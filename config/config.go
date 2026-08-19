package config

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"time"
)

type Config struct {
	Tasks []Task `json:"tasks"`
}

type Task struct {
	Name     string   `json:"name"`
	Schedule Schedule `json:"schedule"`
	Action   Action   `json:"action"`
}

type Schedule struct {
	Days []string `json:"days"`
	Time string   `json:"time"`
}

type Action struct {
	Type   string            `json:"type"`
	Params map[string]string `json:"params,omitempty"`
}

var validDays = map[string]bool{
	"monday":    true,
	"tuesday":   true,
	"wednesday": true,
	"thursday":  true,
	"friday":    true,
	"saturday":  true,
	"sunday":    true,
}

var validActions = map[string]bool{
	"log":            true,
	"script":         true,
	"online_class":   true,
	"lms_attendance": true,
}

func Load(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, fmt.Errorf("reading config: %w", err)
	}

	var config Config

	if err := json.Unmarshal(data, &config); err != nil {
		return Config{}, fmt.Errorf("parsing config: %w", err)
	}

	if err := config.Validate(); err != nil {
		return Config{}, fmt.Errorf("invalid config: %w", err)
	}

	return config, nil
}

func (c Config) Validate() error {
	if len(c.Tasks) == 0 {
		return fmt.Errorf("no tasks defined")
	}

	for i, task := range c.Tasks {
		if err := task.Validate(); err != nil {
			return fmt.Errorf("task %d: %w", i, err)
		}
	}

	return nil
}

func (t Task) Validate() error {
	if t.Name == "" {
		return fmt.Errorf("name cannot be empty")
	}

	if err := t.Schedule.Validate(); err != nil {
		return fmt.Errorf("schedule: %w", err)
	}

	if err := t.Action.Validate(); err != nil {
		return fmt.Errorf("action: %w", err)
	}

	return nil
}

func (s Schedule) Validate() error {
	if len(s.Days) == 0 {
		return fmt.Errorf("at least one day must be specified")
	}

	for _, day := range s.Days {
		if !validDays[day] {
			return fmt.Errorf("invalid day %q", day)
		}
	}

	if _, err := time.Parse("15:04", s.Time); err != nil {
		return fmt.Errorf("invalid time %q (expected HH:MM)", s.Time)
	}

	return nil
}

func (a Action) Validate() error {
	if !validActions[a.Type] {
		return fmt.Errorf("invalid action type %q", a.Type)
	}

	switch a.Type {
	case "log":
		if a.Params["message"] == "" {
			return fmt.Errorf("log action requires a message")
		}

	case "script":
		if a.Params["path"] == "" {
			return fmt.Errorf("script action requires a path")
		}

	case "online_class", "lms_attendance":
		if _, err := a.Duration(); err != nil {
			return err
		}
	}

	return nil
}

// Duration returns the configured active window for time-bound actions.
func (a Action) Duration() (time.Duration, error) {
	minutes, ok := a.Params["duration_minutes"]
	if !ok {
		return 0, fmt.Errorf("%s action requires duration_minutes", a.Type)
	}

	value, err := strconv.Atoi(minutes)
	if err != nil || value <= 0 {
		return 0, fmt.Errorf(
			"invalid duration_minutes %q (expected a positive integer)",
			minutes,
		)
	}

	return time.Duration(value) * time.Minute, nil
}
