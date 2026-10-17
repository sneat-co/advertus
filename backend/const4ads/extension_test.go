package const4ads

import "testing"

func TestExtensionID(t *testing.T) {
	if ExtensionID != "advertus" {
		t.Fatalf("expected ExtensionID 'advertus', got %q", ExtensionID)
	}
}
