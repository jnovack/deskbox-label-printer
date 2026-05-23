//go:build windows

package printer

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	"github.com/rs/zerolog/log"
)

// WindowsDriver prints labels via mspaint.exe and enumerates printers via PowerShell.
type WindowsDriver struct {
	defaultPrinterName string
	media              string
	runner             CommandRunner
	tempDir            string
}

// New returns the Windows mspaint/PowerShell driver.
func New(printerName, media string) Printer {
	return NewWindowsDriver(printerName, media)
}

func NewWindowsDriver(printerName, media string) *WindowsDriver {
	if strings.TrimSpace(media) == "" {
		media = DefaultMedia
	}
	return &WindowsDriver{
		defaultPrinterName: printerName,
		media:              media,
		runner:             ExecRunner{},
	}
}

func (d *WindowsDriver) Print(ctx context.Context, jobName string, pngBytes []byte) error {
	return d.PrintToPrinter(ctx, "", jobName, pngBytes)
}

func (d *WindowsDriver) PrintToPrinter(ctx context.Context, printerName, jobName string, pngBytes []byte) error {
	dir := d.tempDir
	if dir == "" {
		dir = os.TempDir()
	}

	file, err := os.CreateTemp(dir, "deckbox-label-printer-*.png")
	if err != nil {
		return fmt.Errorf("create temp file: %w", err)
	}

	tempPath := file.Name()
	defer os.Remove(tempPath)

	if _, err := file.Write(pngBytes); err != nil {
		file.Close()
		return fmt.Errorf("write temp png: %w", err)
	}
	if err := file.Close(); err != nil {
		return fmt.Errorf("close temp png: %w", err)
	}

	log.Debug().
		Str("path", tempPath).
		Int("bytes", len(pngBytes)).
		Msg("PNG written to temp file")

	targetPrinter, err := d.resolveTargetPrinter(ctx, printerName)
	if err != nil {
		return err
	}

	// mspaint /pt <file> [<printer>]
	// Omitting the printer name uses the Windows default printer.
	args := []string{"/pt", filepath.Clean(tempPath)}
	if targetPrinter != "" {
		args = append(args, targetPrinter)
	}

	log.Debug().Strs("args", append([]string{"mspaint.exe"}, args...)).Msg("mspaint command")

	if err := d.runner.Run(ctx, "mspaint.exe", args...); err != nil {
		log.Error().Err(err).Str("job", jobName).Msg("mspaint print failed")
		return fmt.Errorf("print with mspaint: %w", err)
	}

	log.Info().
		Str("job", jobName).
		Str("printer", targetPrinter).
		Int("bytes", len(pngBytes)).
		Msg("label sent to printer")

	return nil
}

func (d *WindowsDriver) ListPrinters(ctx context.Context) ([]string, error) {
	cmd := exec.CommandContext(ctx, "powershell", "-NoProfile", "-Command",
		"Get-Printer | Select-Object -ExpandProperty Name")
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("list printers via PowerShell: %w", err)
	}

	lines := strings.Split(strings.ReplaceAll(string(output), "\r", ""), "\n")
	printers := make([]string, 0, len(lines))
	seen := make(map[string]struct{}, len(lines))
	for _, line := range lines {
		name := strings.TrimSpace(line)
		if name == "" {
			continue
		}
		if _, ok := seen[name]; ok {
			continue
		}
		seen[name] = struct{}{}
		printers = append(printers, name)
	}
	return printers, nil
}

func (d *WindowsDriver) PreferredPrinterName(ctx context.Context) (string, error) {
	if strings.TrimSpace(d.defaultPrinterName) != "" {
		return strings.TrimSpace(d.defaultPrinterName), nil
	}

	printers, err := d.ListPrinters(ctx)
	if err != nil {
		return "", err
	}

	type scoredPrinter struct {
		name  string
		score int
	}
	scored := make([]scoredPrinter, 0, len(printers))
	for _, name := range printers {
		score := scorePrinterByMetadata(name, "")
		if score > 0 {
			scored = append(scored, scoredPrinter{name: name, score: score})
		}
	}

	sort.SliceStable(scored, func(i, j int) bool {
		if scored[i].score == scored[j].score {
			return scored[i].name < scored[j].name
		}
		return scored[i].score > scored[j].score
	})

	if len(scored) > 0 {
		return scored[0].name, nil
	}
	if len(printers) == 1 {
		return printers[0], nil
	}
	return "", nil
}

func (d *WindowsDriver) resolveTargetPrinter(ctx context.Context, printerName string) (string, error) {
	if strings.TrimSpace(printerName) != "" {
		return strings.TrimSpace(printerName), nil
	}
	target, err := d.PreferredPrinterName(ctx)
	if err != nil {
		return "", fmt.Errorf("resolve printer: %w", err)
	}
	return target, nil
}
