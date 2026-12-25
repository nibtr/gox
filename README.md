# gox

gox is a simple tree-walk interpreter written in Go.

The project is inspired by the book *Crafting Interpreters* but
with my own implementation to learn Go and understand how programming
languages work internally.

This is a learning project and implementation details will evolve over time.

**Status**: Work in progress.

## Tree-walk interpreter

The interpreter executes code by first parsing source code into an AST
(Abstract Syntax Tree), then recursively evaluating each node. It is
simple enough to learn.

## Features

- Dynamic typing
- GC
- Types:
  - Booleans
  - Numbers: float64
  - Strings
  - nil
- Expressions:
  - Ternary
  - Arithmetic
  - Comparison
  - Logical operators
- Statements
- Variables
- Control flow
- Functions: first class -> Closures
- Classes
- Standard lib (planned)

## Process

<source_code> -> lexing -> <tokens> -> parsing -> <syntax_tree> -> static
analysis -> <intermediate_representation> -> optimize -> code gen
(native or bytecode)

## Run

You can build to binary first by `go build -o bin/gox`, or can just run
with `go run main.go`. 

```
go run main.go # run the repl

> 1 * (2 + 3) # 5 

# or with files

go run main.go <file.gox>
```

## Examples

Variables, ternary and block scope:

```js
var a = "6";
var b = "9";
print a + b == "69" ? "nice" : "nope"; // nice

{
  var a = "inner";
  print a; // inner
}
print a; // 6
```

Control flow. Parentheses around conditions are optional:

```js
for var i = 0; i < 10; i = i + 1 {
  if i == 1 continue;
  if i == 4 break;
  print i; // 0, 2, 3
}

var n = 3;
while n > 0 {
  n = n - 1;
}
print n; // 0
```

Functions and closures:

```js
func fib(n) {
  if n <= 1 return n;
  return fib(n - 2) + fib(n - 1);
}
print fib(20); // 6765

func makeCounter() {
  var count = 0;
  func increment() {
    count = count + 1;
    return count;
  }
  return increment;
}

var counter = makeCounter();
print counter(); // 1
print counter(); // 2
```

Classes, with an initializer and static methods:

```js
class Cake {
  init(flavor) {
    this.flavor = flavor;
  }

  static make(flavor) {
    return this(flavor); // 'this' is the class in a static method
  }

  taste() {
    print "The " + this.flavor + " cake is delicious!";
  }
}

Cake("chocolate").taste(); // The chocolate cake is delicious!
print Cake.make("vanilla").flavor; // vanilla
```

Inheritance and `super`:

```js
class Doughnut {
  cook() {
    print "Fry until golden brown.";
  }
}

class BostonCream < Doughnut {
  cook() {
    super.cook();
    print "Pipe full of custard and coat with chocolate.";
  }
}

BostonCream().cook();
// Fry until golden brown.
// Pipe full of custard and coat with chocolate.
```

More sample scripts are in [tests](./tests).

## Grammar

See [GRAMMAR.md](/GRAMMAR.md) for more details.

## License

See [LICENSE](./LICENSE) for more information.
