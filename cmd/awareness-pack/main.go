package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"regexp"
	"slices"

	"github.com/Ploos-AS/Ploos-Awareness/internal/pack"
)

const usage = "Usage: awareness-pack {validate|opml [-locale en]|inventory} PACK.yaml [PACK.yaml ...]\n" + registryUsage + "\n" + profileUsage + "\n" + verifyUsage

var localePattern = regexp.MustCompile(`^[a-z]{2,3}(-[A-Z]{2})?$`)

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string, out io.Writer) error {
	if len(args) == 0 {
		return errors.New(usage)
	}
	command := args[0]
	switch command {
	case "registry":
		return registryCommand(args[1:], out)
	case "profile":
		return profileCommand(args[1:], out)
	case "verify-source":
		return verifySourceCommand(args[1:], out)
	}
	options := flag.NewFlagSet(command, flag.ContinueOnError)
	options.SetOutput(io.Discard)
	var locale string
	switch command {
	case "opml":
		options.StringVar(&locale, "locale", "en", "preferred language")
	case "validate", "inventory":
	default:
		return errors.New(usage)
	}
	if err := options.Parse(args[1:]); err != nil {
		return fmt.Errorf("%w\n%s", err, usage)
	}
	if options.NArg() == 0 || command == "opml" && !localePattern.MatchString(locale) {
		return errors.New(usage)
	}

	paths := slices.Clone(options.Args())
	slices.Sort(paths)
	packs := make([]pack.Pack, 0, len(paths))
	for _, path := range paths {
		manifest, err := read(path)
		if err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		packs = append(packs, manifest)
	}
	if err := pack.Compose(packs); err != nil {
		return err
	}
	switch command {
	case "opml":
		return pack.WriteOPML(out, packs, locale)
	case "inventory":
		return pack.WriteInventory(out, packs)
	default:
		_, err := fmt.Fprintf(out, "Validated %d pack(s).\n", len(packs))
		return err
	}
}

func read(path string) (pack.Pack, error) {
	file, err := os.Open(path)
	if err != nil {
		return pack.Pack{}, err
	}
	defer file.Close()
	return pack.Read(file)
}
