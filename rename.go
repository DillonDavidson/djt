package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
)

type renamePair struct {
	from string
	to   string
}

func renameCmd(args []string) error {
	fs := flag.NewFlagSet("rename", flag.ExitOnError)

	dryRun := fs.Bool("dry-run", false, "preview changes without modifying files")

	fs.Parse(args)
	extensions := fs.Args()

	if len(extensions) < 1 {
		return fmt.Errorf("expected a file extension")
	}

	for _, rawExt := range extensions {
		ext := strings.TrimPrefix(rawExt, ".")
		files, err := findFiles("." + ext)
		if err != nil {
			return err
		}

		var pairs []renamePair
		for count, file := range files {
			newName := fmt.Sprintf("%02d.%s", count+1, ext)
			if file != newName {
				pairs = append(pairs, renamePair{from: file, to: newName})
			}
		}

		if *dryRun {
			for _, p := range pairs {
				fmt.Println("mv", p.from, p.to)
			}
			continue
		}

		// Stage through temporary names so renumbering cannot clobber existing files.
		staged := make([]renamePair, 0, len(pairs))
		for i, p := range pairs {
			tmp := fmt.Sprintf(".ajt_rename_%d_%s", i, p.from)
			if err := os.Rename(p.from, tmp); err != nil {
				return err
			}
			staged = append(staged, renamePair{from: tmp, to: p.to})
		}

		for _, p := range staged {
			if err := os.Rename(p.from, p.to); err != nil {
				return err
			}
		}
	}

	return nil
}
