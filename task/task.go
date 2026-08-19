package task

import (
	"fmt"
	"os"
	"os/exec"
	"strconv"

	"github.com/FlashGrey3000/paimon/config"
)

func Execute(t config.Task) error {
	switch t.Action.Type {
	case "log":
		return executeLog(t)

	case "script":
		return executeScript(t)

	case "online_class":
		return executeOnlineClass(t)

	case "lms_attendance":
		return executeLMSAttendance(t)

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

func executeOnlineClass(t config.Task) error {
	duration, ok := t.Action.Params["duration_minutes"]
	if !ok {
		return fmt.Errorf("online_class action requires duration_minutes")
	}

	if _, err := strconv.Atoi(duration); err != nil {
		return fmt.Errorf("invalid duration_minutes: %q", duration)
	}

	cmd := exec.Command(
		"uv",
		"run",
		"python",
		"online_class/login.py",
		duration,
	)

	cmd.Dir = "automation"
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	return cmd.Run()
}

func executeLMSAttendance(t config.Task) error {
	cmd := exec.Command(
		"uv",
		"run",
		"python",
		"lms/login.py",
	)

	cmd.Dir = "automation"
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	return cmd.Run()
}