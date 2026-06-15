// Lab 4: Runtime values — dynamic typing system.
package interpreter

import (
	"fmt"
	"strings"
)

type ValueType int

const (
	ValInt ValueType = iota
	ValFloat
	ValString
	ValBool
	ValNil
	ValFunction
	ValArray
)

type Value struct {
	Type     ValueType
	IntVal   int64
	FloatVal float64
	StrVal   string
	BoolVal  bool
	FnVal    *Function
	ArrVal   *[]Value
}

// Function holds a user-defined function (Lab 5).
type Function struct {
	Params  []string
	Body    interface{} // *ast.BlockStatement — avoids import cycle
	Closure *Environment
}

var Nil = &Value{Type: ValNil}

func IntValue(v int64) *Value   { return &Value{Type: ValInt, IntVal: v} }
func FloatValue(v float64) *Value { return &Value{Type: ValFloat, FloatVal: v} }
func StringValue(v string) *Value { return &Value{Type: ValString, StrVal: v} }
func BoolValue(v bool) *Value   { return &Value{Type: ValBool, BoolVal: v} }
func ArrayValue(elems []Value) *Value {
	cp := make([]Value, len(elems))
	copy(cp, elems)
	return &Value{Type: ValArray, ArrVal: &cp}
}

func (v *Value) Truthy() bool {
	switch v.Type {
	case ValBool:
		return v.BoolVal
	case ValNil:
		return false
	case ValInt:
		return v.IntVal != 0
	case ValFloat:
		return v.FloatVal != 0
	case ValString:
		return v.StrVal != ""
	default:
		return true
	}
}

func (v *Value) String() string {
	switch v.Type {
	case ValInt:
		return fmt.Sprintf("%d", v.IntVal)
	case ValFloat:
		f := v.FloatVal
		s := fmt.Sprintf("%g", f)
		return s
	case ValString:
		return v.StrVal
	case ValBool:
		if v.BoolVal {
			return "true"
		}
		return "false"
	case ValNil:
		return "nil"
	case ValFunction:
		return "<fn>"
	case ValArray:
		parts := make([]string, len(*v.ArrVal))
		for i, el := range *v.ArrVal {
			cp := el
			parts[i] = cp.String()
		}
		return "[" + strings.Join(parts, ", ") + "]"
	}
	return "unknown"
}

func (v *Value) Equal(other *Value) bool {
	if v.Type != other.Type {
		// int vs float cross-comparison
		if v.Type == ValInt && other.Type == ValFloat {
			return float64(v.IntVal) == other.FloatVal
		}
		if v.Type == ValFloat && other.Type == ValInt {
			return v.FloatVal == float64(other.IntVal)
		}
		return false
	}
	switch v.Type {
	case ValInt:
		return v.IntVal == other.IntVal
	case ValFloat:
		return v.FloatVal == other.FloatVal
	case ValString:
		return v.StrVal == other.StrVal
	case ValBool:
		return v.BoolVal == other.BoolVal
	case ValNil:
		return true
	}
	return false
}
