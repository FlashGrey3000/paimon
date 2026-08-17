package scheduler

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/FlashGrey3000/paimon/config"
	"github.com/FlashGrey3000/paimon/task"
)

type Scheduler struct {
	config config.Config
}

func New(cfg config.Config) *Scheduler {
	return &Scheduler{
		config: cfg,
	}
}

func NextOccurrence(t config.Task, now time.Time) (time.Time, error) {
	schedule := t.Schedule

	scheduledTime, err := time.Parse("15:04", schedule.Time)
	if err != nil {
		return time.Time{}, fmt.Errorf("invalid schedule time: %w", err)
	}

	for daysAhead := 0; daysAhead <= 7; daysAhead++ {
		candidateDate := now.AddDate(0, 0, daysAhead)

		dayName := strings.ToLower(candidateDate.Weekday().String())

		for _, day := range schedule.Days {
			if day != dayName {
				continue
			}

			candidate := time.Date(
				candidateDate.Year(),
				candidateDate.Month(),
				candidateDate.Day(),
				scheduledTime.Hour(),
				scheduledTime.Minute(),
				0,
				0,
				now.Location(),
			)

			if candidate.After(now) {
				return candidate, nil
			}
		}
	}

	return time.Time{}, fmt.Errorf("could not find next occurrence")
}

func (s *Scheduler) Run(ctx context.Context) error {
	for {
		now := time.Now()

		nextTask, nextTime, err := s.nextTask(now)
		if err != nil {
			return err
		}

		waitDuration := time.Until(nextTime)

		fmt.Printf(
			"Next task: %q at %s\n",
			nextTask.Name,
			nextTime.Format("2006-01-02 15:04:05"),
		)

		timer := time.NewTimer(waitDuration)

		select {
		case <-timer.C:
			fmt.Printf("Running task: %q\n", nextTask.Name)

			if err := task.Execute(nextTask); err != nil {
				fmt.Printf(
					"Task %q failed: %v\n",
					nextTask.Name,
					err,
				)
			}

		case <-ctx.Done():
			if !timer.Stop() {
				<-timer.C
			}

			fmt.Println("Scheduler shutting down")

			return nil
		}
	}
}

func (s *Scheduler) nextTask(now time.Time) (config.Task, time.Time, error) {
	var nextTask config.Task
	var nextTime time.Time

	for _, t := range s.config.Tasks {
		candidate, err := NextOccurrence(t, now)
		if err != nil {
			return config.Task{}, time.Time{}, fmt.Errorf(
				"task %q: %w",
				t.Name,
				err,
			)
		}

		if nextTime.IsZero() || candidate.Before(nextTime) {
			nextTask = t
			nextTime = candidate
		}
	}

	if nextTime.IsZero() {
		return config.Task{}, time.Time{}, fmt.Errorf("no tasks scheduled")
	}

	return nextTask, nextTime, nil
}