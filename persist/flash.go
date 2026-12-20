//go:build tinygo

package persist

import "machine"

// FlashStore keeps the record in the first erase block of the flash data
// area that follows the firmware image.
type FlashStore struct{}

func (FlashStore) Load() ([]byte, error) {
	b := make([]byte, Size)
	if _, err := machine.Flash.ReadAt(b, 0); err != nil {
		return nil, err
	}
	return b, nil
}

func (FlashStore) Save(b []byte) error {
	if err := machine.Flash.EraseBlocks(0, 1); err != nil {
		return err
	}
	_, err := machine.Flash.WriteAt(b, 0)
	return err
}
