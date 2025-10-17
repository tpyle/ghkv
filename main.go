package main

import (
	"github.com/tpyle/ghkv/cmd"
)

func main() {
	// ctx := context.Background()

	cmd.Execute()

	// github_token := os.Getenv("GITHUB_TOKEN")
	// client := github.NewTokenClient(ctx, github_token)

	// writer := NewGithubVarWriter(client, "zebratechnologies", "alt-trifecta", "")

	// err := writer.Read()
	// if err != nil {
	// 	panic(err)
	// }
	// println("Read successfully")

	// for i := 0; i < 10000; i++ {
	// 	writer.Set(fmt.Sprintf("var%d", i), "someothervalue")
	// }

	// written, err := writer.Write()
	// if err != nil {
	// 	panic(err)
	// }
	// println("Wrote", written, "bytes")
}
