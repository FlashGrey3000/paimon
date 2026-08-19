package task

import (
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"time"

	"github.com/FlashGrey3000/paimon/config"
)

// Execute runs a task. durationOverride is used when a time-bound task is
// started after its scheduled time; zero uses the configured duration.
func Execute(t config.Task, durationOverride time.Duration) error {
	switch t.Action.Type {
	case "log":
		return executeLog(t)

	case "script":
		return executeScript(t)

	case "online_class":
		return executeOnlineClass(t, durationOverride)

	case "lms_attendance":
		return executeLMSAttendance(t, durationOverride)

	default:
		return fmt.Errorf("unknown action type: %q", t.Action.Type)
	}
}

func executeLog(t config.Task) error {
	fmt.Println(t.Action.Params["message"])
	return nil
}

func executeScript(t config.Task) error {
	path := t.Action.Params["path"]

	cmd := exec.Command(path)

	return cmd.Run()
}

func executeOnlineClass(t config.Task, durationOverride time.Duration) error {
	duration, err := t.Action.Duration()
	if err != nil {
		return err
	}

	if durationOverride > 0 {
		duration = durationOverride
	}

	durationSeconds := strconv.FormatInt(
		int64(duration.Round(time.Second)/time.Second),
		10,
	)

	cmd := exec.Command(
		"uv",
		"run",
		"python",
		"online_class/login.py",
		durationSeconds,
	)

	cmd.Dir = "automation"
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	return cmd.Run()
}

func executeLMSAttendance(t config.Task, durationOverride time.Duration) error {
	duration, err := t.Action.Duration()
	if err != nil {
		return err
	}

	if durationOverride > 0 {
		duration = durationOverride
	}

	durationSeconds := strconv.FormatInt(
		int64(duration.Round(time.Second)/time.Second),
		10,
	)

	cmd := exec.Command(
		"uv",
		"run",
		"python",
		"lms/login.py",
		durationSeconds,
	)

	cmd.Dir = "automation"
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	return cmd.Run()
}
