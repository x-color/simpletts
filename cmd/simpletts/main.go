package main

import (
	"os"

	"github.com/spf13/cobra"
	"github.com/x-color/simpletts/cmd/simpletts/say"
	"github.com/x-color/simpletts/cmd/simpletts/start"
	"github.com/x-color/simpletts/cmd/simpletts/status"
	"github.com/x-color/simpletts/cmd/simpletts/stop"
	"github.com/x-color/simpletts/cmd/simpletts/tts"
)

func main() {
	var rootCmd = &cobra.Command{
		Use:   "simpletts",
		Short: "A simple CLI for TTS server",
	}

	rootCmd.AddCommand(
		start.NewCmd(),
		stop.NewCmd(),
		status.NewCmd(),
		say.NewCmd(),
		tts.NewCmd(),
	)

	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}
