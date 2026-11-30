// Command validate-authoring checks a bundle against the v2 authoring profile.
package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"

	"github.com/anyproto/any-block/bundle"
	"github.com/anyproto/any-block/codec/anyblockjson"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: validate-authoring <bundle-directory>")
		os.Exit(2)
	}
	if err := validate(os.Args[1]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println("ok bundle", os.Args[1])
}

func validate(path string) error {
	root, err := os.OpenRoot(path)
	if err != nil {
		return err
	}
	defer root.Close()

	report, err := bundle.InspectAuthoring(root.FS())
	if err != nil {
		return err
	}
	for _, issue := range report.Issues {
		if issue.Severity != bundle.SeverityError {
			fmt.Fprintf(os.Stderr, "%s: %s\n", issue.Severity, issue.Message)
		}
	}
	if err := report.Err(); err != nil {
		return err
	}

	// InspectAuthoring uses the full-format schemas for these two files.
	index, err := root.ReadFile(anyblockjson.IndexFileName)
	if err != nil {
		return err
	}
	if err := anyblockjson.ValidateAuthoringIndex(index); err != nil {
		return fmt.Errorf("%s: %w", anyblockjson.IndexFileName, err)
	}
	properties, err := root.ReadFile(anyblockjson.PropertiesFileName)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if err := anyblockjson.ValidateAuthoringPropertyDictionary(properties); err != nil {
		return fmt.Errorf("%s: %w", anyblockjson.PropertiesFileName, err)
	}
	return nil
}
