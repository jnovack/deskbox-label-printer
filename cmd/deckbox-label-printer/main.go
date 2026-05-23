package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/jnovack/flag"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"

	"github.com/jnovack/deckbox-label-printer/internal/buildinfo"
	"github.com/jnovack/deckbox-label-printer/internal/mtg"
	"github.com/jnovack/deckbox-label-printer/internal/printer"
	"github.com/jnovack/deckbox-label-printer/internal/render"
	"github.com/jnovack/deckbox-label-printer/internal/web"
)

func main() {
	buildinfo.PopulateFromBuildInfo()

	fs := flag.NewFlagSetWithEnvPrefix(os.Args[0], "", flag.ExitOnError)

	// Server flags
	addr := fs.String("addr", "127.0.0.1:8000", "HTTP listen address")
	printerName := fs.String("printer", "", "Force a specific printer name")
	media := fs.String("media", "", "lp -o media= value (default: Custom.60x30mm)")
	logLevel := fs.String("log-level", "info", "Log level (debug, info, warn, error)")
	versionFlag := fs.Bool("version", false, "Print version and exit")

	// One-shot flags
	title := fs.String("title", "", "Label title (one-shot mode)")
	subtitle := fs.String("subtitle", "", "Label subtitle (one-shot mode)")
	manaStr := fs.String("mana", "", "Mana colors, e.g. WUB or BR (one-shot mode)")
	doPrint := fs.Bool("print", false, "One-shot: render label and send to printer")
	doPNG := fs.Bool("png", false, "One-shot: write PNG to stdout")

	_ = fs.Parse(os.Args[1:])

	if *versionFlag {
		fmt.Printf("deckbox-label-printer version=%s revision=%s built=%s\n",
			buildinfo.Version, buildinfo.Revision, buildinfo.BuildRFC3339)
		os.Exit(0)
	}

	lvl, err := zerolog.ParseLevel(*logLevel)
	if err != nil {
		lvl = zerolog.InfoLevel
	}
	zerolog.SetGlobalLevel(lvl)
	log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr})

	log.Info().
		Str("version", buildinfo.Version).
		Str("revision", buildinfo.Revision).
		Str("built", buildinfo.BuildRFC3339).
		Msg("deckbox-label-printer starting")

	// Mutual exclusion of one-shot output flags
	outputCount := 0
	if *doPrint {
		outputCount++
	}
	if *doPNG {
		outputCount++
	}
	if outputCount > 1 {
		fmt.Fprintln(os.Stderr, "error: at most one of --print, --png may be set")
		os.Exit(1)
	}

	imageRenderer, err := render.NewImageRenderer()
	if err != nil {
		log.Fatal().Err(err).Msg("init image renderer")
	}

	driver := printer.New(*printerName, *media)

	// One-shot mode
	if outputCount == 1 {
		oneShot(driver, imageRenderer, *title, *subtitle, *manaStr, *doPrint, *doPNG)
		return
	}

	// Server mode
	srv := web.NewServer(imageRenderer, driver)
	httpServer := &http.Server{
		Addr:    *addr,
		Handler: srv.Routes(),
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		log.Info().Str("addr", *addr).Msg("listening")
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal().Err(err).Msg("server error")
		}
	}()

	<-ctx.Done()
	log.Info().Msg("shutting down")
	_ = httpServer.Shutdown(context.Background())
}

func oneShot(
	driver printer.Printer,
	imageRenderer *render.ImageRenderer,
	title, subtitle, manaStr string,
	doPrint, doPNG bool,
) {
	if strings.TrimSpace(title) == "" {
		fmt.Fprintln(os.Stderr, "error: --title is required in one-shot mode")
		os.Exit(1)
	}

	var selected []string
	for _, ch := range strings.ToUpper(manaStr) {
		c := string(ch)
		switch c {
		case "W", "U", "B", "R", "G", "C":
			selected = append(selected, c)
		}
	}

	data := render.LabelData{
		Title:    title,
		Subtitle: subtitle,
		Colors:   mtg.OrderColors(selected),
	}

	ctx := context.Background()

	pngBytes, err := imageRenderer.RenderPNG(data, 203)
	if err != nil {
		fmt.Fprintf(os.Stderr, "render: %v\n", err)
		os.Exit(1)
	}

	switch {
	case doPrint:
		if err := driver.Print(ctx, title, pngBytes); err != nil {
			fmt.Fprintf(os.Stderr, "print: %v\n", err)
			os.Exit(1)
		}
		log.Info().Str("title", title).Msg("sent to printer")

	case doPNG:
		if _, err := os.Stdout.Write(pngBytes); err != nil {
			fmt.Fprintf(os.Stderr, "write: %v\n", err)
			os.Exit(1)
		}
	}
}
