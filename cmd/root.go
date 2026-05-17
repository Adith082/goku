// cmd/root.go
package cmd

import (
    "fmt"
    "os"

    "github.com/spf13/cobra"
    "github.com/Adith082/goku/internal/config"
    "github.com/Adith082/goku/internal/convert"
    "github.com/Adith082/goku/internal/output"
)

var (
    inputFile  string
    outputFormat string
)

var rootCmd = &cobra.Command{
    Use:   "goku",
    Short: "A config file converter between JSON and YAML",
    RunE:  runConvert, // Use RunE (returns error) instead of Run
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
    rootCmd.MarkFlagRequired("input") // Cobra handles the error message for you
}

func runConvert(cmd *cobra.Command, args []string) error {
    // 1. Read and parse the file
    cfg, err := config.ReadFile(inputFile)
    if err != nil {
        return fmt.Errorf("reading input: %w", err)
    }

    // 2. Convert to target format
    result, err := convert.Convert(cfg, outputFormat)
    if err != nil {
        return fmt.Errorf("converting: %w", err)
    }

    // 3. Write output
    return output.Print(result)
}