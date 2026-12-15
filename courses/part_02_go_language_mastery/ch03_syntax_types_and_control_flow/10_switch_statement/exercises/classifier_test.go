package classifier

import "testing"

func TestHTTPCategory(t *testing.T) {
	tests := []struct {
		code int
		want string
	}{
		{code: 101, want: "1xx Informational"},
		{code: 200, want: "2xx Success"},
		{code: 204, want: "2xx Success"},
		{code: 301, want: "3xx Redirection"},
		{code: 404, want: "4xx Client Error"},
		{code: 503, want: "5xx Server Error"},
		{code: 99, want: "Unknown"},
		{code: 600, want: "Unknown"},
	}

	for _, tc := range tests {
		if got := HTTPCategory(tc.code); got != tc.want {
			t.Errorf("HTTPCategory(%d) = %q, want %q", tc.code, got, tc.want)
		}
	}
}

func TestIsIdempotentMethod(t *testing.T) {
	tests := []struct {
		method string
		want   bool
	}{
		{method: "GET", want: true},
		{method: "put", want: true},
		{method: " DELETE ", want: true},
		{method: "POST", want: false},
		{method: "PATCH", want: false},
		{method: "", want: false},
	}

	for _, tc := range tests {
		if got := IsIdempotentMethod(tc.method); got != tc.want {
			t.Errorf("IsIdempotentMethod(%q) = %t, want %t", tc.method, got, tc.want)
		}
	}
}

func TestRetryDelaySeconds(t *testing.T) {
	tests := []struct {
		code int
		want int
	}{
		{code: 429, want: 60},
		{code: 502, want: 5},
		{code: 503, want: 5},
		{code: 504, want: 5},
		{code: 200, want: 0},
		{code: 400, want: 0},
	}

	for _, tc := range tests {
		if got := RetryDelaySeconds(tc.code); got != tc.want {
			t.Errorf("RetryDelaySeconds(%d) = %d, want %d", tc.code, got, tc.want)
		}
	}
}
