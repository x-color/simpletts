# Simple TTS Server & CLI

A simple TTS server and CLI client that uses MioTTS-Inference to generate speech.

This directory contains a Go-based CLI (`simpletts`) that automatically manages a local Docker container for MioTTS-Inference using the Docker SDK. It also provides a streamlined client interface to generate speech and manage the server right from your terminal without opening a browser.

## Prerequisites

*   **Docker**: Required to run the local TTS server.
*   **Go** (1.25+): Required to build the CLI.
*   **macOS**: The `simpletts say` command uses the `afplay` utility to play the generated audio, which is specific to macOS. Other commands are cross-platform.

## Installation

You can build and install the CLI using Go:

```bash
# Clone the repository and navigate to it
go build -o simpletts ./cmd/simpletts

# Or install it globally
go install github.com/x-color/simpletts/cmd/simpletts@latest
```

## Usage

The CLI provides several commands to manage the server and generate speech.

### Managing the Server

Before generating speech, you need to start the background server container.

```bash
# Start the TTS server. This builds the Docker image and runs the container.
simpletts start

# Show the TTS server status (Checking the container status and health check).
simpletts status

# Stop the TTS server and terminate the background container.
simpletts stop
```

### Generating Speech

Once the server `status` is Healthy, you can generate speech.

```bash
# Generate audio from the given text and play it immediately (macOS only)
simpletts say <text>

# Generate audio from the given text and save it to a file
# Use the -o or --output flag to specify the file name (default is output.wav)
simpletts tts -o <file.wav> <text>
```
