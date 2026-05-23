package render

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
	"strings"

	"github.com/rs/zerolog/log"
	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

const mmPerInch = 25.4

type vertAlign int

const (
	valignCenter vertAlign = iota
	valignBottom
)

// ImageRenderer renders 60×30 mm labels to PNG using the same layout as LabelRenderer.
type ImageRenderer struct {
	boldFont   *opentype.Font
	italicFont *opentype.Font
}

func NewImageRenderer() (*ImageRenderer, error) {
	bold, err := opentype.Parse(belerenBoldTTF)
	if err != nil {
		return nil, fmt.Errorf("parse beleren bold: %w", err)
	}
	italic, err := opentype.Parse(belerenSmallCapsItalicTTF)
	if err != nil {
		return nil, fmt.Errorf("parse beleren italic: %w", err)
	}
	return &ImageRenderer{boldFont: bold, italicFont: italic}, nil
}

// RenderPNG renders the label at the given DPI.
// Use 203 for thermal-print resolution, 406+ for a crisper web preview.
func (r *ImageRenderer) RenderPNG(data LabelData, dpi float64) ([]byte, error) {
	log.Debug().
		Str("title", data.Title).
		Str("subtitle", data.Subtitle).
		Strs("colors", data.Colors).
		Float64("dpi", dpi).
		Msg("render PNG start")

	px := func(mm float64) int { return int(math.Round(mm / mmPerInch * dpi)) }

	imgW := px(labelWidthMM)
	imgH := px(labelHeightMM)
	margin := px(labelMargin)

	log.Debug().
		Int("width_px", imgW).
		Int("height_px", imgH).
		Int("margin_px", margin).
		Msg("canvas dimensions")

	img := image.NewRGBA(image.Rect(0, 0, imgW, imgH))
	draw.Draw(img, img.Bounds(), image.White, image.Point{}, draw.Src)

	contentW := imgW - 2*margin
	contentH := imgH - 2*margin

	hasMana := len(data.Colors) > 0
	hasSubtitle := data.Subtitle != ""

	manaRowH := 0
	if hasMana {
		manaRowH = px(manaSymbolSize)
	}

	textAreaH := contentH - manaRowH
	if hasMana {
		textAreaH -= px(manaBottomPad) + px(textManaGap)
	}

	titleH := textAreaH
	subtitleH := 0
	if hasSubtitle {
		subtitleH = int(float64(textAreaH) * 0.35)
		titleH = textAreaH - subtitleH
	}

	log.Debug().
		Bool("has_subtitle", hasSubtitle).
		Bool("has_mana", hasMana).
		Int("title_h_px", titleH).
		Int("subtitle_h_px", subtitleH).
		Int("mana_row_h_px", manaRowH).
		Msg("layout computed")

	// Title — bottom-aligned when subtitle present so text sits closer to subtitle
	titleVAlign := valignCenter
	if hasSubtitle {
		titleVAlign = valignBottom
	}
	if err := r.drawText(img, data.Title, r.boldFont, dpi, 15.0, 7.0,
		margin, margin, contentW, titleH, titleVAlign, color.Black); err != nil {
		return nil, fmt.Errorf("draw title: %w", err)
	}

	// Subtitle
	if hasSubtitle {
		subtitleY := margin + titleH
		if err := r.drawText(img, data.Subtitle, r.italicFont, dpi, 9.0, 5.0,
			margin, subtitleY, contentW, subtitleH, valignCenter, color.Black); err != nil {
			return nil, fmt.Errorf("draw subtitle: %w", err)
		}
	}

	// Mana symbols — lifted manaBottomPad above content bottom
	if hasMana {
		symSize := px(manaSymbolSize)
		symGap := px(manaSymbolGap)
		totalW := len(data.Colors)*symSize + (len(data.Colors)-1)*symGap
		startX := margin + (contentW-totalW)/2
		manaY := imgH - margin - symSize - px(manaBottomPad)
		log.Debug().
			Int("sym_size_px", symSize).
			Int("sym_gap_px", symGap).
			Int("total_width_px", totalW).
			Int("start_x", startX).
			Int("mana_y", manaY).
			Str("colors", strings.Join(data.Colors, "")).
			Msg("mana row layout")
		for i, col := range data.Colors {
			x := startX + i*(symSize+symGap)
			symBytes, err := manaSymbols.renderPNG(col, symSize)
			if err != nil {
				log.Error().Err(err).Str("color", col).Msg("render mana symbol failed, using fallback")
				drawFallbackSymbol(img, x, manaY, symSize, col)
				continue
			}
			symImg, _, err := image.Decode(bytes.NewReader(symBytes))
			if err != nil {
				log.Error().Err(err).Str("color", col).Msg("decode mana symbol PNG failed, using fallback")
				drawFallbackSymbol(img, x, manaY, symSize, col)
				continue
			}
			dst := image.Rect(x, manaY, x+symSize, manaY+symSize)
			draw.Draw(img, dst, symImg, image.Point{}, draw.Over)
		}
	}

	var out bytes.Buffer
	if err := png.Encode(&out, img); err != nil {
		return nil, fmt.Errorf("encode png: %w", err)
	}
	result := injectDPI(out.Bytes(), dpi)
	log.Debug().
		Int("bytes", len(result)).
		Float64("dpi", dpi).
		Msg("PNG encoded")
	return result, nil
}

// injectDPI inserts a pHYs chunk into PNG bytes so CUPS can determine physical
// dimensions without needing fit-to-page. The pHYs chunk must appear after IHDR.
// IHDR is always at offset 8 (sig) + 25 (IHDR chunk) = 33.
func injectDPI(data []byte, dpi float64) []byte {
	pixelsPerMeter := uint32(math.Round(dpi * 1000.0 / 25.4))

	chunk := make([]byte, 4+4+9+4) // length(4) + type(4) + data(9) + crc(4)
	binary.BigEndian.PutUint32(chunk[0:4], 9)
	copy(chunk[4:8], "pHYs")
	binary.BigEndian.PutUint32(chunk[8:12], pixelsPerMeter)
	binary.BigEndian.PutUint32(chunk[12:16], pixelsPerMeter)
	chunk[16] = 1 // unit = metre
	crc := crc32.NewIEEE()
	crc.Write(chunk[4:17])
	binary.BigEndian.PutUint32(chunk[17:21], crc.Sum32())

	out := make([]byte, 0, len(data)+len(chunk))
	out = append(out, data[:33]...)
	out = append(out, chunk...)
	out = append(out, data[33:]...)
	return out
}

func (r *ImageRenderer) drawText(
	img *image.RGBA,
	text string,
	otFont *opentype.Font,
	dpi, maxPt, minPt float64,
	boxX, boxY, boxW, boxH int,
	valign vertAlign,
	col color.Color,
) error {
	if text == "" {
		return nil
	}

	// Find the largest point size where the text fits within boxW.
	pt := maxPt
	var face font.Face
	var advance fixed.Int26_6
	for ; pt >= minPt; pt -= 0.5 {
		f, err := opentype.NewFace(otFont, &opentype.FaceOptions{
			Size: pt,
			DPI:  dpi,
		})
		if err != nil {
			return fmt.Errorf("new font face at %.1fpt: %w", pt, err)
		}
		adv := measureText(f, text)
		if adv.Round() <= boxW {
			face = f
			advance = adv
			break
		}
		f.Close()
	}
	if face == nil {
		var err error
		face, err = opentype.NewFace(otFont, &opentype.FaceOptions{Size: minPt, DPI: dpi})
		if err != nil {
			return fmt.Errorf("new font face at min pt: %w", err)
		}
		advance = measureText(face, text)
	}
	defer face.Close()

	metrics := face.Metrics()
	textH := (metrics.Ascent + metrics.Descent).Round()

	x := boxX + (boxW-advance.Round())/2
	var y int
	switch valign {
	case valignBottom:
		y = boxY + boxH - metrics.Descent.Round()
	default: // valignCenter
		y = boxY + (boxH-textH)/2 + metrics.Ascent.Round()
	}

	d := font.Drawer{
		Dst:  img,
		Src:  image.NewUniform(col),
		Face: face,
		Dot:  fixed.P(x, y),
	}
	d.DrawString(text)
	return nil
}

func measureText(face font.Face, text string) fixed.Int26_6 {
	var adv fixed.Int26_6
	for i, r := range text {
		a, ok := face.GlyphAdvance(r)
		if ok {
			adv += a
		}
		if i > 0 {
			adv += face.Kern([]rune(text)[i-1], r)
		}
	}
	return adv
}

func drawFallbackSymbol(img *image.RGBA, x, y, size int, label string) {
	mid := size / 2
	r := mid - 1
	cx := x + mid
	cy := y + mid
	for dy := -r; dy <= r; dy++ {
		for dx := -r; dx <= r; dx++ {
			if dx*dx+dy*dy <= r*r {
				img.Set(cx+dx, cy+dy, color.RGBA{R: 200, G: 200, B: 200, A: 255})
			}
		}
	}
	_ = label
}
