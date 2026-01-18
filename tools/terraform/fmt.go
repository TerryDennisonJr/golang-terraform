package fmt

import (
	"fmt"
	"os"
	"os/exec"
)

func CheckFormat(path string) {
	cmd := exec.Command(
		"terraform0.11",
		"fmt",
		path,
	)

	// Show terraform output in your terminal
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		fmt.Printf("terraform fmt failed: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("terraform fmt completed successfully")
}
