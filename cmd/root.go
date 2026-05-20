// cmd/root.go
package cmd

import (
    "fmt"
    "os"
    "path/filepath"
    "strings"                              
    "github.com/spf13/cobra"
    "github.com/Adith082/goku/internal/config"
    "github.com/Adith082/goku/internal/convert"
    "github.com/Adith082/goku/internal/output"
)

var (
    inputFile    string
    outputFormat string
)

var rootCmd = &cobra.Command{
    Use:   "goku",
    Short: "A config file converter between JSON and YAML",
    RunE:  runConvert,
}

func Execute() {
    if err := rootCmd.Execute(); err != nil {
        fmt.Fprintln(os.Stderr, err)
        os.Exit(1)
    }
}

func init() {
    rootCmd.Flags().StringVarP(&inputFile, "input", "i", "", "Input file path (required)")
    rootCmd.Flags().StringVarP(&outputFormat, "output", "o", "json", "Output format: json or yaml")
    rootCmd.MarkFlagRequired("input")
}

// detectFormat resolves the input file's format from its extension.
func detectFormat(path string) (string, error) {
    ext := strings.ToLower(filepath.Ext(path))
    switch ext {
    case ".json":
        return "json", nil
    case ".yaml", ".yml":
        return "yaml", nil
    default:
        return "", fmt.Errorf("unsupported file extension %q: use .json, .yaml, or .yml", ext)
    }
}

func runConvert(cmd *cobra.Command, args []string) error {
    // 1. Detect input format
    inputFormat, err := detectFormat(inputFile)
    if err != nil {
        return err
    }

    // 2. Guard: same format in and out is pointless
    if inputFormat == strings.ToLower(outputFormat) {
        return fmt.Errorf(
            "input file is already %s — choose a different output format (got -o %s)",
            inputFormat, outputFormat,
        )
    }

    // 3. Read and parse the file
    cfg, err := config.ReadFile(inputFile)
    if err != nil {
        return fmt.Errorf("reading input: %w", err)
    }

    // 4. Convert to target format
    result, err := convert.Convert(cfg, outputFormat)
    if err != nil {
        return fmt.Errorf("converting: %w", err)
    }

    // 5. Write output
    return output.Print(result)
}