package cmd

import (
	"fmt"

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
		Long: "Parse Host blocks from an ssh config file (default: the configured\n" +
			"user_config, ~/.ssh/config) and store them under a namespace. Wildcard/\n" +
			"Match blocks and Include directives are skipped. Existing aliases are\n" +
			"kept unless --force.",
		Args: cobra.MaximumNArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			path := env.Settings.UserConfig()
			if len(args) == 1 {
				path = args[0]
			}
			if ns == "" {
				ns = env.Settings.General.DefaultNamespace
			}

			imported, skipped, err := env.ImportConfig(path, ns, force)
			if err != nil {
				return err
			}
			fmt.Printf("imported %d host(s), skipped %d (namespace %q)\n", imported, skipped, ns)
			if skipped > 0 && !force {
				fmt.Println("  skipped = already present; re-run with --force to overwrite")
			}
			return nil
		},
	}
	c.Flags().StringVar(&ns, "ns", "", "namespace to import into (default: general.default_namespace)")
	c.Flags().BoolVar(&force, "force", false, "overwrite hosts that already exist")
	return c
}
