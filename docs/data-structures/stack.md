# Stack (Dynamic Stack ADT)

A **Stack** is a linear Abstract Data Type (ADT) that adheres strictly to the **LIFO (Last-In, First-Out)** principle: the most recently added element is always the first one to be removed.

---

## 1. Structure & Memory Model

While traditional stacks can be implemented with fixed-size arrays, implementing a stack dynamically with pointers eliminates fixed capacity limits. 

The stack header maintains a single pointer, `top`, referencing the top node in the chain. All insertions (`push`) and deletions (`pop`) occur strictly at the top of the stack in `O(1)` constant time.

```mermaid
flowchart TD
    S["Stack Header<br/>top: AddressStack"] --> TopNode

    subgraph StackChain["Dynamic LIFO Stack (Top to Bottom)"]
        TopNode["Top Node<br/>info: 300<br/>next"] --> MidNode["Middle Node<br/>info: 200<br/>next"]
        MidNode --> BottomNode["Bottom Node<br/>info: 100<br/>next"]
        BottomNode --> NilNode["nil"]
    end
```

---

## 2. Type Definitions

In DAP, a dynamic stack is modeled using an element record with a `next` pointer, an address alias, and a stack wrapper:

```javascript
dictionary
    {{ Stack node element }}
    type ElmStack : <
        info : integer,
        next : pointer to ElmStack
    >

    {{ Address pointer alias }}
    type AddressStack : pointer to ElmStack

    {{ Stack container maintaining the top pointer }}
    type Stack : <
        top : AddressStack
    >
```

---

## 3. Core Operations

### Stack Initialization
Initializes the stack as empty by setting `top` to `nil`:

```javascript
procedure createStack(out S : Stack)
    S.top <- nil
endprocedure
```

### Empty Check (`isEmpty`)
Returns `true` if no elements exist on the stack:

```javascript
function isEmpty(S : Stack) -> boolean
    return S.top == nil
endfunction
```

### Push Operation (`push`)
Allocates a new node, stores value `X`, and prepends it to become the new `top` (`O(1)`):

```mermaid
flowchart LR
    P["New Node (X)"] -->|next| OldTop["Previous Top Node"]
    S["S.top"] -.->|points to| P
```

```javascript
procedure push(inout S : Stack, in X : integer)
    dictionary
        P : AddressStack
    algorithm
        allocate(P)
        P->info <- X
        P->next <- S.top
        S.top <- P
endprocedure
```

### Pop Operation (`pop`)
Removes the current top node, copies its value into output parameter `X`, advances `top`, and deallocates the freed node (`O(1)`):

```javascript
procedure pop(inout S : Stack, out X : integer)
    dictionary
        P : AddressStack
    algorithm
        if S.top != nil then
            P <- S.top
            X <- P->info
            S.top <- S.top->next
            deallocate(P)
        else
            X <- -1  {{ Sentinel value for empty stack }}
        endif
endprocedure
```

### Peek / Top Element Inspection (`topInfo`)
Reads the value of the top element without popping or modifying the stack:

```javascript
function topInfo(S : Stack) -> integer
    if S.top != nil then
        return S.top->info
    else
        return -1
    endif
endfunction
```

### Traversal / Display (`printStack`)
Iterates sequentially from `top` down to the bottom sentinel `nil`:

```javascript
procedure printStack(in S : Stack)
    dictionary
        curr : AddressStack
    algorithm
        output("--- Stack Content (Top to Bottom) ---")
        if S.top == nil then
            output("[Empty Stack]")
        else
            curr <- S.top
            while curr != nil do
                output(curr->info)
                curr <- curr->next
            endwhile
        endif
endprocedure
```

---

## 4. Complete Runnable Example

The following program creates a stack, pushes multiple integer elements (`100`, `200`, `300`), inspects the top element, pops elements in LIFO order, and verifies stack emptiness:

```javascript
program StackDemo
dictionary
    type ElmStack : <
        info : integer,
        next : pointer to ElmStack
    >
    type AddressStack : pointer to ElmStack
    type Stack : <
        top : AddressStack
    >

    procedure createStack(out S : Stack)
        S.top <- nil
    endprocedure

    function isEmpty(S : Stack) -> boolean
        return S.top == nil
    endfunction

    procedure push(inout S : Stack, in X : integer)
        dictionary
            P : AddressStack
        algorithm
            allocate(P)
            P->info <- X
            P->next <- S.top
            S.top <- P
    endprocedure

    procedure pop(inout S : Stack, out X : integer)
        dictionary
            P : AddressStack
        algorithm
            if S.top != nil then
                P <- S.top
                X <- P->info
                S.top <- S.top->next
                deallocate(P)
            else
                X <- -1
            endif
    endprocedure

    function topInfo(S : Stack) -> integer
        if S.top != nil then
            return S.top->info
        else
            return -1
        endif
    endfunction

    procedure printStack(in S : Stack)
        dictionary
            curr : AddressStack
        algorithm
            output("--- Stack Content (Top to Bottom) ---")
            if S.top == nil then
                output("[Empty Stack]")
            else
                curr <- S.top
                while curr != nil do
                    output(curr->info)
                    curr <- curr->next
                endwhile
            endif
    endprocedure

    S : Stack
    val : integer
algorithm
    createStack(S)
    printStack(S)

    if isEmpty(S) then
        output("Stack is currently empty.")
    endif

    output("Pushing: 100, 200, 300")
    push(S, 100)
    push(S, 200)
    push(S, 300)

    printStack(S)

    output("Current Top:")
    output(topInfo(S))

    pop(S, val)
    output("Popped element:")
    output(val)

    output("New Top after pop:")
    output(topInfo(S))

    pop(S, val)
    output("Popped element:")
    output(val)

    pop(S, val)
    output("Popped element:")
    output(val)

    printStack(S)

    if isEmpty(S) then
        output("Stack is now empty.")
    endif
endprogram
```

### Expected Output
```text
--- Stack Content (Top to Bottom) ---
[Empty Stack]
Stack is currently empty.
Pushing: 100, 200, 300
--- Stack Content (Top to Bottom) ---
300
200
100
Current Top:
300
Popped element:
300
New Top after pop:
200
Popped element:
200
Popped element:
100
--- Stack Content (Top to Bottom) ---
[Empty Stack]
Stack is now empty.
```

