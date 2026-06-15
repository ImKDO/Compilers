// Lab 3: Semantic Analysis — static analysis before execution.
// Checks: undeclared variables, type mismatches, unused variables, dead code after return.
package semantic

import (
	"compilers/ast"
	"fmt"
)

type VarInfo struct {
	declared bool
	used     bool
	valType  string // "int", "float", "string", "bool", "nil", "array", "fn", "unknown"
	line     int
}

type Scope struct {
	vars   map[string]*VarInfo
	parent *Scope
}

func newScope(parent *Scope) *Scope {
	return &Scope{vars: make(map[string]*VarInfo), parent: parent}
}

func (s *Scope) declare(name string, t string, line int) {
	s.vars[name] = &VarInfo{declared: true, valType: t, line: line}
}

func (s *Scope) lookup(name string) (*VarInfo, bool) {
	if v, ok := s.vars[name]; ok {
		return v, true
	}
	if s.parent != nil {
		return s.parent.lookup(name)
	}
	return nil, false
}

func (s *Scope) markUsed(name string) {
	if v, ok := s.vars[name]; ok {
		v.used = true
		return
	}
	if s.parent != nil {
		s.parent.markUsed(name)
	}
}

type Analyzer struct {
	scope    *Scope
	errors   []string
	warnings []string
	inFunc   bool
}

func New() *Analyzer {
	return &Analyzer{scope: newScope(nil)}
}

func (a *Analyzer) Errors() []string   { return a.errors }
func (a *Analyzer) Warnings() []string { return a.warnings }

func (a *Analyzer) errorf(line int, format string, args ...interface{}) {
	a.errors = append(a.errors, fmt.Sprintf("line %d: "+format, append([]interface{}{line}, args...)...))
}

func (a *Analyzer) warnf(line int, format string, args ...interface{}) {
	a.warnings = append(a.warnings, fmt.Sprintf("line %d: "+format, append([]interface{}{line}, args...)...))
}

func (a *Analyzer) pushScope() {
	a.scope = newScope(a.scope)
}

func (a *Analyzer) popScope() {
	// Warn about declared but unused variables in this scope
	for name, info := range a.scope.vars {
		if info.declared && !info.used && info.valType != "fn" {
			a.warnf(info.line, "variable %q declared but never used", name)
		}
	}
	a.scope = a.scope.parent
}

// Analyze performs semantic analysis on the program.
func Analyze(prog *ast.Program) ([]string, []string) {
	a := New()
	a.analyzeStatements(prog.Statements)
	// Check top-level unused
	for name, info := range a.scope.vars {
		if info.declared && !info.used && info.valType != "fn" {
			a.warnf(info.line, "variable %q declared but never used", name)
		}
		_ = name
	}
	return a.errors, a.warnings
}

func (a *Analyzer) analyzeStatements(stmts []ast.Statement) {
	hasReturn := false
	for _, stmt := range stmts {
		if hasReturn {
			a.warnf(0, "dead code detected after return statement")
			break
		}
		if _, ok := stmt.(*ast.ReturnStatement); ok {
			hasReturn = true
		}
		a.analyzeStatement(stmt)
	}
}

func (a *Analyzer) analyzeStatement(stmt ast.Statement) {
	switch s := stmt.(type) {
	case *ast.LetStatement:
		t := a.inferType(s.Value)
		a.scope.declare(s.Name, t, s.Line)

	case *ast.AssignStatement:
		if _, ok := a.scope.lookup(s.Name); !ok {
			a.errorf(s.Line, "assignment to undeclared variable %q", s.Name)
		}
		a.scope.markUsed(s.Name)
		a.inferType(s.Value)

	case *ast.IndexAssignStatement:
		a.inferType(s.Object)
		a.inferType(s.Index)
		a.inferType(s.Value)

	case *ast.ReturnStatement:
		if !a.inFunc {
			a.errorf(s.Line, "return statement outside function")
		}
		if s.Value != nil {
			a.inferType(s.Value)
		}

	case *ast.PrintStatement:
		a.inferType(s.Value)

	case *ast.ExpressionStatement:
		a.inferType(s.Expression)

	case *ast.IfStatement:
		condType := a.inferType(s.Condition)
		if condType != "bool" && condType != "unknown" {
			a.errorf(s.Line, "if condition must be bool, got %q", condType)
		}
		a.pushScope()
		a.analyzeStatements(s.Consequence.Statements)
		a.popScope()
		if s.Alternative != nil {
			a.pushScope()
			a.analyzeStatements(s.Alternative.Statements)
			a.popScope()
		}

	case *ast.WhileStatement:
		condType := a.inferType(s.Condition)
		if condType != "bool" && condType != "unknown" {
			a.errorf(s.Line, "while condition must be bool, got %q", condType)
		}
		a.pushScope()
		a.analyzeStatements(s.Body.Statements)
		a.popScope()

	case *ast.FunctionStatement:
		a.scope.declare(s.Name, "fn", s.Line)
		a.scope.markUsed(s.Name) // Functions are considered "used" at declaration
		prevFunc := a.inFunc
		a.inFunc = true
		a.pushScope()
		for _, param := range s.Params {
			a.scope.declare(param, "unknown", s.Line)
			a.scope.markUsed(param)
		}
		a.analyzeStatements(s.Body.Statements)
		a.popScope()
		a.inFunc = prevFunc
	}
}

func (a *Analyzer) inferType(expr ast.Expression) string {
	if expr == nil {
		return "nil"
	}
	switch e := expr.(type) {
	case *ast.IntLiteral:
		return "int"
	case *ast.FloatLiteral:
		return "float"
	case *ast.StringLiteral:
		return "string"
	case *ast.BoolLiteral:
		return "bool"
	case *ast.NilLiteral:
		return "nil"
	case *ast.ArrayExpression:
		for _, el := range e.Elements {
			a.inferType(el)
		}
		return "array"
	case *ast.Identifier:
		info, ok := a.scope.lookup(e.Name)
		if !ok {
			a.errorf(e.Line, "use of undeclared variable %q", e.Name)
			return "unknown"
		}
		a.scope.markUsed(e.Name)
		return info.valType
	case *ast.BinaryExpression:
		lt := a.inferType(e.Left)
		rt := a.inferType(e.Right)
		switch e.Operator {
		case "==", "!=", "<", "<=", ">", ">=", "&&", "||":
			return "bool"
		case "+":
			if lt == "string" || rt == "string" {
				return "string"
			}
			if lt == "float" || rt == "float" {
				return "float"
			}
			if lt != "int" && lt != "unknown" {
				a.errorf(e.Line, "operator + not applicable to type %q", lt)
			}
			return "int"
		case "-", "*", "/", "%":
			if lt == "float" || rt == "float" {
				return "float"
			}
			return "int"
		}
		return "unknown"
	case *ast.UnaryExpression:
		t := a.inferType(e.Operand)
		if e.Operator == "!" && t != "bool" && t != "unknown" {
			a.errorf(e.Line, "operator ! requires bool, got %q", t)
		}
		if e.Operator == "-" {
			return t
		}
		return "bool"
	case *ast.CallExpression:
		a.inferType(e.Callee)
		for _, arg := range e.Args {
			a.inferType(arg)
		}
		return "unknown"
	case *ast.IndexExpression:
		a.inferType(e.Object)
		a.inferType(e.Index)
		return "unknown"
	}
	return "unknown"
}
