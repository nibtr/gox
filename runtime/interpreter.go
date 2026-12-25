package runtime

import (
	"fmt"
	"os"
	"reflect"
	"strings"

	"github.com/nibtr/gox/ast"
	"github.com/nibtr/gox/lexer"
)

const (
	divisionByZeroErrMsg           = "division by zero"
	operandsMustBeTwoNumbersErrMsg = "operands must be two numbers"
	operandMustBeNumberErrMsg      = "operand must be a number"
	operandsMustBeStrOrNumErrMsg   = "operands must be two strings or numbers"
)

type Interpreter struct {
	// global environment
	globals *Environment
	// current environment
	environment *Environment
	locals      map[ast.Expr]int
}

func NewInterpreter() *Interpreter {
	globals := NewEnvironment()

	// stuff native-functions in global scope
	defineBuiltins(globals, os.Stdin)

	return &Interpreter{
		globals:     globals,
		environment: globals,
		locals:      make(map[ast.Expr]int),
	}
}

// RuntimeError represents a runtime evaluation error tied to a token.
type RuntimeError struct {
	Token   *lexer.Token
	Message string
}

func (e *RuntimeError) Error() string {
	return fmt.Sprintf("[line %d] error at '%s': %s\n", e.Token.Line, e.Token.Lexeme, e.Message)
}

// Return is a special error type for unwinding function returns
type Return struct {
	Value any
}

func (e *Return) Error() string {
	return "interpreter return unwind"
}

type BreakSignal struct{}

func (e *BreakSignal) Error() string {
	return "loop break signal"
}

type ContinueSignal struct{}

func (e *ContinueSignal) Error() string {
	return "loop continue signal"
}

func (v *Interpreter) Eval(expr ast.Expr) (any, error) {
	return v.evaluate(expr)
}

func (v *Interpreter) Intepret(statements []ast.Stmt) error {
	for _, s := range statements {
		if err := v.execute(s); err != nil {
			return err
		}
	}
	return nil
}

func (v *Interpreter) Resolve(expr ast.Expr, depth int) {
	v.locals[expr] = depth
}

// ------------ Expression section -------------------

func (v *Interpreter) VisitAssignExpr(expr *ast.Assign) (any, error) {
	value, err := v.evaluate(expr.Value)
	if err != nil {
		return nil, err
	}

	if distance, ok := v.locals[expr]; ok {
		v.environment.assignAt(distance, expr.Name, value)
	} else {
		if err := v.globals.assign(expr.Name, value); err != nil {
			return nil, err
		}
	}

	return value, nil
}

func (v *Interpreter) VisitTernary(expr *ast.Ternary) (any, error) {
	val, err := v.evaluate(expr.Condition)
	if err != nil {
		return nil, err
	}
	if isTruthy(val) {
		return v.evaluate(expr.ThenExpr)
	} else {
		return v.evaluate(expr.ElseExpr)
	}
}

func (v *Interpreter) VisitLogical(expr *ast.Logical) (any, error) {
	left, err := v.evaluate(expr.Left)
	if err != nil {
		return nil, err
	}

	if expr.Operator.TokenType == lexer.OR {
		if isTruthy(left) {
			return left, nil
		}
	} else {
		if !isTruthy(left) {
			return left, nil
		}
	}

	return v.evaluate(expr.Right)
}

func (v *Interpreter) VisitBinary(expr *ast.Binary) (any, error) {
	left, err := v.evaluate(expr.Left)
	if err != nil {
		return nil, err
	}
	right, err := v.evaluate(expr.Right)
	if err != nil {
		return nil, err
	}

	switch expr.Operator.TokenType {
	case lexer.MINUS:
		l, r, err := asTwoFloat64(&expr.Operator, left, right)
		if err != nil {
			return nil, err
		}
		return l - r, nil

	case lexer.STAR:
		l, r, err := asTwoFloat64(&expr.Operator, left, right)
		if err != nil {
			return nil, err
		}
		return l * r, nil

	case lexer.SLASH:
		l, r, err := asTwoFloat64(&expr.Operator, left, right)
		if err != nil {
			return nil, err
		}
		if r == 0 {
			return nil, &RuntimeError{
				Token:   &expr.Operator,
				Message: divisionByZeroErrMsg,
			}
		}
		return l / r, nil

	case lexer.PLUS:
		// string concatenation only allowed if both operands are strings
		if l, ok := left.(string); ok {
			if r, ok := right.(string); ok {
				return l + r, nil
			}
			return nil, &RuntimeError{
				Token:   &expr.Operator,
				Message: operandsMustBeStrOrNumErrMsg,
			}
		}

		// otherwise treat as numeric addition
		l, r, err := asTwoFloat64(&expr.Operator, left, right)
		if err != nil {
			// override error for clarity
			err.Message = operandsMustBeStrOrNumErrMsg
			return nil, err
		}
		return l + r, nil

	case lexer.GREATER, lexer.GREATER_EQUAL, lexer.LESS, lexer.LESS_EQUAL:
		res, err := compareOperands(left, right, &expr.Operator)
		if err != nil {
			return nil, err
		}

		switch expr.Operator.TokenType {
		case lexer.GREATER:
			return res > 0, nil
		case lexer.GREATER_EQUAL:
			return res >= 0, nil
		case lexer.LESS:
			return res < 0, nil
		case lexer.LESS_EQUAL:
			return res <= 0, nil
		}

	case lexer.BANG_EQUAL:
		// TODO: currently using deepEqual. Maybe we limit to compare only string & number ?
		return !isEqual(left, right), nil
	case lexer.EQUAL_EQUAL:
		return isEqual(left, right), nil
	}

	// unreachable
	panic("unreachable")
}

func (v *Interpreter) VisitUnary(expr *ast.Unary) (any, error) {
	right, err := v.evaluate(expr.Right)
	if err != nil {
		return nil, err
	}
	switch expr.Operator.TokenType {
	case lexer.MINUS:
		n, err := asFloat64(&expr.Operator, right)
		if err != nil {
			return nil, err
		}
		return -n, nil
	case lexer.BANG:
		return !isTruthy(right), nil
	}

	// unreachable
	panic("unreachable")
}

func (v *Interpreter) VisitCall(expr *ast.Call) (any, error) {
	callee, err := v.evaluate(expr.Callee)
	if err != nil {
		return nil, err
	}
	arguments := []any{}
	for _, arg := range expr.Arguments {
		value, err := v.evaluate(arg)
		if err != nil {
			return nil, err
		}
		arguments = append(arguments, value)
	}

	function, ok := callee.(Callable)
	// check if callee is callable
	if !ok {
		return nil, &RuntimeError{
			Token:   &expr.Paren,
			Message: "can only call functions and classes",
		}
	}

	// check for arity
	if len(arguments) != function.Arity() {
		return nil, &RuntimeError{
			Token:   &expr.Paren,
			Message: fmt.Sprintf("expected %d arguments but got %d.", function.Arity(), len(arguments)),
		}
	}

	result, err := function.Call(v, arguments)
	if _, isNative := function.(*NativeFunction); isNative && err != nil {
		// natives don't know their call site, so attach it here
		return nil, &RuntimeError{Token: &expr.Paren, Message: err.Error()}
	}
	return result, err
}

func (v *Interpreter) VisitGrouping(expr *ast.Grouping) (any, error) {
	return v.evaluate(expr.Expression)
}

func (v *Interpreter) VisitLiteral(expr *ast.Literal) (any, error) {
	return expr.Value, nil
}

func (v *Interpreter) VisitVariable(expr *ast.Variable) (any, error) {
	return v.lookUpVariable(&expr.Name, expr)
}

func (v *Interpreter) VisitGetExpr(expr *ast.GetExpr) (any, error) {
	object, err := v.evaluate(expr.Object)
	if err != nil {
		return nil, err
	}

	if g, ok := object.(Getter); ok {
		return g.Get(expr.Name)
	}

	return nil, &RuntimeError{
		Token:   &expr.Name,
		Message: "Only instances have properties.",
	}
}

func (v *Interpreter) VisitSetExpr(expr *ast.SetExpr) (any, error) {
	object, err := v.evaluate(expr.Object)
	if err != nil {
		return nil, err
	}

	s, ok := object.(Setter)
	if !ok {
		return nil, &RuntimeError{
			Token:   &expr.Name,
			Message: "Only instances have fields.",
		}
	}

	value, err := v.evaluate(expr.Value)
	if err != nil {
		return nil, err
	}

	s.Set(expr.Name, value)
	return value, nil
}

func (v *Interpreter) VisitThisExpr(expr *ast.ThisExpr) (any, error) {
	return v.lookUpVariable(&expr.Keyword, expr)
}

func (v *Interpreter) VisitSuperExpr(expr *ast.SuperExpr) (any, error) {
	distance, ok := v.locals[expr]
	if !ok {
		// the resolver should always have resolved 'super'
		return nil, &RuntimeError{Token: &expr.Keyword, Message: "Could not resolve 'super'."}
	}

	value, err := v.environment.getAt(distance, "super")
	if err != nil {
		return nil, err
	}
	superclass, ok := value.(*Class)
	if !ok {
		return nil, &RuntimeError{Token: &expr.Keyword, Message: "Superclass must be a class."}
	}

	// 'this' lives one environment closer than 'super'
	thisValue, err := v.environment.getAt(distance-1, "this")
	if err != nil {
		return nil, err
	}
	instance, ok := thisValue.(*ClassInstance)
	if !ok {
		return nil, &RuntimeError{Token: &expr.Keyword, Message: "'this' is not an instance."}
	}

	method := superclass.findMethod(expr.Method.Lexeme)
	if method == nil {
		return nil, &RuntimeError{
			Token:   &expr.Method,
			Message: "Undefined property '" + expr.Method.Lexeme + "'.",
		}
	}

	return method.Bind(instance), nil
}

// ----------- Statement section -------------------

func (v *Interpreter) VisitVarStmt(stmt *ast.VarStmt) error {
	var value any
	if stmt.Initializer != nil {
		v, err := v.evaluate(stmt.Initializer)
		if err != nil {
			return err
		}
		value = v
	}

	v.environment.define(stmt.Name.Lexeme, value)
	return nil
}

func (v *Interpreter) VisitExpressionStmt(stmt *ast.ExpressionStmt) error {
	_, err := v.evaluate(stmt.Expression)
	return err
}

func (v *Interpreter) VisitIfStmt(stmt *ast.IfStmt) error {
	cond, err := v.evaluate(stmt.Condition)
	if err != nil {
		return err
	}
	if isTruthy(cond) {
		return v.execute(stmt.ThenBranch)
	} else if stmt.ElseBranch != nil {
		return v.execute(stmt.ElseBranch)
	}

	return nil
}

func (v *Interpreter) VisitWhileStmt(stmt *ast.WhileStmt) error {
	for {
		cond, err := v.evaluate(stmt.Condition)
		if err != nil {
			return err
		}

		if !isTruthy(cond) {
			return nil
		}

		err = v.execute(stmt.Body)

		switch err.(type) {
		case *BreakSignal:
			return nil
		case *ContinueSignal:
			// fall through to increment below
		case nil:
			// normal execution
		default:
			return err
		}

		if stmt.Increment != nil {
			if _, err := v.evaluate(stmt.Increment); err != nil {
				return err
			}
		}
	}
}

func (v *Interpreter) VisitBreakStmt(stmt *ast.BreakStmt) error {
	return &BreakSignal{}
}

func (v *Interpreter) VisitContinueStmt(stmt *ast.ContinueStmt) error {
	return &ContinueSignal{}
}

func (v *Interpreter) VisitPrintStmt(stmt *ast.PrintStmt) error {
	value, err := v.evaluate(stmt.Expression)
	if err != nil {
		return err
	}

	fmt.Println(value)
	return nil
}

func (v *Interpreter) VisitFunctionStmt(stmt *ast.FunctionStmt) error {
	function := NewFunction(stmt, v.environment, false)
	v.environment.define(stmt.Name.Lexeme, function)
	return nil
}

func (v *Interpreter) VisitReturnStmt(stmt *ast.ReturnStmt) error {
	var value any
	if stmt.Value != nil {
		v, err := v.evaluate(stmt.Value)
		if err != nil {
			return err
		}
		value = v
	}

	// unwind stack to the call site
	return &Return{Value: value}
}

func (v *Interpreter) VisitBlockStmt(stmt *ast.BlockStmt) error {
	return v.executeBlock(stmt.Statements, NewEnvironmentWithEnclosing(v.environment))
}

func (v *Interpreter) VisitClassStmt(stmt *ast.ClassStmt) error {
	var superclass *Class
	if stmt.Superclass != nil {
		c, err := v.evaluate(stmt.Superclass)
		if err != nil {
			return err
		}
		if cast, ok := c.(*Class); !ok {
			return &RuntimeError{Token: &stmt.Superclass.Name, Message: "Superclass must be a class."}
		} else {
			superclass = cast
		}
	}

	v.environment.define(stmt.Name.Lexeme, nil)

	// if superclass, store a reference to super
	if stmt.Superclass != nil {
		v.environment = NewEnvironmentWithEnclosing(v.environment)
		v.environment.define("super", superclass)
	}

	// build static methods
	staticMethods := make(map[string]*Function)
	for _, method := range stmt.StaticMethods {
		fn := NewFunction(&method, v.environment, false)
		staticMethods[method.Name.Lexeme] = fn
	}

	// build methods
	methods := make(map[string]*Function)
	for _, method := range stmt.Methods {
		fn := NewFunction(&method, v.environment, method.Name.Lexeme == "init")
		methods[method.Name.Lexeme] = fn
	}

	metaClass := NewClass(fmt.Sprintf("%v metaclass", stmt.Name.Lexeme), staticMethods, nil, nil)
	class := NewClass(stmt.Name.Lexeme, methods, metaClass, superclass)

	// pop the environment
	if superclass != nil {
		v.environment = v.environment.enclosing
	}

	if err := v.environment.assign(stmt.Name, class); err != nil {
		return err
	}

	return nil
}

// ------------------- Helpers ---------------------

// execute executes a statement
func (v *Interpreter) execute(stmt ast.Stmt) error {
	return stmt.Accept(v)
}

// evaluate dispatches AST node evaluation
func (v *Interpreter) evaluate(e ast.Expr) (any, error) {
	return e.Accept(v)
}

func (v *Interpreter) executeBlock(stmts []ast.Stmt, env *Environment) error {
	// restore previous environment if error occurs
	previous := v.environment
	defer func() {
		v.environment = previous
	}()

	v.environment = env
	for _, stmt := range stmts {
		if err := v.execute(stmt); err != nil {
			return err
		}
	}

	return nil
}

func (v *Interpreter) lookUpVariable(name *lexer.Token, expr ast.Expr) (any, error) {
	if distance, ok := v.locals[expr]; ok {
		return v.environment.getAt(distance, name.Lexeme)
	} else {
		return v.globals.get(*name)
	}
}

// toFloat64 converts supported numeric types into float64
func toFloat64(v any) (float64, bool) {
	switch n := v.(type) {
	case float64:
		return n, true
	case int:
		return float64(n), true
	case int64:
		return float64(n), true
	default:
		return 0, false
	}
}

// asFloat64 validates and converts a single operand (used for unary ops)
func asFloat64(operator *lexer.Token, operand any) (float64, *RuntimeError) {
	n, ok := toFloat64(operand)
	if !ok {
		return 0, &RuntimeError{
			Token:   operator,
			Message: operandMustBeNumberErrMsg,
		}
	}
	return n, nil
}

// asTwoFloat64 validates and converts two operands (used for binary math ops)
func asTwoFloat64(op *lexer.Token, left, right any) (float64, float64, *RuntimeError) {
	l, lok := toFloat64(left)
	r, rok := toFloat64(right)

	if !lok || !rok {
		return 0, 0, &RuntimeError{
			Token:   op,
			Message: operandsMustBeTwoNumbersErrMsg,
		}
	}

	return l, r, nil
}

// isTruthy defines language truthiness rules:
// false values: nil, false, 0, ""
func isTruthy(e any) bool {
	switch v := e.(type) {
	case nil:
		return false
	case bool:
		return v
	case float64:
		return v != 0
	case int:
		return v != 0
	case int64:
		return v != 0
	case string:
		return v != ""
	default:
		return true
	}
}

// compareOperands compares two values if both are numbers or both are strings
// returns: -1 (a < b), 0 (a == b), 1 (a > b)
func compareOperands(a, b any, operator *lexer.Token) (int, *RuntimeError) {
	// string compare
	if l, ok := a.(string); ok {
		if r, ok := b.(string); ok {
			return strings.Compare(l, r), nil
		}

		return 0, &RuntimeError{
			Token:   operator,
			Message: operandsMustBeStrOrNumErrMsg,
		}
	}

	// number compare
	l, r, err := asTwoFloat64(operator, a, b)
	if err != nil {
		err.Message = operandsMustBeStrOrNumErrMsg // override err message for clarity
		return 0, err
	}

	switch {
	case l < r:
		return -1, nil
	case l > r:
		return 1, nil
	default:
		return 0, nil
	}
}

// isEqual checks equality with numeric normalization + deep fallback
func isEqual(a any, b any) bool {
	// nil handling
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}

	// numbers
	if la, ok := toFloat64(a); ok {
		if lb, ok := toFloat64(b); ok {
			return la == lb
		}
	}

	// fallback
	return reflect.DeepEqual(a, b)
}
