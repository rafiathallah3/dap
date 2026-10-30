# Singly Linked List (SLL)

**Singly Linked List (SLL)** atau senarai berantai tunggal adalah struktur data linear dinamis yang tersusun atas simpul-simpul (*nodes*). Setiap simpul memuat data elemen (`info`) dan sebuah penunjuk alamat (`next`) yang mengarah ke simpul berikutnya. Simpul terakhir menunjuk ke `nil`.

---

## 1. Struktur & Model Memori

Berbeda dengan array statis yang membutuhkan blok memori bersebelahan, simpul-simpul senarai berantai dialokasikan secara dinamis di heap dan dapat berada di alamat memori mana pun. Sebuah variabel pembungkus (*list header*) menyimpan pointer ke simpul pertama (`first`).

```mermaid
flowchart LR
    L["List Header<br/>first: Address"] --> Node1
    subgraph SLL["Rantai Singly Linked List"]
        Node1["Simpul 1<br/>info: 5<br/>next"] --> Node2["Simpul 2<br/>info: 10<br/>next"]
        Node2 --> Node3["Simpul 3<br/>info: 15<br/>next"]
        Node3 --> NilNode["nil"]
    end
```

---

## 2. Definisi Tipe Data

Dalam DAP, struktur SLL dibangun menggunakan record elemen, alias tipe pointer alamat (*Address*), dan record pembungkus senarai (*List*):

```javascript
dictionary
    {{ Simpul elemen berisi nilai data dan pointer next }}
    type ElmList : <
        info : integer,
        next : pointer to ElmList
    >

    {{ Alias tipe alamat pointer simpul }}
    type Address : pointer to ElmList

    {{ Header senarai yang menyimpan pointer simpul pertama }}
    type List : <
        first : Address
    >
```

---

## 3. Operasi Dasar (Primitif ADT)

### Inisialisasi Senarai (`createList`)
Membuat senarai kosong dengan mengatur pointer `first` ke nilai `nil`:

```javascript
procedure createList(out L : List)
    L.first <- nil
endprocedure
```

### Alokasi & Deallokasi Memori
Prosedur pembantu untuk membuat dan membebaskan simpul:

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

### Operasi Penyisipan (Insert)

#### 1. Sisip Depan (`insertFirst`)
Menyisipkan simpul `P` pada awal senarai dengan kompleksitas waktu konstan `O(1)`:

```mermaid
flowchart LR
    P["Simpul Baru P"] -->|next| Node1["Simpul 1 (First Lama)"]
    L["L.first"] -.->|perbarui pointer| P
```

```javascript
procedure insertFirst(inout L : List, in P : Address)
    P->next <- L.first
    L.first <- P
endprocedure
```

#### 2. Sisip Belakang (`insertLast`)
Menambahkan simpul `P` ke ujung akhir senarai dengan menelusuri simpul hingga `next == nil` (`O(n)`):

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

#### 3. Sisip Setelah Simpul Tertentu (`insertAfter`)
Menyisipkan simpul baru `P` tepat setelah simpul pendahulu `Prec`:

```javascript
procedure insertAfter(inout L : List, in P : Address, in Prec : Address)
    if Prec != nil then
        P->next <- Prec->next
        Prec->next <- P
    endif
endprocedure
```

### Operasi Penghapusan (Delete)

#### 1. Hapus Depan (`deleteFirst`)
Melepaskan simpul pertama dari rantai dan menyerahkan alamatnya melalui parameter `P`:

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

#### 2. Hapus Belakang (`deleteLast`)
Menelusuri senarai untuk mencari simpul terakhir dengan bantuan pointer `prev`:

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

### Operasi Pencarian (`search`)
Mengembalikan alamat simpul yang memiliki nilai `info == X`, atau `nil` jika tidak ditemukan:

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

## 4. Contoh Program Lengkap yang Dapat Dijalankan

Program berikut mendemonstrasikan pembentukan SLL, pencarian elemen, penambahan data di awal dan akhir, penghapusan simpul, serta pencetakan isi senarai:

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

### Keluaran Program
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

