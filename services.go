package paymenku

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
)

// TransactionsService menangani endpoint transaksi.
type TransactionsService struct {
	client *Client
}

// Create membuat transaksi baru.
func (s *TransactionsService) Create(
	ctx context.Context,
	input CreateTransactionInput,
	opts ...RequestOption,
) (*CreatedTransaction, error) {
	env, err := s.client.do(ctx, http.MethodPost, "/transaction/create", nil, input, opts...)
	if err != nil {
		return nil, err
	}

	data, err := decodeData[CreatedTransaction](env)
	if err != nil {
		return nil, err
	}
	return &data, nil
}

// Get mencari transaksi berdasarkan trx_id atau reference_id.
func (s *TransactionsService) Get(
	ctx context.Context,
	orderID string,
	opts ...RequestOption,
) (*Transaction, error) {
	env, err := s.client.do(
		ctx, http.MethodGet, "/check-status/"+url.PathEscape(orderID), nil, nil, opts...,
	)
	if err != nil {
		return nil, err
	}

	data, err := decodeData[Transaction](env)
	if err != nil {
		return nil, err
	}
	return &data, nil
}

// List mengambil daftar transaksi beserta pagination.
func (s *TransactionsService) List(
	ctx context.Context,
	params ListTransactionsParams,
	opts ...RequestOption,
) (*TransactionList, error) {
	env, err := s.client.do(
		ctx, http.MethodGet, "/transactions", params.values(), nil, opts...,
	)
	if err != nil {
		return nil, err
	}

	data, err := decodeData[[]Transaction](env)
	if err != nil {
		return nil, err
	}

	return &TransactionList{Data: data, Pagination: env.Pagination}, nil
}

// Cancel membatalkan transaksi yang masih pending.
func (s *TransactionsService) Cancel(
	ctx context.Context,
	trxID string,
	opts ...RequestOption,
) (*CancelResult, error) {
	env, err := s.client.do(ctx, http.MethodPost, "/transaction/cancel", nil, map[string]string{
		"trx_id": trxID,
	}, opts...)
	if err != nil {
		return nil, err
	}

	result, err := decodeData[CancelResult](env)
	if err != nil {
		return nil, err
	}
	result.Message = env.Message

	return &result, nil
}

// Refund mengembalikan dana transaksi yang sudah dibayar.
func (s *TransactionsService) Refund(
	ctx context.Context,
	trxID string,
	refundAmount int64,
	reason string,
	opts ...RequestOption,
) (*RefundResult, error) {
	body := map[string]any{
		"trx_id":        trxID,
		"refund_amount": refundAmount,
	}
	if reason != "" {
		body["reason"] = reason
	}

	env, err := s.client.do(ctx, http.MethodPost, "/transaction/refund", nil, body, opts...)
	if err != nil {
		return nil, err
	}

	result, err := decodeData[RefundResult](env)
	if err != nil {
		return nil, err
	}
	result.Message = env.Message

	return &result, nil
}

func (p ListTransactionsParams) values() url.Values {
	query := url.Values{}
	if p.Page != nil {
		query.Set("page", strconv.Itoa(*p.Page))
	}
	if p.PerPage != nil {
		query.Set("per_page", strconv.Itoa(*p.PerPage))
	}
	if p.Status != "" {
		query.Set("status", p.Status)
	}
	if p.ChannelCode != "" {
		query.Set("channel_code", p.ChannelCode)
	}
	if p.ReferenceID != "" {
		query.Set("reference_id", p.ReferenceID)
	}
	if p.DateFrom != "" {
		query.Set("date_from", p.DateFrom)
	}
	if p.DateTo != "" {
		query.Set("date_to", p.DateTo)
	}
	if p.IsSandbox != nil {
		query.Set("is_sandbox", strconv.FormatBool(*p.IsSandbox))
	}
	if p.SortBy != "" {
		query.Set("sort_by", p.SortBy)
	}
	if p.SortOrder != "" {
		query.Set("sort_order", p.SortOrder)
	}

	return query
}

// PaymentChannelsService menangani daftar kanal pembayaran.
type PaymentChannelsService struct {
	client *Client
}

// List mengembalikan kanal yang aktif untuk merchant.
func (s *PaymentChannelsService) List(
	ctx context.Context,
	opts ...RequestOption,
) ([]PaymentChannel, error) {
	env, err := s.client.do(ctx, http.MethodGet, "/payment-channels", nil, nil, opts...)
	if err != nil {
		return nil, err
	}

	return decodeData[[]PaymentChannel](env)
}

// FeesService menangani perhitungan fee.
type FeesService struct {
	client *Client
}

// Calculate menghitung fee untuk satu nominal; code opsional.
func (s *FeesService) Calculate(
	ctx context.Context,
	amount int64,
	code string,
	opts ...RequestOption,
) ([]FeeEstimate, error) {
	query := url.Values{}
	query.Set("amount", strconv.FormatInt(amount, 10))
	if code != "" {
		query.Set("code", code)
	}

	env, err := s.client.do(
		ctx, http.MethodGet, "/merchant/fee-calculator", query, nil, opts...,
	)
	if err != nil {
		return nil, err
	}

	return decodeData[[]FeeEstimate](env)
}

// PaymentInstructionsService menangani panduan cara bayar.
type PaymentInstructionsService struct {
	client *Client
}

// Get mengambil langkah pembayaran untuk satu kanal.
func (s *PaymentInstructionsService) Get(
	ctx context.Context,
	code string,
	options InstructionOptions,
	opts ...RequestOption,
) ([]PaymentInstruction, error) {
	query := url.Values{}
	query.Set("code", code)
	if options.PayCode != "" {
		query.Set("pay_code", options.PayCode)
	}
	if options.Amount != nil {
		query.Set("amount", strconv.FormatInt(*options.Amount, 10))
	}
	if options.AllowHTML != nil {
		query.Set("allow_html", strconv.FormatBool(*options.AllowHTML))
	}

	env, err := s.client.do(
		ctx, http.MethodGet, "/payment/instruction", query, nil, opts...,
	)
	if err != nil {
		return nil, err
	}

	return decodeData[[]PaymentInstruction](env)
}

// PaymentLinksService menangani tautan checkout.
type PaymentLinksService struct {
	client *Client
}

// Create membuat payment link (hanya kunci live).
func (s *PaymentLinksService) Create(
	ctx context.Context,
	input CreatePaymentLinkInput,
	opts ...RequestOption,
) (*PaymentLink, error) {
	env, err := s.client.do(ctx, http.MethodPost, "/payment-link/create", nil, input, opts...)
	if err != nil {
		return nil, err
	}

	data, err := decodeData[PaymentLink](env)
	if err != nil {
		return nil, err
	}
	return &data, nil
}

// Get mengambil detail payment link.
func (s *PaymentLinksService) Get(
	ctx context.Context,
	linkID string,
	opts ...RequestOption,
) (*PaymentLinkDetail, error) {
	env, err := s.client.do(
		ctx, http.MethodGet, "/payment-link/"+url.PathEscape(linkID), nil, nil, opts...,
	)
	if err != nil {
		return nil, err
	}

	data, err := decodeData[PaymentLinkDetail](env)
	if err != nil {
		return nil, err
	}
	return &data, nil
}

// WalletService menangani saldo merchant.
type WalletService struct {
	client *Client
}

// Balance mengembalikan saldo tersedia.
func (s *WalletService) Balance(
	ctx context.Context,
	opts ...RequestOption,
) (*WalletBalance, error) {
	env, err := s.client.do(ctx, http.MethodGet, "/wallet/balance", nil, nil, opts...)
	if err != nil {
		return nil, err
	}

	data, err := decodeData[WalletBalance](env)
	if err != nil {
		return nil, err
	}
	return &data, nil
}

// PendingBalance mengembalikan saldo dalam kliring.
func (s *WalletService) PendingBalance(
	ctx context.Context,
	opts ...RequestOption,
) (*PendingBalance, error) {
	env, err := s.client.do(
		ctx, http.MethodGet, "/wallet/balance/pending", nil, nil, opts...,
	)
	if err != nil {
		return nil, err
	}

	data, err := decodeData[PendingBalance](env)
	if err != nil {
		return nil, err
	}
	return &data, nil
}

// QrisPayService menangani pembayaran QRIS milik merchant lain.
type QrisPayService struct {
	client *Client
}

// Query (langkah 1) membaca QR tanpa memotong saldo dan menerbitkan id.
func (s *QrisPayService) Query(
	ctx context.Context,
	input QrisPayQueryInput,
	opts ...RequestOption,
) (*QrisPayPreview, error) {
	env, err := s.client.do(ctx, http.MethodPost, "/qris/query", nil, input, opts...)
	if err != nil {
		return nil, err
	}

	data, err := decodeData[QrisPayPreview](env)
	if err != nil {
		return nil, err
	}
	return &data, nil
}

// Pay (langkah 2) membayar QRIS memakai id dari Query (hanya kunci live).
// Respons awal berstatus processing; status final dikirim lewat callback
// atau dibaca dengan Get.
func (s *QrisPayService) Pay(
	ctx context.Context,
	input QrisPayPayInput,
	opts ...RequestOption,
) (*QrisPayOrder, error) {
	env, err := s.client.do(ctx, http.MethodPost, "/qris/pay", nil, input, opts...)
	if err != nil {
		return nil, err
	}

	data, err := decodeData[QrisPayOrder](env)
	if err != nil {
		return nil, err
	}
	return &data, nil
}

// Get mengambil status order QRIS Pay.
func (s *QrisPayService) Get(
	ctx context.Context,
	id string,
	opts ...RequestOption,
) (*QrisPayOrder, error) {
	env, err := s.client.do(
		ctx, http.MethodGet, "/qris/pay/"+url.PathEscape(id), nil, nil, opts...,
	)
	if err != nil {
		return nil, err
	}

	data, err := decodeData[QrisPayOrder](env)
	if err != nil {
		return nil, err
	}
	return &data, nil
}
