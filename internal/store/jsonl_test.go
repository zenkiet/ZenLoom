package store

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func TestAppendDraftAndApproved(t *testing.T) {
	dir := t.TempDir()
	s, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	if err := s.AppendDraft(map[string]any{"draft_id": "d1", "v": 1}); err != nil {
		t.Fatal(err)
	}
	if err := s.AppendApproved(map[string]any{"draft_id": "d1", "v": 2}); err != nil {
		t.Fatal(err)
	}

	got := readJSONL(t, filepath.Join(dir, "drafts.jsonl"))
	if len(got) != 1 || got[0]["draft_id"] != "d1" {
		t.Fatalf("drafts: %v", got)
	}
	got = readJSONL(t, filepath.Join(dir, "approved.jsonl"))
	if len(got) != 1 || got[0]["draft_id"] != "d1" {
		t.Fatalf("approved: %v", got)
	}
}

func TestAppendConcurrent(t *testing.T) {
	dir := t.TempDir()
	s, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			_ = s.AppendDraft(map[string]any{"i": i})
		}(i)
	}
	wg.Wait()

	if rows := readJSONL(t, filepath.Join(dir, "drafts.jsonl")); len(rows) != 50 {
		t.Fatalf("want 50 rows, got %d", len(rows))
	}
}

func readJSONL(t *testing.T, path string) []map[string]any {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []map[string]any
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		var row map[string]any
		if err := json.Unmarshal(sc.Bytes(), &row); err != nil {
			t.Fatal(err)
		}
		rows = append(rows, row)
	}
	return rows
}
