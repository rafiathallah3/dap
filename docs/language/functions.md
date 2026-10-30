# Functions & Subroutines

DAP provides robust subroutine mechanisms divided into **Functions** (which compute and return a value) and **Procedures** (which perform actions and support explicit parameter directionality).

---

## 1. Multi-line Function Definition

Define multi-line functions with `function <name>(args) ... endfunction` (or `end`):

```javascript
program FunctionExample
dictionary
    a, b, maxVal : integer

    {{ Function definition with typed parameters and return type }}
    function findMax(x : integer, y : integer) -> integer
        if x > y then
            return x
        else
            return y
        endif
    endfunction
algorithm
    a <- 42
    b <- 99
    maxVal <- findMax(a, b)
    print "The maximum value is: ", maxVal
endprogram
```

Functions can declare their return type using either `-> Type` (e.g., `-> integer`) or `: Type` (e.g., `: integer`).

---

## 2. Procedures & Parameter Modes (`in`, `out`, `inout`)

Procedures (`procedure ... endprocedure`) are subroutines that execute statements without a direct return expression. Instead, they interact with caller arguments using explicit parameter directions:

| Mode | Semantics | Description |
| :--- | :--- | :--- |
| `in` | Pass-by-value | Input parameter (default). Any modifications inside the procedure remain local and do not affect the caller. |
| `out` | Output return | Output parameter. When the procedure finishes, the final local value is written back into the caller's variable. |
| `inout` | Pass-by-reference | Input/Output parameter. The caller's variable is received, read, mutated, and reflected back upon procedure completion. |

### Procedure Syntax & Example
```javascript
program ProcedureDemo
dictionary
    x, y : integer

    procedure swap(inout a : integer, inout b : integer)
        dictionary
            temp : integer
        algorithm
            temp <- a
            a <- b
            b <- temp
    endprocedure

    procedure calculate(in baseVal : integer, out doubled : integer)
        doubled <- baseVal * 2
    endprocedure
algorithm
    x <- 10
    y <- 20
    swap(x, y)
    print "After swap: x=", x, ", y=", y {{ x=20, y=10 }}

    calculate(x, y)
    print "After calculate: y=", y       {{ y=40 }}
endprogram
```

> [!TIP]
> Procedures are the standard paradigm used across all DAP Abstract Data Types (ADTs) for routines such as `createList`, `insertFirst`, `deleteLast`, `push`, and `pop`.

---

## 3. Inline Arrow Functions

For concise mathematical expressions or transformations, use the arrow `->` syntax:

```javascript
program InlineFunctionExample
dictionary
    num, doubled, squared : integer

    function doubleVal(n) -> n * 2
    function squareVal(n) -> n ^ 2
algorithm
    num <- 5
    doubled <- doubleVal(num)
    squared <- squareVal(num)

    print "Number: ", num
    print "Doubled: ", doubled
    print "Squared: ", squared
endprogram
```

---

## 4. Control Flow Statements in Functions & Loops

DAP supports standard subroutine and loop control keywords:

### `return [expression]`
Exits the current function and optionally returns a value back to the caller.

### `break`
Immediately terminates the innermost active loop (`for`, `while`, or `repeat`).

```javascript
for i <- 1 to 100 do
    if i == 5 then
        break {{ Stop the loop when i reaches 5 }}
    endif
    print i
endfor
```

### `continue`
Skips the remainder of the current iteration and proceeds to the next cycle.

```javascript
for i <- 1 to 10 do
    if i % 2 == 0 then
        continue {{ Skip even numbers }}
    endif
    print "Odd number: ", i
endfor
```
