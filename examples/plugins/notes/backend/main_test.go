package main

import (
	"encoding/json"
	"testing"
)

func TestDeletedLegacyIDCannotTargetReplacement(t *testing.T) {
	var req request
	req.Action = "write"
	req.State = json.RawMessage(`[{"id":17,"text":"old"}]`)
	req.Input.Op = "delete"
	req.Input.ID = 17
	persist := func() {
		t.Helper()
		out, err := run(req)
		if err != nil {
			t.Fatal(err)
		}
		req.State, err = json.Marshal(out["state"])
		if err != nil {
			t.Fatal(err)
		}
	}
	persist()
	req.Input.Op = "create"
	req.Input.Text = "new"
	persist()
	book, err := loadNotebook(req.State)
	if err != nil || len(book.Notes) != 1 || book.Notes[0].ID != 18 {
		t.Fatalf("replacement: %+v %v", book, err)
	}
	for _, op := range []string{"delete", "update"} {
		req.Input.Op = op
		if _, err := run(req); err == nil {
			t.Fatalf("stale %s accepted", op)
		}
	}
}
