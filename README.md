# paymenku/sdk-go

SDK Go untuk [API Paymenku](https://paymenku.com) — QRIS, Virtual Account,
e-wallet, gerai ritel, payment link, dan wallet. Tanpa dependensi eksternal,
Go 1.22+.

## Instalasi

```bash
go get github.com/paymenku/sdk-go
```

## Mulai cepat

```go
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	paymenku "github.com/paymenku/sdk-go"
)

func main() {
	client, err := paymenku.NewClient(os.Getenv("PAYMENKU_API_KEY"))
	if err != nil {
		log.Fatal(err)
	}

	trx, err := client.Transactions.Create(context.Background(), paymenku.CreateTransactionInput{
		ChannelCode:   "qris",
		Amount:        15000,
		ReferenceID:   "INV-20261027-001",
		CustomerName:  "Budi Santoso",
		CustomerEmail: "budi@example.com",
		ReturnURL:     "https://tokoanda.com/selesai",
	}, paymenku.WithIdempotencyKey("INV-20261027-001"))
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(trx.TrxID, trx.PayURL)
}
```

Kunci `sk_test_...` membuat transaksi sandbox; `sk_live_...` memakai dana nyata
dan memerlukan KYC yang disetujui.

## Transaksi

```go
ctx := context.Background()

// Cek status berdasarkan trx_id atau reference_id
trx, err := client.Transactions.Get(ctx, "INV-20261027-001")

// Daftar transaksi
page, perPage := 2, 5
sandbox := false
hasil, err := client.Transactions.List(ctx, paymenku.ListTransactionsParams{
	Page:      &page,
	PerPage:   &perPage,
	Status:    "paid",
	IsSandbox: &sandbox,
})
// hasil.Data, hasil.Pagination

// Batalkan transaksi pending
_, err = client.Transactions.Cancel(ctx, trx.TrxID)

// Refund transaksi paid
_, err = client.Transactions.Refund(ctx, trx.TrxID, 25950, "Pesanan dibatalkan")
```

## Kanal, fee, dan instruksi

```go
channels, err := client.PaymentChannels.List(ctx)

fees, err := client.Fees.Calculate(ctx, 100000, "qris")

allowHTML := false
nominal := int64(100000)
langkah, err := client.PaymentInstructions.Get(ctx, "bca_va", paymenku.InstructionOptions{
	PayCode:   "1234567890",
	Amount:    &nominal,
	AllowHTML: &allowHTML,
})
```

## Payment link

```go
link, err := client.PaymentLinks.Create(ctx, paymenku.CreatePaymentLinkInput{
	Amount:        150000,
	Title:         "Invoice #1024",
	CustomerName:  "Budi Santoso",
	CustomerEmail: "budi@example.com",
})

detail, err := client.PaymentLinks.Get(ctx, link.LinkID)
```

Payment link hanya menerima kunci live (`sk_live_`).

## QRIS Pay

Membayar QRIS milik merchant lain memakai saldo tersedia. Hanya untuk kunci
live.

```go
// Langkah 1: baca QR tanpa membayar -> id + detail merchant, nominal, fee, total.
preview, err := client.QrisPay.Query(ctx, paymenku.QrisPayQueryInput{QRString: "000201..."})

// Langkah 2: bayar memakai id dari Query (berlaku 15 menit, sekali pakai).
order, err := client.QrisPay.Pay(ctx, paymenku.QrisPayPayInput{
    ID:        *preview.ID,
    Reference: "INV-1",
}, paymenku.WithIdempotencyKey("INV-1"))

status, err := client.QrisPay.Get(ctx, order.ID)
```

Fee 1% dari nominal (di bawah Rp 10.000 tanpa minimum, mulai Rp 10.000 minimum
Rp 500), batas Rp 1.000–Rp 1.000.000 per transaksi. Respons awal berstatus
`processing`; status final dikirim lewat callback `qris.pay.paid` /
`qris.pay.failed` atau dibaca dengan `Get`.

## Wallet

```go
saldo, err := client.Wallet.Balance(ctx)
kliring, err := client.Wallet.PendingBalance(ctx)
```

## Galat

```go
var apiErr *paymenku.APIError
if errors.As(err, &apiErr) {
	fmt.Println(apiErr.StatusCode) // 422
	fmt.Println(apiErr.Message)    // Validation failed
	fmt.Println(apiErr.Errors)     // map[amount:[validation.min]]
	fmt.Println(apiErr.ErrorCode)
}

var netErr *paymenku.NetworkError
if errors.As(err, &netErr) {
	// timeout atau koneksi gagal
}
```

- `*APIError` dilempar untuk HTTP 4xx/5xx **dan** envelope
  `status: "error"` / `success: false` meskipun HTTP 200.
- `*NetworkError` untuk timeout/koneksi gagal.
- `*ResponseError` bila respons bukan JSON.

SDK tidak melakukan percobaan ulang otomatis. Untuk `429`, hormati
`Retry-After`; untuk `5xx`, ulangi dengan backoff dan `Idempotency-Key`.

## Webhook

```go
func handler(w http.ResponseWriter, r *http.Request) {
	raw, _ := io.ReadAll(r.Body)

	valid := paymenku.VerifyWebhook(
		raw,
		r.Header.Get("X-PaymenKu-Timestamp"),
		r.Header.Get("X-PaymenKu-Signature"),
		os.Getenv("PAYMENKU_WEBHOOK_SECRET"),
	)
	if !valid {
		http.Error(w, "invalid signature", http.StatusUnauthorized)
		return
	}

	w.WriteHeader(http.StatusOK)
	// proses setelah response; idempoten per trx_id
}
```

Jangan parse JSON lalu marshal ulang sebelum verifikasi — urutan kunci dan
spasi berubah dan tanda tangan tidak cocok.

## Konfigurasi

```go
client, err := paymenku.NewClient(apiKey,
	paymenku.WithBaseURL("https://paymenku.com/api/v1"), // bawaan
	paymenku.WithTimeout(30*time.Second),                // bawaan
	paymenku.WithHTTPClient(customClient),               // opsional
)
```

## Catatan

- Nominal pada respons berupa **string desimal** (`"15305.00"`).
- `PaymentInfo` berbeda per kanal; `TransactionID` tidak selalu ada.
- Status resmi datang dari webhook, bukan polling.
- Header rate limit belum diekspos; gunakan `WithHTTPClient` dengan transport
  kustom bila perlu membaca headers mentah.

## Pengembangan

```bash
go test ./...
go vet ./...
```

Lisensi MIT.
