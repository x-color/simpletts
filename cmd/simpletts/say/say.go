package say

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
	"github.com/x-color/simpletts/internal/client"
)

func NewCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "say <text>...",
		Short: "Generate and play speech",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ttsClient, err := client.NewClient(cmd.Context())
			if err != nil {
				return fmt.Errorf("failed to connect to TTS server: %w", err)
			}
			text := strings.Join(args, " ")
			if err := ttsClient.Say(text); err != nil {
				return fmt.Errorf("failed to generate speech: %w", err)
			}
			return nil
		},
	}
}
