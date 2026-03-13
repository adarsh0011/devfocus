package git

import (
	"os/exec"
	"strings"
)

func GetTodayCommits() (int, error) {

	cmd := exec.Command(
		"git",
		"log",
		"--since=midnight",
		"--pretty=format:%H",
	)

	output, err := cmd.Output()
	if err != nil {
		return 0, err
	}

	lines := strings.Split(strings.TrimSpace(string(output)), "\n")

	if len(lines) == 1 && lines[0] == "" {
		return 0, nil
	}

	return len(lines), nil
}
