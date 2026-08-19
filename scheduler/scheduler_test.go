package scheduler

import (
	"testing"
	"time"

	"github.com/FlashGrey3000/paimon/config"
)

func TestNextOccurrence(t *testing.T) {
	location := time.FixedZone("IST", 5*60*60+30*60)

	tests := []struct {
		name     string
		now      time.Time
		task     config.Task
		expected time.Time
	}{
		{
			name: "later today",
			now: time.Date(
				2026, 8, 17,
				14, 0, 0, 0,
				location,
			),
			task: config.Task{
				Schedule: config.Schedule{
					Days: []string{"monday"},
					Time: "15:30",
				},
			},
			expected: time.Date(
				2026, 8, 17,
				15, 30, 0, 0,
				location,
			),
		},
		{
			name: "next occurrence next week",
			now: time.Date(
				2026, 8, 17,
				16, 0, 0, 0,
				location,
			),
			task: config.Task{
				Schedule: config.Schedule{
					Days: []string{"monday"},
					Time: "15:30",
				},
			},
			expected: time.Date(
				2026, 8, 24,
				15, 30, 0, 0,
				location,
			),
		},
		{
			name: "next configured day",
			now: time.Date(
				2026, 8, 17,
				16, 0, 0, 0,
				location,
			),
			task: config.Task{
				Schedule: config.Schedule{
					Days: []string{"monday", "wednesday"},
					Time: "15:30",
				},
			},
			expected: time.Date(
				2026, 8, 19,
				15, 30, 0, 0,
				location,
			),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NextOccurrence(tt.task, tt.now)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if !got.Equal(tt.expected) {
				t.Fatalf("expected %v, got %v", tt.expected, got)
			}
		})
	}
}

func TestActiveTask(t *testing.T) {
	location := time.FixedZone("IST", 5*60*60+30*60)
	now := time.Date(2026, 8, 17, 8, 30, 0, 0, location)

	s := New(config.Config{Tasks: []config.Task{
		{
			Name: "Earlier class",
			Schedule: config.Schedule{
				Days: []string{"monday"},
				Time: "08:00",
			},
			Action: config.Action{
				Type:   "online_class",
				Params: map[string]string{"duration_minutes": "90"},
			},
		},
		{
			Name: "Future class",
			Schedule: config.Schedule{
				Days: []string{"monday"},
				Time: "10:00",
			},
			Action: config.Action{
				Type:   "online_class",
				Params: map[string]string{"duration_minutes": "90"},
			},
		},
	}})

	active, remaining, found, err := s.activeTask(now, map[string]bool{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !found {
		t.Fatal("expected an active task")
	}
	if active.task.Name != "Earlier class" {
		t.Fatalf("expected Earlier class, got %q", active.task.Name)
	}
	if remaining != time.Hour {
		t.Fatalf("expected one hour remaining, got %v", remaining)
	}
}

func TestActiveTaskSkipsExpiredOccurrences(t *testing.T) {
	location := time.FixedZone("IST", 5*60*60+30*60)
	now := time.Date(2026, 8, 17, 9, 30, 0, 0, location)

	s := New(config.Config{Tasks: []config.Task{
		{
			Name: "Expired attendance",
			Schedule: config.Schedule{
				Days: []string{"monday"},
				Time: "09:00",
			},
			Action: config.Action{
				Type:   "lms_attendance",
				Params: map[string]string{"duration_minutes": "15"},
			},
		},
	}})

	_, _, found, err := s.activeTask(now, map[string]bool{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if found {
		t.Fatal("did not expect an expired task to be active")
	}
}

func TestActiveTaskSkipsAttemptedOccurrence(t *testing.T) {
	location := time.FixedZone("IST", 5*60*60+30*60)
	now := time.Date(2026, 8, 17, 9, 5, 0, 0, location)

	s := New(config.Config{Tasks: []config.Task{
		{
			Name: "Active attendance",
			Schedule: config.Schedule{
				Days: []string{"monday"},
				Time: "09:00",
			},
			Action: config.Action{
				Type:   "lms_attendance",
				Params: map[string]string{"duration_minutes": "15"},
			},
		},
	}})

	active, _, found, err := s.activeTask(now, map[string]bool{})
	if err != nil || !found {
		t.Fatalf("expected an active task, found=%v, err=%v", found, err)
	}

	_, _, found, err = s.activeTask(now, map[string]bool{active.key(): true})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if found {
		t.Fatal("did not expect an already attempted task to be active")
	}
}
