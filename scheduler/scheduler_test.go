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