// Package cmd defines shellrc's cobra command tree. Commands operate on a shared
// *app.Env built by the root's PersistentPreRunE - that is the "assert/ensure"
// guard, run before every command so ~/.shellrc always exists first.
package cmd

import (
	"github.com/ThanuMahee12/shellrc/internal/app"

	"github.com/spf13/cobra"
)

var (
	version string   // set by Execute
	env     *app.Env // built per-invocation by the ensure guard
)

// Execute builds the command tree and runs it.
func Execute(v string) error {
	version = v
	return newRoot().Execute()
}

func newRoot() *cobra.Command {
	root := &cobra.Command{
		Use:           "shellrc",
		Short:         "Interactive, OS-aware SSH config & shortcut manager",
		SilenceUsage:  true,
		SilenceErrors: true,
		PersistentPreRunE: func(cmd *cobra.Command, _ []string) error {
			// `version` needs no app home; everything else self-heals first.
			if cmd.Name() == "version" {
				return nil
			}
			e, err := app.Ensure(version)
			if err != nil {
				return err
			}
			env = e
			return nil
		},
		PersistentPostRunE: func(_ *cobra.Command, _ []string) error {
			if env != nil {
				return env.Close()
			}
			return nil
		},
	}

	root.AddCommand(
		initCmd(),
		statusCmd(),
		generateCmd(),
		versionCmd(),
		addCmd(),
		listCmd(),
		showCmd(),
		setCmd(),
		unsetCmd(),
		rmCmd(),
		mvCmd(),
		cpCmd(),
		importCmd(),
	)
	return root
}
