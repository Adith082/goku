// internal/output/writer.go
package output

import (
    "fmt"
    "os"
)

// Print writes the result to stdout.
// Separating this means later you can add --out-file flag easily.
func Print(data []byte) error {
    _, err := fmt.Fprintln(os.Stdout, string(data))
    return err
}