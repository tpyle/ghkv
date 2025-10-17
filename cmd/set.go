package cmd

import (
	"os"

	"github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
)

var setCmd = &cobra.Command{
	Use:     "set <key> <value>",
	Aliases: []string{"s"},
	Short:   "Set a key-value pair in the GitHub Actions variables",
	Long: `Set a key-value pair in the GitHub Actions variables

Arguments:
  key     The key to set
  value   The value to associate with the key`,
	Args: cobra.ExactArgs(2),
	PreRunE: func(cmd *cobra.Command, args []string) error {
		if failedRead {
			logrus.Error("Cannot set key-value pair as existing variables could not be read")
			os.Exit(1)
		}
		return nil
	},
	Run: func(cmd *cobra.Command, args []string) {
		githubVarWriter.Set(args[0], args[1])
	},
}

func init() {
	rootCmd.AddCommand(setCmd)
}
