package lib

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/ascii85"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/google/go-github/v74/github"
	"github.com/sirupsen/logrus"
)

type GithubVarWriter struct {
	client    *github.Client
	Owner     string
	Repo      string
	VarPrefix string
	data      *map[string]string

	SizeLimit uint
	ChunkSize uint
}

const ChunkSize = 16 * 1024         // 16 KB (Github seems to be lying about the maximum size being 48KB per variable, as 36KB produces a 422 too large)
const DefaultSizeLimit = 128 * 1024 // 128 KB

func NewGithubVarWriter(client *github.Client, owner, repo, varPrefix string) *GithubVarWriter {
	if varPrefix == "" {
		varPrefix = "ghkv"
	}
	defaultData := map[string]string{}
	return &GithubVarWriter{
		client:    client,
		Owner:     owner,
		Repo:      repo,
		VarPrefix: varPrefix,
		SizeLimit: DefaultSizeLimit,
		ChunkSize: ChunkSize,
		data:      &defaultData,
	}
}

func (w *GithubVarWriter) ValidateRepoExists(ctx context.Context) error {
	_, resp, err := w.client.Repositories.Get(ctx, w.Owner, w.Repo)
	if resp != nil && resp.StatusCode == 404 {
		return fmt.Errorf("repository %s/%s not found or you are not authorized to access it", w.Owner, w.Repo)
	}
	if err != nil {
		return fmt.Errorf("failed to validate repository exists: %w", err)
	}
	return nil
}

// Deletes all associated github variables from the github repo that are part of this writer's data
func (w *GithubVarWriter) Clean(dryRun bool) error {
	ctx := context.Background()

	page := 1
	prefix := strings.ToUpper(w.VarPrefix + "_")
	for {
		variables, _, err := w.client.Actions.ListRepoVariables(ctx, w.Owner, w.Repo, &github.ListOptions{
			PerPage: 200,
			Page:    page,
		})
		if err != nil {
			return fmt.Errorf("failed to list repository variables: %w", err)
		}
		if variables == nil || len(variables.Variables) == 0 {
			break
		}

		for _, v := range variables.Variables {
			if strings.HasPrefix(strings.ToUpper(v.Name), prefix) {
				if dryRun {
					fmt.Printf("[Dry Run] Would delete variable %s\n", v.Name)
					continue
				} else {
					_, err := w.client.Actions.DeleteRepoVariable(ctx, w.Owner, w.Repo, v.Name)
					if err != nil {
						return fmt.Errorf("failed to delete variable %s: %w", v.Name, err)
					}
					logrus.Infof("Deleted variable %s", v.Name)
					page = 1 // Reset page to 1 as the list has changed
				}
			}
		}
		page++
	}

	return nil
}

func (w *GithubVarWriter) Get(key string) (string, bool) {
	if w.data == nil {
		return "", false
	}
	val, ok := (*w.data)[key]
	return val, ok
}

func (w *GithubVarWriter) Set(key, value string) {
	if w.data == nil {
		w.data = &map[string]string{}
	}
	(*w.data)[key] = value
}

func (w *GithubVarWriter) Delete(key string) {
	if w.data == nil {
		return
	}
	delete(*w.data, key)
}

func (w *GithubVarWriter) Keys() []string {
	if w.data == nil {
		return []string{}
	}
	keys := make([]string, 0, len(*w.data))
	for k := range *w.data {
		keys = append(keys, k)
	}
	return keys
}

func (w *GithubVarWriter) CreateOrUpdateVariable(ctx context.Context, name, value string) error {
	ghvar, resp, err := w.client.Actions.GetRepoVariable(ctx, w.Owner, w.Repo, name)
	if err != nil {
		if resp != nil && resp.StatusCode != 404 {
			return err
		}
	}

	if ghvar != nil {
		ghvar.Value = value
		_, err := w.client.Actions.UpdateRepoVariable(ctx, w.Owner, w.Repo, ghvar)
		return err
	} else {
		newVar := &github.ActionsVariable{
			Name:  name,
			Value: value,
		}
		_, err := w.client.Actions.CreateRepoVariable(ctx, w.Owner, w.Repo, newVar)
		if err != nil {
			return err
		}
	}

	return nil
}

func (w *GithubVarWriter) GetVariable(ctx context.Context, name string) (string, bool, error) {
	ghvar, resp, err := w.client.Actions.GetRepoVariable(ctx, w.Owner, w.Repo, name)
	if err != nil {
		if resp != nil && resp.StatusCode == 404 {
			return "", false, nil
		}
		return "", true, err
	}
	if ghvar == nil {
		return "", false, fmt.Errorf("variable %s not found", name)
	}
	return ghvar.Value, true, nil
}

func (w *GithubVarWriter) Write() (n int, err error) {
	ctx := context.Background()
	p, err := json.Marshal(w.data)
	if err != nil {
		return 0, fmt.Errorf("failed to marshal data: %w", err)
	}

	logrus.Tracef("JSON Marshalled with size %d bytes", len(p))

	var compressed bytes.Buffer
	gzipWriter := gzip.NewWriter(&compressed)
	if _, err := gzipWriter.Write(p); err != nil {
		return 0, fmt.Errorf("failed to compress data: %w", err)
	}
	if err := gzipWriter.Close(); err != nil {
		return 0, fmt.Errorf("failed to close gzip writer: %w", err)
	}

	compressedData := compressed.Bytes()

	logrus.Tracef("Gzip Compressed with size %d bytes", len(compressedData))

	encoded := make([]byte, ascii85.MaxEncodedLen(len(compressedData)))
	encodedLen := ascii85.Encode(encoded, compressedData)
	encoded = encoded[:encodedLen]

	logrus.Tracef("Ascii85 Encoded with size %d bytes", len(encoded))

	totalLen := len(encoded)

	if w.SizeLimit > 0 && uint(len(encoded)) > w.SizeLimit {
		return 0, fmt.Errorf("data size %d exceeds limit of %d bytes", len(encoded), w.SizeLimit)
	}

	numChunks := (totalLen + ChunkSize - 1) / ChunkSize

	err = w.CreateOrUpdateVariable(ctx, fmt.Sprintf("%s_total_chunks", w.VarPrefix), fmt.Sprintf("%d", numChunks))
	if err != nil {
		return 0, fmt.Errorf("failed to create/update total chunks variable: %w", err)
	}

	for i := range numChunks {
		start := i * ChunkSize
		end := start + ChunkSize
		if end > totalLen {
			end = totalLen
		}
		chunk := encoded[start:end]
		varName := fmt.Sprintf("%s_chunk_%d", w.VarPrefix, i)

		err = w.CreateOrUpdateVariable(ctx, varName, string(chunk))
		if err != nil {
			return 0, fmt.Errorf("failed to create/update chunk variable %s: %w", varName, err)
		}
	}

	return totalLen, nil
}

func (w *GithubVarWriter) Read() (err error) {
	ctx := context.Background()

	val, exists, err := w.GetVariable(ctx, fmt.Sprintf("%s_total_chunks", w.VarPrefix))
	if !exists {
		defaultData := map[string]string{}
		w.data = &defaultData
		return nil // No data stored
	}
	if err != nil {
		return fmt.Errorf("failed to get total chunks variable: %w", err)
	}

	var totalChunks int
	_, err = fmt.Sscanf(val, "%d", &totalChunks)
	if err != nil {
		return fmt.Errorf("failed to parse total chunks: %w", err)
	}

	var encodedData bytes.Buffer
	for i := 0; i < totalChunks; i++ {
		varName := fmt.Sprintf("%s_chunk_%d", w.VarPrefix, i)
		chunkVar, present, err := w.GetVariable(ctx, varName)
		if err != nil {
			return fmt.Errorf("failed to get chunk variable %s: %w", varName, err)
		}
		if !present {
			return fmt.Errorf("expected chunk variable %s not found", varName)
		}
		encodedData.WriteString(chunkVar)
	}

	var decodedData bytes.Buffer
	asciiDecoder := ascii85.NewDecoder(&encodedData)

	_, err = decodedData.ReadFrom(asciiDecoder)
	if err != nil {
		return fmt.Errorf("failed to decode ascii85 data: %w", err)
	}

	logrus.Tracef("Ascii85 Decoded with expected size %d bytes", encodedData.Len())

	gzipReader, err := gzip.NewReader(&decodedData)
	if err != nil {
		return fmt.Errorf("failed to create gzip reader: %w", err)
	}
	defer gzipReader.Close()

	decoder := json.NewDecoder(gzipReader)
	err = decoder.Decode(&w.data)
	if err != nil {
		return fmt.Errorf("failed to decode JSON data: %w", err)
	}

	return nil
}
