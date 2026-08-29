// Package config resolves Redoubt's runtime settings from defaults,
// an optional config.yaml, and CLI flags (flags win).
package config

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// Config holds all runtime-configurable settings.
type Config struct {
	Port          int    `yaml:"port"`
	Bind          string `yaml:"bind"`
	DBPath        string `yaml:"db"`
	HouseholdSize int    `yaml:"household_size"`
	Units         string `yaml:"units"`
	NoBrowser     bool   `yaml:"-"`
}

const (
	defaultPort          = 8080
	defaultBind          = "localhost"
	defaultDBName        = "prepper.db"
	defaultHouseholdSize = 1
	defaultUnits         = "imperial"
)

// fileConfig mirrors Config but every field is a pointer so we can tell
// "not present in config.yaml" apart from "explicitly zero".
type fileConfig struct {
	Port          *int    `yaml:"port"`
	Bind          *string `yaml:"bind"`
	DBPath        *string `yaml:"db"`
	HouseholdSize *int    `yaml:"household_size"`
	Units         *string `yaml:"units"`
}

// Load resolves the final Config from defaults, an optional config.yaml
// (next to the executable, or at the path given by -config), and CLI flags.
// Flags always take precedence over the config file.
func Load(args []string) (Config, error) {
	exeDir, err := executableDir()
	if err != nil {
		return Config{}, err
	}

	fs := flag.NewFlagSet("redoubt", flag.ExitOnError)
	port := fs.Int("port", 0, "HTTP port to listen on (default 8080)")
	bind := fs.String("bind", "", "address to bind to, e.g. localhost or 0.0.0.0 (default localhost)")
	dbPath := fs.String("db", "", "path to the SQLite database file (default prepper.db next to the executable)")
	configPath := fs.String("config", filepath.Join(exeDir, "config.yaml"), "path to config.yaml")
	noBrowser := fs.Bool("no-browser", false, "do not attempt to open a browser on startup")
	if err := fs.Parse(args); err != nil {
		return Config{}, err
	}

	cfg := Config{
		Port:          defaultPort,
		Bind:          defaultBind,
		DBPath:        filepath.Join(exeDir, defaultDBName),
		HouseholdSize: defaultHouseholdSize,
		Units:         defaultUnits,
	}

	if fc, err := loadFile(*configPath); err != nil {
		return Config{}, err
	} else if fc != nil {
		applyFile(&cfg, fc)
	}

	fs.Visit(func(f *flag.Flag) {
		switch f.Name {
		case "port":
			cfg.Port = *port
		case "bind":
			cfg.Bind = *bind
		case "db":
			cfg.DBPath = *dbPath
		}
	})
	cfg.NoBrowser = *noBrowser

	return cfg, nil
}

func loadFile(path string) (*fileConfig, error) {
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("reading config file %s: %w", path, err)
	}
	var fc fileConfig
	if err := yaml.Unmarshal(data, &fc); err != nil {
		return nil, fmt.Errorf("parsing config file %s: %w", path, err)
	}
	return &fc, nil
}

func applyFile(cfg *Config, fc *fileConfig) {
	if fc.Port != nil {
		cfg.Port = *fc.Port
	}
	if fc.Bind != nil {
		cfg.Bind = *fc.Bind
	}
	if fc.DBPath != nil {
		cfg.DBPath = *fc.DBPath
	}
	if fc.HouseholdSize != nil {
		cfg.HouseholdSize = *fc.HouseholdSize
	}
	if fc.Units != nil {
		cfg.Units = *fc.Units
	}
}

func executableDir() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", fmt.Errorf("locating executable: %w", err)
	}
	resolved, err := filepath.EvalSymlinks(exe)
	if err != nil {
		return "", fmt.Errorf("resolving executable path: %w", err)
	}
	return filepath.Dir(resolved), nil
}
