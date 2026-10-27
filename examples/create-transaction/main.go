package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	paymenku "github.com/paymenku/sdk-go"
)

func main() {
	apiKey := os.Getenv("PAYMENKU_API_KEY")
	if apiKey == "" {
		apiKey = "sk_test_xxx"
	}

	client, err := paymenku.NewClient(apiKey)
	if err != nil {
		log.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	reference := fmt.Sprintf("INV-%d", time.Now().Unix())

	trx, err := client.Transactions.Create(ctx, paymenku.CreateTransactionInput{
		ChannelCode:   "qris",
		Amount:        15000,
		ReferenceID:   reference,
		CustomerName:  "Budi Santoso",
		CustomerEmail: "budi@example.com",
		ReturnURL:     "https://tokoanda.com/selesai",
	}, paymenku.WithIdempotencyKey(reference))
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("trx_id=%s\npay_url=%s\n", trx.TrxID, trx.PayURL)
}
