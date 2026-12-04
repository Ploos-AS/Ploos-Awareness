package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/Ploos-AS/Ploos-Awareness/internal/profile"
	"github.com/Ploos-AS/Ploos-Awareness/internal/registry"
)

const profileUsage = "Usage: awareness-pack profile {validate|resolve|inspect|opml|inventory|provenance|licensing|lock|validate-lock} [-dir DIRECTORY] PROFILE.yaml [LOCK.json]"

func profileCommand(args []string, out io.Writer) error {
	if len(args) == 0 {
		return errors.New(profileUsage)
	}
	command := args[0]
	options := flag.NewFlagSet(command, flag.ContinueOnError)
	options.SetOutput(io.Discard)
	var dirs []string
	options.Func("dir", "registry directory; repeat to add directories", func(dir string) error {
		dirs = append(dirs, dir)
		return nil
	})
	positional := 1
	switch command {
	case "validate", "resolve", "inspect", "opml", "inventory", "provenance", "licensing", "lock":
	case "validate-lock":
		positional = 2
	default:
		return errors.New(profileUsage)
	}
	if err := options.Parse(args[1:]); err != nil {
		return fmt.Errorf("%w\n%s", err, profileUsage)
	}
	if options.NArg() != positional {
		return errors.New(profileUsage)
	}
	if len(dirs) == 0 {
		dirs = []string{"packs"}
	}

	path := options.Arg(0)
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()
	p, err := profile.Read(file)
	if err != nil {
		return fmt.Errorf("%q: %w", path, err)
	}
	index, err := registry.Load(dirs)
	if err != nil {
		return err
	}
	resolved, err := profile.Compose(p, index)
	if err != nil {
		return fmt.Errorf("profile %s: %w", p.ID, err)
	}
	switch command {
	case "validate":
		_, err := fmt.Fprintf(out, "Validated profile %s@%s (%s).\n", p.ID, p.Version, p.Status)
		return err
	case "inspect":
		return profile.WriteJSON(out, struct {
			ID          string                 `json:"id"`
			Version     string                 `json:"version"`
			Status      string                 `json:"status"`
			Name        map[string]string      `json:"name"`
			Timezone    string                 `json:"timezone"`
			SourceCount int                    `json:"source_count"`
			Packs       []profile.PackMetadata `json:"packs"`
		}{p.ID, p.Version, p.Status, p.Name, p.Timezone, len(resolved.Sources), resolved.Packs})
	case "resolve":
		return profile.WriteJSON(out, resolved)
	case "opml":
		return resolved.WriteOPML(out)
	case "inventory":
		return profile.WriteJSON(out, resolved.Inventory())
	case "provenance":
		return profile.WriteJSON(out, resolved.Provenance())
	case "licensing":
		return profile.WriteJSON(out, resolved.Licensing())
	case "lock":
		return profile.WriteJSON(out, resolved.Lock())
	default: // validate-lock
		lock, err := os.Open(options.Arg(1))
		if err != nil {
			return err
		}
		defer lock.Close()
		if err := resolved.ValidateLock(lock); err != nil {
			return err
		}
		_, err = fmt.Fprintf(out, "Validated lockfile for %s@%s.\n", p.ID, p.Version)
		return err
	}
}
