// cmd/resource.go
package cmd

import (
    "context"
    "fmt"
    "strconv"
    "strings"

    "github.com/spf13/cobra"
    appconfig "github.com/Adith082/goku/config"
    "github.com/Adith082/goku/internal/adapter/postgres"
    "github.com/Adith082/goku/service"
)

// buildService is a helper that wires config → DB pool → repo → service
func buildService() (*service.ResourceService, error) {
    cfg, err := appconfig.Load()
    if err != nil {
        return nil, err
    }

    pool, err := postgres.NewPool(context.Background(), cfg.DatabaseURL)
    if err != nil {
        return nil, err
    }

    repo := postgres.NewResourceRepository(pool)
    return service.NewResourceService(repo), nil
}

var saveCmd = &cobra.Command{
    Use:   "save",
    Short: "Save a resource from a JSON or YAML file into the database",
    Example: "  goku save -i ./resource.json",
    RunE: func(cmd *cobra.Command, args []string) error {
        filePath, _ := cmd.Flags().GetString("input")

        svc, err := buildService()
        if err != nil {
            return err
        }

        resource, err := svc.SaveFromFile(context.Background(), filePath)
        if err != nil {
            return err
        }

        fmt.Printf("✓ Saved resource: id=%d name=%q kind=%q\n",
            resource.ID, resource.Name, resource.Kind)
        return nil
    },
}

var getCmd = &cobra.Command{
    Use:     "get <id>",
    Short:   "Get a resource by ID",
    Example: "  goku get 1",
    Args:    cobra.ExactArgs(1),
    RunE: func(cmd *cobra.Command, args []string) error {
        id, err := strconv.ParseInt(args[0], 10, 64)
        if err != nil {
            return fmt.Errorf("invalid id %q: must be a number", args[0])
        }

        svc, err := buildService()
        if err != nil {
            return err
        }

        resource, err := svc.Get(context.Background(), id)
        if err != nil {
            return err
        }

        fmt.Printf("ID:      %d\n", resource.ID)
        fmt.Printf("Name:    %s\n", resource.Name)
        fmt.Printf("Kind:    %s\n", resource.Kind)
        fmt.Printf("Created: %s\n", resource.CreatedAt.Format("2006-01-02 15:04:05"))
        return nil
    },
}

var listCmd = &cobra.Command{
    Use:   "list",
    Short: "List all saved resources",
    RunE: func(cmd *cobra.Command, args []string) error {
        svc, err := buildService()
        if err != nil {
            return err
        }

        resources, err := svc.List(context.Background())
        if err != nil {
            return err
        }

        if len(resources) == 0 {
            fmt.Println("No resources found.")
            return nil
        }

        fmt.Printf("%-6s %-20s %-15s %s\n", "ID", "NAME", "KIND", "CREATED")
        fmt.Println(strings.Repeat("-", 60))
        for _, r := range resources {
            fmt.Printf("%-6d %-20s %-15s %s\n",
                r.ID, r.Name, r.Kind,
                r.CreatedAt.Format("2006-01-02 15:04"),
            )
        }
        return nil
    },
}

var updateCmd = &cobra.Command{
    Use:     "update <id>",
    Short:   "Update a resource by ID from a file",
    Example: "  goku update 1 -i ./updated.json",
    Args:    cobra.ExactArgs(1),
    RunE: func(cmd *cobra.Command, args []string) error {
        id, err := strconv.ParseInt(args[0], 10, 64)
        if err != nil {
            return fmt.Errorf("invalid id: %w", err)
        }

        filePath, _ := cmd.Flags().GetString("input")

        svc, err := buildService()
        if err != nil {
            return err
        }

        resource, err := svc.Update(context.Background(), id, filePath)
        if err != nil {
            return err
        }

        fmt.Printf("✓ Updated resource: id=%d name=%q\n", resource.ID, resource.Name)
        return nil
    },
}

var deleteCmd = &cobra.Command{
    Use:     "delete <id>",
    Short:   "Delete a resource by ID",
    Example: "  goku delete 1",
    Args:    cobra.ExactArgs(1),
    RunE: func(cmd *cobra.Command, args []string) error {
        id, err := strconv.ParseInt(args[0], 10, 64)
        if err != nil {
            return fmt.Errorf("invalid id: %w", err)
        }

        svc, err := buildService()
        if err != nil {
            return err
        }

        if err := svc.Delete(context.Background(), id); err != nil {
            return err
        }

        fmt.Printf("✓ Deleted resource id=%d\n", id)
        return nil
    },
}

func init() {
    saveCmd.Flags().StringP("input", "i", "", "Path to JSON or YAML file (required)")
    saveCmd.MarkFlagRequired("input")

    updateCmd.Flags().StringP("input", "i", "", "Path to updated JSON or YAML file (required)")
    updateCmd.MarkFlagRequired("input")

    // Register all subcommands on root
    rootCmd.AddCommand(saveCmd, getCmd, listCmd, updateCmd, deleteCmd)
}