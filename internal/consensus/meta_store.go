package consensus

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

// PersistentMeta holds durable consensus state that must survive node restarts.
type PersistentMeta struct {
	CurrentTerm uint64 `json:"current_term"`
	VotedFor    string `json:"voted_for"`
}

// MetaStore provides crash-safe atomic persistence via write-temp -> fsync -> rename.
type MetaStore struct {
	mu       sync.Mutex
	filePath string
}

// NewMetaStore creates a MetaStore backed by the specified file path.
func NewMetaStore(filePath string) *MetaStore {
	return &MetaStore{
		filePath: filePath,
	}
}

// Save atomically persists metadata to disk.
func (m *MetaStore) Save(meta PersistentMeta) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	data, err := json.MarshalIndent(meta, "", "  ")
	if err != nil {
		return fmt.Errorf("metastore: marshal failed: %w", err)
	}

	dir := filepath.Dir(m.filePath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("metastore: mkdir failed: %w", err)
	}

	tmpFile, err := os.CreateTemp(dir, "meta-*.tmp")
	if err != nil {
		return fmt.Errorf("metastore: create temp failed: %w", err)
	}
	tmpName := tmpFile.Name()

	cleanup := func() {
		_ = tmpFile.Close()
		_ = os.Remove(tmpName)
	}

	if _, err := tmpFile.Write(data); err != nil {
		cleanup()
		return fmt.Errorf("metastore: write temp failed: %w", err)
	}

	if err := tmpFile.Sync(); err != nil {
		cleanup()
		return fmt.Errorf("metastore: fsync failed: %w", err)
	}

	if err := tmpFile.Close(); err != nil {
		_ = os.Remove(tmpName)
		return fmt.Errorf("metastore: close temp failed: %w", err)
	}

	if err := os.Rename(tmpName, m.filePath); err != nil {
		_ = os.Remove(tmpName)
		return fmt.Errorf("metastore: atomic rename failed: %w", err)
	}

	return nil
}

// Load reads the persisted metadata from disk. Returns zero-value struct if file does not exist yet.
func (m *MetaStore) Load() (PersistentMeta, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	data, err := os.ReadFile(m.filePath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return PersistentMeta{}, nil
		}
		return PersistentMeta{}, fmt.Errorf("metastore: read failed: %w", err)
	}

	var meta PersistentMeta
	if err := json.Unmarshal(data, &meta); err != nil {
		return PersistentMeta{}, fmt.Errorf("metastore: unmarshal failed: %w", err)
	}

	return meta, nil
}
