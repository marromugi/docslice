package sheetsvg

import "testing"

func TestANumberIsShownToTenDigits(t *testing.T) {
	if got := shownNumber("45000.123456789012"); got != "45000.12346" {
		t.Errorf("got %s", got)
	}
}
