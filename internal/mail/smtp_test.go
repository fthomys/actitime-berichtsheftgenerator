package mail

import (
	"errors"
	"net"
	"net/textproto"
	"testing"
)

func TestRetryableClassification(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want bool
	}{
		{"nil", nil, false},
		{"auth 535", &textproto.Error{Code: 535, Msg: "auth failed"}, false},
		{"transient 421", &textproto.Error{Code: 421, Msg: "try again later"}, true},
		{"net dial", &net.OpError{Op: "dial", Err: errors.New("connection refused")}, true},
		{"plain config error", errors.New("server does not support SMTP AUTH"), false},
	}
	for _, c := range cases {
		if got := retryable(c.err); got != c.want {
			t.Errorf("%s: retryable = %v, want %v", c.name, got, c.want)
		}
	}
}
