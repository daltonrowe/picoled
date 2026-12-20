// Package persist serialises the strip's configuration into a small
// checksummed record so it can be kept in flash across power cycles.
package persist

import (
	"errors"
	"hash/crc32"
	"math"
)

const (
	magic   = "PLED"
	version = 1
	// MaxName is the longest effect name stored.
	MaxName = 24
	// Size is the fixed record length in bytes (a multiple of 4 for flash
	// word programming).
	Size = 68
)

var (
	ErrNoRecord = errors.New("no saved config")
	ErrCorrupt  = errors.New("saved config corrupt")
	ErrVersion  = errors.New("saved config from another version")
	ErrNameLong = errors.New("effect name too long")
)

// Record is everything worth restoring at boot.
type Record struct {
	Effect  string
	Speed   float32
	Period  float32
	Color   [3]uint8
	Color2  [3]uint8
	Reverse bool
	Density float32
	Level   float32

	Brightness uint8
	Gamma      bool
	FadeMs     uint16
	Len        uint16

	RawTimeoutMs   uint32
	RawFallbackOff bool
	RawInterpolate bool
}

// Store is where a record lives. Implementations: flash on the board, a
// file in the simulator, memory in tests.
type Store interface {
	// Load returns the stored bytes (at least Size of them) or an error.
	Load() ([]byte, error)
	// Save replaces the stored bytes.
	Save([]byte) error
}

// Marshal encodes r into a Size byte record.
func (r *Record) Marshal() ([]byte, error) {
	if len(r.Effect) > MaxName {
		return nil, ErrNameLong
	}
	b := make([]byte, 0, Size)
	b = append(b, magic...)
	b = append(b, version)
	b = append(b, byte(len(r.Effect)))
	name := make([]byte, MaxName)
	copy(name, r.Effect)
	b = append(b, name...)
	b = putF32(b, r.Speed)
	b = putF32(b, r.Period)
	b = append(b, r.Color[0], r.Color[1], r.Color[2])
	b = append(b, r.Color2[0], r.Color2[1], r.Color2[2])
	var flags byte
	if r.Reverse {
		flags |= 1
	}
	if r.Gamma {
		flags |= 2
	}
	if r.RawFallbackOff {
		flags |= 4
	}
	if r.RawInterpolate {
		flags |= 8
	}
	b = append(b, flags)
	b = putF32(b, r.Density)
	b = putF32(b, r.Level)
	b = append(b, r.Brightness)
	b = putU16(b, r.FadeMs)
	b = putU16(b, r.Len)
	b = putU32(b, r.RawTimeoutMs)
	for len(b) < Size-4 {
		b = append(b, 0)
	}
	b = putU32(b, crc32.ChecksumIEEE(b))
	return b, nil
}

// Unmarshal decodes a record produced by Marshal.
func Unmarshal(b []byte) (Record, error) {
	var r Record
	if len(b) < Size {
		return r, ErrNoRecord
	}
	b = b[:Size]
	if string(b[:4]) != magic {
		return r, ErrNoRecord
	}
	if crc32.ChecksumIEEE(b[:Size-4]) != getU32(b[Size-4:]) {
		return r, ErrCorrupt
	}
	if b[4] != version {
		return r, ErrVersion
	}
	n := int(b[5])
	if n > MaxName {
		return r, ErrCorrupt
	}
	p := 6
	r.Effect = string(b[p : p+n])
	p += MaxName
	r.Speed = getF32(b[p:])
	p += 4
	r.Period = getF32(b[p:])
	p += 4
	copy(r.Color[:], b[p:p+3])
	p += 3
	copy(r.Color2[:], b[p:p+3])
	p += 3
	flags := b[p]
	p++
	r.Reverse = flags&1 != 0
	r.Gamma = flags&2 != 0
	r.RawFallbackOff = flags&4 != 0
	r.RawInterpolate = flags&8 != 0
	r.Density = getF32(b[p:])
	p += 4
	r.Level = getF32(b[p:])
	p += 4
	r.Brightness = b[p]
	p++
	r.FadeMs = getU16(b[p:])
	p += 2
	r.Len = getU16(b[p:])
	p += 2
	r.RawTimeoutMs = getU32(b[p:])
	return r, nil
}

// Load reads and decodes from s.
func Load(s Store) (Record, error) {
	b, err := s.Load()
	if err != nil {
		return Record{}, err
	}
	return Unmarshal(b)
}

// Save encodes r into s.
func Save(s Store, r *Record) error {
	b, err := r.Marshal()
	if err != nil {
		return err
	}
	return s.Save(b)
}

// Clear overwrites the stored record so Load reports ErrNoRecord.
func Clear(s Store) error {
	return s.Save(make([]byte, Size))
}

// MemStore keeps the record in memory.
type MemStore struct{ b []byte }

func (m *MemStore) Load() ([]byte, error) {
	if m.b == nil {
		return nil, ErrNoRecord
	}
	return m.b, nil
}

func (m *MemStore) Save(b []byte) error {
	m.b = append([]byte(nil), b...)
	return nil
}

func putU16(b []byte, v uint16) []byte { return append(b, byte(v), byte(v>>8)) }
func putU32(b []byte, v uint32) []byte {
	return append(b, byte(v), byte(v>>8), byte(v>>16), byte(v>>24))
}
func putF32(b []byte, v float32) []byte { return putU32(b, math.Float32bits(v)) }
func getU16(b []byte) uint16            { return uint16(b[0]) | uint16(b[1])<<8 }
func getU32(b []byte) uint32 {
	return uint32(b[0]) | uint32(b[1])<<8 | uint32(b[2])<<16 | uint32(b[3])<<24
}
func getF32(b []byte) float32 { return math.Float32frombits(getU32(b)) }
