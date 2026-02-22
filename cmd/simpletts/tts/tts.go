package tts

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
	"github.com/x-color/simpletts/internal/client"
)

func NewCmd() *cobra.Command {
	var ttsOutputFile string
	cmd := &cobra.Command{
		Use:   "tts <text>...",
		Short: "Generate speech and save to file",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ttsClient, err := client.NewClient(cmd.Context())
			if err != nil {
				return fmt.Errorf("failed to connect to the TTS server: %w", err)
			}
			text := strings.Join(args, " ")
			if err := ttsClient.SaveToFile(text, ttsOutputFile); err != nil {
				return fmt.Errorf("failed to generate speech: %w", err)
			}
			fmt.Printf("Audio saved to %s\n", ttsOutputFile)
			return nil
		},
	}
	cmd.Flags().StringVarP(&ttsOutputFile, "output", "o", "output.wav", "Specify output file")
	return cmd
}
