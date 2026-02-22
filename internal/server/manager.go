package server

import (
	"context"
	_ "embed"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/briandowns/spinner"
	"github.com/cenkalti/backoff/v5"
	"github.com/docker/go-sdk/client"
	"github.com/docker/go-sdk/container"
	"github.com/docker/go-sdk/image"
)

const (
	containerName = "simpletts-server"
	imageName     = "simpletts-server:latest"
)

type Manager struct {
	ctr *container.Container
}

func NewManager(ctx context.Context) *Manager {
	m := &Manager{}

	// Set running container if exists
	cli, err := client.New(ctx)
	if err != nil {
		return m
	}
	summary, err := cli.FindContainerByName(ctx, containerName)
	if err != nil {
		return m
	}
	ctr, err := container.FromResponse(ctx, cli, *summary)
	if err != nil {
		return m
	}
	if !ctr.IsRunning() {
		_ = ctr.Terminate(ctx)
		return m
	}

	m.ctr = ctr
	return m
}

func (m *Manager) Start(ctx context.Context) error {
	if m.ctr != nil {
		return nil
	}

	if err := m.build(ctx); err != nil {
		return fmt.Errorf("build image failed: %w", err)
	}

	ctr, err := container.Run(ctx,
		container.WithImage(imageName),
		container.WithName(containerName),
		container.WithExposedPorts("8001/tcp"),
	)
	if err != nil {
		return fmt.Errorf("run container failed: %w", err)
	}
	m.ctr = ctr

	// Wait for health check
	s := spinner.New(spinner.CharSets[14], 100*time.Millisecond)
	s.Prefix = "Starting TTS server "
	s.Start()
	defer s.Stop()
	_, err = backoff.Retry(ctx, func() (bool, error) {
		err := m.isHealthy(ctx)
		return err == nil, err
	}, backoff.WithMaxElapsedTime(3*time.Minute))
	if err != nil {
		return fmt.Errorf("health check failed: %w", err)
	}

	return nil
}

//go:embed data/Dockerfile
var dockerfile []byte

//go:embed data/startup.sh
var startupScript []byte

func (m *Manager) build(ctx context.Context) error {
	// Put Dockerfile and startup script in temp dir
	dir, err := os.MkdirTemp("", "simpletts-build")
	if err != nil {
		return fmt.Errorf("create temp dir: %w", err)
	}
	err = os.WriteFile(filepath.Join(dir, "Dockerfile"), dockerfile, 0644)
	if err != nil {
		return fmt.Errorf("write dockerfile: %w", err)
	}
	err = os.WriteFile(filepath.Join(dir, "startup.sh"), startupScript, 0755)
	if err != nil {
		return fmt.Errorf("write startup script: %w", err)
	}

	// Build image
	tar, err := image.ArchiveBuildContext(dir, "Dockerfile")
	if err != nil {
		return fmt.Errorf("create build context: %w", err)
	}
	defer tar.Close()
	_, err = image.Build(ctx, tar, imageName)
	if err != nil {
		return fmt.Errorf("build failed: %w", err)
	}
	return nil
}

func (m *Manager) Stop(ctx context.Context) error {
	if m.ctr == nil {
		return nil
	}
	return m.ctr.Terminate(ctx)
}

func (m *Manager) Status(ctx context.Context) (string, error) {
	if m.ctr == nil {
		return "Not Running", nil
	}
	if err := m.isHealthy(ctx); err != nil {
		return "Unhealthy", nil
	}
	return "Healthy", nil
}

func (m *Manager) Endpoint(ctx context.Context) (string, error) {
	return m.ctr.Endpoint(ctx, "http")
}

func (m *Manager) isHealthy(ctx context.Context) error {
	endpoint, err := m.Endpoint(ctx)
	if err != nil {
		return fmt.Errorf("failed to get endpoint: %w", err)
	}
	resp, err := http.Get(fmt.Sprintf("%s/health", endpoint))
	if err != nil {
		return fmt.Errorf("health check failed: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unhealthy status code: %d", resp.StatusCode)
	}
	return nil
}
