package ast

import (
	"github.com/nibtr/gox/lexer"
)

type ExprVisitor interface {
	// VisitAssignExpr evaluates an assignment expression by evaluating
	// the right-hand side and assigning the result to the left-hand side.
	VisitAssignExpr(n *Assign) (any, error)
	// VisitTernary evaluates condition ? thenExpr : elseExpr
	VisitTernary(n *Ternary) (any, error)
	// VisitLogical evaluates a logical expression (and/or) using
	// short-circuit semantics and returns the resulting value.
	VisitLogical(n *Logical) (any, error)
	// VisitBinary evaluates binary expressions like +, -, *, /, comparisons
	VisitBinary(n *Binary) (any, error)
	// VisitCall evaluates a function call
	VisitCall(n *Call) (any, error)
	// VisitUnary evaluates unary expressions like -x and !x
	VisitUnary(n *Unary) (any, error)
	// VisitGrouping evaluates expressions inside parentheses (...)
	VisitGrouping(n *Grouping) (any, error)
	// VisitLiteral returns a literal value directly
	VisitLiteral(n *Literal) (any, error)
	// VisitVariable evaluates variable expressions (identifier lookup)
	VisitVariable(n *Variable) (any, error)
	// VisitGetExpr evaluates a property access
	VisitGetExpr(n *GetExpr) (any, error)
	// VisitSetExpr evaluates an expression and assign to property
	VisitSetExpr(n *SetExpr) (any, error)
	// VisitThisExpr evaluates a this expression
	VisitThisExpr(n *ThisExpr) (any, error)
	// VisitSuperExpr evaluates a super expression
	VisitSuperExpr(n *SuperExpr) (any, error)
}

type Expr interface {
	Accept(v ExprVisitor) (any, error)
}

type Assign struct {
	Name  lexer.Token
	Value Expr
}

type Ternary struct {
	Condition Expr
	ThenExpr  Expr
	ElseExpr  Expr
}

type Logical struct {
	Left     Expr
	Operator lexer.Token
	Right    Expr
}

type Binary struct {
	Left     Expr
	Operator lexer.Token
	Right    Expr
}

type Call struct {
	Callee    Expr
	Paren     lexer.Token
	Arguments []Expr
}

type Unary struct {
	Operator lexer.Token
	Right    Expr
}

type Grouping struct {
	Expression Expr
}

type Literal struct {
	Value any
}

type Variable struct {
	Name lexer.Token
}

type GetExpr struct {
	Object Expr
	Name   lexer.Token
}

type SetExpr struct {
	Object Expr
	Name   lexer.Token
	Value  Expr
}

type ThisExpr struct {
	Keyword lexer.Token
}

type SuperExpr struct {
	Keyword lexer.Token
	Method  lexer.Token
}

func (n *Assign) Accept(v ExprVisitor) (any, error) {
	return v.VisitAssignExpr(n)
}

func (n *Ternary) Accept(v ExprVisitor) (any, error) {
	return v.VisitTernary(n)
}

func (n *Logical) Accept(v ExprVisitor) (any, error) {
	return v.VisitLogical(n)
}

func (n *Binary) Accept(v ExprVisitor) (any, error) {
	return v.VisitBinary(n)
}

func (n *Call) Accept(v ExprVisitor) (any, error) {
	return v.VisitCall(n)
}

func (n *Unary) Accept(v ExprVisitor) (any, error) {
	return v.VisitUnary(n)
}

func (n *Grouping) Accept(v ExprVisitor) (any, error) {
	return v.VisitGrouping(n)
}

func (n *Literal) Accept(v ExprVisitor) (any, error) {
	return v.VisitLiteral(n)
}

func (n *Variable) Accept(v ExprVisitor) (any, error) {
	return v.VisitVariable(n)
}

func (n *GetExpr) Accept(v ExprVisitor) (any, error) {
	return v.VisitGetExpr(n)
}

func (n *SetExpr) Accept(v ExprVisitor) (any, error) {
	return v.VisitSetExpr(n)
}

func (n *ThisExpr) Accept(v ExprVisitor) (any, error) {
	return v.VisitThisExpr(n)
}

func (n *SuperExpr) Accept(v ExprVisitor) (any, error) {
	return v.VisitSuperExpr(n)
}
