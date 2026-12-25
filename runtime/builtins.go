package runtime

import (
	"bufio"
	"io"
)

// defineBuiltins registers every native global in env.
// stdin is where natives such as input() read from.
func defineBuiltins(env *Environment, stdin io.Reader) {
	for _, fn := range coreBuiltins(bufio.NewReader(stdin)) {
		env.define(fn.name, fn)
	}
}
