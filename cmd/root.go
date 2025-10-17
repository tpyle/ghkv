package cmd

import (
	"fmt"
	"os"

	"github.com/google/go-github/v74/github"
	"github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
	"github.com/tpyle/ghkv/lib"
)

var owner string
var repo string
var token string

var githubVarWriter *lib.GithubVarWriter
var failedRead bool

var rootCmd = &cobra.Command{
	Use:   "ghkv",
	Short: "A tool to store large key-value data in GitHub Actions variables",
	Long:  `ghkv is a command-line tool that allows you to store and retrieve large key-value data in GitHub Actions variables by condensing, compressing, and splitting into multiple parts.`,
	Run: func(cmd *cobra.Command, args []string) {
		cmd.Help()
	},
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		err := validateGlobalFlags()
		if err != nil {
			return err
		}

		client := github.NewTokenClient(cmd.Context(), token)
		githubVarWriter = lib.NewGithubVarWriter(client, owner, repo, "")

		err = githubVarWriter.ValidateRepoExists(cmd.Context())
		if err != nil {
			logrus.Error(err)
			os.Exit(1)
		}

		err = githubVarWriter.Read()

		if err != nil {
			failedRead = true
			logrus.Warnf("Failed to read existing variables: %v", err)
		}

		return nil
	},
	PersistentPostRun: func(cmd *cobra.Command, args []string) {
		if !failedRead {
			written, err := githubVarWriter.Write()
			if err != nil {
				logrus.WithError(err).Error("Failed to write variables")
			}
			logrus.Debugf("Wrote %d bytes", written)
		}
	},
}

func validateGlobalFlags() error {
	// Handle token validation - check flag first, then environment variable
	if token == "" {
		if envToken := os.Getenv("GITHUB_TOKEN"); envToken != "" {
			token = envToken
		} else {
			return fmt.Errorf("token flag or GITHUB_TOKEN environment variable is required")
		}
	}

	// Additional validation logic can go here
	return nil
}

func init() {
	rootCmd.PersistentFlags().StringVarP(&owner, "owner", "o", "", "GitHub repository owner")
	rootCmd.PersistentFlags().StringVarP(&repo, "repo", "r", "", "GitHub repository name")
	rootCmd.PersistentFlags().StringVarP(&token, "token", "t", "", "GitHub personal access token. If not set, the GITHUB_TOKEN environment variable will be used")

	rootCmd.MarkPersistentFlagRequired("owner")
	rootCmd.MarkPersistentFlagRequired("repo")
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}
