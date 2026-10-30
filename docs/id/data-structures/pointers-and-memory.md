# Pointer & Memori Dinamis

Pointer pada DAP memungkinkan program menyimpan alamat memori, mengalokasikan dan membebaskan memori heap secara dinamis, serta membangun struktur data rekursif seperti senarai berantai (*linked list*) dan pohon (*tree*).

---

## 1. Pengenalan Pointer

**Pointer** adalah variabel yang menyimpan alamat memori dari variabel lain atau elemen record yang dialokasikan di memori heap.

Pada array statis biasa, ukuran memori harus ditentukan terlebih dahulu (`array[1..100] of integer`). Sebaliknya, pointer mendukung **alokasi memori dinamis**: program dapat menambah simpul (*node*) baru kapan pun diperlukan dan membebaskannya saat tidak lagi digunakan.

```mermaid
flowchart LR
    subgraph Stack["Variabel Stack"]
        P["Pointer P (Alamat: 0x100)"]
    end
    subgraph Heap["Memori Heap"]
        Node["Elemen Node<br/>----------------<br/>info: 42<br/>next: nil"]
    end
    P -->|menunjuk ke| Node
```

---

## 2. Sintaksis & Deklarasi Pointer

Deklarasi variabel pointer atau alias tipe alamat (*address*) dilakukan menggunakan sintaksis `pointer to <TipeTarget>` di dalam blok `dictionary`.

### Deklarasi Tipe
```javascript
dictionary
    {{ Pointer ke tipe primitif integer }}
    ptrInt : pointer to integer

    {{ Definisi tipe node senarai dengan pointer ke diri sendiri }}
    type ElmList : <
        info : integer,
        next : pointer to ElmList
    >

    {{ Alias tipe alamat yang lazim digunakan }}
    type Address : pointer to ElmList
    head : Address
```

### Literal `nil`
Saat dideklarasikan, pointer secara otomatis memiliki nilai awal `nil`. Nilai `nil` merepresentasikan pointer kosong (tidak menunjuk ke alamat mana pun). Nilai ini berfungsi sebagai:
- Inisialisasi senarai/tumpukan kosong (`L.first <- nil`).
- Penanda simpul akhir rantai linked list (`node->next <- nil`).
- Nilai kembalian sentinel ketika pencarian tidak menemukan simpul (`return nil`).

---

## 3. Primitif Manajemen Memori: `allocate` dan `deallocate`

DAP menyediakan prosedur bawaan (*built-in procedures*) untuk mengelola siklus hidup memori heap:

### `allocate(P)`
Mengalokasikan blok memori heap baru sesuai ukuran tipe target pointer `P`, menginisialisasi field-fieldnya dengan nilai bawaan nol, dan menyimpan alamat memori tersebut ke dalam `P`.

```javascript
dictionary
    P : Address
algorithm
    allocate(P)
    {{ P sekarang menjadi referensi yang sah ke record ElmList di heap }}
```

### `deallocate(P)`
Membebaskan memori heap yang sebelumnya dialokasikan untuk pointer `P` dan mengosongkan referensi pointer tersebut.

```javascript
deallocate(P)
{{ Memori yang ditunjuk oleh P telah dibebaskan }}
```

---

## 4. Operator Pointer & Aturan Akses

### Address-Of (`&`) dan Dereference (`*`)
- **`&` (Address-Of)**: Mengambil alamat memori dari variabel yang sudah ada.
- **`*` (Dereference)**: Mengakses atau mengubah nilai yang disimpan pada alamat memori yang ditunjuk oleh pointer.

```javascript
program ContohDeref
dictionary
    x, y : integer
    p : pointer to integer
algorithm
    x <- 10
    p <- &x        {{ p menunjuk ke variabel x }}
    print *p       {{ Mencetak 10 }}

    *p <- 25       {{ Mengubah nilai x melalui dereference pointer }}
    print x        {{ Mencetak 25 }}
endprogram
```

### Operator Panah (`->`) vs. Titik (`.`)
Saat bekerja dengan record (struct), DAP menerapkan aturan ketat untuk membedakan record statis dengan pointer record:

| Tipe Struktur | Operator Akses | Contoh | Pesan Kesalahan Jika Salah |
| :--- | :--- | :--- | :--- |
| **Pointer ke Record** | `->` | `P->info <- 50` | Menggunakan `P.info` memicu: *"Cannot use '.' on pointer; use '->' to access fields of a pointer"* |
| **Instans Record Statis** | `.` | `L.first <- P` | Menggunakan `L->first` memicu: *"Cannot use '->' on non-pointer struct; use '.' to access fields of a struct"* |

---

## 5. Program Demonstrasi Lengkap

Program berikut mengilustrasikan siklus hidup pointer, *aliasing*, dereference, serta alokasi memori dinamis di DAP:

```javascript
program DemonstrasiPointer
dictionary
    type Node : <
        value : integer,
        next  : pointer to Node
    >
    type NodePtr : pointer to Node

    p1, p2 : NodePtr
    angka  : integer
    pAngka : pointer to integer
algorithm
    {{ 1. Pointer ke tipe primitif & dereference }}
    angka <- 100
    pAngka <- &angka
    print "Nilai awal: ", angka
    *pAngka <- 200
    print "Nilai setelah diubah via *pAngka: ", angka

    {{ 2. Alokasi heap dinamis }}
    allocate(p1)
    p1->value <- 42
    p1->next <- nil

    {{ 3. Aliasing pointer }}
    p2 <- p1
    print "Nilai melalui p1: ", p1->value
    print "Nilai melalui alias p2: ", p2->value

    {{ Mengubah nilai melalui p2 turut mengubah p1 }}
    p2->value <- 99
    print "Nilai terbaru melalui p1: ", p1->value

    {{ 4. Deallokasi memori }}
    deallocate(p1)
    print "Memori berhasil dibebaskan."
endprogram
```

### Keluaran Program
```text
Nilai awal: 100
Nilai setelah diubah via *pAngka: 200
Nilai melalui p1: 42
Nilai melalui alias p2: 42
Nilai terbaru melalui p1: 99
Memori berhasil dibebaskan.
```

