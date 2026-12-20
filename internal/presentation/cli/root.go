// Package cli is shellrc's presentation layer: the cobra command tree. It is the
// outermost ring — it depends inward on the application service and the domain
// model, and it reaches the composition root (bootstrap) only to build that
// service. Commands operate on a shared *application.Service built by the root's
// PersistentPreRunE, the "assert/ensure" guard run before every command.
package cli

import (
	"github.com/ThanuMahee12/shellrc/internal/application"
	"github.com/ThanuMahee12/shellrc/internal/infrastructure/bootstrap"

	"github.com/spf13/cobra"
)

var (
	version string               // set by Execute
	svc     *application.Service // built per-invocation by the ensure guard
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
			s, err := bootstrap.Ensure(version)
			if err != nil {
				return err
			}
			svc = s
			return nil
		},
		PersistentPostRunE: func(_ *cobra.Command, _ []string) error {
			if svc != nil {
				return svc.Close()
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
