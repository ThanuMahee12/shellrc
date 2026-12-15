package cmd

import (
	"fmt"

	"github.com/ThanuMahee12/shellrc/internal/paths"

	"github.com/spf13/cobra"
)

func importCmd() *cobra.Command {
	var (
		ns    string
		force bool
	)
	c := &cobra.Command{
		Use:   "import [path]",
		Short: "Import hosts from an existing ssh config into shellrc",
		Long: "Parse Host blocks from an ssh config file (default ~/.ssh/config) and\n" +
			"store them under a namespace. Wildcard/Match blocks and Include\n" +
			"directives are skipped. Existing aliases are kept unless --force.",
		Args: cobra.MaximumNArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			path := ""
			if len(args) == 1 {
				path = args[0]
			}
			if path == "" {
				p, err := paths.UserSSHConfig()
				if err != nil {
					return err
				}
				path = p
			}

			imported, skipped, err := env.ImportConfig(path, ns, force)
			if err != nil {
				return err
			}
			fmt.Printf("imported %d host(s), skipped %d (namespace %q)\n", imported, skipped, nsOr(ns))
			if skipped > 0 && !force {
				fmt.Println("  skipped = already present; re-run with --force to overwrite")
			}
			return nil
		},
	}
	c.Flags().StringVar(&ns, "ns", "default", "namespace to import into")
	c.Flags().BoolVar(&force, "force", false, "overwrite hosts that already exist")
	return c
}
