package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestVerifySourceRequiresExplicitLiveAndValidTargets(t *testing.T) {
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"verify-source", "https://publisher.example/rss"}, "-live"},
		{[]string{"verify-source", "-live", "https://publisher.example/rss", "https://127.0.0.1/rss"}, "feed URL 2"},
		{[]string{"verify-source", "-live", "https://publisher.example:8443/rss"}, "standard HTTPS port"},
		{[]string{"verify-source", "-live", "https://publisher.example/rss?access_token=secret"}, "credential"},
	} {
		var out bytes.Buffer
		err := run(tc.args, &out)
		if err == nil || !strings.Contains(err.Error(), tc.want) || out.Len() != 0 {
			t.Fatalf("got %q, %v; want %s", out.String(), err, tc.want)
		}
	}
}
