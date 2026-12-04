package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strings"

	"github.com/Ploos-AS/Ploos-Awareness/internal/registry"
)

const registryUsage = "Usage: awareness-pack registry {list|inspect|versions|search|resolve|validate|export} [-dir DIRECTORY] ..."

var countryPattern = regexp.MustCompile(`^[A-Za-z]{2}$`)

func registryCommand(args []string, out io.Writer) error {
	if len(args) == 0 {
		return errors.New(registryUsage)
	}
	command := args[0]
	options := flag.NewFlagSet(command, flag.ContinueOnError)
	options.SetOutput(io.Discard)
	var dirs []string
	options.Func("dir", "registry directory; repeat to add directories", func(dir string) error {
		dirs = append(dirs, dir)
		return nil
	})

	var filter registry.Filter
	var version string
	var positional int
	switch command {
	case "list", "search":
		options.StringVar(&filter.Category, "category", "", "pack category")
		options.StringVar(&filter.Scope, "scope", "", "geographic scope kind")
		options.StringVar(&filter.Country, "country", "", "geographic country code")
		options.StringVar(&filter.ScopeName, "scope-name", "", "geographic scope name")
		options.StringVar(&filter.Language, "language", "", "supported language")
		options.StringVar(&filter.Verification, "verification", "", "verified, unverified, or none")
		options.StringVar(&filter.Status, "status", "", "illustrative or usable")
		if command == "search" {
			positional = 1
		}
	case "inspect", "resolve":
		options.StringVar(&version, "version", "", "exact version (default: newest)")
		positional = 1
	case "versions":
		positional = 1
	case "validate", "export":
	default:
		return errors.New(registryUsage)
	}
	if err := options.Parse(args[1:]); err != nil {
		return fmt.Errorf("%w\n%s", err, registryUsage)
	}
	if options.NArg() != positional || positional == 1 && strings.TrimSpace(options.Arg(0)) == "" {
		return errors.New(registryUsage)
	}
	if err := checkRegistryFilter(filter); err != nil {
		return err
	}
	if len(dirs) == 0 {
		dirs = []string{"packs"}
	}
	index, err := registry.Load(dirs)
	if err != nil {
		return err
	}
	var value any
	switch command {
	case "list", "search":
		filter.Text = strings.TrimSpace(options.Arg(0))
		value = index.Search(filter)
	case "inspect":
		value, err = index.Inspect(options.Arg(0), version)
	case "versions":
		value, err = index.Versions(options.Arg(0))
	case "resolve":
		value, err = index.Resolve(options.Arg(0), version)
	case "export":
		value = index.Catalog()
	case "validate":
		stats := index.Statistics()
		_, err := fmt.Fprintf(out, "Validated %d pack(s), %d version(s).\n", stats.PackCount, stats.VersionCount)
		return err
	}
	if err != nil {
		return err
	}
	encoder := json.NewEncoder(out)
	encoder.SetIndent("", "  ")
	return encoder.Encode(value)
}

func checkRegistryFilter(filter registry.Filter) error {
	for _, criterion := range []struct {
		flag, value string
		choices     []string
	}{
		{"category", filter.Category, []string{"geographic", "industry", "organization", "operational", "preparedness", "technology", "custom"}},
		{"scope", filter.Scope, []string{"global", "country", "region", "municipality", "custom"}},
		{"verification", filter.Verification, []string{"verified", "unverified", "none"}},
		{"status", filter.Status, []string{"illustrative", "usable"}},
	} {
		if criterion.value != "" && !slices.Contains(criterion.choices, criterion.value) {
			return fmt.Errorf("invalid -%s; choose %s", criterion.flag, strings.Join(criterion.choices, ", "))
		}
	}
	if filter.Country != "" && !countryPattern.MatchString(filter.Country) {
		return errors.New("invalid -country; use a two-letter country code")
	}
	if filter.Language != "" && !localePattern.MatchString(filter.Language) {
		return errors.New("invalid -language; use a language code such as en or nb")
	}
	return nil
}
