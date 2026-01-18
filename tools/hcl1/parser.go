package hcl1

import (
	"bytes"
	"fmt"
	"os"
	"strings"

	"github.com/hashicorp/hcl"
	"github.com/hashicorp/hcl/hcl/ast"
	"github.com/hashicorp/hcl/hcl/printer"
)

func ParseFileToString(path string, bucketName string) (string, error) {
	f, root, err := ParseFile(path)
	if err != nil {
		return "", err
	}

	if err := checkResources(root, path, bucketName); err != nil {
		return "", err
	}

	return stringify(f)
}

func ParseFile(filePath string) (*ast.File, *ast.ObjectList, error) {
	src, err := os.ReadFile(filePath)
	if err != nil {
		return nil, nil, fmt.Errorf("read %s: %w", filePath, err)
	}

	f, err := hcl.Parse(string(src))
	if err != nil {
		return nil, nil, fmt.Errorf("parse %s: %w", filePath, err)
	}

	root, ok := f.Node.(*ast.ObjectList)
	if !ok {
		return nil, nil, fmt.Errorf("unexpected root type: %T", f.Node)
	}

	return f, root, nil
}

func stringify(f *ast.File) (string, error) {
	var buf bytes.Buffer
	if err := printer.Fprint(&buf, f.Node); err != nil {
		return "", fmt.Errorf("print hcl: %w", err)
	}
	return buf.String(), nil
}

func checkResources(root *ast.ObjectList, filePath string, bucketName string) error {
	bucketName = strings.TrimSpace(bucketName)

	// ✅ PASS EARLY if bucketName appears in the file path
	// (use ToLower if you want case-insensitive matching)
	if strings.Contains(filePath, bucketName) {
		// Optional: you might still want to ensure the file has *some* aws_s3_bucket block
		return nil
	}

	// Otherwise, enforce: resource "aws_s3_bucket" "<bucketName>" exists
	for _, item := range root.Filter("resource").Items {
		if len(item.Keys) < 2 {
			continue
		}

		rType := unquote(item.Keys[0].Token.Text)
		rName := unquote(item.Keys[1].Token.Text)

		// Debug
		// fmt.Printf("DEBUG seen type=%q name=%q want=%q\n", rType, rName, bucketName)

		if rType == "aws_s3_bucket" && rName == bucketName {
			if _, ok := item.Val.(*ast.ObjectType); !ok {
				return fmt.Errorf("unexpected resource body type: %T", item.Val)
			}
			return nil
		}
	}

	// Not found
	var b strings.Builder
	b.WriteString(fmt.Sprintf(
		`No match by path, and resource "aws_s3_bucket" "%s" not found. Resource items seen:`+"\n",
		bucketName,
	))
	for _, it := range root.Filter("resource").Items {
		b.WriteString(fmt.Sprintf("  keys(%d):", len(it.Keys)))
		for _, k := range it.Keys {
			b.WriteString(" " + k.Token.Text)
		}
		b.WriteString("\n")
	}
	return fmt.Errorf(b.String())
}

func unquote(s string) string {
	return strings.Trim(s, `"`)
}
