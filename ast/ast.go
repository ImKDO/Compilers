// Lab 2: AST node definitions.
// Every construct in the language is represented as a Node.
package ast

import "fmt"

// Node is the base interface for all AST nodes.
type Node interface {
	nodeTag()
	String() string
}

// ---- Statements ----

type Statement interface {
	Node
	stmtTag()
}

type Expression interface {
	Node
	exprTag()
}

// Program is the root node.
type Program struct {
	Statements []Statement
}

func (p *Program) nodeTag()       {}
func (p *Program) String() string { return "<program>" }

// LetStatement: let <name> = <value>;
type LetStatement struct {
	Line  int
	Name  string
	Value Expression
}

func (s *LetStatement) nodeTag()       {}
func (s *LetStatement) stmtTag()       {}
func (s *LetStatement) String() string { return fmt.Sprintf("let %s = %s", s.Name, s.Value) }

// AssignStatement: <name> = <value>;
type AssignStatement struct {
	Line  int
	Name  string
	Value Expression
}

func (s *AssignStatement) nodeTag()       {}
func (s *AssignStatement) stmtTag()       {}
func (s *AssignStatement) String() string { return fmt.Sprintf("%s = %s", s.Name, s.Value) }

// IndexAssignStatement: <name>[<index>] = <value>;  (Lab 7)
type IndexAssignStatement struct {
	Line   int
	Object Expression
	Index  Expression
	Value  Expression
}

func (s *IndexAssignStatement) nodeTag()       {}
func (s *IndexAssignStatement) stmtTag()       {}
func (s *IndexAssignStatement) String() string {
	return fmt.Sprintf("%s[%s] = %s", s.Object, s.Index, s.Value)
}

// ReturnStatement: return <value>;
type ReturnStatement struct {
	Line  int
	Value Expression
}

func (s *ReturnStatement) nodeTag()       {}
func (s *ReturnStatement) stmtTag()       {}
func (s *ReturnStatement) String() string { return fmt.Sprintf("return %s", s.Value) }

// ExpressionStatement: <expr>;
type ExpressionStatement struct {
	Line       int
	Expression Expression
}

func (s *ExpressionStatement) nodeTag()       {}
func (s *ExpressionStatement) stmtTag()       {}
func (s *ExpressionStatement) String() string { return s.Expression.String() }

// PrintStatement: print(<expr>);
type PrintStatement struct {
	Line  int
	Value Expression
}

func (s *PrintStatement) nodeTag()       {}
func (s *PrintStatement) stmtTag()       {}
func (s *PrintStatement) String() string { return fmt.Sprintf("print(%s)", s.Value) }

// BlockStatement: { <stmts> }
type BlockStatement struct {
	Line       int
	Statements []Statement
}

func (s *BlockStatement) nodeTag()       {}
func (s *BlockStatement) stmtTag()       {}
func (s *BlockStatement) String() string { return "<block>" }

// IfStatement: if (<cond>) <then> else <else>
type IfStatement struct {
	Line        int
	Condition   Expression
	Consequence *BlockStatement
	Alternative *BlockStatement
}

func (s *IfStatement) nodeTag()       {}
func (s *IfStatement) stmtTag()       {}
func (s *IfStatement) String() string { return "if ..." }

// WhileStatement: while (<cond>) <body>
type WhileStatement struct {
	Line      int
	Condition Expression
	Body      *BlockStatement
}

func (s *WhileStatement) nodeTag()       {}
func (s *WhileStatement) stmtTag()       {}
func (s *WhileStatement) String() string { return "while ..." }

// FunctionStatement: fn <name>(<params>) <body>
type FunctionStatement struct {
	Line   int
	Name   string
	Params []string
	Body   *BlockStatement
}

func (s *FunctionStatement) nodeTag()       {}
func (s *FunctionStatement) stmtTag()       {}
func (s *FunctionStatement) String() string { return fmt.Sprintf("fn %s(...)", s.Name) }

// ---- Expressions ----

// IntLiteral
type IntLiteral struct {
	Line  int
	Value int64
}

func (e *IntLiteral) nodeTag()       {}
func (e *IntLiteral) exprTag()       {}
func (e *IntLiteral) String() string { return fmt.Sprintf("%d", e.Value) }

// FloatLiteral
type FloatLiteral struct {
	Line  int
	Value float64
}

func (e *FloatLiteral) nodeTag()       {}
func (e *FloatLiteral) exprTag()       {}
func (e *FloatLiteral) String() string { return fmt.Sprintf("%g", e.Value) }

// StringLiteral
type StringLiteral struct {
	Line  int
	Value string
}

func (e *StringLiteral) nodeTag()       {}
func (e *StringLiteral) exprTag()       {}
func (e *StringLiteral) String() string { return fmt.Sprintf("%q", e.Value) }

// BoolLiteral
type BoolLiteral struct {
	Line  int
	Value bool
}

func (e *BoolLiteral) nodeTag()       {}
func (e *BoolLiteral) exprTag()       {}
func (e *BoolLiteral) String() string {
	if e.Value {
		return "true"
	}
	return "false"
}

// NilLiteral
type NilLiteral struct{ Line int }

func (e *NilLiteral) nodeTag()       {}
func (e *NilLiteral) exprTag()       {}
func (e *NilLiteral) String() string { return "nil" }

// Identifier
type Identifier struct {
	Line int
	Name string
}

func (e *Identifier) nodeTag()       {}
func (e *Identifier) exprTag()       {}
func (e *Identifier) String() string { return e.Name }

// BinaryExpression: <left> <op> <right>
type BinaryExpression struct {
	Line     int
	Operator string
	Left     Expression
	Right    Expression
}

func (e *BinaryExpression) nodeTag() {}
func (e *BinaryExpression) exprTag() {}
func (e *BinaryExpression) String() string {
	return fmt.Sprintf("(%s %s %s)", e.Left, e.Operator, e.Right)
}

// UnaryExpression: <op><operand>
type UnaryExpression struct {
	Line     int
	Operator string
	Operand  Expression
}

func (e *UnaryExpression) nodeTag()       {}
func (e *UnaryExpression) exprTag()       {}
func (e *UnaryExpression) String() string { return fmt.Sprintf("(%s%s)", e.Operator, e.Operand) }

// CallExpression: <callee>(<args>)
type CallExpression struct {
	Line   int
	Callee Expression
	Args   []Expression
}

func (e *CallExpression) nodeTag()       {}
func (e *CallExpression) exprTag()       {}
func (e *CallExpression) String() string { return fmt.Sprintf("%s(...)", e.Callee) }

// ArrayExpression: [<elems>]  (Lab 7)
type ArrayExpression struct {
	Line     int
	Elements []Expression
}

func (e *ArrayExpression) nodeTag()       {}
func (e *ArrayExpression) exprTag()       {}
func (e *ArrayExpression) String() string { return "[...]" }

// IndexExpression: <object>[<index>]  (Lab 7)
type IndexExpression struct {
	Line   int
	Object Expression
	Index  Expression
}

func (e *IndexExpression) nodeTag()       {}
func (e *IndexExpression) exprTag()       {}
func (e *IndexExpression) String() string { return fmt.Sprintf("%s[%s]", e.Object, e.Index) }
