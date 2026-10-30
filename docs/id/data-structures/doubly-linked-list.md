# Doubly Linked List (DLL)

**Doubly Linked List (DLL)** atau senarai berantai ganda adalah struktur data linear dinamis di mana setiap simpul memiliki dua penunjuk arah: satu menunjuk ke simpul berikutnya (`next`) dan satu menunjuk ke simpul sebelumnya (`prev`). Header senarai menyimpan penunjuk ke simpul pertama (`first`) dan simpul terakhir (`last`).

---

## 1. Struktur & Model Memori

Keberadaan dua pointer pada setiap simpul serta referensi langsung ke kepala (`first`) dan ekor (`last`) memberikan keuntungan signifikan:
- Penelusuran dapat dilakukan dua arah: maju (*forward*: `first → last`) dan mundur (*backward*: `last → first`).
- Operasi penyisipan dan penghapusan di ujung akhir (*tail*) berlangsung dalam waktu konstan `O(1)` tanpa perlu menelusuri seluruh senarai.

```mermaid
flowchart LR
    L_first["L.first"] --> Node1
    L_last["L.last"] --> Node3

    subgraph DLL["Rantai Doubly Linked List Dua Arah"]
        NilL["nil"] --- Node1["Simpul 1<br/>prev | info: 6 | next"]
        Node1 <-->|prev / next| Node2["Simpul 2<br/>prev | info: 12 | next"]
        Node2 <-->|prev / next| Node3["Simpul 3<br/>prev | info: 89 | next"]
        Node3 --- NilR["nil"]
    end
```

---

## 2. Definisi Tipe Data

Dalam DAP, struktur DLL didefinisikan dengan dua field pointer pada record elemennya:

```javascript
dictionary
    {{ Simpul elemen berisi nilai data, pointer next, dan pointer prev }}
    type ElmList2 : <
        info : integer,
        next : pointer to ElmList2,
        prev : pointer to ElmList2
    >

    {{ Alias tipe alamat pointer }}
    type Address2 : pointer to ElmList2

    {{ Header senarai yang menyimpan pointer first dan last }}
    type List2 : <
        first : Address2,
        last  : Address2
    >
```

---

## 3. Operasi Dasar (Primitif ADT)

### Inisialisasi Senarai (`createList`)
Menginisialisasi kedua penunjuk batas ke `nil`:

```javascript
procedure createList(out L : List2)
    L.first <- nil
    L.last  <- nil
endprocedure
```

### Alokasi & Deallokasi Memori
Mengatur kedua pointer tetangga ke `nil` saat simpul baru dibuat:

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

### Operasi Penyisipan (Insert)

#### 1. Sisip Depan (`insertFirst`)
Menyisipkan simpul `P` pada awal senarai. Jika senarai sebelumnya kosong, maka `first` dan `last` akan sama-sama menunjuk ke `P`:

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

#### 2. Sisip Belakang (`insertLast`)
Menambahkan simpul `P` di ujung belakang senarai dalam waktu konstan `O(1)`:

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

#### 3. Sisip Setelah Simpul Tertentu (`insertAfter`)
Menyisipkan simpul `P` tepat setelah simpul `Prec` dan memperbarui tautan dua arah:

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

### Operasi Penghapusan (Delete)

#### 1. Hapus Depan (`deleteFirst`)
Menghapus simpul pertama dalam waktu `O(1)`:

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

#### 2. Hapus Belakang (`deleteLast`)
Menghapus simpul terakhir langsung menggunakan pointer `L.last` dalam waktu konstan `O(1)`:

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

### Penelusuran Maju & Mundur

Karena tautan tersambung dua arah, senarai dapat ditelusuri dari depan maupun belakang:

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

## 4. Contoh Program Lengkap yang Dapat Dijalankan

Program berikut mendemonstrasikan pembuatan DLL, penyisipan simpul, penelusuran maju dan mundur, serta penghapusan simpul di kedua ujung:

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

### Keluaran Program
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

