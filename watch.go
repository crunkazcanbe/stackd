package main

import (
	"fmt"
	"time"
)

func cmdWatch(args []string) {
	cfg := loadConfig()
	if hasFlag(args, "--dry-run") {
		fmt.Printf("stackd watch [dry-run] — would guard %d services every %ds (heal with %s, escalate=%v)\n",
			len(cfg.BootServices), cfg.WatchInterval, cfg.StartStrategy, cfg.Escalate)
		return
	}
	fmt.Printf("stackd watch — guarding %d services every %ds\n", len(cfg.BootServices), cfg.WatchInterval)
	waitDocker()
	for {
		for _, e := range cfg.BootServices {
			stack, svc := splitEntry(e)
			if !entryHealthy(stack, svc) {
				fmt.Printf("[watch] %s is down -> healing\n", e)
				startEntry(cfg, stack, svc, false)
			}
		}
		time.Sleep(time.Duration(cfg.WatchInterval) * time.Second)
	}
}
