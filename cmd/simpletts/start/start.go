package start

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/x-color/simpletts/internal/server"
)

func NewCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "start",
		Short: "Start the TTS server (Docker)",
		RunE: func(cmd *cobra.Command, args []string) error {
			srvManager := server.NewManager(cmd.Context())
			if err := srvManager.Start(cmd.Context()); err != nil {
				return fmt.Errorf("failed to start TTS server: %w", err)
			}
			return nil
		},
	}
}
