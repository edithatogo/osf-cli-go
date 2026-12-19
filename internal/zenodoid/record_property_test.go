package zenodoid

import (
	"math/rand"
	"strconv"
	"strings"
	"testing"
	"testing/quick"
)

// These fixed seeds make every generated failure replayable by ordinary tests.
// The relations come from the public identity contract, not a second parser.
func TestParseRecordRepresentationsProperty(t *testing.T) {
	const seed int64 = 0x5e4f444f
	property := func(number uint64, padding uint8) bool {
		id := strings.Repeat("0", int(padding%4)) + strconv.FormatUint(number, 10)
		for _, representation := range []string{
			id,
			"zenodo:record:" + id,
			"https://zenodo.org/records/" + id,
			"https://sandbox.zenodo.org/records/" + id + "/",
			"https://ZENODO.ORG/records/" + id,
		} {
			for _, surrounding := range []string{"", " \t\n"} {
				got, err := ParseRecord(surrounding + representation + surrounding)
				if err != nil || got != id {
					return false
				}
				// Canonicalization is idempotent and preserves all decimal digits.
				again, err := ParseRecord(got)
				if err != nil || again != id {
					return false
				}
			}
		}
		return true
	}
	if err := quick.Check(property, &quick.Config{MaxCount: 512, Rand: rand.New(rand.NewSource(seed))}); err != nil {
		t.Fatalf("record representation property (seed=%d): %v", seed, err)
	}
}

func TestParseRecordRejectsChangedIdentityProperty(t *testing.T) {
	const seed int64 = 0x424f554e44
	property := func(number uint64) bool {
		id := strconv.FormatUint(number, 10)
		for _, changed := range []string{
			"zenodo:deposition:" + id,
			"zenodo:file:" + id,
			"osf:project:" + id,
			"http://zenodo.org/records/" + id,
			"https://example.org/records/" + id,
			"https://zenodo.org:443/records/" + id,
			"https://user@zenodo.org/records/" + id,
			"https://zenodo.org/records/" + id + "?view=1",
			"https://zenodo.org/records/" + id + "#file",
			"https://zenodo.org/deposits/" + id,
			"https://zenodo.org/records/" + id + "/files",
		} {
			if _, err := ParseRecord(changed); err == nil {
				return false
			}
		}
		return true
	}
	if err := quick.Check(property, &quick.Config{MaxCount: 256, Rand: rand.New(rand.NewSource(seed))}); err != nil {
		t.Fatalf("changed identity property (seed=%d): %v", seed, err)
	}
}

func TestParseRecordDecimalBoundaryMetamorphisms(t *testing.T) {
	// Explicit edge digits complement generated uint64 values. Removing one
	// digit from a nonempty decimal identifier cannot make the rest non-decimal;
	// adding a non-decimal character must never be silently normalized away.
	for _, id := range []string{"0", "9", "00", "09", "90", "99", strings.Repeat("9", 80)} {
		t.Run(id, func(t *testing.T) {
			for n := 1; n <= len(id); n++ {
				got, err := ParseRecord(id[:n])
				if err != nil || got != id[:n] {
					t.Fatalf("decimal prefix %q = %q, %v", id[:n], got, err)
				}
			}
			for _, separator := range []string{"/", ":", "?", "#", " ", "\\", "+", "-", "a", "９", "٠"} {
				changed := id + separator + id
				if _, err := ParseRecord(changed); err == nil {
					t.Fatalf("accepted non-decimal identity %q", changed)
				}
			}
		})
	}
}
