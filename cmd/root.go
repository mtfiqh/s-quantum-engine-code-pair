package cmd

import (
	"otp/internal/bootstrap"
	"otp/internal/pkg"
	"otp/migration"

	"github.com/spf13/cobra"
)

const envFileName = ".env"

// Start boots the CLI, parsing arguments and executing the appropriate command.
func Start() error {
	return newRootCommand().Execute()
}

func newRootCommand() *cobra.Command {
	root := &cobra.Command{
		Use:           "otp",
		Short:         "Manage the OTP service",
		SilenceErrors: true,
		SilenceUsage:  true,
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			return pkg.LoadEnvFile(envFileName)
		},
	}

	root.AddCommand(newStartCommand())
	root.AddCommand(newMigrationCommand())

	return root
}

func newStartCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "start",
		Short: "Start the OTP HTTP server",
		Run: func(cmd *cobra.Command, args []string) {
			app := bootstrap.NewApp()
			app.Run()
		},
	}
}

func newMigrationCommand() *cobra.Command {
	migrationCmd := &cobra.Command{
		Use:   "migration",
		Short: "Manage database migrations",
	}

	migrationCmd.AddCommand(
		newMigrationCreateCommand(),
		newMigrationUpCommand(),
	)

	return migrationCmd
}

func newMigrationCreateCommand() *cobra.Command {
	var format string

	cmd := &cobra.Command{
		Use:   "create [name]",
		Short: "Create a new migration file",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			name := args[0]
			if err := migration.CreateWithFx(cmd.Context(), name, format); err != nil {
				return err
			}
			cmd.Printf("created migration %q (%s)\n", name, format)
			return nil
		},
	}

	cmd.Flags().StringVarP(&format, "type", "t", "sql", "Migration file type (sql|go)")

	return cmd
}

func newMigrationUpCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "up",
		Short: "Apply database migrations",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := migration.UpWithFx(cmd.Context()); err != nil {
				return err
			}
			cmd.Println("migrations applied")
			return nil
		},
	}
}
