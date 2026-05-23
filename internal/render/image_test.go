package render_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/jnovack/deckbox-label-printer/internal/mtg"
	"github.com/jnovack/deckbox-label-printer/internal/render"
)

func TestRenderPNG_GoldenLabel(t *testing.T) {
	golden := filepath.Join("..", "..", "test", "fixtures", "test-label.png")
	want, err := os.ReadFile(golden)
	if err != nil {
		t.Fatalf("read golden file %s: %v", golden, err)
	}

	r, err := render.NewImageRenderer()
	if err != nil {
		t.Fatalf("new image renderer: %v", err)
	}

	data := render.LabelData{
		Title:    "Toph, Hardheaded Teacher",
		Subtitle: "This is how I show affection",
		Colors:   mtg.OrderColors([]string{"R", "G"}),
	}

	got, err := r.RenderPNG(data, 203)
	if err != nil {
		t.Fatalf("RenderPNG: %v", err)
	}

	if len(got) != len(want) {
		t.Errorf("PNG size mismatch: got %d bytes, want %d bytes", len(got), len(want))
		return
	}

	for i := range want {
		if got[i] != want[i] {
			t.Errorf("byte mismatch at offset %d (0x%x): got 0x%02x, want 0x%02x", i, i, got[i], want[i])
			return
		}
	}
}

// TestRenderPNG_UpdateGolden regenerates the golden file. Run with:
//
//	go test ./internal/render/ -run TestRenderPNG_UpdateGolden -update
func TestRenderPNG_UpdateGolden(t *testing.T) {
	if os.Getenv("UPDATE_GOLDEN") == "" {
		t.Skip("set UPDATE_GOLDEN=1 to regenerate golden file")
	}

	r, err := render.NewImageRenderer()
	if err != nil {
		t.Fatalf("new image renderer: %v", err)
	}

	data := render.LabelData{
		Title:    "Toph, Hardheaded Teacher",
		Subtitle: "This is how I show affection",
		Colors:   mtg.OrderColors([]string{"R", "G"}),
	}

	got, err := r.RenderPNG(data, 203)
	if err != nil {
		t.Fatalf("RenderPNG: %v", err)
	}

	golden := filepath.Join("..", "..", "test", "fixtures", "test-label.png")
	if err := os.WriteFile(golden, got, 0o644); err != nil {
		t.Fatalf("write golden file: %v", err)
	}
	t.Logf("updated golden file: %s (%d bytes)", golden, len(got))
}
