package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var includeValues bool

var listCmd = &cobra.Command{
	Use:     "list",
	Aliases: []string{"ls", "l"},
	Short:   "List all keys tored in the GitHub Actions variables",
	Run: func(cmd *cobra.Command, args []string) {
		keys := githubVarWriter.Keys()
		for _, key := range keys {
			if includeValues {
				if val, ok := githubVarWriter.Get(key); ok {
					fmt.Printf("%s: %s\n", key, val)
				}
			} else {
				fmt.Println(key)
			}
		}
	},
}

func init() {
	listCmd.Flags().BoolVarP(&includeValues, "values", "v", false, "Include values in the output")
	rootCmd.AddCommand(listCmd)
}
