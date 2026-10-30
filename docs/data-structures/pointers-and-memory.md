# Pointers & Dynamic Memory

Pointers in DAP allow programs to reference memory addresses, dynamically allocate and free heap records, and construct flexible, recursive data structures such as linked lists and trees.

---

## 1. Overview of Pointers

A **pointer** holds the memory address of another variable or a dynamically allocated record. 

In traditional static arrays, memory bounds must be declared ahead of time (`array[1..100] of integer`). In contrast, pointers enable **dynamic memory allocation**: your program creates nodes on demand as new elements arrive and deallocates them when removed.

```mermaid
flowchart LR
    subgraph Stack["Stack Variables"]
        P["Pointer P (Address: 0x100)"]
    end
    subgraph Heap["Heap Memory"]
        Node["Element Node<br/>----------------<br/>info: 42<br/>next: nil"]
    end
    P -->|points to| Node
```

---

## 2. Pointer Syntax & Declaration

Declare pointer variables or custom address type aliases using the `pointer to <TargetType>` syntax inside the `dictionary` block.

### Type Declarations
```javascript
dictionary
    {{ Pointer to primitive integer }}
    ptrInt : pointer to integer

    {{ Forward-declaration or self-referential record pointer }}
    type ElmList : <
        info : integer,
        next : pointer to ElmList
    >

    {{ Idiomatic address type alias }}
    type Address : pointer to ElmList
    head : Address
```

### The `nil` Literal
When declared, uninitialized pointers default to `nil`. The literal `nil` represents a null pointer—meaning it points to no valid memory location. It serves as:
- An initial value indicating an empty collection (`L.first <- nil`).
- A terminal marker indicating the end of a chain (`node->next <- nil`).
- A sentinel return value when an item is not found (`return nil`).

---

## 3. Dynamic Memory Primitives: `allocate` and `deallocate`

DAP provides built-in procedures for manual memory lifecycle management on the heap:

### `allocate(P)`
Allocates a new heap block sized to the target type of pointer `P`, initializes its fields to their zero-values, and assigns the memory address to `P`.

```javascript
dictionary
    P : Address
algorithm
    allocate(P)
    {{ P is now a valid reference to a new ElmList record }}
```

### `deallocate(P)`
Releases the heap memory previously reserved for pointer `P` and invalidates the pointer, freeing resources.

```javascript
deallocate(P)
{{ The memory pointed to by P is freed }}
```

---

## 4. Pointer Operators & Access Rules

### Address-Of (`&`) and Dereference (`*`)
- **`&` (Address-Of)**: Retrieves the pointer address of an existing variable.
- **`*` (Dereference)**: Accesses or mutates the value residing at the address held by the pointer.

```javascript
program DerefExample
dictionary
    x, y : integer
    p : pointer to integer
algorithm
    x <- 10
    p <- &x        {{ p points to variable x }}
    print *p       {{ Outputs 10 }}

    *p <- 25       {{ Modifies x through pointer dereference }}
    print x        {{ Outputs 25 }}
endprogram
```

### Arrow Operator (`->`) vs. Dot (`.`)
When dealing with records (structures), DAP enforces strict, clear syntax rules to distinguish value records from pointer records:

| Structure Type | Access Operator | Example | Error if Misused |
| :--- | :--- | :--- | :--- |
| **Pointer to Record** | `->` | `P->info <- 50` | Using `P.info` raises: *"Cannot use '.' on pointer; use '->' to access fields of a pointer"* |
| **Direct Record Instance** | `.` | `L.first <- P` | Using `L->first` raises: *"Cannot use '->' on non-pointer struct; use '.' to access fields of a struct"* |

---

## 5. Comprehensive Pointer Demonstration

The following program demonstrates pointer aliasing, address manipulation, and dynamic heap allocation in DAP:

```javascript
program PointerLifecycleDemo
dictionary
    type Node : <
        value : integer,
        next  : pointer to Node
    >
    type NodePtr : pointer to Node

    p1, p2 : NodePtr
    num    : integer
    numPtr : pointer to integer
algorithm
    {{ 1. Primitive pointer dereferencing }}
    num <- 100
    numPtr <- &num
    print "Initial num: ", num
    *numPtr <- 200
    print "Modified num via *numPtr: ", num

    {{ 2. Dynamic heap allocation }}
    allocate(p1)
    p1->value <- 42
    p1->next <- nil

    {{ 3. Pointer aliasing }}
    p2 <- p1
    print "Value via p1: ", p1->value
    print "Value via alias p2: ", p2->value

    {{ Modifying via p2 affects p1 }}
    p2->value <- 99
    print "Updated value via p1: ", p1->value

    {{ 4. Deallocation }}
    deallocate(p1)
    print "Deallocated successfully."
endprogram
```

### Expected Output
```text
Initial num: 100
Modified num via *numPtr: 200
Value via p1: 42
Value via alias p2: 42
Updated value via p1: 99
Deallocated successfully.
```

