package main

import (
	"fmt"
	"strings"
)

func cmdBoot(args []string) {
	dry := hasFlag(args, "--dry-run")
	cfg := loadConfig()
	fmt.Printf("stackd boot — strategy=%s escalate=%v download_missing=%v (%d services)\n",
		cfg.StartStrategy, cfg.Escalate, cfg.DownloadMissing, len(cfg.BootServices))
	if dry {
		fmt.Println("[dry-run: nothing will be changed]")
	} else {
		waitDocker()
	}
	for _, e := range cfg.BootServices {
		stack, svc := splitEntry(e)
		startEntry(cfg, stack, svc, dry)
	}
	if cfg.DownloadMissing {
		downloadMissing(cfg, dry)
	}
	fmt.Println("stackd boot complete.")
}

// startEntry starts one entry with the configured strategy, escalating only if
// the gentle pass leaves it unhealthy.
func startEntry(cfg Config, stack, svc string, dry bool) {
	label := stack
	if svc != "" {
		label = stack + "/" + svc
	}
	first := upArgs(stack, svc, cfg.StartStrategy)
	if dry {
		fmt.Printf("  [dry] %s %s\n", cfg.StacksCmd, strings.Join(first, " "))
		return
	}
	fmt.Printf("--- %s (%s) ---\n", label, cfg.StartStrategy)
	run(cfg.StacksCmd, first...)
	if !cfg.Escalate || entryHealthy(stack, svc) {
		fmt.Printf("  -> %s OK\n", label)
		return
	}
	for _, step := range cfg.Escalation {
		fmt.Printf("  -> %s not healthy, escalating: %s\n", label, step)
		run(cfg.StacksCmd, upArgs(stack, svc, step)...)
		if entryHealthy(stack, svc) {
			fmt.Printf("  -> %s OK after %s\n", label, step)
			return
		}
	}
	fmt.Printf("  -> %s STILL not healthy after escalation\n", label)
}

// entryHealthy = all target containers exist and are running.
func entryHealthy(stack, svc string) bool {
	cs := targetContainers(stack, svc)
	if len(cs) == 0 {
		return false
	}
	for _, c := range cs {
		if !containerRunning(c) {
			return false
		}
	}
	return true
}

// downloadMissing pulls images for every stack NOT in the boot list so they're
// on disk and ready — without starting them (they stay stopped).
func downloadMissing(cfg Config, dry bool) {
	fmt.Println("===== download_missing: pulling images for non-boot stacks (kept stopped) =====")
	bootStacks := map[string]bool{}
	for _, e := range cfg.BootServices {
		s, _ := splitEntry(e)
		bootStacks[s] = true
	}
	for _, st := range allStacks(cfg) {
		if bootStacks[st] {
			continue
		}
		if dry {
			fmt.Printf("  [dry] %s pull %s\n", cfg.StacksCmd, st)
			continue
		}
		fmt.Printf("  pulling %s ...\n", st)
		run(cfg.StacksCmd, "pull", st)
	}
}

// allStacks lists stack names from `stacks ls` (ANSI-stripped).
func allStacks(cfg Config) []string {
	out := runOut(cfg.StacksCmd, "ls")
	var stacks []string
	for _, line := range strings.Split(out, "\n") {
		line = stripANSI(strings.TrimSpace(line))
		if line == "" || strings.Contains(line, "stacks in") {
			continue
		}
		if !strings.ContainsAny(line, " \t:/") { // a bare stack name
			stacks = append(stacks, line)
		}
	}
	return stacks
}

// stripANSI removes color escape sequences so we can parse `stacks ls`.
func stripANSI(s string) string {
	var b strings.Builder
	inEsc := false
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c == 0x1b {
			inEsc = true
			continue
		}
		if inEsc {
			if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') {
				inEsc = false
			}
			continue
		}
		b.WriteByte(c)
	}
	return b.String()
}
