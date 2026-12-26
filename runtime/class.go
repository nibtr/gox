package runtime

import (
	"fmt"

	"github.com/nibtr/gox/lexer"
)

type Getter interface {
	Get(name lexer.Token) (any, error)
}

type Setter interface {
	Set(name lexer.Token, value any)
}

type Class struct {
	Name       string
	Methods    map[string]*Function
	Metaclass  *Class
	Superclass *Class
}

func NewClass(name string, methods map[string]*Function, metaclass *Class, superclass *Class) *Class {
	return &Class{
		Name:       name,
		Methods:    methods,
		Metaclass:  metaclass,
		Superclass: superclass,
	}
}

func (f *Class) String() string {
	return f.Name
}

func (f *Class) Call(i *Interpreter, args []any) (any, error) {
	instance := NewClassInstance(f, make(map[string]any))
	initializer := f.findMethod("init")
	if initializer != nil {
		if _, err := initializer.Bind(instance).Call(i, args); err != nil {
			return nil, err
		}
	}
	return instance, nil
}

func (f *Class) Arity() int {
	initializer := f.findMethod("init")
	if initializer == nil {
		return 0
	}
	return initializer.Arity()
}

func (f *Class) Get(name lexer.Token) (any, error) {
	if f.Metaclass != nil {
		method := f.Metaclass.findMethod(name.Lexeme)
		if method != nil {
			return method.Bind(f), nil
		}
	}

	return nil, &RuntimeError{
		Token:   &name,
		Message: fmt.Sprintf("Undefined property '%v' on class %v.", name.Lexeme, f.Name),
	}
}

func (f *Class) findMethod(name string) *Function {
	if v, ok := f.Methods[name]; ok {
		return v
	}
	if f.Superclass != nil {
		return f.Superclass.findMethod(name)
	}
	return nil
}

type ClassInstance struct {
	Klass  *Class
	Fields map[string]any
}

func NewClassInstance(klass *Class, fields map[string]any) *ClassInstance {
	return &ClassInstance{
		Klass:  klass,
		Fields: fields,
	}
}

func (ci *ClassInstance) String() string {
	return fmt.Sprintf("%v instance", ci.Klass.Name)
}

func (ci *ClassInstance) Get(name lexer.Token) (any, error) {
	if v, ok := ci.Fields[name.Lexeme]; ok {
		return v, nil
	}

	method := ci.Klass.findMethod(name.Lexeme)
	if method != nil {
		return method.Bind(ci), nil
	}

	return nil, &RuntimeError{
		Token:   &name,
		Message: fmt.Sprintf("Undefined property '%v'.", name.Lexeme),
	}
}

func (ci *ClassInstance) Set(name lexer.Token, value any) {
	ci.Fields[name.Lexeme] = value
}
