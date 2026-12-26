package runtime

import (
	"fmt"
	"maps"

	"github.com/nibtr/gox/lexer"
)

// compile-time checks that natives satisfy the interfaces the interpreter uses
var (
	_ Callable = (*NativeFunction)(nil)
	_ Getter   = (*NativeModule)(nil)
)

type NativeFunction struct {
	name  string
	arity int
	fn    func(args []any) (any, error)
}

func (f *NativeFunction) Arity() int {
	return f.arity
}

func (f *NativeFunction) Call(_ *Interpreter, args []any) (any, error) {
	return f.fn(args)
}

func (f *NativeFunction) String() string { return "<native fn " + f.name + ">" }

// NativeModule is a namespace of native members.
// It has no Set method to prevent changing its members
type NativeModule struct {
	name    string
	members map[string]any
}

func newNativeModule(name string, constants map[string]any, fns ...*NativeFunction) *NativeModule {
	members := make(map[string]any, len(constants)+len(fns))
	maps.Copy(members, constants)
	for _, fn := range fns {
		members[fn.name] = fn
	}
	return &NativeModule{name: name, members: members}
}

func (m *NativeModule) Get(name lexer.Token) (any, error) {
	if member, ok := m.members[name.Lexeme]; ok {
		return member, nil
	}
	return nil, &RuntimeError{
		Token:   &name,
		Message: fmt.Sprintf("Undefined property '%s' on %s.", name.Lexeme, m.name),
	}
}

func (m *NativeModule) String() string { return "<native module " + m.name + ">" }
