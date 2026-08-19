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

type occurrence struct {
	task     config.Task
	index    int
	startsAt time.Time
	duration time.Duration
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
	attempted := make(map[string]bool)

	for {
		now := time.Now()

		activeTask, remaining, found, err := s.activeTask(now, attempted)
		if err != nil {
			return err
		}

		if found {
			attempted[activeTask.key()] = true
			fmt.Printf(
				"Joining active task: %q (%s remaining)\n",
				activeTask.task.Name,
				remaining.Round(time.Second),
			)

			if err := task.Execute(activeTask.task, remaining); err != nil {
				fmt.Printf("Task %q failed: %v\n", activeTask.task.Name, err)
			}

			continue
		}

		nextTask, err := s.nextTask(now)
		if err != nil {
			return err
		}

		waitDuration := time.Until(nextTask.startsAt)

		fmt.Printf(
			"Next task: %q at %s\n",
			nextTask.task.Name,
			nextTask.startsAt.Format("2006-01-02 15:04:05"),
		)

		timer := time.NewTimer(waitDuration)

		select {
		case <-timer.C:
			attempted[nextTask.key()] = true
			fmt.Printf("Running task: %q\n", nextTask.task.Name)

			if err := task.Execute(nextTask.task, nextTask.duration); err != nil {
				fmt.Printf(
					"Task %q failed: %v\n",
					nextTask.task.Name,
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

func (s *Scheduler) nextTask(now time.Time) (occurrence, error) {
	var nextTask occurrence

	for i, t := range s.config.Tasks {
		candidate, err := NextOccurrence(t, now)
		if err != nil {
			return occurrence{}, fmt.Errorf(
				"task %q: %w",
				t.Name,
				err,
			)
		}

		duration, err := actionDuration(t)
		if err != nil {
			return occurrence{}, fmt.Errorf("task %q: %w", t.Name, err)
		}

		if nextTask.startsAt.IsZero() || candidate.Before(nextTask.startsAt) {
			nextTask = occurrence{task: t, index: i, startsAt: candidate, duration: duration}
		}
	}

	if nextTask.startsAt.IsZero() {
		return occurrence{}, fmt.Errorf("no tasks scheduled")
	}

	return nextTask, nil
}

func (s *Scheduler) activeTask(now time.Time, attempted map[string]bool) (occurrence, time.Duration, bool, error) {
	var active occurrence

	for index, t := range s.config.Tasks {
		if t.Action.Type != "online_class" && t.Action.Type != "lms_attendance" {
			continue
		}

		duration, err := actionDuration(t)
		if err != nil {
			return occurrence{}, 0, false, fmt.Errorf("task %q: %w", t.Name, err)
		}

		for daysAgo := 0; daysAgo <= 7; daysAgo++ {
			candidateDate := now.AddDate(0, 0, -daysAgo)
			startsAt, matches, err := occurrenceOnDate(t, candidateDate, now.Location())
			if err != nil {
				return occurrence{}, 0, false, fmt.Errorf("task %q: %w", t.Name, err)
			}
			if !matches || now.Before(startsAt) || !now.Before(startsAt.Add(duration)) {
				continue
			}

			candidate := occurrence{task: t, index: index, startsAt: startsAt, duration: duration}
			if attempted[candidate.key()] {
				continue
			}
			if active.startsAt.IsZero() || candidate.startsAt.After(active.startsAt) {
				active = candidate
			}
		}
	}

	if active.startsAt.IsZero() {
		return occurrence{}, 0, false, nil
	}

	return active, active.startsAt.Add(active.duration).Sub(now), true, nil
}

func occurrenceOnDate(t config.Task, date time.Time, location *time.Location) (time.Time, bool, error) {
	scheduledTime, err := time.Parse("15:04", t.Schedule.Time)
	if err != nil {
		return time.Time{}, false, fmt.Errorf("invalid schedule time: %w", err)
	}

	dayName := strings.ToLower(date.Weekday().String())
	for _, day := range t.Schedule.Days {
		if day == dayName {
			return time.Date(date.Year(), date.Month(), date.Day(), scheduledTime.Hour(), scheduledTime.Minute(), 0, 0, location), true, nil
		}
	}

	return time.Time{}, false, nil
}

func (o occurrence) key() string {
	return fmt.Sprintf("%d:%d", o.index, o.startsAt.Unix())
}

func actionDuration(t config.Task) (time.Duration, error) {
	if t.Action.Type != "online_class" && t.Action.Type != "lms_attendance" {
		return 0, nil
	}

	return t.Action.Duration()
}
