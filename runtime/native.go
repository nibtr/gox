package runtime

// compile-time check that NativeFunction satisfies Callable
var _ Callable = (*NativeFunction)(nil)

// NativeFunction is a Callable implemented in Go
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
