package actitime

import (
	"errors"
	"net/http"
	"testing"
)

func TestRetryableHTTP(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want bool
	}{
		{"unauthorized", ErrUnauthorized, false},
		{"not found", &statusError{code: http.StatusNotFound}, false},
		{"server error", &statusError{code: http.StatusInternalServerError}, true},
		{"too many requests", &statusError{code: http.StatusTooManyRequests}, true},
		{"transport", &transportError{err: errors.New("timeout")}, true},
		{"decode", errors.New("decode error"), false},
	}
	for _, c := range cases {
		if got := retryableHTTP(c.err); got != c.want {
			t.Errorf("%s: retryableHTTP = %v, want %v", c.name, got, c.want)
		}
	}
}
