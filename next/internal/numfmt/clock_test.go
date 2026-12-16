package numfmt

import "testing"

func TestTimesAreShownAsTimes(t *testing.T) {
	codes := map[int]string{164: "h:mm;@", 165: `h"時"mm"分"`, 166: "m", 167: "[h]:mm", 168: "yyyy/m/d h:mm", 169: "mmm"}
	for _, c := range []struct {
		value string
		id    int
		want  string
	}{
		{"0", 20, "0:00"}, {"0.29166666666666702", 20, "7:00"}, {"0.875", 18, "9:00 PM"}, {"0", 18, "12:00 AM"}, {"1.5", 21, "12:00:00"},
		{"0.52083333333333304", 164, "12:30"}, {"0.375", 165, "9時00分"}, {"1.5", 167, "36:00"},
		{"0.5", 166, ""}, {"45000.5", 168, ""}, {"0.5", 169, ""}, {"-0.5", 20, ""},
	} {
		if got, _ := Shown(c.value, c.id, codes); got != c.want {
			t.Errorf("%s under %d: %q, want %q", c.value, c.id, got, c.want)
		}
	}
}
