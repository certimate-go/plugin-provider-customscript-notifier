package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/certimate-go/certimate/pkg/plugin"
)

type optionsConfig struct {
	ExitStatus string `json:"exitStatus"`
}

func (*server) Process(ctx context.Context, req *plugin.Request, _ *slog.Logger) (*plugin.Result, error) {
	var options optionsConfig
	if req.ExtendedConfigJSON != "" {
		if err := json.Unmarshal([]byte(req.ExtendedConfigJSON), &options); err != nil {
			return nil, errors.New("invalid notification config configuration")
		}
	}

	if err := notify(ctx, options, req.Notify.Subject, req.Notify.Message); err != nil {
		return nil, err
	}
	return &plugin.Result{Notify: &plugin.NotifyResult{}}, nil
}

func notify(ctx context.Context, options optionsConfig, subject, message string) error {
	switch options.ExitStatus {
	case "", "0", "1", "2":
	default:
		return errors.New("invalid script status argument")
	}
	return runCommand(ctx, os.Getenv("CERTIMATE_NOTIFY_SCRIPT"), nil, subject, message, options.ExitStatus)
}

func runCommand(ctx context.Context, path string, input io.Reader, args ...string) error {
	if !filepath.IsAbs(path) {
		return errors.New("configure an absolute path to the notification executable on the Certimate host")
	}
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	command := exec.CommandContext(ctx, path, args...)
	command.Stdin = input
	command.WaitDelay = time.Second
	if err := command.Run(); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			return fmt.Errorf("notification command exited with status %d", exit.ExitCode())
		}
		return errors.New("could not run the notification executable")
	}
	return nil
}
