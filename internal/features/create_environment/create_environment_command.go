package create_environment

import (
	"context"
	"fmt"
	"time"

	"github.com/bidirekt/cli/internal/paint"
	"github.com/spf13/cobra"
)

const requestTimeout = 30 * time.Second

func NewCreateEnvironmentCommand(client *CreateEnvironmentClient) *cobra.Command {
	commandHandler := func(command *cobra.Command, args []string) error {
		command.SilenceUsage = true

		name := args[0]
		if name == "" {
			return fmt.Errorf("environment name must not be empty")
		}

		after, err := command.Flags().GetString("after")
		if err != nil {
			return err
		}

		ctx, cancel := context.WithTimeout(command.Context(), requestTimeout)
		defer cancel()

		requestBody := &CreateEnvironmentRequestBody{
			Environment: name,
			After:       after,
		}

		message, err := client.Create(ctx, requestBody)
		if err != nil {
			return err
		}

		writer := command.OutOrStdout()
		brush := paint.For(writer)
		if _, err := fmt.Fprintln(writer, brush.Green(name+" "+message)); err != nil {
			return err
		}

		return nil
	}

	command := &cobra.Command{
		Use:   "create-environment [name]",
		Short: "Create a new environment on the broker",
		Args:  cobra.ExactArgs(1),
		RunE:  commandHandler,
	}

	command.Flags().String("after", "", "Existing environment the new one comes right after (default: at the end)")

	return command
}
