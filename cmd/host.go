package cmd

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/ThanuMahee12/shellrc/internal/model"
	"github.com/ThanuMahee12/shellrc/internal/sshconfig"

	"github.com/spf13/cobra"
)

func addCmd() *cobra.Command {
	var (
		ns, host, user, key, proxy string
		port                       int
		sets                       []string
	)
	c := &cobra.Command{
		Use:   "add <alias>",
		Short: "Add (or replace) an SSH host",
		Long: "Add a host. Common attributes have flags; any other SSH directive\n" +
			"goes through --set Key=Value (repeatable), e.g. --set ForwardAgent=yes.",
		Args: cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			if ns == "" {
				ns = env.Settings.General.DefaultNamespace
			}
			if !model.ValidName(args[0]) {
				return fmt.Errorf("invalid alias %q (use letters, digits, . - _)", args[0])
			}
			if !model.ValidName(ns) {
				return fmt.Errorf("invalid namespace %q (use letters, digits, . - _)", ns)
			}
			h := model.Host{Alias: args[0], Namespace: ns}
			add := func(k, v string) {
				if v != "" {
					h.Directives = append(h.Directives, model.Directive{Keyword: k, Value: v})
				}
			}
			add("HostName", host)
			add("User", user)
			if port != 0 {
				add("Port", strconv.Itoa(port))
			}
			add("IdentityFile", key)
			add("ProxyJump", proxy)
			for _, kv := range sets {
				k, v, ok := strings.Cut(kv, "=")
				if !ok || strings.TrimSpace(k) == "" {
					return fmt.Errorf("--set expects Key=Value, got %q", kv)
				}
				h.Directives = append(h.Directives, model.Directive{
					Keyword: strings.TrimSpace(k), Value: strings.TrimSpace(v),
				})
			}
			if len(h.Directives) == 0 {
				return fmt.Errorf("nothing to add: give --host (HostName) or --set Key=Value")
			}
			if err := env.SaveHost(h); err != nil {
				return err
			}
			fmt.Printf("added %q in namespace %q\n", h.Alias, nsOr(ns))
			return nil
		},
	}
	f := c.Flags()
	f.StringVar(&ns, "ns", "", "namespace (default: general.default_namespace from settings)")
	f.StringVar(&host, "host", "", "HostName (IP or DNS)")
	f.StringVar(&user, "user", "", "User")
	f.IntVar(&port, "port", 0, "Port")
	f.StringVar(&key, "key", "", "IdentityFile path")
	f.StringVar(&proxy, "proxy", "", "ProxyJump host")
	f.StringArrayVar(&sets, "set", nil, "any SSH directive: --set Key=Value (repeatable)")
	return c
}

func listCmd() *cobra.Command {
	var ns string
	c := &cobra.Command{
		Use:     "list",
		Aliases: []string{"ls"},
		Short:   "List hosts (optionally filtered by namespace)",
		Args:    cobra.NoArgs,
		RunE: func(*cobra.Command, []string) error {
			hosts, err := env.Store.List(ns)
			if err != nil {
				return err
			}
			if len(hosts) == 0 {
				fmt.Println("no hosts yet - add one: shellrc add <alias> --host <ip> --user <you>")
				return nil
			}
			fmt.Printf("%-18s %-12s %-22s %s\n", "ALIAS", "NAMESPACE", "HOSTNAME", "USER")
			for _, h := range hosts {
				fmt.Printf("%-18s %-12s %-22s %s\n", h.Alias, h.Namespace, h.Get("HostName"), h.Get("User"))
			}
			return nil
		},
	}
	c.Flags().StringVar(&ns, "ns", "", "filter by namespace")
	return c
}

func showCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "show <alias>",
		Short: "Show a host's full SSH config block",
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			h, ok, err := env.Store.Get(args[0])
			if err != nil {
				return err
			}
			if !ok {
				return fmt.Errorf("no host named %q", args[0])
			}
			fmt.Printf("# namespace: %s\n%s", h.Namespace, sshconfig.RenderHost(h))
			return nil
		},
	}
}

func setCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "set <alias> <Keyword> <Value>",
		Short: "Set or replace any SSH attribute on a host",
		Args:  cobra.MinimumNArgs(3),
		RunE: func(_ *cobra.Command, args []string) error {
			value := strings.Join(args[2:], " ")
			if err := env.SetDirective(args[0], args[1], value); err != nil {
				return err
			}
			fmt.Printf("set %s = %s on %q\n", args[1], value, args[0])
			return nil
		},
	}
}

func unsetCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "unset <alias> <Keyword>",
		Short: "Remove an SSH attribute from a host",
		Args:  cobra.ExactArgs(2),
		RunE: func(_ *cobra.Command, args []string) error {
			removed, err := env.UnsetDirective(args[0], args[1])
			if err != nil {
				return err
			}
			if !removed {
				return fmt.Errorf("%q has no %s directive", args[0], args[1])
			}
			fmt.Printf("unset %s on %q\n", args[1], args[0])
			return nil
		},
	}
}

func rmCmd() *cobra.Command {
	return &cobra.Command{
		Use:     "rm <alias>",
		Aliases: []string{"remove", "delete"},
		Short:   "Delete a host",
		Args:    cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			ok, err := env.DeleteHost(args[0])
			if err != nil {
				return err
			}
			if !ok {
				return fmt.Errorf("no host named %q", args[0])
			}
			fmt.Printf("removed %q\n", args[0])
			return nil
		},
	}
}

func mvCmd() *cobra.Command {
	return &cobra.Command{
		Use:     "mv <alias> <new-namespace>",
		Aliases: []string{"move"},
		Short:   "Move a host to another namespace",
		Args:    cobra.ExactArgs(2),
		RunE: func(_ *cobra.Command, args []string) error {
			ok, err := env.MoveHost(args[0], args[1])
			if err != nil {
				return err
			}
			if !ok {
				return fmt.Errorf("no host named %q", args[0])
			}
			fmt.Printf("moved %q -> namespace %q\n", args[0], args[1])
			return nil
		},
	}
}

func cpCmd() *cobra.Command {
	var ns string
	c := &cobra.Command{
		Use:     "cp <alias> <new-alias>",
		Aliases: []string{"copy"},
		Short:   "Copy a host under a new alias",
		Args:    cobra.ExactArgs(2),
		RunE: func(_ *cobra.Command, args []string) error {
			if err := env.CopyHost(args[0], args[1], ns); err != nil {
				return err
			}
			fmt.Printf("copied %q -> %q\n", args[0], args[1])
			return nil
		},
	}
	c.Flags().StringVar(&ns, "ns", "", "target namespace (default: same as source)")
	return c
}

// nsOr returns "default" for an empty namespace, for display.
func nsOr(ns string) string {
	if ns == "" {
		return "default"
	}
	return ns
}
