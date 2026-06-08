package main

import "fmt"

func cmdStatus(args []string) {
	cfg := loadConfig()
	fmt.Printf("stackd config: %s\n", configPath())
	fmt.Printf("  start_strategy  : %s\n", cfg.StartStrategy)
	fmt.Printf("  escalate        : %v  %v\n", cfg.Escalate, cfg.Escalation)
	fmt.Printf("  download_missing: %v\n", cfg.DownloadMissing)
	fmt.Printf("  watch_interval  : %ds\n", cfg.WatchInterval)
	fmt.Printf("  stacks_cmd      : %s\n", cfg.StacksCmd)
	fmt.Printf("\n24/7 boot list (%d):\n", len(cfg.BootServices))
	upTotal := 0
	for _, e := range cfg.BootServices {
		stack, svc := splitEntry(e)
		cs := targetContainers(stack, svc)
		up := 0
		for _, c := range cs {
			if containerRunning(c) {
				up++
			}
		}
		state := "DOWN"
		switch {
		case len(cs) == 0:
			state = "— (not created)"
		case up == len(cs):
			state = "UP"
			upTotal++
		case up > 0:
			state = fmt.Sprintf("%d/%d up", up, len(cs))
		}
		fmt.Printf("  %-30s %s\n", e, state)
	}
	fmt.Printf("\n%d/%d entries fully up\n", upTotal, len(cfg.BootServices))
}
