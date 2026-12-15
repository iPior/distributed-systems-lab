package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"log"
	"net/http"
	"net/url"
)

// Keep the work identical across replicas, even when CPU scheduling varies.
func computeRounds(rawQuery string) (int, bool) {
	const medium = 25000
	if rawQuery == "" {
		return medium, true
	}
	params, err := url.ParseQuery(rawQuery)
	if err != nil || len(params) != 1 || len(params["size"]) != 1 {
		return 0, false
	}
	switch params.Get("size") {
	case "small":
		return 5000, true
	case "medium":
		return medium, true
	case "large":
		return 125000, true
	default:
		return 0, false
	}
}

func hashChain(rounds int) [sha256.Size]byte {
	var digest [sha256.Size]byte
	for range rounds {
		digest = sha256.Sum256(digest[:])
	}
	return digest
}

func compute(w http.ResponseWriter, r *http.Request) {
	rounds, ok := computeRounds(r.URL.RawQuery)
	if !ok {
		http.Error(w, "expected only size=small, medium or large", http.StatusBadRequest)
		return
	}
	digest := hashChain(rounds)
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	if err := json.NewEncoder(w).Encode(map[string]any{
		"iterations": rounds,
		"digest":     hex.EncodeToString(digest[:]),
	}); err != nil {
		log.Printf("write compute response: %v", err)
	}
}
