package store

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type Store struct {
	mu       sync.Mutex
	drafts   *os.File
	approved *os.File
}

func Open(dir string) (*Store, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("mkdir data dir: %w", err)
	}
	drafts, err := openAppend(filepath.Join(dir, "drafts.jsonl"))
	if err != nil {
		return nil, err
	}
	approved, err := openAppend(filepath.Join(dir, "approved.jsonl"))
	if err != nil {
		_ = drafts.Close()
		return nil, err
	}
	return &Store{drafts: drafts, approved: approved}, nil
}

func (s *Store) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	errD := s.drafts.Close()
	errA := s.approved.Close()
	if errD != nil {
		return errD
	}
	return errA
}

func (s *Store) AppendDraft(record map[string]any) error {
	return s.write(s.drafts, record)
}

func (s *Store) AppendApproved(record map[string]any) error {
	return s.write(s.approved, record)
}

func (s *Store) write(f *os.File, record map[string]any) error {
	envelope := make(map[string]any, len(record)+1)
	envelope["ts"] = time.Now().UTC().Format(time.RFC3339Nano)
	for k, v := range record {
		envelope[k] = v
	}
	line, err := json.Marshal(envelope)
	if err != nil {
		return fmt.Errorf("marshal jsonl: %w", err)
	}
	line = append(line, '\n')

	s.mu.Lock()
	defer s.mu.Unlock()
	if _, err := f.Write(line); err != nil {
		return fmt.Errorf("write jsonl: %w", err)
	}
	return nil
}

func openAppend(path string) (*os.File, error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", path, err)
	}
	return f, nil
}
