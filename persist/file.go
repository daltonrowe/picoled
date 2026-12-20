//go:build !tinygo

package persist

import "os"

// FileStore keeps the record in a file; used by the host simulator.
type FileStore struct{ Path string }

func (f FileStore) Load() ([]byte, error) {
	b, err := os.ReadFile(f.Path)
	if err != nil {
		return nil, ErrNoRecord
	}
	return b, nil
}

func (f FileStore) Save(b []byte) error {
	return os.WriteFile(f.Path, b, 0o644)
}
