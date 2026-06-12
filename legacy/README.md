# Legacy boot/watchdog artifacts (RETIRED 2026-06-12)

These are the old, separate Docker-startup pieces that the **main `stacks` Go
program** now replaces entirely (`stacks up --boot`, `stacks watch`,
`stacks boot install`). Kept here only as a backup; removed from the live system.

- `stacks-up.service`           — old service: ran `stackd boot` + `stackd watch`
- `stackd-boot/-watch.service`  — earlier split units for the stackd daemon
- `docker-stacks*.service`, `docker-watchdog.service` — even older bring-up units
- `docker-stacks-up`            — the original shell boot script

The `stackd` daemon source itself is the rest of this repo (also retired in favor
of the boot engine living inside `stacksgo/lib/boot.go`).
