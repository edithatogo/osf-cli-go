package repository

import (
	"bytes"
	"encoding/json"
	"math/rand"
	"reflect"
	"testing"
	"testing/quick"
)

func TestQualifiedIDGeneratedRoundTrip(t *testing.T) {
	const seed int64 = 0x4944454e54
	property := func(native string, zenodo bool) bool {
		id := QualifiedID{Provider: ProviderOSF, Kind: KindProject, NativeID: "synthetic:" + native}
		if zenodo {
			id.Provider, id.Kind = ProviderZenodo, KindRecord
		}
		key, err := id.Key()
		if err != nil {
			return false
		}
		got, err := ParseQualifiedID(key)
		if err != nil || got != id {
			return false
		}
		again, err := got.Key()
		return err == nil && again == key
	}
	if err := quick.Check(property, &quick.Config{MaxCount: 512, Rand: rand.New(rand.NewSource(seed))}); err != nil {
		t.Fatalf("qualified identity round trip (seed=%d): %v", seed, err)
	}
}

func TestNativeMetadataGeneratedIsolation(t *testing.T) {
	const seed int64 = 0x4e4154495645
	property := func(generated []byte) bool {
		original := append([]byte{0}, generated...)
		input := bytes.Clone(original)
		metadata, err := NewNativeMetadata("application/octet-stream", input)
		if err != nil {
			return false
		}
		input[0] ^= 0xff
		returned := metadata.Bytes()
		returned[len(returned)-1] ^= 0xff
		if !bytes.Equal(metadata.Bytes(), original) {
			return false
		}
		encoded, err := json.Marshal(metadata)
		if err != nil {
			return false
		}
		var restored NativeMetadata
		if err := json.Unmarshal(encoded, &restored); err != nil {
			return false
		}
		return restored.MediaType() == metadata.MediaType() && bytes.Equal(restored.Bytes(), original)
	}
	if err := quick.Check(property, &quick.Config{MaxCount: 512, Rand: rand.New(rand.NewSource(seed))}); err != nil {
		t.Fatalf("native metadata isolation (seed=%d): %v", seed, err)
	}
}

func TestNativeMetadataJSONFormattingMetamorphism(t *testing.T) {
	const seed int64 = 0x4a534f4e
	property := func(value string) bool {
		quoted, err := json.Marshal(value)
		if err != nil {
			return false
		}
		compact := append([]byte(`{"unknown":`), quoted...)
		compact = append(compact, []byte(`,"id":"9007199254740993"}`)...)
		var formatted bytes.Buffer
		if err := json.Indent(&formatted, compact, "", "  "); err != nil {
			return false
		}
		variants := [][]byte{compact, formatted.Bytes(), append(append([]byte(" \n"), compact...), '\t')}
		var first map[string]any
		for i, input := range variants {
			metadata, err := NewNativeMetadata("application/json", input)
			if err != nil || !bytes.Equal(metadata.Bytes(), input) {
				return false
			}
			var decoded map[string]any
			if err := json.Unmarshal(metadata.Bytes(), &decoded); err != nil {
				return false
			}
			if i == 0 {
				first = decoded
			} else if !reflect.DeepEqual(first, decoded) {
				return false
			}
		}
		return true
	}
	if err := quick.Check(property, &quick.Config{MaxCount: 256, Rand: rand.New(rand.NewSource(seed))}); err != nil {
		t.Fatalf("native JSON formatting relation (seed=%d): %v", seed, err)
	}
}
