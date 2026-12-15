package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

func initCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "init",
		Short: "Set up ~/.shellrc on this machine and link ~/.ssh/config",
		Args:  cobra.NoArgs,
		RunE:  func(*cobra.Command, []string) error { return env.Init() },
	}
}

func statusCmd() *cobra.Command {
	return &cobra.Command{
		Use:     "status",
		Aliases: []string{"doctor"},
		Short:   "Show where shellrc lives and what it detected",
		Args:    cobra.NoArgs,
		RunE:    func(*cobra.Command, []string) error { return env.Status() },
	}
}

func generateCmd() *cobra.Command {
	return &cobra.Command{
		Use:     "generate",
		Aliases: []string{"gen"},
		Short:   "Regenerate ~/.ssh/.shellrc/*.config from the store",
		Args:    cobra.NoArgs,
		RunE: func(*cobra.Command, []string) error {
			if err := env.Generate(); err != nil {
				return err
			}
			fmt.Println("regenerated ~/.ssh/.shellrc/*.config")
			return nil
		},
	}
}

func versionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print the shellrc version",
		Args:  cobra.NoArgs,
		Run:   func(*cobra.Command, []string) { fmt.Println("shellrc " + version) },
	}
}
