package findbucketfile

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

var errFound = errors.New("file found")

func FindFile(root, target string) (string, error) {
	var foundPath string

	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}

		// Skip directories
		if d.IsDir() {
			return nil
		}
		if filepath.Ext(d.Name()) != ".tf" {
			return nil
		}
		// 1️⃣ Check filename OR path
		if (strings.Contains(d.Name(), target) && d.Name() == "aws_s3_bucket") ||
			strings.Contains(path, target) {
			foundPath = path
			fmt.Printf("'%s' found by name/path @: %s\n", target, foundPath)
			return errFound
		}

		// 2️⃣ Check file contents
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}

		if strings.Contains(string(data), target) {
			foundPath = path
			fmt.Printf("'%s' found by contents @: %s\n", target, foundPath)
			return errFound
		}

		return nil
	})

	if err != nil && err != errFound {
		return "", err
	}

	return foundPath, nil
}
