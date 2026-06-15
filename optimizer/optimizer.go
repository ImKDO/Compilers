// Lab 6: AST Middle-end Optimizer.
// Performs Constant Folding and Dead Code Elimination on the AST tree.
package optimizer

import (
	"compilers/ast"
	"fmt"
	"strconv"
)

// Optimize rewrites the AST in-place, returning the optimized program.
func Optimize(prog *ast.Program) *ast.Program {
	stmts := make([]ast.Statement, 0, len(prog.Statements))
	for _, stmt := range prog.Statements {
		if s := optimizeStmt(stmt); s != nil {
			stmts = append(stmts, s)
		}
	}
	return &ast.Program{Statements: stmts}
}

func optimizeStmt(stmt ast.Statement) ast.Statement {
	switch s := stmt.(type) {
	case *ast.LetStatement:
		s.Value = optimizeExpr(s.Value)
		return s
	case *ast.AssignStatement:
		s.Value = optimizeExpr(s.Value)
		return s
	case *ast.IndexAssignStatement:
		s.Object = optimizeExpr(s.Object)
		s.Index = optimizeExpr(s.Index)
		s.Value = optimizeExpr(s.Value)
		return s
	case *ast.PrintStatement:
		s.Value = optimizeExpr(s.Value)
		return s
	case *ast.ReturnStatement:
		if s.Value != nil {
			s.Value = optimizeExpr(s.Value)
		}
		return s
	case *ast.ExpressionStatement:
		s.Expression = optimizeExpr(s.Expression)
		return s
	case *ast.IfStatement:
		s.Condition = optimizeExpr(s.Condition)
		// Dead code elimination: if condition is a constant bool
		if b, ok := s.Condition.(*ast.BoolLiteral); ok {
			if b.Value {
				return optimizeBlock(s.Consequence)
			}
			if s.Alternative != nil {
				return optimizeBlock(s.Alternative)
			}
			return nil // both branches eliminated
		}
		s.Consequence = optimizeBlockStmt(s.Consequence)
		if s.Alternative != nil {
			s.Alternative = optimizeBlockStmt(s.Alternative)
		}
		return s
	case *ast.WhileStatement:
		s.Condition = optimizeExpr(s.Condition)
		// Dead code: while(false) is eliminated
		if b, ok := s.Condition.(*ast.BoolLiteral); ok && !b.Value {
			return nil
		}
		s.Body = optimizeBlockStmt(s.Body)
		return s
	case *ast.BlockStatement:
		return optimizeBlock(s)
	case *ast.FunctionStatement:
		s.Body = optimizeBlockStmt(s.Body)
		return s
	}
	return stmt
}

func optimizeBlock(block *ast.BlockStatement) ast.Statement {
	// Flatten single-statement block into just that statement
	optimized := optimizeBlockStmt(block)
	if len(optimized.Statements) == 1 {
		return optimized.Statements[0]
	}
	return optimized
}

func optimizeBlockStmt(block *ast.BlockStatement) *ast.BlockStatement {
	stmts := make([]ast.Statement, 0, len(block.Statements))
	for _, stmt := range block.Statements {
		s := optimizeStmt(stmt)
		if s != nil {
			stmts = append(stmts, s)
		}
		// Dead code after return
		if _, ok := stmt.(*ast.ReturnStatement); ok {
			break
		}
	}
	return &ast.BlockStatement{Line: block.Line, Statements: stmts}
}

func optimizeExpr(expr ast.Expression) ast.Expression {
	if expr == nil {
		return nil
	}
	switch e := expr.(type) {
	case *ast.BinaryExpression:
		return foldBinary(e)
	case *ast.UnaryExpression:
		return foldUnary(e)
	case *ast.CallExpression:
		e.Callee = optimizeExpr(e.Callee)
		for i, arg := range e.Args {
			e.Args[i] = optimizeExpr(arg)
		}
		return e
	case *ast.ArrayExpression:
		for i, el := range e.Elements {
			e.Elements[i] = optimizeExpr(el)
		}
		return e
	case *ast.IndexExpression:
		e.Object = optimizeExpr(e.Object)
		e.Index = optimizeExpr(e.Index)
		return e
	}
	return expr
}

func foldBinary(e *ast.BinaryExpression) ast.Expression {
	e.Left = optimizeExpr(e.Left)
	e.Right = optimizeExpr(e.Right)

	// Constant folding: both sides are numeric literals
	lInt, lIsInt := e.Left.(*ast.IntLiteral)
	rInt, rIsInt := e.Right.(*ast.IntLiteral)
	lFlt, lIsFlt := e.Left.(*ast.FloatLiteral)
	rFlt, rIsFlt := e.Right.(*ast.FloatLiteral)
	lStr, lIsStr := e.Left.(*ast.StringLiteral)
	rStr, rIsStr := e.Right.(*ast.StringLiteral)
	lBool, lIsBool := e.Left.(*ast.BoolLiteral)
	rBool, rIsBool := e.Right.(*ast.BoolLiteral)

	// String concatenation folding
	if e.Operator == "+" && lIsStr && rIsStr {
		return &ast.StringLiteral{Line: e.Line, Value: lStr.Value + rStr.Value}
	}

	// Bool folding for && and ||
	if e.Operator == "&&" && lIsBool && rIsBool {
		return &ast.BoolLiteral{Line: e.Line, Value: lBool.Value && rBool.Value}
	}
	if e.Operator == "||" && lIsBool && rIsBool {
		return &ast.BoolLiteral{Line: e.Line, Value: lBool.Value || rBool.Value}
	}
	// Short-circuit: false && X => false
	if e.Operator == "&&" && lIsBool && !lBool.Value {
		return &ast.BoolLiteral{Line: e.Line, Value: false}
	}
	// Short-circuit: true || X => true
	if e.Operator == "||" && lIsBool && lBool.Value {
		return &ast.BoolLiteral{Line: e.Line, Value: true}
	}

	// Integer arithmetic folding
	if lIsInt && rIsInt {
		l, r := lInt.Value, rInt.Value
		switch e.Operator {
		case "+":
			return &ast.IntLiteral{Line: e.Line, Value: l + r}
		case "-":
			return &ast.IntLiteral{Line: e.Line, Value: l - r}
		case "*":
			return &ast.IntLiteral{Line: e.Line, Value: l * r}
		case "/":
			if r != 0 {
				return &ast.IntLiteral{Line: e.Line, Value: l / r}
			}
		case "%":
			if r != 0 {
				return &ast.IntLiteral{Line: e.Line, Value: l % r}
			}
		case "==":
			return &ast.BoolLiteral{Line: e.Line, Value: l == r}
		case "!=":
			return &ast.BoolLiteral{Line: e.Line, Value: l != r}
		case "<":
			return &ast.BoolLiteral{Line: e.Line, Value: l < r}
		case "<=":
			return &ast.BoolLiteral{Line: e.Line, Value: l <= r}
		case ">":
			return &ast.BoolLiteral{Line: e.Line, Value: l > r}
		case ">=":
			return &ast.BoolLiteral{Line: e.Line, Value: l >= r}
		}
	}

	// Float arithmetic folding (promote int to float if needed)
	if (lIsInt || lIsFlt) && (rIsInt || rIsFlt) && (lIsFlt || rIsFlt) {
		var lv, rv float64
		if lIsInt {
			lv = float64(lInt.Value)
		} else {
			lv = lFlt.Value
		}
		if rIsInt {
			rv = float64(rInt.Value)
		} else {
			rv = rFlt.Value
		}
		switch e.Operator {
		case "+":
			return &ast.FloatLiteral{Line: e.Line, Value: lv + rv}
		case "-":
			return &ast.FloatLiteral{Line: e.Line, Value: lv - rv}
		case "*":
			return &ast.FloatLiteral{Line: e.Line, Value: lv * rv}
		case "/":
			if rv != 0 {
				return &ast.FloatLiteral{Line: e.Line, Value: lv / rv}
			}
		case "<":
			return &ast.BoolLiteral{Line: e.Line, Value: lv < rv}
		case "<=":
			return &ast.BoolLiteral{Line: e.Line, Value: lv <= rv}
		case ">":
			return &ast.BoolLiteral{Line: e.Line, Value: lv > rv}
		case ">=":
			return &ast.BoolLiteral{Line: e.Line, Value: lv >= rv}
		}
	}

	_ = lStr; _ = rStr; _ = lBool; _ = rBool
	_ = lIsBool; _ = rIsBool; _ = lIsStr; _ = rIsStr
	_ = lIsFlt; _ = rIsFlt; _ = lFlt; _ = rFlt

	return e
}

func foldUnary(e *ast.UnaryExpression) ast.Expression {
	e.Operand = optimizeExpr(e.Operand)
	switch e.Operator {
	case "-":
		if i, ok := e.Operand.(*ast.IntLiteral); ok {
			return &ast.IntLiteral{Line: e.Line, Value: -i.Value}
		}
		if f, ok := e.Operand.(*ast.FloatLiteral); ok {
			return &ast.FloatLiteral{Line: e.Line, Value: -f.Value}
		}
	case "!":
		if b, ok := e.Operand.(*ast.BoolLiteral); ok {
			return &ast.BoolLiteral{Line: e.Line, Value: !b.Value}
		}
	}
	return e
}

// PrintAST prints the optimized AST for debugging.
func PrintAST(prog *ast.Program, indent int) {
	prefix := ""
	for i := 0; i < indent; i++ {
		prefix += "  "
	}
	for _, stmt := range prog.Statements {
		fmt.Printf("%s%s\n", prefix, stmtStr(stmt))
	}
}

func stmtStr(s ast.Statement) string {
	switch st := s.(type) {
	case *ast.LetStatement:
		return fmt.Sprintf("let %s = %s", st.Name, exprStr(st.Value))
	case *ast.PrintStatement:
		return fmt.Sprintf("print(%s)", exprStr(st.Value))
	case *ast.ReturnStatement:
		return fmt.Sprintf("return %s", exprStr(st.Value))
	case *ast.FunctionStatement:
		return fmt.Sprintf("fn %s(%v) {...}", st.Name, st.Params)
	}
	return fmt.Sprintf("%T", s)
}

func exprStr(e ast.Expression) string {
	if e == nil {
		return "nil"
	}
	switch ex := e.(type) {
	case *ast.IntLiteral:
		return strconv.FormatInt(ex.Value, 10)
	case *ast.FloatLiteral:
		return strconv.FormatFloat(ex.Value, 'g', -1, 64)
	case *ast.StringLiteral:
		return fmt.Sprintf("%q", ex.Value)
	case *ast.BoolLiteral:
		return strconv.FormatBool(ex.Value)
	case *ast.Identifier:
		return ex.Name
	case *ast.BinaryExpression:
		return fmt.Sprintf("(%s %s %s)", exprStr(ex.Left), ex.Operator, exprStr(ex.Right))
	}
	return fmt.Sprintf("%T", e)
}
