package lifecyclehook

import (
	"context"
	"errors"
	"os/exec"
	"strings"
)

// RefuseExit is the exit status with which a check command refuses what it
// was asked about. Any other failure is trouble with the check itself.
const RefuseExit = 10

// Check runs path with stdin and reports whether it refused, with what it
// printed as the reason. An error means the check gave no answer.
func Check(ctx context.Context, path string, stdin []byte) (reason string, refused bool, err error) {
	output, err := run(ctx, []string{path}, nil, stdin)
	var exit *exec.ExitError
	if errors.As(err, &exit) && exit.ExitCode() == RefuseExit {
		return strings.TrimSpace(output), true, nil
	}
	return "", false, err
}
