package web

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/rs/zerolog/log"

	"github.com/jnovack/deckbox-label-printer/internal/mtg"
	"github.com/jnovack/deckbox-label-printer/internal/printer"
	"github.com/jnovack/deckbox-label-printer/internal/render"
)

// Server handles HTTP requests for the label printer web UI.
type Server struct {
	imageRenderer *render.ImageRenderer
	driver        printer.Printer
}

func NewServer(imageRenderer *render.ImageRenderer, driver printer.Printer) *Server {
	return &Server{
		imageRenderer: imageRenderer,
		driver:        driver,
	}
}

func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", s.handleIndex)
	mux.HandleFunc("/favicon.svg", handleFavicon)
	mux.HandleFunc("/favicon.ico", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/favicon.svg", http.StatusMovedPermanently)
	})
	mux.HandleFunc("/mana/", s.handleManaSymbol)
	mux.HandleFunc("/font/", s.handleFont)
	mux.HandleFunc("/preview", s.handlePreview)
	mux.HandleFunc("/print", s.handlePrint)
	return mux
}

func handleFavicon(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "image/svg+xml")
	w.Header().Set("Cache-Control", "public, max-age=86400")
	_, _ = w.Write([]byte(faviconSVG))
}

func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	printers, _ := s.driver.ListPrinters(r.Context())
	preferred, _ := s.driver.PreferredPrinterName(r.Context())

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := renderIndexHTML(w, preferred, printers); err != nil {
		log.Error().Err(err).Msg("render index")
	}
}

func (s *Server) handleManaSymbol(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimPrefix(r.URL.Path, "/mana/")
	name = strings.TrimSuffix(name, ".svg")
	if name == "" {
		http.NotFound(w, r)
		return
	}

	data, err := render.ManaAssetFS.ReadFile("assets/mana/" + strings.ToUpper(name) + ".svg")
	if err != nil {
		http.NotFound(w, r)
		return
	}

	w.Header().Set("Content-Type", "image/svg+xml")
	w.Header().Set("Cache-Control", "public, max-age=86400")
	_, _ = w.Write(data)
}

func (s *Server) handleFont(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimPrefix(r.URL.Path, "/font/")
	switch name {
	case "beleren-bold.ttf":
		data, _ := render.BelerenBoldTTF()
		w.Header().Set("Content-Type", "font/ttf")
		w.Header().Set("Cache-Control", "public, max-age=86400")
		_, _ = w.Write(data)
	case "beleren-smallcaps-italic.ttf":
		data, _ := render.BelerenSmallCapsItalicTTF()
		w.Header().Set("Content-Type", "font/ttf")
		w.Header().Set("Cache-Control", "public, max-age=86400")
		_, _ = w.Write(data)
	default:
		http.NotFound(w, r)
	}
}

func (s *Server) handlePreview(w http.ResponseWriter, r *http.Request) {
	data := labelDataFromRequest(r)
	log.Debug().
		Str("title", data.Title).
		Str("subtitle", data.Subtitle).
		Strs("colors", data.Colors).
		Msg("preview request")
	pngBytes, err := s.imageRenderer.RenderPNG(data, 406)
	if err != nil {
		log.Error().Err(err).Str("title", data.Title).Msg("render preview failed")
		http.Error(w, fmt.Sprintf("render preview: %v", err), http.StatusInternalServerError)
		return
	}

	log.Debug().Int("bytes", len(pngBytes)).Msg("preview PNG ready")
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(pngBytes)
}

func (s *Server) handlePrint(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	data := labelDataFromRequest(r)
	log.Info().
		Str("title", data.Title).
		Str("subtitle", data.Subtitle).
		Strs("colors", data.Colors).
		Msg("print request received")

	pngBytes, err := s.imageRenderer.RenderPNG(data, 203)
	if err != nil {
		log.Error().Err(err).Str("title", data.Title).Msg("render label failed")
		http.Error(w, fmt.Sprintf("render label: %v", err), http.StatusInternalServerError)
		return
	}

	log.Debug().Int("bytes", len(pngBytes)).Msg("label PNG rendered for print")

	jobName := data.Title
	if jobName == "" {
		jobName = "deckbox-label"
	}

	if err := s.driver.Print(r.Context(), jobName, pngBytes); err != nil {
		log.Error().Err(err).Str("job", jobName).Msg("print failed")
		http.Error(w, fmt.Sprintf("print: %v", err), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func labelDataFromRequest(r *http.Request) render.LabelData {
	q := r.URL.Query()
	if r.Method == http.MethodPost {
		_ = r.ParseForm()
		q = r.Form
	}

	title := strings.TrimSpace(q.Get("title"))
	subtitle := strings.TrimSpace(q.Get("subtitle"))
	colorsParam := strings.ToUpper(strings.TrimSpace(q.Get("colors")))

	var selected []string
	for _, ch := range colorsParam {
		c := string(ch)
		switch c {
		case "W", "U", "B", "R", "G", "C":
			selected = append(selected, c)
		}
	}

	return render.LabelData{
		Title:    title,
		Subtitle: subtitle,
		Colors:   mtg.OrderColors(selected),
	}
}

// printerContext is used for startup printer detection.
func printerContext() context.Context {
	return context.Background()
}
