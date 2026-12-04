package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"

	"github.com/Ploos-AS/Ploos-Awareness/internal/profile"
	"github.com/Ploos-AS/Ploos-Awareness/internal/sourcecheck"
)

const verifyUsage = "Usage: awareness-pack verify-source -live [-user-agent IDENTIFICATION] HTTPS_FEED [HTTPS_FEED ...]"

func verifySourceCommand(args []string, out io.Writer) error {
	options := flag.NewFlagSet("verify-source", flag.ContinueOnError)
	options.SetOutput(io.Discard)
	live := options.Bool("live", false, "explicitly allow live publisher requests")
	agent := options.String("user-agent", "Ploos-Awareness-Source-Check/0.1 (+https://github.com/Ploos-AS/Ploos-Awareness)", "publisher-facing identification")
	if err := options.Parse(args); err != nil {
		return fmt.Errorf("%w\n%s", err, verifyUsage)
	}
	if !*live || options.NArg() == 0 || options.NArg() > 20 {
		return errors.New(verifyUsage)
	}
	if strings.TrimSpace(*agent) == "" || strings.ContainsAny(*agent, "\r\n") {
		return errors.New("user-agent must be a nonempty HTTP header value")
	}
	for i, raw := range options.Args() {
		if err := sourcecheck.ValidateTarget(raw); err != nil {
			return fmt.Errorf("feed URL %d: %w", i+1, err)
		}
	}
	checker := sourcecheck.New(*agent)
	results := make([]sourcecheck.Result, 0, options.NArg())
	failed := false
	for _, raw := range options.Args() {
		result := checker.Check(context.Background(), raw)
		results = append(results, result)
		failed = failed || !result.OK
	}
	if err := profile.WriteJSON(out, results); err != nil {
		return err
	}
	if failed {
		return errors.New("one or more feeds failed verification")
	}
	return nil
}
