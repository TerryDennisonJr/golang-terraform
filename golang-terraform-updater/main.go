package main

import (
	"flag"
	"fmt"

	findbucketfile "terraform-validator/tools/github"
	hcl1 "terraform-validator/tools/hcl1"
)

func main() {
	// ---- FLAGS ----
	dryRun := flag.Bool("dry-run", false, "Run without making changes")
	flag.Parse()

	fmt.Println("dry-run:", *dryRun)

	// ---- APP LOGIC ----
	// Hard-coded or internally discovered bucket name
	bucketName := "terry_bucket"

	foundPath, err := findbucketfile.FindFile("./cloudops", bucketName)
	if err != nil {
		panic(err)
	}
	fmt.Printf("Bucket found @: %s\n", foundPath)

	contents, err := hcl1.ParseFileToString(foundPath, bucketName)
	if err != nil {
		panic(err)
	}

	fmt.Printf("\n--- FILE CONTENTS ---\n%s\n", contents)

	if *dryRun {
		fmt.Println("Dry run enabled — no files will be modified, terraform fmt will not run.")
		return
	}

	// Real execution path here
	// - write file
	// - terraform fmt
}

// 	// Upsert: key_name = "my-keypair"
// 	upsertMapAttr(body, "lifecycle_rules", map[string]string{
// 		"noncurrent_days":       "3",
// 		"noncurrent_expiration": "2",
// 	})

// 	var buf bytes.Buffer
// 	// Print modified HCL
// 	if err := printer.Fprint(&buf, file); err != nil {
// 		panic(err)
// 	}

// 	fmt.Println()

// 	tffmt.CheckFormat("work/old_main.tf")
// }

// func upsertMapAttr(body *ast.ObjectType, key string, kv map[string]string) {
// 	// Build a snippet like:
// 	// x { my_map = { noncurrent_days = 3 noncurrent_expiration = 2 } }
// 	var b strings.Builder
// 	b.WriteString("x { ")
// 	b.WriteString(key)
// 	b.WriteString(" = { ")
// 	for k, v := range kv {
// 		// v should already be valid HCL scalar text (e.g. 3, "abc", true)
// 		b.WriteString(k)
// 		b.WriteString(" = ")
// 		b.WriteString(v)
// 		b.WriteString(" ")
// 	}
// 	b.WriteString("} }")

// 	// Parse snippet to get a correct AST node for the attribute assignment
// 	tmpFile, err := hcl.Parse(b.String())
// 	if err != nil {
// 		panic(fmt.Errorf("parse snippet: %w", err))
// 	}

// 	tmpRoot, ok := tmpFile.Node.(*ast.ObjectList)
// 	if !ok {
// 		panic(fmt.Sprintf("unexpected snippet root type: %T", tmpFile.Node))
// 	}

// 	xItems := tmpRoot.Filter("x").Items
// 	if len(xItems) == 0 {
// 		panic("snippet: block x not found")
// 	}

// 	xBody, ok := xItems[0].Val.(*ast.ObjectType)
// 	if !ok || len(xBody.List.Items) == 0 {
// 		panic("snippet: unexpected x body")
// 	}

// 	// This is the attribute ObjectItem:  my_map = { ... }
// 	newItem := xBody.List.Items[0]

// 	// Replace if exists, else append
// 	for i, it := range body.List.Items {
// 		if len(it.Keys) == 0 {
// 			continue
// 		}
// 		if it.Keys[0].Token.Text == key {
// 			body.List.Items[i] = newItem
// 			return
// 		}
// 	}
// 	body.List.Items = append(body.List.Items, newItem)
// }
