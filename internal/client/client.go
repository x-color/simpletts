package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"

	"github.com/x-color/simpletts/internal/server"
)

type Client struct {
	BaseURL string
}

func NewClient(ctx context.Context) (*Client, error) {
	m := server.NewManager(ctx)
	endpoint, err := m.Endpoint(ctx)
	if err != nil {
		return nil, err
	}
	return &Client{
		BaseURL: fmt.Sprintf("%s/v1/tts", endpoint),
	}, nil
}

type TTSRequest struct {
	Text      string         `json:"text"`
	Reference ReferenceData  `json:"reference"`
	Output    OutputSettings `json:"output"`
}

type ReferenceData struct {
	Type     string `json:"type"`
	PresetID string `json:"preset_id"`
}

type OutputSettings struct {
	Format string `json:"format"`
}

func (c *Client) Generate(text string) ([]byte, error) {
	reqBody := TTSRequest{
		Text: text,
		Reference: ReferenceData{
			Type:     "preset",
			PresetID: "jp_female",
		},
		Output: OutputSettings{
			Format: "wav",
		},
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return nil, err
	}

	resp, err := http.Post(c.BaseURL, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("server returned error (%d): %s", resp.StatusCode, string(body))
	}

	return io.ReadAll(resp.Body)
}

func (c *Client) SaveToFile(text, filePath string) error {
	data, err := c.Generate(text)
	if err != nil {
		return err
	}

	return os.WriteFile(filePath, data, 0644)
}

func (c *Client) Say(text string) error {
	tmpFile, err := os.CreateTemp("", "simpletts-*.wav")
	if err != nil {
		return err
	}
	defer os.Remove(tmpFile.Name())

	data, err := c.Generate(text)
	if err != nil {
		return err
	}

	if _, err := tmpFile.Write(data); err != nil {
		return err
	}
	tmpFile.Close()

	cmd := exec.Command("afplay", tmpFile.Name())
	return cmd.Run()
}
