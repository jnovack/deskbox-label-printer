package printer

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
)

const DefaultMedia = "Custom.60x30mm"

// CommandRunner abstracts exec so drivers are testable without real system commands.
type CommandRunner interface {
	Run(ctx context.Context, name string, args ...string) error
}

type ExecRunner struct{}

func (ExecRunner) Run(ctx context.Context, name string, args ...string) error {
	cmd := exec.CommandContext(ctx, name, args...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		message := strings.TrimSpace(string(output))
		if message != "" {
			return fmt.Errorf("%s: %w", message, err)
		}
		return err
	}
	return nil
}

func scorePrinterByMetadata(name, metadata string) int {
	score := 0
	lowerName := strings.ToLower(name)
	lowerMetadata := strings.ToLower(metadata)

	for _, needle := range []string{"thermal", "receipt", "label", "pedoolo", "by-482bt", "482bt"} {
		if strings.Contains(lowerName, needle) {
			score += 3
		}
	}

	if strings.Contains(lowerMetadata, "mediamethod/method") && strings.Contains(lowerMetadata, "direct") {
		score += 5
	}
	if strings.Contains(lowerMetadata, "mediatracking") || strings.Contains(lowerMetadata, "zemediatracking") {
		score += 5
	}
	if strings.Contains(lowerMetadata, "203dpi") {
		score += 3
	}
	if strings.Contains(lowerMetadata, "custom.widthxheight") {
		score += 2
	}
	if strings.Contains(lowerMetadata, "darkness/darkness") {
		score += 2
	}
	if strings.Contains(lowerMetadata, "letter legal") && strings.Contains(lowerMetadata, "duplex") {
		score -= 4
	}

	return score
}
