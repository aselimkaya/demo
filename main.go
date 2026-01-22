// main.go
package main

import (
	"encoding/json"
	"net/http"
)

type EventResponse struct {
	EventName    string `json:"event_name"`
	IsPremium    bool   `json:"is_premium"`
	XPMultiplier int    `json:"xp_multiplier"`
}

func eventHandler(w http.ResponseWriter, r *http.Request) {
	premium := r.URL.Query().Get("premium")
	isPremium := premium == "true"

	xpMultiplier := 2
	if isPremium {
		xpMultiplier = 5
	}

	response := EventResponse{
		EventName:    "Weekend XP Event",
		IsPremium:    isPremium,
		XPMultiplier: xpMultiplier,
	}

	w.Header().Set("Content-Type", "application/json")
	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	encoder.Encode(response)
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("ok"))
}

func main() {
	http.HandleFunc("/event", eventHandler)
	http.HandleFunc("/health", healthHandler)

	println("listening on :8080")
	http.ListenAndServe(":8080", nil)
}
