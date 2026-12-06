# Level 01 — Validasi Pembayaran

Latihan ini menerapkan aturan validasi pembayaran yang sama di TypeScript dan Go. Fungsi `validatePayment` menerima nominal pembayaran (`amount`) dan saldo tersedia (`balance`).

## Struktur folder

```text
polyglot-dojo/
└── level-01/
    ├── typescript/
    │   └── validator.ts
    ├── go/
    │   └── main.go
    └── README.md
```

## Aturan validasi

Fungsi memeriksa aturan dari atas ke bawah dan berhenti pada kesalahan pertama.

| Kondisi | Hasil |
| --- | --- |
| Nominal kurang dari atau sama dengan 0 | `INVALID_AMOUNT` |
| Nominal kurang dari 10.000 | `BELOW_MINIMUM` |
| Nominal melebihi saldo | `INSUFFICIENT_BALANCE` |
| Nominal minimal 10.000 dan saldo mencukupi | Pembayaran valid |

TypeScript melempar `Error` saat validasi gagal. Go mengembalikan `error` saat gagal dan `nil` saat pembayaran valid.

## Cara menjalankan

Jalankan perintah berikut dari folder `polyglot-dojo/`.

### Go

```bash
go run ./level-01/go/main.go
```

Contoh bawaan memvalidasi nominal `5000` dengan saldo `1000` dan mencetak `BELOW_MINIMUM`.

### TypeScript

Untuk mencoba pembayaran yang valid, tambahkan contoh ini di akhir `validator.ts`.

```typescript
validatePayment(10_000, 10_000);
console.log("Pembayaran valid");
```

Jalankan dengan Node.js 22.19.0 untuk melihat keluaran `Pembayaran valid`.

```bash
node ./level-01/typescript/validator.ts
```
