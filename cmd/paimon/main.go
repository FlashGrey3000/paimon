package main

import (
	"fmt"
	"os"

	"github.com/FlashGrey3000/paimon/config"
)

func main() {
	configPath := "examples/schedule.json"

	cfg, err := config.Load(configPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Loaded %d task(s)\n", len(cfg.Tasks))

	for _, task := range cfg.Tasks {
		fmt.Printf("- %s at %s\n", task.Name, task.Schedule.Time)
	}
}