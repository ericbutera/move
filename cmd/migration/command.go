package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"

	"github.com/ericbutera/move/internal/core/config"
	"github.com/ericbutera/move/internal/migration"
	"github.com/ericbutera/move/internal/storage/database"
	"github.com/spf13/cobra"
)

const (
	migrationCommandName        = "migration"
	migrationCommandDescription = "Manage the Move database schema"
	upCommandName               = "up"
	upCommandDescription        = "Apply pending migrations"
	statusCommandName           = "status"
	statusCommandDescription    = "Show migration versions and state"
	statusLineFormat            = "%d %s\n"
)

func newCommand() *cobra.Command {
	root := &cobra.Command{
		Use: migrationCommandName, Short: migrationCommandDescription,
		Args: cobra.NoArgs, SilenceUsage: true, SilenceErrors: true,
		RunE: func(command *cobra.Command, _ []string) error { return command.Help() },
	}
	root.AddCommand(
		&cobra.Command{
			Use: upCommandName, Short: upCommandDescription, Args: cobra.NoArgs,
			RunE: func(command *cobra.Command, _ []string) error {
				return withDatabase(command.Context(), migration.Apply)
			},
		},
		&cobra.Command{
			Use: statusCommandName, Short: statusCommandDescription, Args: cobra.NoArgs,
			RunE: func(command *cobra.Command, _ []string) error {
				return withDatabase(command.Context(), func(ctx context.Context, connection *sql.DB) error {
					return printStatus(ctx, connection, command.OutOrStdout())
				})
			},
		},
	)

	return root
}

func withDatabase(ctx context.Context, operation func(context.Context, *sql.DB) error) (result error) {
	settings := config.Load()

	ctx, cancel := context.WithTimeout(ctx, settings.StartupTimeout)
	defer cancel()

	connection := database.Open(ctx, settings.DatabaseURL)
	defer func() { result = errors.Join(result, connection.Close()) }()

	return operation(ctx, connection.SQLDB)
}

func printStatus(ctx context.Context, connection *sql.DB, output io.Writer) error {
	statuses, err := migration.Status(ctx, connection)
	if err != nil {
		return err
	}

	for _, status := range statuses {
		if _, err := fmt.Fprintf(output, statusLineFormat, status.Source.Version, status.State); err != nil {
			return err
		}
	}

	return nil
}
