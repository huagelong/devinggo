package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

type note struct {
	ID   int    `json:"id"`
	Text string `json:"text"`
}
type notebook struct {
	Notes  []note `json:"notes"`
	LastID int    `json:"lastId"`
}

func loadNotebook(raw json.RawMessage) (notebook, error) {
	book := notebook{Notes: []note{}}
	if len(raw) == 0 || string(raw) == "null" {
		return book, nil
	}
	if raw[0] != '[' {
		err := json.Unmarshal(raw, &book)
		return book, err
	}
	// Version 1 persisted only the notes array.
	if err := json.Unmarshal(raw, &book.Notes); err != nil {
		return book, err
	}
	for _, n := range book.Notes {
		if n.ID > book.LastID {
			book.LastID = n.ID
		}
	}
	return book, nil
}

type request struct {
	Action string          `json:"action"`
	State  json.RawMessage `json:"state"`
	Input  struct {
		Op   string `json:"op"`
		ID   int    `json:"id"`
		Text string `json:"text"`
	} `json:"input"`
}

func run(req request) (map[string]any, error) {
	book, err := loadNotebook(req.State)
	if err != nil {
		return nil, err
	}
	notes := book.Notes
	switch req.Action {
	case "probe", "read":
		return map[string]any{"data": notes}, nil
	case "write":
	default:
		return nil, fmt.Errorf("unknown action")
	}
	input := req.Input
	text := strings.TrimSpace(input.Text)
	if input.Op != "delete" && (text == "" || len(text) > 4096) {
		return nil, fmt.Errorf("empty or oversized note")
	}
	switch input.Op {
	case "create":
		book.LastID++
		notes = append(notes, note{book.LastID, text})
	case "update", "delete":
		found := false
		for i, n := range notes {
			if n.ID == input.ID {
				found = true
				if input.Op == "delete" {
					notes = append(notes[:i], notes[i+1:]...)
				} else {
					notes[i].Text = text
				}
				break
			}
		}
		if !found {
			return nil, fmt.Errorf("unknown note")
		}
	default:
		return nil, fmt.Errorf("unknown operation")
	}
	book.Notes = notes
	return map[string]any{"data": notes, "state": book}, nil
}
func main() {
	var req request
	if err := json.NewDecoder(os.Stdin).Decode(&req); err != nil {
		os.Exit(1)
	}
	result, err := run(req)
	if err != nil {
		result = map[string]any{"error": err.Error()}
	}
	_ = json.NewEncoder(os.Stdout).Encode(result)
}
