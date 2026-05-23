package render

import _ "embed"

//go:embed assets/fonts/Beleren2016-Bold.ttf
var belerenBoldTTF []byte

//go:embed assets/fonts/Beleren2016SmallCaps-BoldItalic.ttf
var belerenSmallCapsItalicTTF []byte

const (
	labelWidthMM  = 60.0
	labelHeightMM = 30.0

	labelMargin    = 1.5
	manaSymbolSize = 11.0
	manaSymbolGap  = 0.5 // tight enough that 5 symbols fit across 57mm content width
	manaBottomPad  = 1.0 // mm of padding below mana row
	textManaGap    = 0.5 // mm gap between text block and mana row
)

var manaSymbols = newManaSymbolLibrary()

// BelerenBoldTTF returns the embedded Beleren Bold TTF bytes.
func BelerenBoldTTF() ([]byte, error) { return belerenBoldTTF, nil }

// BelerenSmallCapsItalicTTF returns the embedded Beleren SmallCaps Italic TTF bytes.
func BelerenSmallCapsItalicTTF() ([]byte, error) { return belerenSmallCapsItalicTTF, nil }

// LabelData is the input to the PNG renderer.
type LabelData struct {
	Title    string
	Subtitle string
	Colors   []string // canonical display order from mtg.OrderColors
}
