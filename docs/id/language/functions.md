# Fungsi & Subrutin

DAP menyediakan mekanisme subrutin modular yang terbagi menjadi **Fungsi** (menghitung dan mengembalikan nilai ekspresi) dan **Prosedur** (menjalankan rangkaian instruksi dengan pengarahan parameter yang eksplisit).

---

## 1. Definisi Fungsi Banyak Baris

Mendefinisikan fungsi banyak baris menggunakan sintaksis `function <nama>(argumen) ... endfunction` (atau `end`):

```javascript
program ContohFungsi
dictionary
    a, b, nilaiMaks : integer

    {{ Definisi fungsi dengan parameter bertipe dan tipe kembalian }}
    function cariMaks(x : integer, y : integer) -> integer
        if x > y then
            return x
        else
            return y
        endif
    endfunction
algorithm
    a <- 42
    b <- 99
    nilaiMaks <- cariMaks(a, b)
    print "Nilai maksimum adalah: ", nilaiMaks
endprogram
```

Fungsi dapat mendeklarasikan tipe nilai kembalian menggunakan sintaksis panah `-> Tipe` (misal `-> integer`) maupun titik dua `: Tipe` (misal `: integer`).

---

## 2. Prosedur & Pengarah Parameter (`in`, `out`, `inout`)

Prosedur (`procedure ... endprocedure`) adalah subrutin yang mengeksekusi blok algoritma tanpa mengembalikan nilai ekspresi secara langsung. Interaksi dengan variabel pemanggil diatur melalui arah parameter yang jelas:

| Pengarah | Semantik | Penjelasan |
| :--- | :--- | :--- |
| `in` | *Pass-by-value* | Parameter masukan (bawaan). Perubahan nilai di dalam prosedur bersifat lokal dan tidak mengubah variabel luar pemanggil. |
| `out` | *Output return* | Parameter keluaran. Nilai akhir variabel lokal ini akan disalin kembali ke variabel argumen pemanggil setelah prosedur selesai. |
| `inout` | *Pass-by-reference* | Parameter masukan sekaligus keluaran. Variabel pemanggil dialirkan masuk, dibaca, dimutasi, dan perubahan langsung tercermin pada pemanggil. |

### Sintaksis & Contoh Prosedur
```javascript
program ContohProsedur
dictionary
    x, y : integer

    procedure tukar(inout a : integer, inout b : integer)
        dictionary
            sementara : integer
        algorithm
            sementara <- a
            a <- b
            b <- sementara
    endprocedure

    procedure kaliDua(in nilaiAwal : integer, out hasil : integer)
        hasil <- nilaiAwal * 2
    endprocedure
algorithm
    x <- 10
    y <- 20
    tukar(x, y)
    print "Setelah tukar: x=", x, ", y=", y {{ x=20, y=10 }}

    kaliDua(x, y)
    print "Setelah kaliDua: y=", y          {{ y=40 }}
endprogram
```

> [!TIP]
> Prosedur merupakan paradigma standar yang digunakan di seluruh Tipe Data Abstrak (ADT) DAP untuk operasi seperti `createList`, `insertFirst`, `deleteLast`, `push`, dan `pop`.

---

## 3. Fungsi Sebaris (Inline Arrow Function)

Untuk ekspresi matematika atau transformasi sederhana, gunakan sintaksis panah `->`:

```javascript
program ContohFungsiSebaris
dictionary
    angka, duaKali, kuadrat : integer

    function kaliDua(n) -> n * 2
    function pangkatDua(n) -> n ^ 2
algorithm
    angka <- 5
    duaKali <- kaliDua(angka)
    kuadrat <- pangkatDua(angka)

    print "Angka: ", angka
    print "Hasil Kali Dua: ", duaKali
    print "Hasil Pangkat Dua: ", kuadrat
endprogram
```

---

## 4. Pernyataan Kendali Fungsi & Perulangan

DAP menyediakan kata kunci pengendalian eksekusi:

### `return [ekspresi]`
Menghentikan eksekusi fungsi yang sedang berjalan dan mengembalikan nilai ke pemanggil.

### `break`
Menghentikan paksa perulangan terdalam (`for`, `while`, atau `repeat`).

```javascript
for i <- 1 to 100 do
    if i == 5 then
        break {{ Hentikan perulangan saat i mencapai 5 }}
    endif
    print i
endfor
```

### `continue`
Melewati sisa perintah pada iterasi saat ini dan langsung melompat ke iterasi berikutnya.

```javascript
for i <- 1 to 10 do
    if i % 2 == 0 then
        continue {{ Lewati bilangan genap }}
    endif
    print "Bilangan ganjil: ", i
endfor
```
