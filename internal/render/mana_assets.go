package render

import (
	"bytes"
	"embed"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"strings"
	"sync"

	"github.com/srwiley/oksvg"
	"github.com/srwiley/rasterx"
)

//go:embed assets/mana/*.svg
var ManaAssetFS embed.FS

type manaSymbolLibrary struct {
	mu    sync.Mutex
	cache map[string][]byte
}

func newManaSymbolLibrary() *manaSymbolLibrary {
	return &manaSymbolLibrary{
		cache: make(map[string][]byte),
	}
}

func (l *manaSymbolLibrary) renderPNG(key string, pixelSize int) ([]byte, error) {
	cacheKey := fmt.Sprintf("%s-%d", strings.ToLower(key), pixelSize)

	l.mu.Lock()
	data, ok := l.cache[cacheKey]
	l.mu.Unlock()

	if ok {
		return data, nil
	}

	path := "assets/mana/" + key + ".svg"
	buf, err := ManaAssetFS.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read mana asset %q: %w", key, err)
	}

	icon, err := oksvg.ReadIconStream(bytes.NewReader(buf))
	if err != nil {
		return nil, fmt.Errorf("parse mana svg %q: %w", key, err)
	}

	icon.SetTarget(0, 0, float64(pixelSize), float64(pixelSize))

	img := image.NewRGBA(image.Rect(0, 0, pixelSize, pixelSize))
	scanner := rasterx.NewScannerGV(pixelSize, pixelSize, img, img.Bounds())
	raster := rasterx.NewDasher(pixelSize, pixelSize, scanner)
	icon.Draw(raster, 1.0)

	thresholdMonochrome(img)

	var out bytes.Buffer
	if err := png.Encode(&out, img); err != nil {
		return nil, fmt.Errorf("encode mana png %q: %w", key, err)
	}

	rendered := out.Bytes()
	l.mu.Lock()
	l.cache[cacheKey] = rendered
	l.mu.Unlock()

	return rendered, nil
}

func thresholdMonochrome(img *image.RGBA) {
	bounds := img.Bounds()
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			p := img.RGBAAt(x, y)
			if p.A == 0 {
				continue
			}

			luminance := int(p.R)*299 + int(p.G)*587 + int(p.B)*114
			if luminance >= 128000 {
				img.SetRGBA(x, y, color.RGBA{R: 255, G: 255, B: 255, A: p.A})
				continue
			}

			img.SetRGBA(x, y, color.RGBA{R: 0, G: 0, B: 0, A: p.A})
		}
	}
}

// SymbolAssetName converts a mana token (e.g. "W", "2/W") to its SVG asset filename key.
func SymbolAssetName(token string) string { return symbolAssetName(token) }

func symbolAssetName(token string) string {
	token = strings.ToUpper(strings.TrimSpace(token))
	replacer := strings.NewReplacer(
		"/", "",
		"½", "HALF",
		"∞", "INFINITY",
	)
	token = replacer.Replace(token)
	return token
}
