// Minimal historical writer for the v1 notes array wire format.
package main

import (
	"encoding/json"
	"os"
)

type note struct {
	ID   int    `json:"id"`
	Text string `json:"text"`
}

func main() {
	var req struct {
		Action string
		State  []note
		Input  struct{ Text string }
	}
	if err := json.NewDecoder(os.Stdin).Decode(&req); err != nil {
		os.Exit(1)
	}
	notes := req.State
	if notes == nil {
		notes = []note{}
	}
	result := map[string]any{}
	if req.Action == "write" {
		notes = append(notes, note{len(notes) + 1, req.Input.Text})
		result["state"] = notes
	}
	result["data"] = notes
	if err := json.NewEncoder(os.Stdout).Encode(result); err != nil {
		os.Exit(1)
	}
}
