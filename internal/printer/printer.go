package printer

import "context"

// Printer is the platform-agnostic interface for sending labels to a printer.
type Printer interface {
	Print(ctx context.Context, jobName string, pngBytes []byte) error
	PrintToPrinter(ctx context.Context, printerName, jobName string, pngBytes []byte) error
	ListPrinters(ctx context.Context) ([]string, error)
	PreferredPrinterName(ctx context.Context) (string, error)
}
