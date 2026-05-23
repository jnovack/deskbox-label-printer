package mtg

import "sort"

// colorIndex maps each valid color to its WUBRG sort position.
var colorIndex = map[string]int{
	"W": 0, "U": 1, "B": 2, "R": 3, "G": 4, "C": 5,
}

// sortedToCanonical maps a WUBRG-sorted color key to its guild/shard display order.
// Keys are formed by sorting the input colors by their colorIndex, then joining.
var sortedToCanonical = map[string][]string{
	// 2-color guilds
	"WU": {"W", "U"}, // Azorius
	"WB": {"W", "B"}, // Orzhov
	"WR": {"R", "W"}, // Boros
	"WG": {"G", "W"}, // Selesnya
	"UB": {"U", "B"}, // Dimir
	"UR": {"U", "R"}, // Izzet
	"UG": {"G", "U"}, // Simic
	"BR": {"B", "R"}, // Rakdos
	"BG": {"B", "G"}, // Golgari
	"RG": {"R", "G"}, // Gruul
	// 3-color shards/wedges
	"WUB": {"W", "U", "B"}, // Esper
	"WUR": {"U", "R", "W"}, // Jeskai
	"WUG": {"G", "W", "U"}, // Bant
	"WBR": {"R", "W", "B"}, // Mardu
	"WBG": {"W", "B", "G"}, // Abzan
	"WRG": {"R", "G", "W"}, // Naya
	"UBR": {"U", "B", "R"}, // Grixis
	"UBG": {"B", "G", "U"}, // Sultai
	"URG": {"G", "U", "R"}, // Temur
	"BRG": {"B", "R", "G"}, // Jund
}

// OrderColors returns the input colors in canonical MTG guild/shard display order.
// Unknown colors are silently dropped. Duplicates are deduplicated.
// For 4-color, 5-color, colorless-only, or unrecognised combos, falls back to WUBRG order with C last.
func OrderColors(selected []string) []string {
	seen := make(map[string]bool, len(selected))
	valid := make([]string, 0, len(selected))
	for _, c := range selected {
		if _, ok := colorIndex[c]; ok && !seen[c] {
			seen[c] = true
			valid = append(valid, c)
		}
	}

	if len(valid) == 0 {
		return nil
	}

	sort.Slice(valid, func(i, j int) bool {
		return colorIndex[valid[i]] < colorIndex[valid[j]]
	})

	key := ""
	for _, c := range valid {
		key += c
	}

	if canonical, ok := sortedToCanonical[key]; ok {
		return canonical
	}

	return valid
}
