
.PHONY: png
png:
	go run cmd/deckbox-label-printer/main.go --title "Toph, Hardheaded Teacher" --subtitle "This is how I show affection" --mana rg --png > label.png

.PHONY: print
print:
	go run cmd/deckbox-label-printer/main.go --title "Toph, Hardheaded Teacher" --subtitle "This is how I show affection" --mana rg --print
