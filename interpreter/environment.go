// Lab 4+5: Environment (scope) for variable storage.
// Each function call creates a new Environment with a parent pointer (Lab 5).
package interpreter

import "fmt"

type Environment struct {
	store  map[string]*Value
	parent *Environment
}

func NewEnvironment() *Environment {
	return &Environment{store: make(map[string]*Value)}
}

func NewEnclosedEnvironment(parent *Environment) *Environment {
	env := NewEnvironment()
	env.parent = parent
	return env
}

func (e *Environment) Get(name string) (*Value, bool) {
	val, ok := e.store[name]
	if !ok && e.parent != nil {
		return e.parent.Get(name)
	}
	return val, ok
}

func (e *Environment) Set(name string, val *Value) {
	e.store[name] = val
}

// Assign walks up the chain to update an existing binding (for AssignStatement).
func (e *Environment) Assign(name string, val *Value) error {
	if _, ok := e.store[name]; ok {
		e.store[name] = val
		return nil
	}
	if e.parent != nil {
		return e.parent.Assign(name, val)
	}
	return fmt.Errorf("undefined variable %q", name)
}
