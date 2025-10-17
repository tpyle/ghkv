package cmd

import (
	"os"

	"github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
)

var deleteCmd = &cobra.Command{
	Use:     "delete <key>",
	Aliases: []string{"d", "rm"},
	Short:   "Delete a key-value pair from the GitHub Actions variables",
	Long: `Delete a key-value pair from the GitHub Actions variables

Arguments:
  key     The key to delete`,
	Args: cobra.ExactArgs(1),
	PreRunE: func(cmd *cobra.Command, args []string) error {
		if failedRead {
			logrus.Error("Cannot delete key-value pair as existing variables could not be read")
			os.Exit(1)
		}
		return nil
	},
	Run: func(cmd *cobra.Command, args []string) {
		val, present := githubVarWriter.Get(args[0])
		if !present {
			logrus.Errorf("Key '%s' not found", args[0])
			os.Exit(1)
		}
		githubVarWriter.Delete(args[0])
		println(val)
	},
}

func init() {
	rootCmd.AddCommand(deleteCmd)
}
