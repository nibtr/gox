package runtime

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"
)

// coreBuiltins lists the native functions available as globals.
// To add one, add it to this slice.
func coreBuiltins(stdin *bufio.Reader) []*NativeFunction {
	return []*NativeFunction{
		{name: "clock", arity: 0, fn: clock},
		{name: "input", arity: 0, fn: newInput(stdin)},
	}
}

// clock returns the current time in seconds since the Unix epoch.
func clock(_ []any) (any, error) {
	return float64(time.Now().UnixNano()) / 1e9, nil
}

// newInput returns a native that reads one line from stdin, without its line
// ending. It returns nil at end of input. All calls share the same reader, so
// lines it has buffered are not lost between calls.
func newInput(stdin *bufio.Reader) func(args []any) (any, error) {
	return func(_ []any) (any, error) {
		line, err := stdin.ReadString('\n')
		if err != nil && !errors.Is(err, io.EOF) {
			return nil, fmt.Errorf("input: %w", err)
		}
		if err != nil && line == "" {
			return nil, nil
		}
		return strings.TrimRight(line, "\r\n"), nil
	}
}
