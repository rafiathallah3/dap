# Multi-Linked List (MLL)

A **Multi-Linked List (MLL)** is a composite, non-linear linked data structure that represents **hierarchical one-to-many (1:N) relationships**. Instead of maintaining disconnected tables, an MLL links parent records directly to a sub-chain of child records.

Typical applications include:
- Departments → Employees
- Academic Courses → Enrolled Students
- File System Directories → Contained Files

---

## 1. Structure & Memory Model

An MLL consists of two distinct node tiers:
1. **Parent Nodes (`ElmParent`)**: Linear chain representing parent entities, holding a `name`, a pointer to the next parent (`nextParent`), and a pointer to the head of its child list (`firstChild`).
2. **Child Nodes (`ElmChild`)**: Linear sub-chain representing dependent entities, holding an element payload and a `nextChild` pointer.

```mermaid
flowchart TD
    M["MultiList Header<br/>firstParent"] --> P1

    subgraph ParentTier["Parent Nodes (Departments)"]
        P1["Parent: Engineering<br/>firstChild | nextParent"] --> P2["Parent: Design<br/>firstChild | nextParent: nil"]
    end

    subgraph EngChildren["Engineering Team (1:N)"]
        C1["Child: Alice<br/>nextChild"] --> C2["Child: Bob<br/>nextChild: nil"]
    end

    subgraph DesignChildren["Design Team (1:N)"]
        C3["Child: Charlie<br/>nextChild: nil"]
    end

    P1 -->|firstChild| C1
    P2 -->|firstChild| C3
```

---

## 2. Type Definitions

In DAP, an MLL is constructed using two self-referential record types and a top-level wrapper:

```javascript
dictionary
    {{ Child element definition }}
    type ElmChild : <
        name : string,
        nextChild : pointer to ElmChild
    >
    type AddressChild : pointer to ElmChild

    {{ Parent element definition containing a sublist pointer }}
    type ElmParent : <
        name : string,
        firstChild : AddressChild,
        nextParent : pointer to ElmParent
    >
    type AddressParent : pointer to ElmParent

    {{ Top-level Multi-List header }}
    type MultiList : <
        firstParent : AddressParent
    >
```

---

## 3. Core Operations

### Multi-List Initialization
Initializes an empty multi-linked list header:

```javascript
procedure createMultiList(out M : MultiList)
    M.firstParent <- nil
endprocedure
```

### Node Allocations

#### 1. Allocate Parent (`alokasiParent`)
Initializes both `firstChild` and `nextParent` to `nil`:

```javascript
procedure alokasiParent(out P : AddressParent, in name : string)
    allocate(P)
    P->name <- name
    P->firstChild <- nil
    P->nextParent <- nil
endprocedure
```

#### 2. Allocate Child (`alokasiChild`)
Initializes the child's `nextChild` pointer to `nil`:

```javascript
procedure alokasiChild(out C : AddressChild, in name : string)
    allocate(C)
    C->name <- name
    C->nextChild <- nil
endprocedure
```

### Insertion Operations

#### 1. Insert Parent (`insertParent`)
Appends a new parent record to the tail of the parent list:

```javascript
procedure insertParent(inout M : MultiList, in P : AddressParent)
    dictionary
        last : AddressParent
    algorithm
        if M.firstParent == nil then
            M.firstParent <- P
        else
            last <- M.firstParent
            while last->nextParent != nil do
                last <- last->nextParent
            endwhile
            last->nextParent <- P
        endif
endprocedure
```

#### 2. Insert Child into Parent (`insertChild`)
Appends a child record into the specified parent's `firstChild` sub-list:

```javascript
procedure insertChild(inout P : AddressParent, in C : AddressChild)
    dictionary
        last : AddressChild
    algorithm
        if P->firstChild == nil then
            P->firstChild <- C
        else
            last <- P->firstChild
            while last->nextChild != nil do
                last <- last->nextChild
            endwhile
            last->nextChild <- C
        endif
endprocedure
```

### Searching Parents
Traverses the parent chain to find a department or category by name:

```javascript
function searchParent(M : MultiList, name : string) -> AddressParent
    dictionary
        curr : AddressParent
    algorithm
        curr <- M.firstParent
        while curr != nil do
            if curr->name == name then
                return curr
            endif
            curr <- curr->nextParent
        endwhile
        return nil
endfunction
```

---

## 4. Complete Runnable Example

The following program creates a departmental structure, inserts parent departments ("Engineering", "Design"), assigns employees into their respective teams, and displays the full hierarchy:

```javascript
program MultiLinkedListDemo
dictionary
    type ElmChild : <
        name : string,
        nextChild : pointer to ElmChild
    >
    type AddressChild : pointer to ElmChild

    type ElmParent : <
        name : string,
        firstChild : AddressChild,
        nextParent : pointer to ElmParent
    >
    type AddressParent : pointer to ElmParent

    type MultiList : <
        firstParent : AddressParent
    >

    procedure createMultiList(out M : MultiList)
        M.firstParent <- nil
    endprocedure

    procedure alokasiParent(out P : AddressParent, in name : string)
        allocate(P)
        P->name <- name
        P->firstChild <- nil
        P->nextParent <- nil
    endprocedure

    procedure alokasiChild(out C : AddressChild, in name : string)
        allocate(C)
        C->name <- name
        C->nextChild <- nil
    endprocedure

    procedure insertParent(inout M : MultiList, in P : AddressParent)
        dictionary
            last : AddressParent
        algorithm
            if M.firstParent == nil then
                M.firstParent <- P
            else
                last <- M.firstParent
                while last->nextParent != nil do
                    last <- last->nextParent
                endwhile
                last->nextParent <- P
            endif
    endprocedure

    procedure insertChild(inout P : AddressParent, in C : AddressChild)
        dictionary
            last : AddressChild
        algorithm
            if P->firstChild == nil then
                P->firstChild <- C
            else
                last <- P->firstChild
                while last->nextChild != nil do
                    last <- last->nextChild
                endwhile
                last->nextChild <- C
            endif
    endprocedure

    function searchParent(M : MultiList, name : string) -> AddressParent
        dictionary
            curr : AddressParent
        algorithm
            curr <- M.firstParent
            while curr != nil do
                if curr->name == name then
                    return curr
                endif
                curr <- curr->nextParent
            endwhile
            return nil
    endfunction

    procedure printAll(in M : MultiList)
        dictionary
            currP : AddressParent
            currC : AddressChild
        algorithm
            output("=== Multi-Linked List (Parent-Child) ===")
            if M.firstParent == nil then
                output("[Empty Multi-List]")
            else
                currP <- M.firstParent
                while currP != nil do
                    output("Parent Department: " + currP->name)
                    currC <- currP->firstChild
                    while currC != nil do
                        output("  - Member: " + currC->name)
                        currC <- currC->nextChild
                    endwhile
                    currP <- currP->nextParent
                endwhile
            endif
    endprocedure

    M : MultiList
    pEng, pDesign : AddressParent
    cNode : AddressChild
algorithm
    createMultiList(M)
    printAll(M)

    alokasiParent(pEng, "Engineering")
    insertParent(M, pEng)

    alokasiParent(pDesign, "Design")
    insertParent(M, pDesign)

    alokasiChild(cNode, "Alice")
    insertChild(pEng, cNode)

    alokasiChild(cNode, "Bob")
    insertChild(pEng, cNode)

    alokasiChild(cNode, "Charlie")
    insertChild(pDesign, cNode)

    printAll(M)
endprogram
```

### Expected Output
```text
=== Multi-Linked List (Parent-Child) ===
[Empty Multi-List]
=== Multi-Linked List (Parent-Child) ===
Parent Department: Engineering
  - Member: Alice
  - Member: Bob
Parent Department: Design
  - Member: Charlie
```

