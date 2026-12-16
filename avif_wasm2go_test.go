//go:build wasm2go

package avif

import (
	"bytes"
	"errors"
	"testing"
)

func TestDecodeMaxMemory(t *testing.T) {
	tests := []struct {
		name    string
		max     uint64
		wantErr bool
	}{
		{"none", 0, false},
		{"generous", 1 << 30, false},
		{"below need", 8 << 20, true},
		{"below current", 1, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := DecodeAll(bytes.NewReader(testAvifAnim), Options{Limits: DecodeLimits{MaxMemory: tt.max}})
			if tt.wantErr && !errors.Is(err, ErrDecode) {
				t.Errorf("got %v, want ErrDecode", err)
			}

			if !tt.wantErr && err != nil {
				t.Errorf("got %v", err)
			}
		})
	}
}
