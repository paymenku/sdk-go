package paymenku

import "fmt"

// APIError adalah galat yang dikembalikan API (HTTP 4xx/5xx atau envelope error).
type APIError struct {
	StatusCode int
	Message    string
	Errors     map[string][]string
	ErrorCode  string
	Body       []byte
}

func (e *APIError) Error() string {
	if e.StatusCode > 0 {
		return fmt.Sprintf("paymenku: %s (HTTP %d)", e.Message, e.StatusCode)
	}
	return "paymenku: " + e.Message
}

// NetworkError adalah kegagalan koneksi atau timeout.
type NetworkError struct {
	Err error
}

func (e *NetworkError) Error() string { return "paymenku: " + e.Err.Error() }
func (e *NetworkError) Unwrap() error { return e.Err }

// ResponseError adalah respons yang tidak dapat di-parse sebagai JSON.
type ResponseError struct {
	StatusCode int
	Body       []byte
}

func (e *ResponseError) Error() string {
	return fmt.Sprintf("paymenku: respons bukan JSON (HTTP %d)", e.StatusCode)
}
