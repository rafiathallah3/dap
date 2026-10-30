# Multi-Linked List (MLL)

**Multi-Linked List (MLL)** adalah struktur data berantai majemuk yang digunakan untuk merepresentasikan **relasi hierarkis satu-ke-banyak (1:N / *one-to-many*)**. Daripada memisahkan data ke tabel berbeda, MLL menghubungkan entitas induk (*parent*) langsung ke sub-senarai simpul anak (*child*).

Penerapan umum MLL meliputi:
- Departemen → Anggota / Karyawan
- Mata Kuliah → Mahasiswa Terdaftar
- Folder Direktori → Berkas di dalamnya

---

## 1. Struktur & Model Memori

MLL memiliki dua tingkatan simpul:
1. **Simpul Induk (`ElmParent`)**: Rantai utama yang merepresentasikan entitas induk. Memiliki field data (`name`), penunjuk ke induk berikutnya (`nextParent`), dan penunjuk ke kepala sub-senarai anak (`firstChild`).
2. **Simpul Anak (`ElmChild`)**: Sub-rantai yang merepresentasikan entitas bawahan. Memiliki field data dan penunjuk ke simpul anak berikutnya (`nextChild`).

```mermaid
flowchart TD
    M["MultiList Header<br/>firstParent"] --> P1

    subgraph ParentTier["Rantai Induk (Departemen)"]
        P1["Induk: Engineering<br/>firstChild | nextParent"] --> P2["Induk: Design<br/>firstChild | nextParent: nil"]
    end

    subgraph EngChildren["Sub-Senarai Anak Engineering (1:N)"]
        C1["Anak: Alice<br/>nextChild"] --> C2["Anak: Bob<br/>nextChild: nil"]
    end

    subgraph DesignChildren["Sub-Senarai Anak Design (1:N)"]
        C3["Anak: Charlie<br/>nextChild: nil"]
    end

    P1 -->|firstChild| C1
    P2 -->|firstChild| C3
```

---

## 2. Definisi Tipe Data

Dalam DAP, struktur MLL didefinisikan dengan dua record elemen bertingkat dan satu record pembungkus senarai:

```javascript
dictionary
    {{ Definisi elemen anak }}
    type ElmChild : <
        name : string,
        nextChild : pointer to ElmChild
    >
    type AddressChild : pointer to ElmChild

    {{ Definisi elemen induk yang menyimpan pointer ke sub-senarai anak }}
    type ElmParent : <
        name : string,
        firstChild : AddressChild,
        nextParent : pointer to ElmParent
    >
    type AddressParent : pointer to ElmParent

    {{ Header pembungkus Multi-List }}
    type MultiList : <
        firstParent : AddressParent
    >
```

---

## 3. Operasi Dasar (Primitif ADT)

### Inisialisasi Senarai Majemuk (`createMultiList`)
Mengatur pointer `firstParent` ke `nil`:

```javascript
procedure createMultiList(out M : MultiList)
    M.firstParent <- nil
endprocedure
```

### Alokasi Simpul

#### 1. Alokasi Induk (`alokasiParent`)
Menginisialisasi kedua pointer `firstChild` dan `nextParent` ke `nil`:

```javascript
procedure alokasiParent(out P : AddressParent, in name : string)
    allocate(P)
    P->name <- name
    P->firstChild <- nil
    P->nextParent <- nil
endprocedure
```

#### 2. Alokasi Anak (`alokasiChild`)
Menginisialisasi pointer `nextChild` ke `nil`:

```javascript
procedure alokasiChild(out C : AddressChild, in name : string)
    allocate(C)
    C->name <- name
    C->nextChild <- nil
endprocedure
```

### Operasi Penyisipan (Insert)

#### 1. Sisip Induk (`insertParent`)
Menambahkan simpul induk baru di ujung akhir rantai induk:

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

#### 2. Sisip Anak ke Induk (`insertChild`)
Menyisipkan simpul anak ke dalam sub-senarai `firstChild` milik induk tertentu:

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

### Pencarian Simpul Induk (`searchParent`)
Mencari departemen atau kategori induk berdasarkan nama:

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

## 4. Contoh Program Lengkap yang Dapat Dijalankan

Program berikut membangun hierarki departemen perusahaan, memasukkan divisi ("Engineering" dan "Design"), menambahkan karyawan ke masing-masing divisi, dan mencetak struktur pohon hierarki secara rapi:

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

### Keluaran Program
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

