package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/FlashGrey3000/paimon/config"
	"github.com/FlashGrey3000/paimon/scheduler"
)

func main() {
	configPath := "examples/timetable-7a.json"

	cfg, err := config.Load(configPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Loaded %d task(s)\n", len(cfg.Tasks))

	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	s := scheduler.New(cfg)

	if err := s.Run(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "Scheduler error: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("Paimon stopped")
}