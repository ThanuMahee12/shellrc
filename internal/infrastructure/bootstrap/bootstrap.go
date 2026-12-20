// Package bootstrap is the composition root: the single place allowed to depend
// on every layer, where concrete infrastructure adapters are constructed and
// injected into the application service through its ports. It also carries the
// self-healing "ensure" guard that runs before every command, so the program
// never acts on a half-set-up machine.
package bootstrap

import (
	"fmt"
	"os"

	"github.com/ThanuMahee12/shellrc/internal/application"
	"github.com/ThanuMahee12/shellrc/internal/infrastructure/filesystem"
	"github.com/ThanuMahee12/shellrc/internal/infrastructure/logging"
	"github.com/ThanuMahee12/shellrc/internal/infrastructure/persistence"
	"github.com/ThanuMahee12/shellrc/internal/infrastructure/platform"
	"github.com/ThanuMahee12/shellrc/internal/infrastructure/settings"
	"github.com/ThanuMahee12/shellrc/internal/infrastructure/sshconfig"
)

// Ensure is the guard run at the start of EVERY command. It self-heals a
// machine: creates ~/.shellrc, loads (generating on first run) settings.toml,
// starts the event log, opens/migrates the store, caches system info, and wires
// all of it into the application service. Callers must Close the result.
func Ensure(version string) (*application.Service, error) {
	home, err := platform.Home()
	if err != nil {
		return nil, fmt.Errorf("resolve home: %w", err)
	}
	if err := os.MkdirAll(home, 0o700); err != nil {
		return nil, fmt.Errorf("create %s: %w", home, err)
	}

	settingsPath := platform.SettingsPath(home)
	cfg, err := settings.Load(settingsPath)
	if err != nil {
		return nil, fmt.Errorf("load settings: %w", err)
	}
	appCfg := cfg.ToConfig(home, settingsPath)

	if err := logging.Init(logging.Options{
		Dir:        appCfg.LogDir,
		FileName:   cfg.Log.File,
		MaxSizeMB:  cfg.Log.MaxSizeMB,
		MaxBackups: cfg.Log.MaxBackups,
		MaxAgeDays: cfg.Log.RetentionDays,
		Compress:   cfg.Log.Compress,
		Level:      cfg.LogLevel(),
	}); err != nil {
		return nil, fmt.Errorf("init event log: %w", err)
	}

	store, err := persistence.Open(appCfg.DBPath)
	if err != nil {
		return nil, fmt.Errorf("open store: %w", err)
	}

	sys := platform.Detect()
	if err := store.SaveSystem(sys, version); err != nil {
		store.Close()
		return nil, fmt.Errorf("cache system info: %w", err)
	}

	logging.Event("startup", "version", version, "os", sys.OS, "arch", sys.Arch)

	svc := &application.Service{
		Store:   store,
		Render:  sshconfig.Codec{},
		Parser:  sshconfig.Codec{},
		Files:   filesystem.ConfigFiles{},
		Log:     logging.Port(),
		Config:  appCfg,
		Sys:     sys,
		Version: version,
		OnClose: func() error {
			err := store.Close()
			_ = logging.Close()
			return err
		},
	}
	return svc, nil
}
