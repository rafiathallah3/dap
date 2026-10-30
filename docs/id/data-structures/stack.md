# Stack (Tumpukan Dinamis ADT)

**Stack** atau tumpukan adalah Tipe Data Abstrak (ADT) linear yang beroperasi dengan prinsip **LIFO (Last-In, First-Out)**: elemen yang paling terakhir dimasukkan akan menjadi elemen yang paling pertama dikeluarkan.

---

## 1. Struktur & Model Memori

Implementasi stack menggunakan senarai berantai dengan pointer (*linked stack*) memberikan keunggulan fleksibilitas memori heap: kapasitas stack dapat berkembang secara dinamis tanpa batasan batas ukuran array tetap.

Header stack hanya memerlukan sebuah pointer tunggal, yaitu `top`, yang selalu menunjuk ke simpul teratas. Operasi penambahan (`push`) maupun pengambilan (`pop`) selalu dilakukan di posisi `top` dalam waktu konstan `O(1)`.

```mermaid
flowchart TD
    S["Stack Header<br/>top: AddressStack"] --> TopNode

    subgraph StackChain["Tumpukan Dinamis LIFO (Atas ke Bawah)"]
        TopNode["Simpul Top (Teratas)<br/>info: 300<br/>next"] --> MidNode["Simpul Tengah<br/>info: 200<br/>next"]
        MidNode --> BottomNode["Simpul Dasar (Terbawah)<br/>info: 100<br/>next"]
        BottomNode --> NilNode["nil"]
    end
```

---

## 2. Definisi Tipe Data

Dalam DAP, struktur stack dinamis didefinisikan menggunakan record elemen berantai, alias pointer alamat, dan record pembungkus stack:

```javascript
dictionary
    {{ Simpul elemen tumpukan }}
    type ElmStack : <
        info : integer,
        next : pointer to ElmStack
    >

    {{ Alias pointer alamat elemen stack }}
    type AddressStack : pointer to ElmStack

    {{ Header stack yang menyimpan pointer elemen teratas (top) }}
    type Stack : <
        top : AddressStack
    >
```

---

## 3. Operasi Dasar (Primitif ADT)

### Inisialisasi Tumpukan (`createStack`)
Menginisialisasi tumpukan kosong dengan mengatur pointer `top` ke `nil`:

```javascript
procedure createStack(out S : Stack)
    S.top <- nil
endprocedure
```

### Pemeriksaan Kosong (`isEmpty`)
Mengembalikan nilai `true` jika tumpukan tidak memuat elemen sama sekali:

```javascript
function isEmpty(S : Stack) -> boolean
    return S.top == nil
endfunction
```

### Operasi Push (`push`)
Mengalokasikan simpul baru, mengisi nilai data `X`, dan meletakkannya sebagai simpul `top` baru dalam waktu `O(1)`:

```mermaid
flowchart LR
    P["Simpul Baru (X)"] -->|next| OldTop["Simpul Top Lama"]
    S["S.top"] -.->|menunjuk ke| P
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

### Operasi Pop (`pop`)
Mengambil elemen teratas, menyalin nilainya ke variabel keluaran `X`, memajukan pointer `top`, dan membebaskan simpul yang dilepas dalam waktu `O(1)`:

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
            X <- -1  {{ Nilai sentinel jika stack kosong }}
        endif
endprocedure
```

### Mengintip Elemen Teratas (`topInfo`)
Melihat nilai elemen puncak stack tanpa menghapusnya dari tumpukan:

```javascript
function topInfo(S : Stack) -> integer
    if S.top != nil then
        return S.top->info
    else
        return -1
    endif
endfunction
```

### Penelusuran & Pencetakan Isi Stack (`printStack`)
Menelusuri isi tumpukan secara berurutan mulai dari elemen puncak (`top`) hingga dasar (`nil`):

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

## 4. Contoh Program Lengkap yang Dapat Dijalankan

Program berikut menginisialisasi stack dinamis, memasukkan data berurutan (`100`, `200`, `300`), melihat puncak stack, mengambil elemen dengan urutan LIFO, dan memastikan kondisi stack kembali kosong:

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

### Keluaran Program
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

