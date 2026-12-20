package application

// Config is the application's resolved configuration: a plain value object with
// every path already expanded to an absolute location by the time it reaches
// the core. The TOML schema, file generation, and `~` expansion all live in
// infrastructure/settings, which adapts the on-disk file into this struct —
// so the application never touches a config file format or the user's home dir.
type Config struct {
	Home         string // ~/.shellrc (program assets)
	SettingsPath string // ~/.shellrc/settings.toml

	DefaultNamespace string            // namespace for new hosts
	DBPath           string            // resolved SQLite store path
	LogDir           string            // resolved active-log directory
	SSHConfigDir     string            // resolved dir for generated <namespace>.config
	UserConfig       string            // resolved ~/.ssh/config that Includes them
	IncludeLine      string            // the Include line written into UserConfig
	ManageInclude    bool              // auto-maintain that Include line
	Defaults         map[string]string // [ssh.defaults] applied to every host
}
