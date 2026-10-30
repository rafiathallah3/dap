# Singly Linked List (SLL)

A **Singly Linked List (SLL)** is a linear dynamic data structure composed of sequential nodes. Each node contains a data payload (`info`) and a pointer (`next`) referencing the subsequent node in the list. The final node points to `nil`.

---

## 1. Structure & Memory Model

Unlike contiguous arrays, linked list nodes are dynamically allocated in heap memory and can reside anywhere in memory. A separate list header record holds a pointer to the first node (`first`).

```mermaid
flowchart LR
    L["List Header<br/>first: Address"] --> Node1
    subgraph SLL["Singly Linked List Chain"]
        Node1["Node 1<br/>info: 5<br/>next"] --> Node2["Node 2<br/>info: 10<br/>next"]
        Node2 --> Node3["Node 3<br/>info: 15<br/>next"]
        Node3 --> NilNode["nil"]
    end
```

---

## 2. Type Definitions

In DAP, an SLL is constructed with an element record, a pointer address alias, and a list wrapper:

```javascript
dictionary
    {{ Node element containing value and next pointer }}
    type ElmList : <
        info : integer,
        next : pointer to ElmList
    >

    {{ Pointer type alias representing a node's address }}
    type Address : pointer to ElmList

    {{ List header encapsulating the first pointer }}
    type List : <
        first : Address
    >
```

---

## 3. Core Operations

### List Creation
Initializes a new list by setting its head pointer to `nil`:

```javascript
procedure createList(out L : List)
    L.first <- nil
endprocedure
```

### Memory Allocation & Deallocation
Helper routines to manage node creation and cleanup:

```javascript
procedure alokasi(out P : Address, in X : integer)
    allocate(P)
    P->info <- X
    P->next <- nil
endprocedure

procedure dealokasi(inout P : Address)
    deallocate(P)
endprocedure
```

### Insertion Operations

#### 1. Insert First (`insertFirst`)
Inserts node `P` at the beginning of the list in `O(1)` constant time:

```mermaid
flowchart LR
    P["New Node P"] -->|next| Node1["Node 1 (Old first)"]
    L["L.first"] -.->|update pointer| P
```

```javascript
procedure insertFirst(inout L : List, in P : Address)
    P->next <- L.first
    L.first <- P
endprocedure
```

#### 2. Insert Last (`insertLast`)
Appends node `P` to the end of the list by traversing until `next == nil` (`O(n)`):

```javascript
procedure insertLast(inout L : List, in P : Address)
    dictionary
        last : Address
    algorithm
        if L.first == nil then
            L.first <- P
        else
            last <- L.first
            while last->next != nil do
                last <- last->next
            endwhile
            last->next <- P
        endif
endprocedure
```

#### 3. Insert After (`insertAfter`)
Inserts node `P` immediately after a specified predecessor node `Prec`:

```javascript
procedure insertAfter(inout L : List, in P : Address, in Prec : Address)
    if Prec != nil then
        P->next <- Prec->next
        Prec->next <- P
    endif
endprocedure
```

### Deletion Operations

#### 1. Delete First (`deleteFirst`)
Removes the head node and returns its address via `P`:

```javascript
procedure deleteFirst(inout L : List, out P : Address)
    if L.first != nil then
        P <- L.first
        L.first <- L.first->next
        P->next <- nil
    else
        P <- nil
    endif
endprocedure
```

#### 2. Delete Last (`deleteLast`)
Traverses to find the last node while maintaining a `prev` pointer:

```javascript
procedure deleteLast(inout L : List, out P : Address)
    dictionary
        last, prev : Address
    algorithm
        if L.first == nil then
            P <- nil
        else
            if L.first->next == nil then
                P <- L.first
                L.first <- nil
            else
                prev <- nil
                last <- L.first
                while last->next != nil do
                    prev <- last
                    last <- last->next
                endwhile
                P <- last
                prev->next <- nil
            endif
        endif
endprocedure
```

### Search Operation
Returns the address of the node matching value `X`, or `nil` if not found:

```javascript
function search(L : List, X : integer) -> Address
    dictionary
        curr : Address
    algorithm
        curr <- L.first
        while curr != nil do
            if curr->info == X then
                return curr
            endif
            curr <- curr->next
        endwhile
        return nil
endfunction
```

---

## 4. Complete Runnable Example

The following program demonstrates building an SLL, searching for elements, inserting items, deleting from head and tail, and printing the results:

```javascript
program SinglyLinkedListDemo
dictionary
    type ElmList : <
        info : integer,
        next : pointer to ElmList
    >
    type Address : pointer to ElmList
    type List : <
        first : Address
    >

    procedure createList(out L : List)
        L.first <- nil
    endprocedure

    procedure alokasi(out P : Address, in X : integer)
        allocate(P)
        P->info <- X
        P->next <- nil
    endprocedure

    procedure dealokasi(inout P : Address)
        deallocate(P)
    endprocedure

    procedure insertFirst(inout L : List, in P : Address)
        P->next <- L.first
        L.first <- P
    endprocedure

    procedure insertLast(inout L : List, in P : Address)
        dictionary
            last : Address
        algorithm
            if L.first == nil then
                L.first <- P
            else
                last <- L.first
                while last->next != nil do
                    last <- last->next
                endwhile
                last->next <- P
            endif
    endprocedure

    procedure insertAfter(inout L : List, in P : Address, in Prec : Address)
        if Prec != nil then
            P->next <- Prec->next
            Prec->next <- P
        endif
    endprocedure

    procedure deleteFirst(inout L : List, out P : Address)
        if L.first != nil then
            P <- L.first
            L.first <- L.first->next
            P->next <- nil
        else
            P <- nil
        endif
    endprocedure

    procedure deleteLast(inout L : List, out P : Address)
        dictionary
            last, prev : Address
        algorithm
            if L.first == nil then
                P <- nil
            else
                if L.first->next == nil then
                    P <- L.first
                    L.first <- nil
                else
                    prev <- nil
                    last <- L.first
                    while last->next != nil do
                        prev <- last
                        last <- last->next
                    endwhile
                    P <- last
                    prev->next <- nil
                endif
            endif
    endprocedure

    function search(L : List, X : integer) -> Address
        dictionary
            curr : Address
        algorithm
            curr <- L.first
            while curr != nil do
                if curr->info == X then
                    return curr
                endif
                curr <- curr->next
            endwhile
            return nil
    endfunction

    procedure printList(in L : List)
        dictionary
            curr : Address
        algorithm
            output("--- Singly Linked List ---")
            if L.first == nil then
                output("[Empty List]")
            else
                curr <- L.first
                while curr != nil do
                    output(curr->info)
                    curr <- curr->next
                endwhile
            endif
    endprocedure

    L : List
    P, foundNode : Address
algorithm
    createList(L)
    printList(L)

    alokasi(P, 10)
    insertFirst(L, P)

    alokasi(P, 5)
    insertFirst(L, P)

    alokasi(P, 20)
    insertLast(L, P)

    foundNode <- search(L, 10)
    if foundNode != nil then
        alokasi(P, 15)
        insertAfter(L, P, foundNode)
    endif

    printList(L)

    deleteFirst(L, P)
    if P != nil then
        output("Deleted First Element:")
        output(P->info)
        dealokasi(P)
    endif

    deleteLast(L, P)
    if P != nil then
        output("Deleted Last Element:")
        output(P->info)
        dealokasi(P)
    endif

    printList(L)
endprogram
```

### Expected Output
```text
--- Singly Linked List ---
[Empty List]
--- Singly Linked List ---
5
10
15
20
Deleted First Element:
5
Deleted Last Element:
20
--- Singly Linked List ---
10
15
```

