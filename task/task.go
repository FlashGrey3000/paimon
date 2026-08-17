package task

import (
	"fmt"
	"os/exec"

	"github.com/FlashGrey3000/paimon/config"
)

func Execute(t config.Task) error {
	switch t.Action.Type {
	case "log":
		fmt.Println(t.Action.Message)
		return nil

	case "script":
		cmd := exec.Command(t.Action.Path)
		return cmd.Run()

	default:
		return fmt.Errorf("unknown action type: %q", t.Action.Type)
	}
}