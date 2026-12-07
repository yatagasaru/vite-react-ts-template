package cmds

import (
	"fmt"
	"io"
)

// writef writes to the command output; write errors are ignored.
func writef(out io.Writer, format string, args ...any) {
	_, _ = fmt.Fprintf(out, format, args...)
}
