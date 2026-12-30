package snapshot

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

const (
	KindCreate = "create"
	KindEdit   = "edit"
	KindDelete = "delete"
)

// Change records a reversible file mutation.
type Change struct {
	ID         string    `json:"id"`
	Path       string    `json:"path"`
	AbsPath    string    `json:"abs_path"`
	Kind       string    `json:"kind"`
	Diff       string    `json:"diff"`
	Existed    bool      `json:"existed"`
	RolledBack bool      `json:"rolled_back"`
	CreatedAt  time.Time `json:"created_at"`
	before     []byte
}

type Store struct {
	mu      sync.Mutex
	dir     string
	changes []*Change
	index   map[string]*Change
}

func New(dir string) (*Store, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	s := &Store{dir: dir, index: map[string]*Change{}}
	_ = s.load()
	return s, nil
}

func (s *Store) Record(absPath, relPath, kind string, before []byte, existed bool, diff string) (*Change, error) {
	id, err := randomID()
	if err != nil {
		return nil, err
	}
	ch := &Change{
		ID:        id,
		Path:      relPath,
		AbsPath:   absPath,
		Kind:      kind,
		Diff:      diff,
		Existed:   existed,
		CreatedAt: time.Now().UTC(),
		before:    append([]byte(nil), before...),
	}
	if err := s.persist(ch); err != nil {
		return nil, err
	}
	s.mu.Lock()
	s.changes = append(s.changes, ch)
	s.index[ch.ID] = ch
	s.mu.Unlock()
	return ch, nil
}

func (s *Store) List() []Change {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]Change, 0, len(s.changes))
	for i := len(s.changes) - 1; i >= 0; i-- {
		c := *s.changes[i]
		c.before = nil
		out = append(out, c)
	}
	return out
}

func (s *Store) Get(id string) (*Change, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	ch, ok := s.index[id]
	if !ok {
		return nil, false
	}
	cp := *ch
	cp.before = append([]byte(nil), ch.before...)
	return &cp, true
}

// Rollback restores the previous file state.
func (s *Store) Rollback(id string) (*Change, error) {
	s.mu.Lock()
	ch, ok := s.index[id]
	if !ok {
		s.mu.Unlock()
		return nil, fmt.Errorf("change not found")
	}
	if ch.RolledBack {
		s.mu.Unlock()
		return nil, fmt.Errorf("already rolled back")
	}
	abs := ch.AbsPath
	existed := ch.Existed
	before := append([]byte(nil), ch.before...)
	s.mu.Unlock()

	if !existed {
		if err := os.Remove(abs); err != nil && !os.IsNotExist(err) {
			return nil, err
		}
	} else {
		if err := os.MkdirAll(filepath.Dir(abs), 0o755); err != nil {
			return nil, err
		}
		if err := os.WriteFile(abs, before, 0o644); err != nil {
			return nil, err
		}
	}

	s.mu.Lock()
	ch.RolledBack = true
	_ = s.persistLocked(ch)
	cp := *ch
	s.mu.Unlock()
	return &cp, nil
}

func (s *Store) persist(ch *Change) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.persistLocked(ch)
}

func (s *Store) persistLocked(ch *Change) error {
	dir := filepath.Join(s.dir, ch.ID)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	meta, err := json.MarshalIndent(ch, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "meta.json"), meta, 0o600); err != nil {
		return err
	}
	if ch.Existed {
		if err := os.WriteFile(filepath.Join(dir, "before"), ch.before, 0o600); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) load() error {
	entries, err := os.ReadDir(s.dir)
	if err != nil {
		return err
	}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		metaPath := filepath.Join(s.dir, e.Name(), "meta.json")
		data, err := os.ReadFile(metaPath)
		if err != nil {
			continue
		}
		var ch Change
		if err := json.Unmarshal(data, &ch); err != nil {
			continue
		}
		if ch.Existed {
			before, err := os.ReadFile(filepath.Join(s.dir, e.Name(), "before"))
			if err == nil {
				ch.before = before
			}
		}
		cp := ch
		s.changes = append(s.changes, &cp)
		s.index[cp.ID] = &cp
	}
	return nil
}

func randomID() (string, error) {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(b[:]), nil
}
