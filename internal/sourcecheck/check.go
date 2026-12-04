// Package sourcecheck performs explicitly requested publisher feed checks.
package sourcecheck

import (
	"bytes"
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/Ploos-AS/Ploos-Awareness/internal/pack"
)

const (
	bodyLimit     = 2 << 20
	redirectLimit = 3
)

type Result struct {
	URL        string `json:"url"`
	FinalURL   string `json:"final_url,omitempty"`
	HTTPStatus int    `json:"http_status,omitempty"`
	Format     string `json:"format,omitempty"`
	Items      *int   `json:"items,omitempty"`
	OK         bool   `json:"ok"`
	Error      string `json:"error,omitempty"`
}

type Checker struct {
	client *http.Client
	agent  string
}

func New(agent string) *Checker {
	dialer := &net.Dialer{Timeout: 3 * time.Second}
	transport := &http.Transport{
		DialContext:            guardedDial(net.DefaultResolver.LookupNetIP, dialer.DialContext),
		DisableKeepAlives:      true,
		DisableCompression:     true,
		TLSHandshakeTimeout:    4 * time.Second,
		ResponseHeaderTimeout:  5 * time.Second,
		MaxResponseHeaderBytes: 64 << 10,
	}
	return &Checker{agent: agent, client: &http.Client{
		Transport:     &pace{next: transport, interval: time.Second},
		Timeout:       15 * time.Second,
		CheckRedirect: checkRedirect,
	}}
}

// ValidateTarget checks URL syntax without resolving DNS or making requests.
func ValidateTarget(raw string) error {
	if err := pack.ValidatePublicURL(raw); err != nil {
		return err
	}
	target, err := url.Parse(raw)
	if err != nil {
		return err
	}
	if target.Port() != "" && target.Port() != "443" {
		return errors.New("only the standard HTTPS port is permitted")
	}
	return nil
}

func checkRedirect(req *http.Request, via []*http.Request) error {
	if len(via) > redirectLimit {
		return errors.New("redirect limit exceeded")
	}
	return ValidateTarget(req.URL.String())
}

type lookupFunc func(context.Context, string, string) ([]netip.Addr, error)
type dialFunc func(context.Context, string, string) (net.Conn, error)

func guardedDial(lookup lookupFunc, dial dialFunc) dialFunc {
	return func(ctx context.Context, network, address string) (net.Conn, error) {
		host, port, err := net.SplitHostPort(address)
		if err != nil || port != "443" {
			return nil, errors.New("invalid HTTPS destination")
		}
		lookupCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
		defer cancel()
		addrs, err := lookup(lookupCtx, "ip", host)
		if err != nil {
			return nil, fmt.Errorf("DNS lookup: %w", err)
		}
		if len(addrs) == 0 {
			return nil, errors.New("no DNS addresses")
		}
		for _, addr := range addrs {
			if !publicAddress(addr) {
				return nil, errors.New("DNS returned a private or special-use address")
			}
		}
		// TLS still verifies the original hostname. Only the socket uses the
		// validated address, so a later DNS change cannot redirect this dial.
		var failures []error
		for _, addr := range addrs {
			conn, err := dial(lookupCtx, network, net.JoinHostPort(addr.Unmap().String(), port))
			if err == nil {
				return conn, nil
			}
			failures = append(failures, err)
		}
		return nil, errors.Join(failures...)
	}
}

var globalIPv6 = netip.MustParsePrefix("2000::/3")
var specialPrefixes = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"),
	netip.MustParsePrefix("100.64.0.0/10"),
	netip.MustParsePrefix("192.0.0.0/24"),
	netip.MustParsePrefix("192.0.2.0/24"),
	netip.MustParsePrefix("192.88.99.0/24"),
	netip.MustParsePrefix("198.18.0.0/15"),
	netip.MustParsePrefix("198.51.100.0/24"),
	netip.MustParsePrefix("203.0.113.0/24"),
	netip.MustParsePrefix("240.0.0.0/4"),
	netip.MustParsePrefix("2001::/23"),
	netip.MustParsePrefix("2001:db8::/32"),
	netip.MustParsePrefix("2002::/16"),
	netip.MustParsePrefix("3fff::/20"),
}

func publicAddress(addr netip.Addr) bool {
	addr = addr.Unmap()
	if !addr.IsGlobalUnicast() || addr.IsPrivate() || addr.Is6() && !globalIPv6.Contains(addr) {
		return false
	}
	for _, prefix := range specialPrefixes {
		if prefix.Contains(addr) {
			return false
		}
	}
	return true
}

type pace struct {
	next     http.RoundTripper
	interval time.Duration
	mu       sync.Mutex
	last     time.Time
}

func (p *pace) RoundTrip(req *http.Request) (*http.Response, error) {
	p.mu.Lock()
	if wait := time.Until(p.last.Add(p.interval)); wait > 0 {
		timer := time.NewTimer(wait)
		defer timer.Stop()
		select {
		case <-req.Context().Done():
			p.mu.Unlock()
			return nil, req.Context().Err()
		case <-timer.C:
		}
	}
	p.last = time.Now()
	p.mu.Unlock()
	return p.next.RoundTrip(req)
}

func (c *Checker) Check(ctx context.Context, raw string) Result {
	result := Result{URL: raw}
	if err := c.check(ctx, &result); err != nil {
		result.Error = err.Error()
	} else {
		result.OK = true
	}
	return result
}

func (c *Checker) check(ctx context.Context, result *Result) error {
	if err := ValidateTarget(result.URL); err != nil {
		return err
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, result.URL, nil)
	if err != nil {
		return err
	}
	request.Header.Set("User-Agent", c.agent)
	request.Header.Set("Accept", "application/rss+xml, application/atom+xml, application/xml, text/xml")
	response, err := c.client.Do(request)
	if err != nil {
		var requestErr *url.Error
		if errors.As(err, &requestErr) {
			// The standard library's malformed Location error includes the
			// entire unvalidated header, which can contain credentials.
			if strings.HasPrefix(requestErr.Err.Error(), "failed to parse Location header") {
				return errors.New("invalid redirect Location")
			}
			return requestErr.Err
		}
		return err
	}
	defer response.Body.Close()
	result.FinalURL = response.Request.URL.String()
	result.HTTPStatus = response.StatusCode
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("expected HTTP 200, got %d", response.StatusCode)
	}
	if encoding := response.Header.Get("Content-Encoding"); encoding != "" && !strings.EqualFold(encoding, "identity") {
		return errors.New("compressed responses are unsupported")
	}
	if response.ContentLength > bodyLimit {
		return errors.New("response exceeds 2 MiB")
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, bodyLimit+1))
	if err != nil {
		return err
	}
	if len(body) > bodyLimit {
		return errors.New("response exceeds 2 MiB")
	}
	format, count, err := parseFeed(body)
	if err != nil {
		return err
	}
	result.Format, result.Items = format, &count
	return nil
}

func parseFeed(body []byte) (string, int, error) {
	const atom = "http://www.w3.org/2005/Atom"
	decoder := xml.NewDecoder(bytes.NewReader(body))
	var format string
	var stack []xml.Name
	var channel, title bool
	var count int
	for {
		token, err := decoder.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return "", 0, fmt.Errorf("invalid feed XML: %w", err)
		}
		switch t := token.(type) {
		case xml.Directive:
			return "", 0, errors.New("XML directives are forbidden")
		case xml.CharData:
			if len(stack) == 0 && len(bytes.TrimSpace(t)) > 0 {
				return "", 0, errors.New("unexpected text outside the feed")
			}
		case xml.StartElement:
			if len(stack) >= 64 {
				return "", 0, errors.New("excessive XML nesting")
			}
			switch {
			case len(stack) == 0:
				if format != "" {
					return "", 0, errors.New("multiple XML root elements")
				}
				switch t.Name {
				case xml.Name{Local: "rss"}:
					format = "rss"
				case xml.Name{Space: atom, Local: "feed"}:
					format = "atom"
				default:
					return "", 0, errors.New("expected RSS or Atom feed")
				}
			case format == "rss" && len(stack) == 1 && t.Name == (xml.Name{Local: "channel"}):
				if channel {
					return "", 0, errors.New("multiple RSS channels")
				}
				channel = true
			case format == "rss" && len(stack) == 2 && stack[1] == (xml.Name{Local: "channel"}):
				title = title || t.Name == (xml.Name{Local: "title"})
				if t.Name == (xml.Name{Local: "item"}) {
					count++
				}
			case format == "atom" && len(stack) == 1:
				title = title || t.Name == (xml.Name{Space: atom, Local: "title"})
				if t.Name == (xml.Name{Space: atom, Local: "entry"}) {
					count++
				}
			}
			stack = append(stack, t.Name)
		case xml.EndElement:
			stack = stack[:len(stack)-1]
		}
	}
	if !title {
		return "", 0, errors.New("feed is missing a channel or feed title")
	}
	return format, count, nil
}
