package paymenku_test

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	paymenku "github.com/paymenku/sdk-go"
)

type recorded struct {
	method string
	path   string
	query  string
	header http.Header
	body   []byte
}

func newTestClient(t *testing.T, status int, response string) (*paymenku.Client, *[]recorded) {
	t.Helper()

	requests := &[]recorded{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		*requests = append(*requests, recorded{
			method: r.Method,
			path:   r.URL.Path,
			query:  r.URL.RawQuery,
			header: r.Header.Clone(),
			body:   body,
		})

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(response))
	}))
	t.Cleanup(server.Close)

	client, err := paymenku.NewClient("sk_test_example",
		paymenku.WithBaseURL(server.URL+"/api/v1"),
		paymenku.WithHTTPClient(server.Client()),
	)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	return client, requests
}

func TestCreateTransaction(t *testing.T) {
	response := `{"status":"success","data":{
		"trx_id":"IDP1","reference_id":"INV-1","amount":"15305.00","status":"pending",
		"pay_url":"https://paymenku.com/pay/IDP1",
		"payment_info":{"transaction_id":"ref-1","transaction_status":"pending","qr_url":"https://paymenku.com/api/qris/IDP1"}
	}}`
	client, requests := newTestClient(t, 200, response)
	ctx := context.Background()

	trx, err := client.Transactions.Create(ctx, paymenku.CreateTransactionInput{
		ChannelCode:   "qris",
		Amount:        15000,
		ReferenceID:   "INV-1",
		CustomerName:  "Budi",
		CustomerEmail: "budi@example.com",
		ReturnURL:     "https://tokoanda.com/selesai",
		OrderItems:    []paymenku.OrderItem{{Name: "Paket", Quantity: 1}},
	}, paymenku.WithIdempotencyKey("INV-1"))
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	request := (*requests)[0]
	if request.method != http.MethodPost {
		t.Errorf("method = %s, want POST", request.method)
	}
	if request.path != "/api/v1/transaction/create" {
		t.Errorf("path = %s", request.path)
	}
	if got := request.header.Get("Authorization"); got != "Bearer sk_test_example" {
		t.Errorf("Authorization = %q", got)
	}
	if got := request.header.Get("Idempotency-Key"); got != "INV-1" {
		t.Errorf("Idempotency-Key = %q", got)
	}
	if got := request.header.Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type = %q", got)
	}

	var body map[string]any
	if err := json.Unmarshal(request.body, &body); err != nil {
		t.Fatalf("body bukan JSON: %v", err)
	}
	if body["amount"].(float64) != 15000 {
		t.Errorf("amount = %v", body["amount"])
	}

	if trx.TrxID != "IDP1" || trx.Amount != "15305.00" {
		t.Errorf("trx = %+v", trx)
	}
	if trx.PaymentInfo.TransactionID == nil || *trx.PaymentInfo.TransactionID != "ref-1" {
		t.Errorf("payment_info.transaction_id = %v", trx.PaymentInfo.TransactionID)
	}
}

func TestAPIError422(t *testing.T) {
	response := `{"status":"error","message":"Validation failed","errors":{"amount":["validation.min"]}}`
	client, _ := newTestClient(t, 422, response)

	_, err := client.Transactions.Create(context.Background(), paymenku.CreateTransactionInput{
		ChannelCode: "qris", Amount: 1, ReferenceID: "INV-1",
		CustomerName: "Budi", CustomerEmail: "budi@example.com", ReturnURL: "https://tokoanda.com",
	})

	var apiErr *paymenku.APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("err = %v, want APIError", err)
	}
	if apiErr.StatusCode != 422 {
		t.Errorf("status = %d", apiErr.StatusCode)
	}
	if apiErr.Message != "Validation failed" {
		t.Errorf("message = %q", apiErr.Message)
	}
	if got := apiErr.Errors["amount"]; len(got) != 1 || got[0] != "validation.min" {
		t.Errorf("errors = %v", apiErr.Errors)
	}
}

func TestEnvelopeErrorOnHTTP200(t *testing.T) {
	client, _ := newTestClient(t, 200, `{"success":false,"message":"Wallet not found"}`)

	_, err := client.Wallet.Balance(context.Background())

	var apiErr *paymenku.APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != 200 {
		t.Fatalf("err = %v", err)
	}
}

func TestListTransactions(t *testing.T) {
	response := `{"status":"success","data":[],"pagination":{
		"current_page":2,"per_page":5,"total":12,"total_pages":3,"has_more":true
	}}`
	client, requests := newTestClient(t, 200, response)

	page, perPage, sandbox := 2, 5, true
	result, err := client.Transactions.List(context.Background(), paymenku.ListTransactionsParams{
		Page:      &page,
		PerPage:   &perPage,
		Status:    "paid",
		IsSandbox: &sandbox,
	})
	if err != nil {
		t.Fatalf("List: %v", err)
	}

	query := (*requests)[0].query
	for _, want := range []string{"status=paid", "per_page=5", "is_sandbox=true", "page=2"} {
		if !strings.Contains(query, want) {
			t.Errorf("query %q tidak memuat %q", query, want)
		}
	}
	if result.Pagination.TotalPages != 3 || !result.Pagination.HasMore {
		t.Errorf("pagination = %+v", result.Pagination)
	}
}

func TestCancelAndRefund(t *testing.T) {
	cancelClient, cancelRequests := newTestClient(t, 200,
		`{"status":"success","message":"Transaction cancelled successfully","data":{"trx_id":"IDP1","status":"cancelled"}}`)

	cancelled, err := cancelClient.Transactions.Cancel(context.Background(), "IDP1")
	if err != nil {
		t.Fatalf("Cancel: %v", err)
	}
	if cancelled.Status != "cancelled" || cancelled.Message != "Transaction cancelled successfully" {
		t.Errorf("cancel = %+v", cancelled)
	}
	if (*cancelRequests)[0].path != "/api/v1/transaction/cancel" {
		t.Errorf("path = %s", (*cancelRequests)[0].path)
	}

	refundClient, refundRequests := newTestClient(t, 200,
		`{"status":"success","message":"Transaction refunded successfully","data":{"trx_id":"IDP1","status":"refunded","refund_amount":25950,"merchant_refund_no":"REF1"}}`)

	refunded, err := refundClient.Transactions.Refund(context.Background(), "IDP1", 25950, "Pesanan dibatalkan")
	if err != nil {
		t.Fatalf("Refund: %v", err)
	}
	if refunded.RefundAmount != 25950 || refunded.MerchantRefundNo != "REF1" {
		t.Errorf("refund = %+v", refunded)
	}

	var body map[string]any
	_ = json.Unmarshal((*refundRequests)[0].body, &body)
	if body["reason"] != "Pesanan dibatalkan" {
		t.Errorf("reason = %v", body["reason"])
	}
}

func TestChannelsFeesInstructions(t *testing.T) {
	client, requests := newTestClient(t, 200, `{"status":"success","success":true,"data":[],"message":""}`)

	if _, err := client.PaymentChannels.List(context.Background()); err != nil {
		t.Fatalf("Channels: %v", err)
	}
	if got := (*requests)[0].path; got != "/api/v1/payment-channels" {
		t.Errorf("path = %s", got)
	}

	if _, err := client.Fees.Calculate(context.Background(), 100000, "qris"); err != nil {
		t.Fatalf("Fees: %v", err)
	}
	if query := (*requests)[1].query; !strings.Contains(query, "amount=100000") || !strings.Contains(query, "code=qris") {
		t.Errorf("query = %s", query)
	}

	allowHTML := false
	if _, err := client.PaymentInstructions.Get(context.Background(), "bca_va", paymenku.InstructionOptions{
		PayCode:   "123",
		AllowHTML: &allowHTML,
	}); err != nil {
		t.Fatalf("Instructions: %v", err)
	}
	query := (*requests)[2].query
	for _, want := range []string{"code=bca_va", "pay_code=123", "allow_html=false"} {
		if !strings.Contains(query, want) {
			t.Errorf("query %q tidak memuat %q", query, want)
		}
	}
}

func TestPaymentLinksAndWallet(t *testing.T) {
	client, _ := newTestClient(t, 200, `{"status":"success","success":true,"data":{
		"link_id":"PL1","payment_url":"https://paymenku.com/link/PL1","amount":150000,
		"status":"active","is_single_use":true,"expires_at":"2026-10-28T09:00:00+07:00",
		"customer_name":"Budi","customer_email":"budi@example.com","created_at":"2026-10-27T09:00:00+07:00",
		"tersedia":true
	}}`)

	link, err := client.PaymentLinks.Create(context.Background(), paymenku.CreatePaymentLinkInput{
		Amount: 150000, CustomerName: "Budi", CustomerEmail: "budi@example.com",
	})
	if err != nil {
		t.Fatalf("Create link: %v", err)
	}
	if link.LinkID != "PL1" {
		t.Errorf("link = %+v", link)
	}

	if _, err := client.PaymentLinks.Get(context.Background(), "PL1"); err != nil {
		t.Fatalf("Get link: %v", err)
	}
	if _, err := client.Wallet.Balance(context.Background()); err != nil {
		t.Fatalf("Balance: %v", err)
	}
	if _, err := client.Wallet.PendingBalance(context.Background()); err != nil {
		t.Fatalf("Pending: %v", err)
	}
}

func TestQrisPayQuery(t *testing.T) {
	client, requests := newTestClient(t, 200, `{"success":true,"data":{
		"id":"q-1","merchant_name":"Merchant QR","merchant_location":"LOMBOK TIMUR",
		"acquirer_name":"SHOPEEPAY","qr_type":"dynamic","amount":"1159.00",
		"fee":"12.00","total":"1171.00","amount_required":false,"qr_already_used":false
	}}`)

	preview, err := client.QrisPay.Query(context.Background(), paymenku.QrisPayQueryInput{
		QRString: "000201...",
	})
	if err != nil {
		t.Fatalf("Query: %v", err)
	}
	if preview.ID == nil || *preview.ID != "q-1" || preview.Fee == nil || *preview.Fee != "12.00" {
		t.Errorf("preview = %+v", preview)
	}

	reqs := *requests
	if len(reqs) != 1 || reqs[0].path != "/api/v1/qris/query" {
		t.Errorf("requests = %+v", reqs)
	}
}

func TestQrisPay(t *testing.T) {
	client, requests := newTestClient(t, 202, `{"success":true,"data":{
		"id":"c06cd948-9e81-46e6-86e1-d9a7aa574092","reference":"INV-1",
		"status":"processing","amount":"1159.00","fee":"12.00","total":"1171.00",
		"merchant_name":"Merchant QR","merchant_location":"LOMBOK TIMUR",
		"partner_reference_no":"QT-1","provider_reference_no":"ref-1",
		"paid_at":null,"fail_reason":null,"receipt_url":null,
		"created_at":"2026-12-26T20:47:01+07:00"
	}}`)

	order, err := client.QrisPay.Pay(context.Background(), paymenku.QrisPayPayInput{
		ID: "c06cd948-9e81-46e6-86e1-d9a7aa574092", Reference: "INV-1",
	}, paymenku.WithIdempotencyKey("INV-1"))
	if err != nil {
		t.Fatalf("Pay: %v", err)
	}
	if order.Status != "processing" || order.Fee != "12.00" {
		t.Errorf("order = %+v", order)
	}

	if _, err := client.QrisPay.Get(context.Background(), order.ID); err != nil {
		t.Fatalf("Get: %v", err)
	}

	reqs := *requests
	if len(reqs) != 2 {
		t.Fatalf("requests = %d", len(reqs))
	}
	if reqs[0].method != http.MethodPost || reqs[0].path != "/api/v1/qris/pay" {
		t.Errorf("req0 = %s %s", reqs[0].method, reqs[0].path)
	}
	if reqs[0].header.Get("Idempotency-Key") != "INV-1" {
		t.Errorf("idempotency header = %q", reqs[0].header.Get("Idempotency-Key"))
	}
	if reqs[1].method != http.MethodGet || reqs[1].path != "/api/v1/qris/pay/"+order.ID {
		t.Errorf("req1 = %s %s", reqs[1].method, reqs[1].path)
	}
}

func TestVerifyWebhook(t *testing.T) {
	raw := []byte(`{"event":"payment.status_updated","status":"paid"}`)
	timestamp := "1793067181"
	secret := "whsec_contoh"

	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(timestamp + "." + string(raw)))
	signature := hex.EncodeToString(mac.Sum(nil))

	if !paymenku.VerifyWebhook(raw, timestamp, signature, secret) {
		t.Error("tanda tangan valid seharusnya diterima")
	}
	if paymenku.VerifyWebhook(raw, timestamp, signature+"0", secret) {
		t.Error("tanda tangan salah seharusnya ditolak")
	}
	if paymenku.VerifyWebhook(raw, timestamp, "", secret) {
		t.Error("tanda tangan kosong seharusnya ditolak")
	}
}

func TestNonJSONResponse(t *testing.T) {
	client, _ := newTestClient(t, 200, `<html>bad gateway</html>`)

	_, err := client.PaymentChannels.List(context.Background())

	var responseErr *paymenku.ResponseError
	if !errors.As(err, &responseErr) {
		t.Fatalf("err = %v, want ResponseError", err)
	}
}
