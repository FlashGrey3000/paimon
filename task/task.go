package task

import (
	"fmt"
	"os/exec"

	"github.com/FlashGrey3000/paimon/config"
)

func Execute(t config.Task) error {
	switch t.Action.Type {
	case "log":
		return executeLog(t)

	case "script":
		return executeScript(t)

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