package cmd

import (
	"os"

	"github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
)

var dryRun bool
var cleanCmd = &cobra.Command{
	Use:   "clean",
	Short: "Delete github actions variables associated with this program",
	Long:  `Deletes all associated github actions variables associated with this program`,
	Run: func(cmd *cobra.Command, args []string) {
		err := githubVarWriter.Clean(dryRun)
		if err != nil {
			logrus.Fatalf("Failed to clean variables: %v", err)
		}
		os.Exit(0)
	},
}

func init() {
	cleanCmd.Flags().BoolVar(&dryRun, "dry-run", false, "Perform a trial run with no changes made")
	rootCmd.AddCommand(cleanCmd)
}
