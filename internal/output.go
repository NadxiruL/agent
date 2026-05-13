package internal

import (
	"encoding/json"
	"fmt"
	"os"
)

// PrintJSON prints any value as JSON to stdout and exits cleanly.
func PrintJSON(data any) {
	b, err := json.Marshal(data)
	if err != nil {
		PrintError("failed to encode JSON: " + err.Error())
		return
	}
	fmt.Println(string(b))
}

// PrintError writes an error JSON to stderr and exits with code 1.
func PrintError(message string) {
	b, _ := json.Marshal(map[string]string{
		"status":  "error",
		"message": message,
	})
	fmt.Fprintln(os.Stderr, string(b))
	os.Exit(1)
}
