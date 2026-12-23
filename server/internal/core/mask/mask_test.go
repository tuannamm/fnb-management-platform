package mask

import (
	"strings"
	"testing"
)

func TestTC0_16_BR510_PhoneKeepsOnlyTheLastFourDigits(t *testing.T) {
	for _, value := range []string{"0912346789", "+84912346789", "56789"} {
		if got := Phone(value); got != "******6789" {
			t.Errorf("Phone(%q) = %q, want ******6789", value, got)
		}
	}
	for _, value := range []string{"6789", "789", "9"} {
		if got := Phone(value); strings.ContainsAny(got, "0123456789") {
			t.Errorf("Phone(%q) = %q, want no digit at all", value, got)
		}
	}
}
