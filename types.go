package paymenku

// OrderItem adalah rincian produk pada transaksi atau payment link.
type OrderItem struct {
	Name     string `json:"name"`
	Quantity int    `json:"quantity,omitempty"`
}

// CreateTransactionInput adalah body POST /transaction/create.
type CreateTransactionInput struct {
	ChannelCode   string      `json:"channel_code"`
	Amount        int64       `json:"amount"`
	ReferenceID   string      `json:"reference_id"`
	CustomerName  string      `json:"customer_name"`
	CustomerEmail string      `json:"customer_email"`
	CustomerPhone string      `json:"customer_phone,omitempty"`
	ReturnURL     string      `json:"return_url"`
	OrderItems    []OrderItem `json:"order_items,omitempty"`
}

// PaymentInfo bentuknya bergantung kanal. Tidak semua field terisi;
// TransactionID tidak ada pada QRIS Custom.
type PaymentInfo struct {
	TransactionID     *string          `json:"transaction_id"`
	TransactionStatus *string          `json:"transaction_status"`
	VANumber          *string          `json:"va_number"`
	Bank              *string          `json:"bank"`
	PaymentCode       *string          `json:"payment_code"`
	Store             *string          `json:"store"`
	CheckoutURL       *string          `json:"checkout_url"`
	CheckoutURLApp    *string          `json:"checkout_url_app"`
	PaymentActions    []map[string]any `json:"payment_actions"`
	QRURL             *string          `json:"qr_url"`
	QRString          *string          `json:"qr_string"`
	MerchantName      *string          `json:"merchant_name"`
	ExpirationDate    *string          `json:"expiration_date"`
	Sandbox           *bool            `json:"sandbox"`
	SimulatorURL      *string          `json:"simulator_url"`
}

// CreatedTransaction adalah data pada respons pembuatan transaksi.
type CreatedTransaction struct {
	TrxID         string      `json:"trx_id"`
	ReferenceID   string      `json:"reference_id"`
	Amount        string      `json:"amount"`
	Status        string      `json:"status"`
	PayURL        string      `json:"pay_url"`
	PaymentInfo   PaymentInfo `json:"payment_info"`
	SandboxMode   *bool       `json:"sandbox_mode"`
	SandboxNotice *string     `json:"sandbox_notice"`
}

// PaymentChannelSummary adalah ringkasan kanal pada transaksi.
type PaymentChannelSummary struct {
	Code string `json:"code"`
	Name string `json:"name"`
	Type string `json:"type"`
}

// Transaction adalah transaksi pada respons cek status dan daftar transaksi.
type Transaction struct {
	TrxID          string                 `json:"trx_id"`
	ReferenceID    string                 `json:"reference_id"`
	Amount         string                 `json:"amount"`
	TotalFee       string                 `json:"total_fee"`
	AmountReceived string                 `json:"amount_received"`
	Status         string                 `json:"status"`
	IsSandbox      bool                   `json:"is_sandbox"`
	CustomerName   string                 `json:"customer_name"`
	CustomerEmail  string                 `json:"customer_email"`
	CustomerPhone  *string                `json:"customer_phone"`
	OrderItems     []OrderItem            `json:"order_items"`
	PaymentChannel *PaymentChannelSummary `json:"payment_channel"`
	PayURL         string                 `json:"pay_url"`
	PaidAt         *string                `json:"paid_at"`
	CreatedAt      string                 `json:"created_at"`
	UpdatedAt      string                 `json:"updated_at"`
}

// Pagination adalah metadata halaman pada daftar transaksi.
type Pagination struct {
	CurrentPage int  `json:"current_page"`
	PerPage     int  `json:"per_page"`
	Total       int  `json:"total"`
	TotalPages  int  `json:"total_pages"`
	HasMore     bool `json:"has_more"`
}

// TransactionList adalah hasil GET /transactions.
type TransactionList struct {
	Data       []Transaction
	Pagination Pagination
}

// ListTransactionsParams berisi filter opsional daftar transaksi.
type ListTransactionsParams struct {
	Page        *int
	PerPage     *int
	Status      string
	ChannelCode string
	ReferenceID string
	DateFrom    string
	DateTo      string
	IsSandbox   *bool
	SortBy      string
	SortOrder   string
}

// PaymentChannel adalah kanal aktif milik merchant.
type PaymentChannel struct {
	Code       string  `json:"code"`
	Name       string  `json:"name"`
	Type       string  `json:"type"`
	Group      *string `json:"group"`
	FlowType   string  `json:"flow_type"`
	Icon       *string `json:"icon"`
	FeeMode    string  `json:"fee_mode"`
	FeeFlat    float64 `json:"fee_flat"`
	FeePercent float64 `json:"fee_percent"`
	MinAmount  *int64  `json:"min_amount"`
	MaxAmount  *int64  `json:"max_amount"`
}

// FeeEstimate adalah satu baris hasil perhitungan fee.
type FeeEstimate struct {
	Code  string `json:"code"`
	Name  string `json:"name"`
	Group string `json:"group"`
	Type  string `json:"type"`
	Flow  string `json:"flow"`
	Fee   struct {
		Flat    float64 `json:"flat"`
		Percent float64 `json:"percent"`
	} `json:"fee"`
	TotalFee struct {
		Merchant float64 `json:"merchant"`
		Customer float64 `json:"customer"`
	} `json:"total_fee"`
	FeeMode string `json:"fee_mode"`
	Limits  struct {
		MinAmount        int64  `json:"min_amount"`
		MaxAmount        *int64 `json:"max_amount"`
		MinExpiryMinutes int    `json:"min_expiry_minutes"`
		MaxExpiryMinutes int    `json:"max_expiry_minutes"`
	} `json:"limits"`
}

// PaymentInstruction adalah panduan bayar untuk satu metode.
type PaymentInstruction struct {
	Title string   `json:"title"`
	Steps []string `json:"steps"`
}

// InstructionOptions adalah parameter opsional panduan bayar.
type InstructionOptions struct {
	PayCode   string
	Amount    *int64
	AllowHTML *bool
}

// CreatePaymentLinkInput adalah body POST /payment-link/create.
type CreatePaymentLinkInput struct {
	Amount           int64       `json:"amount"`
	Title            string      `json:"title,omitempty"`
	Description      string      `json:"description,omitempty"`
	CustomerName     string      `json:"customer_name"`
	CustomerEmail    string      `json:"customer_email"`
	ReturnURL        string      `json:"return_url,omitempty"`
	ExpiresInMinutes *int        `json:"expires_in_minutes,omitempty"`
	IsSingleUse      *bool       `json:"is_single_use,omitempty"`
	OrderItems       []OrderItem `json:"order_items,omitempty"`
}

// PaymentLink adalah tautan checkout.
type PaymentLink struct {
	LinkID           string      `json:"link_id"`
	PaymentURL       string      `json:"payment_url"`
	Title            string      `json:"title"`
	Description      *string     `json:"description"`
	Amount           float64     `json:"amount"`
	Items            []OrderItem `json:"items"`
	Status           string      `json:"status"`
	IsSingleUse      bool        `json:"is_single_use"`
	ExpiresAt        string      `json:"expires_at"`
	ExpiresInMinutes *int        `json:"expires_in_minutes"`
	CustomerName     string      `json:"customer_name"`
	CustomerEmail    string      `json:"customer_email"`
	ReturnURL        *string     `json:"return_url"`
	CreatedAt        string      `json:"created_at"`
}

// PaymentLinkDetail menambahkan status ketersediaan dan transaksi terkait.
type PaymentLinkDetail struct {
	PaymentLink
	Tersedia  bool `json:"tersedia"`
	Transaksi *struct {
		TrxID  string  `json:"trx_id"`
		Status string  `json:"status"`
		PaidAt *string `json:"paid_at"`
	} `json:"transaksi"`
}

// WalletBalance adalah saldo tersedia.
type WalletBalance struct {
	Balance   string `json:"balance"`
	Currency  string `json:"currency"`
	Formatted string `json:"formatted"`
}

// PendingBalance adalah saldo dalam kliring.
type PendingBalance struct {
	PendingBalance string `json:"pending_balance"`
	Currency       string `json:"currency"`
	Formatted      string `json:"formatted"`
	ClearingDays   int    `json:"clearing_days"`
	Note           string `json:"note"`
}

// CancelResult adalah hasil pembatalan transaksi.
type CancelResult struct {
	TrxID   string `json:"trx_id"`
	Status  string `json:"status"`
	Message string `json:"-"`
}

// RefundResult adalah hasil refund transaksi.
type RefundResult struct {
	TrxID            string  `json:"trx_id"`
	Status           string  `json:"status"`
	RefundAmount     float64 `json:"refund_amount"`
	MerchantRefundNo string  `json:"merchant_refund_no"`
	Message          string  `json:"-"`
}

// QrisPayPayInput adalah permintaan membayar QRIS memakai id dari Query.
type QrisPayPayInput struct {
	ID          string `json:"id"`
	Reference   string `json:"reference,omitempty"`
	CallbackURL string `json:"callback_url,omitempty"`
}

// QrisPayOrder adalah order QRIS Pay.
type QrisPayOrder struct {
	ID                  string  `json:"id"`
	Reference           *string `json:"reference"`
	Status              string  `json:"status"`
	Amount              string  `json:"amount"`
	Fee                 string  `json:"fee"`
	Total               string  `json:"total"`
	MerchantName        *string `json:"merchant_name"`
	MerchantLocation    *string `json:"merchant_location"`
	MerchantCategory    *string `json:"merchant_category"`
	QRType              string  `json:"qr_type"`
	PartnerReferenceNo  string  `json:"partner_reference_no"`
	ProviderReferenceNo *string `json:"provider_reference_no"`
	PaidAt              *string `json:"paid_at"`
	FailReason          *string `json:"fail_reason"`
	ReceiptURL          *string `json:"receipt_url"`
	CreatedAt           string  `json:"created_at"`
}

// QrisPayQueryInput adalah permintaan baca QR tanpa membayar.
type QrisPayQueryInput struct {
	QRString string `json:"qr_string"`
	Amount   int64  `json:"amount,omitempty"`
}

// QrisPayPreview adalah hasil baca QR sebelum membayar.
type QrisPayPreview struct {
	ID               *string `json:"id"`
	MerchantName     *string `json:"merchant_name"`
	MerchantLocation *string `json:"merchant_location"`
	AcquirerName     *string `json:"acquirer_name"`
	MerchantCategory *string `json:"merchant_category"`
	QRType           string  `json:"qr_type"`
	Amount           *string `json:"amount"`
	Fee              *string `json:"fee"`
	Total            *string `json:"total"`
	AmountRequired   bool    `json:"amount_required"`
	QRAlreadyUsed    bool    `json:"qr_already_used"`
	ExpiresAt        *string `json:"expires_at"`
}
