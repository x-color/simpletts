package status

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/x-color/simpletts/internal/server"
)

func NewCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "status",
		Short: "Show server status",
		RunE: func(cmd *cobra.Command, args []string) error {
			srvManager := server.NewManager(cmd.Context())
			status, err := srvManager.Status(cmd.Context())
			if err != nil {
				return fmt.Errorf("failed to get server status: %w", err)
			}
			fmt.Printf("Status: %s\n", status)
			return nil
		},
	}
}
