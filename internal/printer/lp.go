//go:build !windows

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

type LPDriver struct {
	defaultPrinterName string
	media              string
	runner             CommandRunner
	tempDir            string
}

// New returns the CUPS-based lp driver for Unix/macOS.
func New(printerName, media string) Printer {
	return NewLPDriver(printerName, media)
}

func NewLPDriver(printerName, media string) *LPDriver {
	if strings.TrimSpace(media) == "" {
		media = DefaultMedia
	}
	return &LPDriver{
		defaultPrinterName: printerName,
		media:              media,
		runner:             ExecRunner{},
	}
}

func (d *LPDriver) Print(ctx context.Context, jobName string, pdfBytes []byte) error {
	return d.PrintToPrinter(ctx, "", jobName, pdfBytes)
}

func (d *LPDriver) PrintToPrinter(ctx context.Context, printerName, jobName string, pdfBytes []byte) error {
	if _, err := exec.LookPath("lp"); err != nil {
		return fmt.Errorf("find lp command: %w", err)
	}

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

	if _, err := file.Write(pdfBytes); err != nil {
		file.Close()
		return fmt.Errorf("write temp pdf: %w", err)
	}

	if err := file.Close(); err != nil {
		return fmt.Errorf("close temp pdf: %w", err)
	}

	log.Debug().
		Str("path", tempPath).
		Int("bytes", len(pdfBytes)).
		Msg("PNG written to temp file")

	args := []string{"-t", sanitizeJobName(jobName), "-n", "1"}
	targetPrinter, err := d.resolveTargetPrinter(ctx, printerName)
	if err != nil {
		return err
	}
	if targetPrinter != "" {
		args = append(args, "-d", targetPrinter)
	}
	media := strings.TrimSpace(d.media)
	if media != "" {
		args = append(args, "-o", "media="+media, "-o", "fit-to-page")
	}
	args = append(args, filepath.Clean(tempPath))

	log.Debug().Strs("args", append([]string{"lp"}, args...)).Msg("lp command")

	if err := d.runner.Run(ctx, "lp", args...); err != nil {
		log.Error().Err(err).Str("job", jobName).Msg("lp failed")
		return fmt.Errorf("print with lp: %w", err)
	}

	log.Info().
		Str("job", jobName).
		Str("printer", targetPrinter).
		Int("bytes", len(pdfBytes)).
		Msg("label sent to printer")

	return nil
}

func sanitizeJobName(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return "deckbox-label-printer"
	}
	return strings.ReplaceAll(name, "\n", " ")
}

func (d *LPDriver) DefaultPrinterName() string {
	return strings.TrimSpace(d.defaultPrinterName)
}

func (d *LPDriver) MediaOption() string {
	return strings.TrimSpace(d.media)
}

func (d *LPDriver) PreferredPrinterName(ctx context.Context) (string, error) {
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
		score, scoreErr := d.scorePrinter(ctx, name)
		if scoreErr != nil {
			continue
		}
		scored = append(scored, scoredPrinter{name: name, score: score})
	}

	sort.SliceStable(scored, func(i, j int) bool {
		if scored[i].score == scored[j].score {
			return scored[i].name < scored[j].name
		}
		return scored[i].score > scored[j].score
	})

	if len(scored) > 0 && scored[0].score > 0 {
		return scored[0].name, nil
	}

	if len(printers) == 1 {
		return printers[0], nil
	}

	return "", nil
}

func (d *LPDriver) ListPrinters(ctx context.Context) ([]string, error) {
	if _, err := exec.LookPath("lpstat"); err != nil {
		return nil, fmt.Errorf("find lpstat command: %w", err)
	}

	cmd := exec.CommandContext(ctx, "lpstat", "-e")
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("list printers with lpstat: %w", err)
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

func (d *LPDriver) resolveTargetPrinter(ctx context.Context, printerName string) (string, error) {
	if strings.TrimSpace(printerName) != "" {
		return strings.TrimSpace(printerName), nil
	}

	targetPrinter, err := d.PreferredPrinterName(ctx)
	if err != nil {
		return "", fmt.Errorf("resolve printer: %w", err)
	}

	return targetPrinter, nil
}

func (d *LPDriver) scorePrinter(ctx context.Context, name string) (int, error) {
	options, err := d.printerOptions(ctx, name)
	if err != nil {
		return 0, err
	}
	return scorePrinterByMetadata(name, options), nil
}

func (d *LPDriver) printerOptions(ctx context.Context, name string) (string, error) {
	if _, err := exec.LookPath("lpoptions"); err != nil {
		return "", fmt.Errorf("find lpoptions command: %w", err)
	}

	cmd := exec.CommandContext(ctx, "lpoptions", "-p", name, "-l")
	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("inspect printer %q: %w", name, err)
	}

	return string(output), nil
}
