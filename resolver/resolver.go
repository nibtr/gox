package resolver

import (
	"slices"

	"github.com/nibtr/gox/ast"
	"github.com/nibtr/gox/lexer"
	"github.com/nibtr/gox/parser"
	"github.com/nibtr/gox/runtime"
)

type FunctionType int
type ClassType int

const (
	FunctionTypeNone FunctionType = iota
	FunctionTypeFunction
	FunctionTypeInitializer
	FunctionTypeMethod
)

const (
	ClassTypeNone ClassType = iota
	ClassTypeClass
	ClassTypeSubclass
)

// Resolver is a struct that performs sematic-analysis in a new
// single pass over the tree to resolve all of the variables it contains.
//
// Implements the ExprVisitor and StmtVisitor and sits after parse step
// and before interpret step.
type Resolver struct {
	Interpreter *runtime.Interpreter
	// The scope stack used for local block scopes.
	Scopes          []scope
	CurrentFunction FunctionType
	CurrentClass    ClassType
}

// scope behaves like a linked list - the chain of Environment objects.
// The value associated with a key in the scope map represents
// whether or not we have finished resolving that variable’s initializer
type scope map[string]bool

// peek returns the innermost scope. ok is false when s is empty
// (i.e. we are at global scope).
func peek(s []scope) (sc scope, ok bool) {
	if len(s) == 0 {
		return nil, false
	}
	return s[len(s)-1], true
}

// pop returns s without its innermost scope. Popping an empty
// stack is a no-op and returns s unchanged.
func pop(s []scope) []scope {
	if len(s) == 0 {
		return s
	}
	return s[:len(s)-1]
}

func NewResolver(i *runtime.Interpreter) *Resolver {
	return &Resolver{
		Interpreter:     i,
		Scopes:          make([]scope, 0),
		CurrentFunction: FunctionTypeNone,
	}
}

// ---------- Statements -----------

func (r *Resolver) VisitClassStmt(stmt *ast.ClassStmt) error {
	enclosingClass := r.CurrentClass
	r.CurrentClass = ClassTypeClass

	if err := r.declare(&stmt.Name); err != nil {
		return err
	}

	r.define(&stmt.Name)

	if stmt.Superclass != nil && stmt.Name.Lexeme == stmt.Superclass.Name.Lexeme {
		return &parser.ParseError{
			Token:   &stmt.Superclass.Name,
			Message: "A class cannot inherit from itself.",
		}
	}

	if stmt.Superclass != nil {
		r.CurrentClass = ClassTypeSubclass
		if err := r.resolveExpr(stmt.Superclass); err != nil {
			return err
		}
	}

	if stmt.Superclass != nil {
		r.beginScope()
		if sc, ok := peek(r.Scopes); ok {
			sc["super"] = true
		}
	}

	r.beginScope()
	if sc, ok := peek(r.Scopes); ok {
		sc["this"] = true
	}

	for _, method := range stmt.Methods {
		decl := FunctionTypeMethod
		if method.Name.Lexeme == "init" {
			decl = FunctionTypeInitializer
		}
		if err := r.resolveFunction(&method, decl); err != nil {
			return err
		}
	}

	for _, method := range stmt.StaticMethods {
		if err := r.resolveFunction(&method, FunctionTypeMethod); err != nil {
			return err
		}
	}

	r.endScope()

	if stmt.Superclass != nil {
		r.endScope()
	}

	r.CurrentClass = enclosingClass
	return nil
}

func (r *Resolver) VisitSuperExpr(expr *ast.SuperExpr) (any, error) {
	if r.CurrentClass == ClassTypeNone {
		return nil, &parser.ParseError{
			Token:   &expr.Keyword,
			Message: "Cannot use 'super' outside of a class.",
		}
	} else if r.CurrentClass != ClassTypeSubclass {
		return nil, &parser.ParseError{
			Token:   &expr.Keyword,
			Message: "Cannot use 'super' in a class with no superclass.",
		}
	}

	r.resolveLocal(expr, &expr.Keyword)
	return nil, nil
}

func (r *Resolver) VisitBlockStmt(stmt *ast.BlockStmt) error {
	r.beginScope()
	defer r.endScope()
	return r.ResolveStmts(stmt.Statements)
}

func (r *Resolver) VisitVarStmt(stmt *ast.VarStmt) error {
	if err := r.declare(&stmt.Name); err != nil {
		return err
	}
	if stmt.Initializer != nil {
		if err := r.resolveExpr(stmt.Initializer); err != nil {
			return err
		}
	}
	r.define(&stmt.Name)
	return nil
}

func (r *Resolver) VisitVariable(expr *ast.Variable) (any, error) {
	if sc, ok := peek(r.Scopes); ok {
		if defined, declared := sc[expr.Name.Lexeme]; declared && !defined {
			return nil, &parser.ParseError{
				Token:   &expr.Name,
				Message: "Can't read local variable in its own initializer.",
			}
		}
	}

	r.resolveLocal(expr, &expr.Name)
	return nil, nil
}

func (r *Resolver) VisitAssignExpr(expr *ast.Assign) (any, error) {
	if err := r.resolveExpr(expr.Value); err != nil {
		return nil, err
	}

	r.resolveLocal(expr, &expr.Name)
	return nil, nil
}

func (r *Resolver) VisitFunctionStmt(stmt *ast.FunctionStmt) error {
	if err := r.declare(&stmt.Name); err != nil {
		return err
	}
	r.define(&stmt.Name)
	if err := r.resolveFunction(stmt, FunctionTypeFunction); err != nil {
		return err
	}
	return nil
}

func (r *Resolver) VisitExpressionStmt(stmt *ast.ExpressionStmt) error {
	return r.resolveExpr(stmt.Expression)
}

func (r *Resolver) VisitIfStmt(stmt *ast.IfStmt) error {
	if err := r.resolveExpr(stmt.Condition); err != nil {
		return err
	}

	if err := r.resolveStmt(stmt.ThenBranch); err != nil {
		return err
	}

	if stmt.ElseBranch != nil {
		if err := r.resolveStmt(stmt.ElseBranch); err != nil {
			return err
		}
	}

	return nil
}

func (r *Resolver) VisitPrintStmt(stmt *ast.PrintStmt) error {
	return r.resolveExpr(stmt.Expression)
}

func (r *Resolver) VisitReturnStmt(stmt *ast.ReturnStmt) error {
	if r.CurrentFunction == FunctionTypeNone {
		return &parser.ParseError{
			Token:   &stmt.Keyword,
			Message: "Can't return from top-level code.",
		}
	}
	if stmt.Value != nil {
		if r.CurrentFunction == FunctionTypeInitializer {
			return &parser.ParseError{
				Token:   &stmt.Keyword,
				Message: "Can't return a value from an initializer.",
			}
		}

		return r.resolveExpr(stmt.Value)
	}

	return nil
}

func (r *Resolver) VisitWhileStmt(stmt *ast.WhileStmt) error {
	if err := r.resolveExpr(stmt.Condition); err != nil {
		return err
	}

	if err := r.resolveStmt(stmt.Body); err != nil {
		return err
	}

	if stmt.Increment != nil {
		if err := r.resolveExpr(stmt.Increment); err != nil {
			return err
		}
	}

	return nil
}

func (r *Resolver) VisitBreakStmt(stmt *ast.BreakStmt) error       { return nil }
func (r *Resolver) VisitContinueStmt(stmt *ast.ContinueStmt) error { return nil }

// ------------ Expressions ----------------

func (r *Resolver) VisitBinary(expr *ast.Binary) (any, error) {
	if err := r.resolveExpr(expr.Left); err != nil {
		return nil, err
	}

	if err := r.resolveExpr(expr.Right); err != nil {
		return nil, err
	}

	return nil, nil
}

func (r *Resolver) VisitCall(expr *ast.Call) (any, error) {
	if err := r.resolveExpr(expr.Callee); err != nil {
		return nil, err
	}

	for _, arg := range expr.Arguments {
		if err := r.resolveExpr(arg); err != nil {
			return nil, err
		}
	}

	return nil, nil
}

func (r *Resolver) VisitGrouping(expr *ast.Grouping) (any, error) {
	return nil, r.resolveExpr(expr.Expression)
}

func (r *Resolver) VisitLiteral(expr *ast.Literal) (any, error) {
	return nil, nil
}

func (r *Resolver) VisitLogical(expr *ast.Logical) (any, error) {
	if err := r.resolveExpr(expr.Left); err != nil {
		return nil, err
	}

	if err := r.resolveExpr(expr.Right); err != nil {
		return nil, err
	}

	return nil, nil
}

func (r *Resolver) VisitUnary(expr *ast.Unary) (any, error) {
	return nil, r.resolveExpr(expr.Right)
}

func (r *Resolver) VisitTernary(expr *ast.Ternary) (any, error) {
	if err := r.resolveExpr(expr.Condition); err != nil {
		return nil, err
	}

	if err := r.resolveExpr(expr.ThenExpr); err != nil {
		return nil, err
	}

	if expr.ElseExpr != nil {
		if err := r.resolveExpr(expr.ElseExpr); err != nil {
			return nil, err
		}
	}

	return nil, nil
}

func (r *Resolver) VisitGetExpr(n *ast.GetExpr) (any, error) {
	if err := r.resolveExpr(n.Object); err != nil {
		return nil, err
	}
	return nil, nil
}

func (r *Resolver) VisitSetExpr(n *ast.SetExpr) (any, error) {
	if err := r.resolveExpr(n.Value); err != nil {
		return nil, err
	}
	if err := r.resolveExpr(n.Object); err != nil {
		return nil, err
	}
	return nil, nil
}

func (r *Resolver) VisitThisExpr(n *ast.ThisExpr) (any, error) {
	if r.CurrentClass == ClassTypeNone {
		return nil, &runtime.RuntimeError{
			Token:   &n.Keyword,
			Message: "Cannot use 'this' outside of a class",
		}
	}
	r.resolveLocal(n, &n.Keyword)
	return nil, nil
}

// ------- Helpers ---------

func (r *Resolver) ResolveStmts(stmts []ast.Stmt) error {
	for _, stmt := range stmts {
		if err := r.resolveStmt(stmt); err != nil {
			return err
		}
	}
	return nil
}

func (r *Resolver) resolveStmt(stmt ast.Stmt) error {
	return stmt.Accept(r)
}

func (r *Resolver) resolveExpr(expr ast.Expr) error {
	_, err := expr.Accept(r)
	return err
}

func (r *Resolver) beginScope() {
	r.Scopes = append(r.Scopes, make(scope))
}

func (r *Resolver) endScope() {
	r.Scopes = pop(r.Scopes)
}

func (r *Resolver) declare(name *lexer.Token) error {
	scope, ok := peek(r.Scopes)
	if !ok {
		return nil
	}

	if _, exists := scope[name.Lexeme]; exists {
		return &parser.ParseError{
			Token:   name,
			Message: "Already variable with this name in this scope.",
		}
	}

	scope[name.Lexeme] = false
	return nil
}

func (r *Resolver) define(name *lexer.Token) {
	scope, ok := peek(r.Scopes)
	if !ok {
		return
	}

	scope[name.Lexeme] = true
}

func (r *Resolver) resolveLocal(expr ast.Expr, name *lexer.Token) {
	for i := range slices.Backward(r.Scopes) {
		if _, ok := r.Scopes[i][name.Lexeme]; ok {
			r.Interpreter.Resolve(expr, len(r.Scopes)-1-i)
			return
		}
	}
}

func (r *Resolver) resolveFunction(f *ast.FunctionStmt, funcType FunctionType) error {
	enclosingFunc := r.CurrentFunction
	r.CurrentFunction = funcType

	r.beginScope()
	defer func() {
		r.endScope()
		r.CurrentFunction = enclosingFunc
	}()

	for _, param := range f.Params {
		if err := r.declare(&param); err != nil {
			return err
		}
		r.define(&param)
	}

	return r.ResolveStmts(f.Body)
}
