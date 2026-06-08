package main

import (
	"os"
	"os/user"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

type Config struct {
	StartStrategy   string   `yaml:"start_strategy"`   // repair | fix | recreate
	Escalate        bool     `yaml:"escalate"`         // escalate if the gentle pass is unhealthy
	Escalation      []string `yaml:"escalation"`       // ordered steps tried only if needed
	DownloadMissing bool     `yaml:"download_missing"` // pull images for every stack (don't start)
	WatchInterval   int      `yaml:"watch_interval"`   // seconds between watchdog checks
	StacksCmd       string   `yaml:"stacks_cmd"`       // path to the stacks program
	BootServices    []string `yaml:"boot_services"`    // the 24/7 list (stack OR stack/service)
}

func defaultConfig() Config {
	return Config{
		StartStrategy:   "repair",
		Escalate:        true,
		Escalation:      []string{"recreate", "fix"},
		DownloadMissing: true,
		WatchInterval:   30,
		StacksCmd:       "/usr/local/bin/stacks",
		BootServices:    defaultBootServices,
	}
}

var defaultBootServices = []string{
	"net_2/traefik", "net_2/sablier", "net_2/errorpages",
	"net_2/crowdsec_bouncer", "net_2/pangolin-client",
	"net_3/pangolin", "net_3/gerbil", "net_3/authentik_server", "net_3/authentik_worker",
	"net_0/cloudflaredtunnelcore",
	"net_1/pihole", "net_1/adguardhome", "net_1/technitium", "net_1/tailscaleisp",
	"db_2/authentik_db", "db_2/authentik_redis",
	"dev_4/bellzloader",
}

// configDir resolves where stackd's config lives, robustly enough to work when
// the boot service runs as root: $STACKD_CONFIG_DIR -> invoking user's home
// (under sudo) -> $XDG_CONFIG_HOME/stackd -> ~/.config/stackd.
func configDir() string {
	if d := os.Getenv("STACKD_CONFIG_DIR"); d != "" {
		return d
	}
	if su := os.Getenv("SUDO_USER"); su != "" {
		if u, err := user.Lookup(su); err == nil {
			return filepath.Join(u.HomeDir, ".config", "stackd")
		}
	}
	if x := os.Getenv("XDG_CONFIG_HOME"); x != "" {
		return filepath.Join(x, "stackd")
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config", "stackd")
}

func configPath() string { return filepath.Join(configDir(), "config.yaml") }

func loadConfig() Config {
	cfg := defaultConfig()
	data, err := os.ReadFile(configPath())
	if err != nil {
		return cfg // file missing -> defaults
	}
	_ = yaml.Unmarshal(data, &cfg)
	if cfg.StacksCmd == "" {
		cfg.StacksCmd = "/usr/local/bin/stacks"
	}
	if cfg.WatchInterval <= 0 {
		cfg.WatchInterval = 30
	}
	if cfg.StartStrategy == "" {
		cfg.StartStrategy = "repair"
	}
	return cfg
}

// writeDefaultConfig writes the commented default config if none exists.
func writeDefaultConfig() error {
	p := configPath()
	if _, err := os.Stat(p); err == nil {
		return nil // already exists — don't clobber the user's edits
	}
	if err := os.MkdirAll(configDir(), 0o755); err != nil {
		return err
	}
	return os.WriteFile(p, []byte(defaultConfigYAML), 0o644)
}

const defaultConfigYAML = "# stackd — keeps your 24/7 stacks running, on top of the `stacks` program.\n" + `
# How stackd starts each service on the first (gentle) pass:
#   repair   -> stacks up <x> repair    (non-destructive, recommended)
#   recreate -> stacks up <x> recreate  (force re-create)
#   fix      -> stacks up <x> fix        (deep fix)
start_strategy: repair

# If the gentle pass leaves a service unhealthy, try these in order (only if
# needed). Set escalate: false to never escalate.
escalate: true
escalation: [recreate, fix]

# Download any images NOT on disk for ALL stacks (so nothing has to pull at
# first use) but DON'T start them — they stay stopped. false = skip.
download_missing: true

# Watchdog: seconds between checks.
watch_interval: 30

# The stacks program stackd drives.
stacks_cmd: /usr/local/bin/stacks

# THE 24/7 LIST. Each line is a whole stack (e.g. "net_1") OR a single service
# (e.g. "net_1/pihole"). ONLY these start at boot and are kept alive.
boot_services:
  - net_2/traefik
  - net_2/sablier
  - net_2/errorpages
  - net_2/crowdsec_bouncer
  - net_2/pangolin-client
  - net_3/pangolin
  - net_3/gerbil
  - net_3/authentik_server
  - net_3/authentik_worker
  - net_0/cloudflaredtunnelcore
  - net_1/pihole
  - net_1/adguardhome
  - net_1/technitium
  - net_1/tailscaleisp
  - db_2/authentik_db
  - db_2/authentik_redis
  - dev_4/bellzloader
`
