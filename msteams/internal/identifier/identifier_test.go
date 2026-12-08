package identifier_test

import (
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/internal/identifier"
)

func TestUnitIdentifierSyntaxKeepsOpaqueAndSegmentContractsDistinct(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		value                 string
		text, opaque, segment bool
	}{
		{"", false, false, false}, {"  ", false, false, false}, {"a\nb", false, false, false},
		{".", true, false, false}, {"..", true, false, false}, {`a\b`, true, false, false},
		{"a/b", true, true, false}, {" a ", true, true, true}, {"a%2Fb", true, true, true},
		{"雪", true, true, true}, {"a?b#c", true, true, true},
	} {
		if identifier.Text(tc.value) != tc.text || identifier.Opaque(tc.value) != tc.opaque || identifier.Segment(tc.value) != tc.segment {
			t.Fatalf("syntax changed for %q", tc.value)
		}
	}
	for _, value := range []string{"00000000-0000-4000-8000-000000000001", "ABCDEFAB-CDEF-ABCD-EFAB-CDEFABCDEFAB"} {
		if !identifier.UUID(value) {
			t.Fatal("UUID rejected")
		}
	}
	for _, value := range []string{"{00000000-0000-4000-8000-000000000001}", "00000000000040008000000000000001", " 00000000-0000-4000-8000-000000000001"} {
		if identifier.UUID(value) {
			t.Fatal("noncanonical UUID accepted")
		}
	}
}
