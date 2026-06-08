package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

const (
	bootUnitPath  = "/etc/systemd/system/stackd-boot.service"
	watchUnitPath = "/etc/systemd/system/stackd-watch.service"
	binPath       = "/usr/local/bin/stackd"
)

func cmdInstall(args []string) {
	dry := hasFlag(args, "--dry-run")
	home, _ := os.UserHomeDir()
	cfgDir := configDir()
	cfg := defaultConfig()

	fmt.Println("stackd install:")

	// 1) make sure the stacks program (our dependency) is present
	if _, err := os.Stat(cfg.StacksCmd); err != nil {
		fmt.Printf("  ! stacks not found at %s — install it or set stacks_cmd in the config.\n", cfg.StacksCmd)
	} else {
		fmt.Printf("  ✓ stacks found at %s\n", cfg.StacksCmd)
	}

	// 2) default config (never clobbers an existing one)
	if dry {
		fmt.Printf("  [dry] would write default config to %s (if missing)\n", configPath())
	} else if err := writeDefaultConfig(); err != nil {
		fmt.Printf("  ! config write failed: %v\n", err)
	} else {
		fmt.Printf("  ✓ config at %s\n", configPath())
	}

	// 3) systemd units (carry HOME + STACKD_CONFIG_DIR so root resolves config)
	boot := unitBoot(home, cfgDir)
	watch := unitWatch(home, cfgDir)
	if dry {
		fmt.Printf("\n----- %s -----\n%s\n----- %s -----\n%s\n", bootUnitPath, boot, watchUnitPath, watch)
	} else {
		writeRoot(bootUnitPath, boot)
		writeRoot(watchUnitPath, watch)
		run("systemctl", "daemon-reload")
		fmt.Println("  ✓ systemd units written + daemon reloaded")
	}

	// 4) disable Docker's own autostart (set every container restart=no)
	ids := strings.Fields(runOut("docker", "ps", "-aq"))
	if dry {
		fmt.Printf("  [dry] would set restart=no on %d containers (disables docker autostart)\n", len(ids))
	} else if len(ids) > 0 {
		_ = exec.Command("docker", append([]string{"update", "--restart=no"}, ids...)...).Run()
		fmt.Printf("  ✓ restart=no on %d containers (docker autostart off; stackd is in charge)\n", len(ids))
	}

	fmt.Println()
	if dry {
		fmt.Println("[dry-run] nothing changed. Run without --dry-run to apply, then enable:")
	} else {
		fmt.Println("Installed. Enable at boot with:")
	}
	fmt.Println("  sudo systemctl enable stackd-boot.service stackd-watch.service")
	fmt.Println("  sudo systemctl disable docker-stacks.service docker-watchdog.service   # retire the old ones")
}

func cmdUninstall(args []string) {
	run("systemctl", "disable", "--now", "stackd-boot.service", "stackd-watch.service")
	os.Remove(bootUnitPath)
	os.Remove(watchUnitPath)
	run("systemctl", "daemon-reload")
	fmt.Println("stackd uninstalled (units removed). Config kept at", configPath())
}

func writeRoot(path, content string) {
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		fmt.Printf("  ! write %s failed (need sudo?): %v\n", path, err)
	}
}

func unitBoot(home, cfgDir string) string {
	return fmt.Sprintf(`[Unit]
Description=stackd — bring up the 24/7 stacks (drives the stacks program)
After=docker.service docker-direct.service network-online.target
Wants=docker.service

[Service]
Type=oneshot
RemainAfterExit=yes
Environment=HOME=%s
Environment=STACKD_CONFIG_DIR=%s
ExecStart=%s boot
TimeoutStartSec=7200
OOMScoreAdjust=-1000
StandardOutput=journal
StandardError=journal

[Install]
WantedBy=multi-user.target
`, home, cfgDir, binPath)
}

func unitWatch(home, cfgDir string) string {
	return fmt.Sprintf(`[Unit]
Description=stackd — watchdog keeping the 24/7 stacks alive
After=stackd-boot.service
Wants=stackd-boot.service

[Service]
Type=simple
Environment=HOME=%s
Environment=STACKD_CONFIG_DIR=%s
ExecStart=%s watch
Restart=always
RestartSec=5
OOMScoreAdjust=-800
StandardOutput=journal
StandardError=journal

[Install]
WantedBy=multi-user.target
`, home, cfgDir, binPath)
}
