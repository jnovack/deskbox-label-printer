package mtg

import (
	"reflect"
	"testing"
)

func TestOrderColors(t *testing.T) {
	tests := []struct {
		name  string
		input []string
		want  []string
	}{
		// Single colors
		{"white only", []string{"W"}, []string{"W"}},
		{"blue only", []string{"U"}, []string{"U"}},
		{"black only", []string{"B"}, []string{"B"}},
		{"red only", []string{"R"}, []string{"R"}},
		{"green only", []string{"G"}, []string{"G"}},
		{"colorless only", []string{"C"}, []string{"C"}},

		// Guilds — canonical ordering
		{"azorius WU", []string{"W", "U"}, []string{"W", "U"}},
		{"azorius reversed", []string{"U", "W"}, []string{"W", "U"}},
		{"dimir UB", []string{"U", "B"}, []string{"U", "B"}},
		{"rakdos BR", []string{"B", "R"}, []string{"B", "R"}},
		{"rakdos reversed", []string{"R", "B"}, []string{"B", "R"}},
		{"gruul RG", []string{"R", "G"}, []string{"R", "G"}},
		{"selesnya GW", []string{"G", "W"}, []string{"G", "W"}},
		{"selesnya reversed", []string{"W", "G"}, []string{"G", "W"}},
		{"orzhov WB", []string{"W", "B"}, []string{"W", "B"}},
		{"izzet UR", []string{"U", "R"}, []string{"U", "R"}},
		{"golgari BG", []string{"B", "G"}, []string{"B", "G"}},
		{"boros RW", []string{"R", "W"}, []string{"R", "W"}},
		{"boros reversed", []string{"W", "R"}, []string{"R", "W"}},
		{"simic GU", []string{"G", "U"}, []string{"G", "U"}},

		// Shards/wedges
		{"esper WUB", []string{"W", "U", "B"}, []string{"W", "U", "B"}},
		{"grixis UBR", []string{"U", "B", "R"}, []string{"U", "B", "R"}},
		{"jund BRG", []string{"B", "R", "G"}, []string{"B", "R", "G"}},
		{"naya RGW", []string{"R", "G", "W"}, []string{"R", "G", "W"}},
		{"bant GWU", []string{"G", "W", "U"}, []string{"G", "W", "U"}},
		{"mardu RWB shuffled", []string{"W", "B", "R"}, []string{"R", "W", "B"}},
		{"jeskai URW shuffled", []string{"W", "U", "R"}, []string{"U", "R", "W"}},
		{"sultai BGU shuffled", []string{"U", "B", "G"}, []string{"B", "G", "U"}},
		{"abzan WBG shuffled", []string{"G", "W", "B"}, []string{"W", "B", "G"}},
		{"temur GUR shuffled", []string{"R", "U", "G"}, []string{"G", "U", "R"}},

		// 4-color — fallback WUBRG order
		{"4-color WUBR", []string{"W", "U", "B", "R"}, []string{"W", "U", "B", "R"}},
		{"4-color shuffled", []string{"G", "W", "U", "B"}, []string{"W", "U", "B", "G"}},

		// 5-color — fallback WUBRG order
		{"5-color", []string{"R", "G", "W", "B", "U"}, []string{"W", "U", "B", "R", "G"}},

		// Edge cases
		{"empty", []string{}, nil},
		{"nil", nil, nil},
		{"duplicates", []string{"R", "R", "B"}, []string{"B", "R"}},
		{"unknown dropped", []string{"X", "W", "Y"}, []string{"W"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := OrderColors(tt.input)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("OrderColors(%v) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}
