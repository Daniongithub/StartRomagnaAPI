package main

import (
	"fmt"
	"log"
	"os"

	"startromagnaapi/config"
	"startromagnaapi/internal/gtfs"
	"startromagnaapi/internal/notify"
	"startromagnaapi/internal/repository"
)

const commandUsage = `Usage:
  startromagnaapi                     Start the API service.
  startromagnaapi update-static-gtfs  Run the static GTFS import once on a primary host.
`

func runCommand(args []string) int {
	if len(args) == 1 {
		switch args[0] {
		case "-h", "--help":
			fmt.Print(commandUsage)
			return 0
		case "update-static-gtfs":
			return updateStaticOnce()
		}
	}

	fmt.Fprint(os.Stderr, "Invalid command or arguments.\n"+commandUsage)
	return 2
}

func updateStaticOnce() int {
	config.LoadStaticImport()
	if !config.IS_PRIMARY {
		log.Println("Manual static GTFS updates require IS_PRIMARY=true.")
		return 1
	}

	repository.InitStatic()
	defer repository.DB_STATIC.Close()
	err := gtfs.RunStaticUpdate(func(operation string, err error, summary string) {
		notify.ReportErrorBeforeExit(operation, err, "Manual update\n"+summary)
	})
	if err != nil {
		return 1
	}
	notify.SendBeforeExit("Manual static GTFS update completed. All three basins (RA, FC, RN) were updated.")
	return 0
}
