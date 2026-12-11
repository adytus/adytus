package ebook

import (
	"context"
	"net"
	"testing"
)

func TestEmailDomain(t *testing.T) {
	for _, test := range []struct {
		email string
		want  string
	}{
		{"reader+topic@example.org", "example.org"},
		{"reader@例え.jp", "xn--r8jz45g.jp"},
		{"reader@example", ""},
		{"reader@-example.org", ""},
		{"reader@example.org.", ""},
		{"Reader <reader@example.org>", ""},
		{"reader..name@example.org", ""},
	} {
		t.Run(test.email, func(t *testing.T) {
			domain, ok := emailDomain(test.email)
			if ok != (test.want != "") || (ok && domain != test.want) {
				t.Fatalf("emailDomain = %q, %v, want %q", domain, ok, test.want)
			}
		})
	}
}

type testResolver struct {
	mx    []*net.MX
	mxErr error
	ip    []net.IPAddr
	ipErr error
}

func (r testResolver) LookupMX(context.Context, string) ([]*net.MX, error) {
	return r.mx, r.mxErr
}

func (r testResolver) LookupIPAddr(context.Context, string) ([]net.IPAddr, error) {
	return r.ip, r.ipErr
}

func TestAcceptsMail(t *testing.T) {
	missing := &net.DNSError{IsNotFound: true}
	outage := &net.DNSError{IsTemporary: true}
	addresses := []net.IPAddr{{IP: net.IPv4(192, 0, 2, 1)}}
	for _, test := range []struct {
		name    string
		dns     testResolver
		want    bool
		wantErr bool
	}{
		{"mail exchanger", testResolver{mx: []*net.MX{{Host: "mx.example.org."}}}, true, false},
		{"null MX with address record", testResolver{mx: []*net.MX{{Host: "."}}, ip: addresses}, false, false},
		{"implicit mail exchanger", testResolver{mxErr: missing, ip: addresses}, true, false},
		{"missing domain", testResolver{mxErr: missing, ipErr: missing}, false, false},
		{"temporary DNS failure", testResolver{mxErr: outage}, false, true},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, err := acceptsMail(context.Background(), test.dns, "example.org")
			if got != test.want || (err != nil) != test.wantErr {
				t.Fatalf("acceptsMail = %v, %v, want %v, error %v", got, err, test.want, test.wantErr)
			}
		})
	}
}
