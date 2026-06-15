// Lab 4: Tree-Walk Interpreter.
// Lab 5: Function calls and stack frames via enclosed environments.
// Lab 7: Array indexing and mutation.
package interpreter

import (
	"compilers/ast"
	"fmt"
	"math"
)

// returnSignal propagates return values up the call stack (Lab 5).
type returnSignal struct{ val *Value }

func (r returnSignal) Error() string { return "return" }

type Interpreter struct {
	globals *Environment
	output  []string
	Output  func(s string) // hook for capturing print output
}

func New() *Interpreter {
	interp := &Interpreter{globals: NewEnvironment()}
	interp.Output = func(s string) { fmt.Println(s) }
	return interp
}

// Run executes the program in the global environment.
func (in *Interpreter) Run(prog *ast.Program) error {
	_, err := in.execStatements(prog.Statements, in.globals)
	if err != nil {
		if _, ok := err.(returnSignal); ok {
			return nil // top-level return is fine
		}
		return err
	}
	return nil
}

func (in *Interpreter) execStatements(stmts []ast.Statement, env *Environment) (*Value, error) {
	for _, stmt := range stmts {
		val, err := in.execStatement(stmt, env)
		if err != nil {
			return nil, err
		}
		if val != nil {
			return val, nil
		}
	}
	return nil, nil
}

func (in *Interpreter) execStatement(stmt ast.Statement, env *Environment) (*Value, error) {
	switch s := stmt.(type) {

	case *ast.LetStatement:
		val, err := in.evalExpr(s.Value, env)
		if err != nil {
			return nil, err
		}
		env.Set(s.Name, val)

	case *ast.AssignStatement:
		val, err := in.evalExpr(s.Value, env)
		if err != nil {
			return nil, err
		}
		if err := env.Assign(s.Name, val); err != nil {
			return nil, fmt.Errorf("line %d: %w", s.Line, err)
		}

	case *ast.IndexAssignStatement:
		obj, err := in.evalExpr(s.Object, env)
		if err != nil {
			return nil, err
		}
		idx, err := in.evalExpr(s.Index, env)
		if err != nil {
			return nil, err
		}
		val, err := in.evalExpr(s.Value, env)
		if err != nil {
			return nil, err
		}
		if obj.Type != ValArray {
			return nil, fmt.Errorf("line %d: index assignment on non-array", s.Line)
		}
		i, err := toIndex(idx, len(*obj.ArrVal), s.Line)
		if err != nil {
			return nil, err
		}
		(*obj.ArrVal)[i] = *val

	case *ast.PrintStatement:
		val, err := in.evalExpr(s.Value, env)
		if err != nil {
			return nil, err
		}
		in.Output(val.String())

	case *ast.ExpressionStatement:
		_, err := in.evalExpr(s.Expression, env)
		if err != nil {
			return nil, err
		}

	case *ast.ReturnStatement:
		var val *Value = Nil
		if s.Value != nil {
			v, err := in.evalExpr(s.Value, env)
			if err != nil {
				return nil, err
			}
			val = v
		}
		return nil, returnSignal{val}

	case *ast.BlockStatement:
		inner := NewEnclosedEnvironment(env)
		return in.execStatements(s.Statements, inner)

	case *ast.IfStatement:
		cond, err := in.evalExpr(s.Condition, env)
		if err != nil {
			return nil, err
		}
		if cond.Truthy() {
			inner := NewEnclosedEnvironment(env)
			return in.execStatements(s.Consequence.Statements, inner)
		} else if s.Alternative != nil {
			inner := NewEnclosedEnvironment(env)
			return in.execStatements(s.Alternative.Statements, inner)
		}

	case *ast.WhileStatement:
		for {
			cond, err := in.evalExpr(s.Condition, env)
			if err != nil {
				return nil, err
			}
			if !cond.Truthy() {
				break
			}
			inner := NewEnclosedEnvironment(env)
			_, err = in.execStatements(s.Body.Statements, inner)
			if err != nil {
				return nil, err
			}
		}

	case *ast.FunctionStatement:
		fn := &Function{
			Params:  s.Params,
			Body:    s.Body,
			Closure: env,
		}
		env.Set(s.Name, &Value{Type: ValFunction, FnVal: fn})
	}

	return nil, nil
}

func (in *Interpreter) evalExpr(expr ast.Expression, env *Environment) (*Value, error) {
	if expr == nil {
		return Nil, nil
	}
	switch e := expr.(type) {

	case *ast.IntLiteral:
		return IntValue(e.Value), nil

	case *ast.FloatLiteral:
		return FloatValue(e.Value), nil

	case *ast.StringLiteral:
		return StringValue(e.Value), nil

	case *ast.BoolLiteral:
		return BoolValue(e.Value), nil

	case *ast.NilLiteral:
		return Nil, nil

	case *ast.Identifier:
		val, ok := env.Get(e.Name)
		if !ok {
			return nil, fmt.Errorf("line %d: undefined variable %q", e.Line, e.Name)
		}
		return val, nil

	case *ast.UnaryExpression:
		return in.evalUnary(e, env)

	case *ast.BinaryExpression:
		return in.evalBinary(e, env)

	case *ast.CallExpression:
		return in.evalCall(e, env)

	case *ast.ArrayExpression:
		elems := make([]Value, len(e.Elements))
		for i, el := range e.Elements {
			v, err := in.evalExpr(el, env)
			if err != nil {
				return nil, err
			}
			elems[i] = *v
		}
		return ArrayValue(elems), nil

	case *ast.IndexExpression:
		return in.evalIndex(e, env)
	}
	return Nil, nil
}

func (in *Interpreter) evalUnary(e *ast.UnaryExpression, env *Environment) (*Value, error) {
	val, err := in.evalExpr(e.Operand, env)
	if err != nil {
		return nil, err
	}
	switch e.Operator {
	case "!":
		return BoolValue(!val.Truthy()), nil
	case "-":
		switch val.Type {
		case ValInt:
			return IntValue(-val.IntVal), nil
		case ValFloat:
			return FloatValue(-val.FloatVal), nil
		}
		return nil, fmt.Errorf("line %d: cannot negate %s", e.Line, val.String())
	}
	return Nil, nil
}

func (in *Interpreter) evalBinary(e *ast.BinaryExpression, env *Environment) (*Value, error) {
	// Short-circuit evaluation for && and || (Lab 4)
	if e.Operator == "&&" {
		left, err := in.evalExpr(e.Left, env)
		if err != nil || !left.Truthy() {
			return BoolValue(false), err
		}
		right, err := in.evalExpr(e.Right, env)
		if err != nil {
			return nil, err
		}
		return BoolValue(right.Truthy()), nil
	}
	if e.Operator == "||" {
		left, err := in.evalExpr(e.Left, env)
		if err != nil {
			return nil, err
		}
		if left.Truthy() {
			return BoolValue(true), nil
		}
		right, err := in.evalExpr(e.Right, env)
		if err != nil {
			return nil, err
		}
		return BoolValue(right.Truthy()), nil
	}

	left, err := in.evalExpr(e.Left, env)
	if err != nil {
		return nil, err
	}
	right, err := in.evalExpr(e.Right, env)
	if err != nil {
		return nil, err
	}

	switch e.Operator {
	case "==":
		return BoolValue(left.Equal(right)), nil
	case "!=":
		return BoolValue(!left.Equal(right)), nil
	case "+":
		return addValues(left, right, e.Line)
	case "-", "*", "/", "%":
		return arith(e.Operator, left, right, e.Line)
	case "<":
		return compareValues("<", left, right, e.Line)
	case "<=":
		return compareValues("<=", left, right, e.Line)
	case ">":
		return compareValues(">", left, right, e.Line)
	case ">=":
		return compareValues(">=", left, right, e.Line)
	}
	return Nil, fmt.Errorf("line %d: unknown operator %q", e.Line, e.Operator)
}

func addValues(l, r *Value, line int) (*Value, error) {
	// String concatenation
	if l.Type == ValString || r.Type == ValString {
		return StringValue(l.String() + r.String()), nil
	}
	if l.Type == ValFloat || r.Type == ValFloat {
		return FloatValue(toFloat(l) + toFloat(r)), nil
	}
	if l.Type == ValInt && r.Type == ValInt {
		return IntValue(l.IntVal + r.IntVal), nil
	}
	return nil, fmt.Errorf("line %d: cannot add %s and %s", line, l.String(), r.String())
}

func arith(op string, l, r *Value, line int) (*Value, error) {
	if l.Type == ValFloat || r.Type == ValFloat {
		lf, rf := toFloat(l), toFloat(r)
		switch op {
		case "-":
			return FloatValue(lf - rf), nil
		case "*":
			return FloatValue(lf * rf), nil
		case "/":
			if rf == 0 {
				return FloatValue(math.NaN()), nil
			}
			return FloatValue(lf / rf), nil
		case "%":
			return FloatValue(math.Mod(lf, rf)), nil
		}
	}
	if l.Type == ValInt && r.Type == ValInt {
		switch op {
		case "-":
			return IntValue(l.IntVal - r.IntVal), nil
		case "*":
			return IntValue(l.IntVal * r.IntVal), nil
		case "/":
			if r.IntVal == 0 {
				return nil, fmt.Errorf("line %d: division by zero", line)
			}
			return IntValue(l.IntVal / r.IntVal), nil
		case "%":
			if r.IntVal == 0 {
				return nil, fmt.Errorf("line %d: modulo by zero", line)
			}
			return IntValue(l.IntVal % r.IntVal), nil
		}
	}
	return nil, fmt.Errorf("line %d: cannot apply %q to %s and %s", line, op, l.String(), r.String())
}

func compareValues(op string, l, r *Value, line int) (*Value, error) {
	if (l.Type == ValInt || l.Type == ValFloat) && (r.Type == ValInt || r.Type == ValFloat) {
		lf, rf := toFloat(l), toFloat(r)
		switch op {
		case "<":
			return BoolValue(lf < rf), nil
		case "<=":
			return BoolValue(lf <= rf), nil
		case ">":
			return BoolValue(lf > rf), nil
		case ">=":
			return BoolValue(lf >= rf), nil
		}
	}
	if l.Type == ValString && r.Type == ValString {
		switch op {
		case "<":
			return BoolValue(l.StrVal < r.StrVal), nil
		case "<=":
			return BoolValue(l.StrVal <= r.StrVal), nil
		case ">":
			return BoolValue(l.StrVal > r.StrVal), nil
		case ">=":
			return BoolValue(l.StrVal >= r.StrVal), nil
		}
	}
	return nil, fmt.Errorf("line %d: cannot compare %s and %s", line, l.String(), r.String())
}

func (in *Interpreter) evalCall(e *ast.CallExpression, env *Environment) (*Value, error) {
	calleeVal, err := in.evalExpr(e.Callee, env)
	if err != nil {
		return nil, err
	}
	if calleeVal.Type != ValFunction {
		return nil, fmt.Errorf("line %d: %s is not callable", e.Line, calleeVal.String())
	}
	fn := calleeVal.FnVal

	if len(e.Args) != len(fn.Params) {
		return nil, fmt.Errorf("line %d: function expects %d args, got %d", e.Line, len(fn.Params), len(e.Args))
	}

	// Create a new stack frame enclosed in the closure's environment (Lab 5)
	frame := NewEnclosedEnvironment(fn.Closure)
	for i, param := range fn.Params {
		argVal, err := in.evalExpr(e.Args[i], env)
		if err != nil {
			return nil, err
		}
		frame.Set(param, argVal)
	}

	body := fn.Body.(*ast.BlockStatement)
	_, err = in.execStatements(body.Statements, frame)
	if err != nil {
		if ret, ok := err.(returnSignal); ok {
			return ret.val, nil
		}
		return nil, err
	}
	return Nil, nil
}

func (in *Interpreter) evalIndex(e *ast.IndexExpression, env *Environment) (*Value, error) {
	obj, err := in.evalExpr(e.Object, env)
	if err != nil {
		return nil, err
	}
	idx, err := in.evalExpr(e.Index, env)
	if err != nil {
		return nil, err
	}
	switch obj.Type {
	case ValArray:
		i, err := toIndex(idx, len(*obj.ArrVal), e.Line)
		if err != nil {
			return nil, err
		}
		v := (*obj.ArrVal)[i]
		return &v, nil
	case ValString:
		i, err := toIndex(idx, len(obj.StrVal), e.Line)
		if err != nil {
			return nil, err
		}
		return StringValue(string(obj.StrVal[i])), nil
	}
	return nil, fmt.Errorf("line %d: cannot index %s", e.Line, obj.String())
}

func toFloat(v *Value) float64 {
	if v.Type == ValInt {
		return float64(v.IntVal)
	}
	return v.FloatVal
}

func toIndex(idx *Value, length int, line int) (int, error) {
	if idx.Type != ValInt {
		return 0, fmt.Errorf("line %d: index must be integer", line)
	}
	i := int(idx.IntVal)
	if i < 0 {
		i = length + i
	}
	if i < 0 || i >= length {
		return 0, fmt.Errorf("line %d: index %d out of bounds (length %d)", line, idx.IntVal, length)
	}
	return i, nil
}
