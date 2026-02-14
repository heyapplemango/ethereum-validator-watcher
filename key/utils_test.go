package key

import "testing"

func TestExtractProvider(t *testing.T) {
	testCases := []struct {
		nodeID   string
		expected string
	}{
		{"etherfi-obol_1", "etherfi-obol"},
		{"lido_09", "lido"},
		{"mantle-testnode_5", "mantle-testnode"},
		{"single", "single"},
		{"", ""},
		{"a_b_c", "a"},
	}

	for _, tc := range testCases {
		t.Run(tc.nodeID, func(t *testing.T) {
			result := ExtractProvider(tc.nodeID)
			if result != tc.expected {
				t.Errorf("ExtractProvider(%s) = %s, want %s", tc.nodeID, result, tc.expected)
			}
		})
	}
}
