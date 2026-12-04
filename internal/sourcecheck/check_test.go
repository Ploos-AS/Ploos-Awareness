package sourcecheck

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/netip"
	"os"
	"strings"
	"testing"
	"time"
)

func TestParseFeed(t *testing.T) {
	for _, test := range []struct {
		name, format string
		count        int
	}{
		{"sample.rss", "rss", 2}, {"sample.atom", "atom", 1},
	} {
		body, err := os.ReadFile("testdata/" + test.name)
		if err != nil {
			t.Fatal(err)
		}
		format, count, err := parseFeed(body)
		if err != nil || format != test.format || count != test.count {
			t.Fatalf("%s: got %q, %d, %v", test.name, format, count, err)
		}
	}
	for _, body := range []string{
		"<html>Sign in</html>", "<rss><channel></rss>", "<rss><item/></rss>",
		"<feed><title>Wrong namespace</title></feed>", "<!DOCTYPE rss><rss/>",
		"<rss><channel><title>Valid</title></channel></rss><second/>",
		"extra<rss><channel><title>Valid</title></channel></rss>",
		strings.Repeat("<x>", 65) + strings.Repeat("</x>", 65),
	} {
		if _, _, err := parseFeed([]byte(body)); err == nil {
			t.Fatalf("accepted invalid feed %q", body)
		}
	}
	if _, count, err := parseFeed([]byte("<rss><channel><title>Quiet feed</title></channel></rss>")); err != nil || count != 0 {
		t.Fatalf("empty feed: %d, %v", count, err)
	}
}

type transportFunc func(*http.Request) (*http.Response, error)

func (f transportFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestHTTPChecks(t *testing.T) {
	rss, err := os.ReadFile("testdata/sample.rss")
	if err != nil {
		t.Fatal(err)
	}
	const start = "https://publisher.example/feed"
	for _, tc := range []struct {
		name, location, body, encoding, want string
		status, declared                     int
	}{
		{name: "success", body: string(rss), status: 200},
		{name: "denied", status: 403, want: "HTTP 200"},
		{name: "limited", status: 429, want: "429"},
		{name: "non-feed", status: 200, body: "<html>Unavailable</html>", want: "expected RSS"},
		{name: "size-header", status: 200, declared: bodyLimit + 1, want: "2 MiB"},
		{name: "size-stream", status: 200, body: strings.Repeat("x", bodyLimit+1), want: "2 MiB"},
		{name: "compressed", status: 200, encoding: "gzip", want: "compressed"},
		{name: "private-redirect", status: 302, location: "https://127.0.0.1/secret", want: "HTTPS hostname"},
		{name: "http-redirect", status: 302, location: "http://publisher.example/feed", want: "HTTPS hostname"},
		{name: "credentials-redirect", status: 302, location: "https://user:pass@publisher.example/feed", want: "credentials"},
		{name: "malformed-redirect", status: 302, location: "https://user:pass@%xx", want: "invalid redirect Location"},
		{name: "loop", status: 302, location: start, want: "redirect limit"},
		{name: "redirect", status: 302, location: "https://publisher.example/final"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			requests := 0
			client := &http.Client{CheckRedirect: checkRedirect, Transport: transportFunc(func(req *http.Request) (*http.Response, error) {
				requests++
				if req.Method != http.MethodGet || req.UserAgent() != "test-agent" {
					t.Fatal("wrong request method or identity")
				}
				status, body := tc.status, tc.body
				headers := make(http.Header)
				if tc.location != "" {
					headers.Set("Location", tc.location)
				}
				if tc.encoding != "" {
					headers.Set("Content-Encoding", tc.encoding)
				}
				if req.URL.Path == "/final" {
					status, body = 200, string(rss)
				}
				return &http.Response{StatusCode: status, Header: headers, ContentLength: int64(tc.declared),
					Body: io.NopCloser(strings.NewReader(body)), Request: req}, nil
			})}
			result := (&Checker{client: client, agent: "test-agent"}).Check(context.Background(), start)
			if tc.want != "" {
				if result.OK || !strings.Contains(result.Error, tc.want) || strings.Contains(result.Error, "user:pass") {
					t.Fatalf("expected %q, got %+v", tc.want, result)
				}
			} else if !result.OK || result.Format != "rss" || result.Items == nil || *result.Items != 2 {
				t.Fatalf("unexpected result: %+v", result)
			}
			if result.HTTPStatus == 429 && requests != 1 || tc.name == "loop" && requests != redirectLimit+1 {
				t.Fatalf("unexpected number of requests: %d", requests)
			}
		})
	}
}

func TestGuardedDialPinsPublicIP(t *testing.T) {
	for _, value := range []string{"127.0.0.1", "::1", "10.0.0.1", "192.168.0.1", "169.254.169.254",
		"100.64.0.1", "::ffff:192.168.1.1", "192.0.2.1", "2001:db8::1", "3fff::1", "fc00::1", "64:ff9b::a00:1"} {
		if publicAddress(netip.MustParseAddr(value)) {
			t.Fatalf("accepted blocked address %s", value)
		}
	}
	const want = "93.184.215.14:443"
	for _, mixed := range []bool{false, true} {
		attempted := false
		dial := guardedDial(func(_ context.Context, network, host string) ([]netip.Addr, error) {
			if network != "ip" || host != "publisher.example" {
				t.Fatalf("unexpected resolution: %s %s", network, host)
			}
			ips := []netip.Addr{netip.MustParseAddr("93.184.215.14")}
			if mixed {
				ips = append(ips, netip.MustParseAddr("10.0.0.1"))
			}
			return ips, nil
		}, func(_ context.Context, _, address string) (net.Conn, error) {
			attempted = true
			if address != want {
				t.Fatalf("not pinned: %s", address)
			}
			return nil, errors.New("fixture dial stopped")
		})
		_, err := dial(context.Background(), "tcp", "publisher.example:443")
		if err == nil || attempted == mixed {
			t.Fatalf("mixed=%v attempted=%v err=%v", mixed, attempted, err)
		}
	}
}

func TestPaceAndTimeout(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://publisher.example/feed", nil)
	if err != nil {
		t.Fatal(err)
	}
	p := &pace{last: time.Now(), interval: time.Hour, next: transportFunc(func(*http.Request) (*http.Response, error) {
		t.Fatal("cancelled request reached publisher transport")
		return nil, nil
	})}
	if _, err := p.RoundTrip(req); !errors.Is(err, context.Canceled) {
		t.Fatalf("pace: %v", err)
	}
	client := &http.Client{Timeout: 10 * time.Millisecond, Transport: transportFunc(func(req *http.Request) (*http.Response, error) {
		<-req.Context().Done()
		return nil, req.Context().Err()
	})}
	result := (&Checker{client: client}).Check(context.Background(), "https://publisher.example/feed")
	if result.OK || !strings.Contains(result.Error, "deadline exceeded") {
		t.Fatalf("timeout: %+v", result)
	}
}
