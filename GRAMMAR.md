# Grammar

## Some basics

Backus-Naur form (BNF):

- Terminal: Tokens coming from the lexer (`if` or `1234`)
- Nonterminal: A named reference to another rule in the grammar

For the notation (simplified): 

```
rule_name -> <sequence_of_symbols> ;
```

## Expressions

- Literals: numbers, strings, booleans, nil
- Unary expressions: a prefix ! to perform a logical not, and - to negate a
number.
- Binary expressions: infix arithmetic ( + , - , * , / ) and logic (==,
!=, <, <=, >, >=)
- Parentheses: ( and )

E.g: `1 - (2 * 3) < 4 == false`

```
expression -> literal
              | unary
              | binary
              | grouping ;

literal    -> NUMBER | STRING | "true" | "false" | "nil" ;
grouping   -> "(" expression ")"
unary      -> ("-" | "!") expression ;
binary     -> expression operator expression;
operator   -> "==" | "!=" | "<" | "<=" | ">" | ">=" | "+" | "-" | "*" | "/" ;
```

**Note**: CAPITALIZE terminals that are a single lexeme whose text
representation may vary. NUMBER is any number literal, and STRING is
any string literal.

### Precedence

```
expression -> assignment ;

assignment -> (call ".")? IDENTIFIER "=" assignment
              | ternary ;

ternary    -> logic_or
              | logic_or "?" expression ":" ternary ;

logic_or   -> logic_and ( "or" logic_and )* ;
logic_and  -> equality ( "and" equality )* ;
equality   -> comparison ( ( "!=" | "==" ) comparison )* ;
comparison -> term ( ( ">" | ">=" | "<" | "<=" ) term )* ;
term       -> factor ( ( "-" | "+" ) factor )* ;
factor     -> unary ( ( "/" | "*" ) unary )* ;
unary      -> ( "!" | "-" ) unary | call ;

call       -> primary ( "(" arguments? ")" | "." IDENTIFIER )* ;
arguments  -> expression ( "," expression )* ;

primary    -> NUMBER | STRING | "true" | "false" | "nil"
              | "(" expression ")"
              | IDENTIFIER ;
              | "super" "." IDENTIFIER ;
```

## Statements

```
program     -> declaration* EOF ;

declaration -> classDecl
             | funcDecl
             | varDecl 
             | statement ;

classDecl   -> "class" IDENTIFER ( "<" IDENTIFIER )? {" "static"? function* "}" ;

funcDecl    -> "func" function ;
function    -> IDENTIFER "(" parameters? ")" block ;
parameters  -> IDENTIFER ( "," IDENTIFER )* ;

varDecl     -> "var" IDENTIFIER ( "=" expression )? ";" ;

statement   -> exprStmt
             | forStmt
             | ifStmt
             | printStmt
             | returnStmt
             | whileStmt
             | breakStmt
             | continueStmt
             | block ;

forStmt     -> "for" ( varDecl | exprStmt | ";" )
               expression? ";"
               expression? statement ;

ifStmt      -> "if" expression statement
               ( "else" statement )? ;

exprStmt     -> expression ";" ;
printStmt    -> print expression ";" ;
returnStmt   -> "return" expression? ";" ;
whileStmt    -> "while" expression statement ;
breakStmt    -> "break" ;
continueStmt -> "continue" ;
block        -> "{" declaration* "}" ;
```
