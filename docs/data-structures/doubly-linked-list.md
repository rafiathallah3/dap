# Doubly Linked List (DLL)

A **Doubly Linked List (DLL)** is a linear data structure where each node holds two pointers: one pointing forward to the `next` node, and one pointing backward to the `prev` node. The list wrapper maintains pointers to both the `first` and `last` elements.

---

## 1. Structure & Memory Model

Because each node has bidirectional links and the list retains direct access to both head (`first`) and tail (`last`):
- Traversal can be performed in both directions: forward (`head → tail`) and backward (`tail → head`).
- Insertion and deletion at both ends run in `O(1)` constant time, eliminating the need to traverse the entire list to access or delete the tail.

```mermaid
flowchart LR
    L_first["L.first"] --> Node1
    L_last["L.last"] --> Node3

    subgraph DLL["Doubly Linked List Bidirectional Chain"]
        NilL["nil"] --- Node1["Node 1<br/>prev | info: 6 | next"]
        Node1 <-->|prev / next| Node2["Node 2<br/>prev | info: 12 | next"]
        Node2 <-->|prev / next| Node3["Node 3<br/>prev | info: 89 | next"]
        Node3 --- NilR["nil"]
    end
```

---

## 2. Type Definitions

In DAP, a Doubly Linked List is declared with two pointer fields per element:

```javascript
dictionary
    {{ Node element containing value, next pointer, and prev pointer }}
    type ElmList2 : <
        info : integer,
        next : pointer to ElmList2,
        prev : pointer to ElmList2
    >

    {{ Address pointer type alias }}
    type Address2 : pointer to ElmList2

    {{ List header maintaining both first and last pointers }}
    type List2 : <
        first : Address2,
        last  : Address2
    >
```

---

## 3. Core Operations

### List Creation
Initializes both boundary pointers to `nil`:

```javascript
procedure createList(out L : List2)
    L.first <- nil
    L.last  <- nil
endprocedure
```

### Allocation & Deallocation
Sets both neighbor pointers to `nil` upon node creation:

```javascript
procedure alokasi(out P : Address2, in X : integer)
    allocate(P)
    P->info <- X
    P->next <- nil
    P->prev <- nil
endprocedure

procedure dealokasi(inout P : Address2)
    deallocate(P)
endprocedure
```

### Insertion Operations

#### 1. Insert First (`insertFirst`)
Inserts node `P` at the beginning. If the list was empty, both `first` and `last` point to `P`:

```javascript
procedure insertFirst(inout L : List2, in P : Address2)
    if L.first != nil and L.last != nil then
        P->next <- L.first
        L.first->prev <- P
        L.first <- P
    else
        L.first <- P
        L.last  <- P
    endif
endprocedure
```

#### 2. Insert Last (`insertLast`)
Appends node `P` at the tail in `O(1)` constant time:

```javascript
procedure insertLast(inout L : List2, in P : Address2)
    if L.first != nil and L.last != nil then
        P->prev <- L.last
        L.last->next <- P
        L.last <- P
    else
        L.first <- P
        L.last  <- P
    endif
endprocedure
```

#### 3. Insert After (`insertAfter`)
Inserts node `P` directly after node `Prec`, updating links in both directions:

```javascript
procedure insertAfter(inout L : List2, in P : Address2, in Prec : Address2)
    if Prec != nil then
        P->next <- Prec->next
        P->prev <- Prec
        if Prec->next != nil then
            Prec->next->prev <- P
        else
            L.last <- P
        endif
        Prec->next <- P
    endif
endprocedure
```

### Deletion Operations

#### 1. Delete First (`deleteFirst`)
Removes the first node and adjusts `L.first` in `O(1)`:

```javascript
procedure deleteFirst(inout L : List2, out P : Address2)
    if L.first != nil and L.last != nil then
        P <- L.first
        if L.first == L.last then
            L.first <- nil
            L.last  <- nil
        else
            L.first <- L.first->next
            L.first->prev <- nil
            P->next <- nil
        endif
    else
        P <- nil
    endif
endprocedure
```

#### 2. Delete Last (`deleteLast`)
Removes the last node in `O(1)` without any list traversal:

```javascript
procedure deleteLast(inout L : List2, out P : Address2)
    if L.first != nil and L.last != nil then
        P <- L.last
        if L.first == L.last then
            L.first <- nil
            L.last  <- nil
        else
            L.last <- L.last->prev
            L.last->next <- nil
            P->prev <- nil
        endif
    else
        P <- nil
    endif
endprocedure
```

### Traversals: Forward & Backward

Because links point in both directions, the list can be seamlessly traversed from either head or tail:

```javascript
procedure printForward(in L : List2)
    dictionary
        curr : Address2
    algorithm
        output("--- DLL Forward Traversal ---")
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

procedure printBackward(in L : List2)
    dictionary
        curr : Address2
    algorithm
        output("--- DLL Backward Traversal ---")
        if L.last == nil then
            output("[Empty List]")
        else
            curr <- L.last
            while curr != nil do
                output(curr->info)
                curr <- curr->prev
            endwhile
        endif
endprocedure
```

---

## 4. Complete Runnable Example

The following program creates a Doubly Linked List, inserts elements at both ends, executes forward and backward traversals, and removes items:

```javascript
program DoublyLinkedListDemo
dictionary
    type ElmList2 : <
        info : integer,
        next : pointer to ElmList2,
        prev : pointer to ElmList2
    >
    type Address2 : pointer to ElmList2
    type List2 : <
        first : Address2,
        last  : Address2
    >

    procedure createList(out L : List2)
        L.first <- nil
        L.last  <- nil
    endprocedure

    procedure alokasi(out P : Address2, in X : integer)
        allocate(P)
        P->info <- X
        P->next <- nil
        P->prev <- nil
    endprocedure

    procedure dealokasi(inout P : Address2)
        deallocate(P)
    endprocedure

    procedure insertFirst(inout L : List2, in P : Address2)
        if L.first != nil and L.last != nil then
            P->next <- L.first
            L.first->prev <- P
            L.first <- P
        else
            L.first <- P
            L.last  <- P
        endif
    endprocedure

    procedure insertLast(inout L : List2, in P : Address2)
        if L.first != nil and L.last != nil then
            P->prev <- L.last
            L.last->next <- P
            L.last <- P
        else
            L.first <- P
            L.last  <- P
        endif
    endprocedure

    procedure insertAfter(inout L : List2, in P : Address2, in Prec : Address2)
        if Prec != nil then
            P->next <- Prec->next
            P->prev <- Prec
            if Prec->next != nil then
                Prec->next->prev <- P
            else
                L.last <- P
            endif
            Prec->next <- P
        endif
    endprocedure

    procedure deleteFirst(inout L : List2, out P : Address2)
        if L.first != nil and L.last != nil then
            P <- L.first
            if L.first == L.last then
                L.first <- nil
                L.last  <- nil
            else
                L.first <- L.first->next
                L.first->prev <- nil
                P->next <- nil
            endif
        else
            P <- nil
        endif
    endprocedure

    procedure deleteLast(inout L : List2, out P : Address2)
        if L.first != nil and L.last != nil then
            P <- L.last
            if L.first == L.last then
                L.first <- nil
                L.last  <- nil
            else
                L.last <- L.last->prev
                L.last->next <- nil
                P->prev <- nil
            endif
        else
            P <- nil
        endif
    endprocedure

    function search(L : List2, X : integer) -> Address2
        dictionary
            curr : Address2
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

    procedure printForward(in L : List2)
        dictionary
            curr : Address2
        algorithm
            output("--- DLL Forward Traversal ---")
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

    procedure printBackward(in L : List2)
        dictionary
            curr : Address2
        algorithm
            output("--- DLL Backward Traversal ---")
            if L.last == nil then
                output("[Empty List]")
            else
                curr <- L.last
                while curr != nil do
                    output(curr->info)
                    curr <- curr->prev
                endwhile
            endif
    endprocedure

    L : List2
    P, foundNode : Address2
algorithm
    createList(L)
    printForward(L)

    alokasi(P, 12)
    insertFirst(L, P)

    alokasi(P, 6)
    insertFirst(L, P)

    alokasi(P, 89)
    insertLast(L, P)

    foundNode <- search(L, 12)
    if foundNode != nil then
        alokasi(P, 68)
        insertAfter(L, P, foundNode)
    endif

    printForward(L)
    printBackward(L)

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

    printForward(L)
    printBackward(L)
endprogram
```

### Expected Output
```text
--- DLL Forward Traversal ---
[Empty List]
--- DLL Forward Traversal ---
6
12
68
89
--- DLL Backward Traversal ---
89
68
12
6
Deleted First Element:
6
Deleted Last Element:
89
--- DLL Forward Traversal ---
12
68
--- DLL Backward Traversal ---
68
12
```

