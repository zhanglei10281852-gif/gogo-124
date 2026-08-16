package quality

import (
	"strings"
	"testing"
)

// TestReportKeepsTheClothItReadFrom checks that a report can still be shown the cloth it read.
// Every fault this package finds is a place in the cloth, and a reader who is told that an end
// never interlaces will want to look at that end, so the report has to keep hold of what it read
// rather than leaving the caller to weave it again.
func TestReportKeepsTheClothItReadFrom(t *testing.T) {
	fabric := mustWeave(t, "floating-end")
	assessed := mustAssess(t, fabric, DefaultLimit)

	back := assessed.Cloth()
	if !back.Equal(fabric) {
		t.Fatalf("the report gave back a different cloth: %s", back.Describe())
	}
	if back.Ends != assessed.Ends || back.Picks != assessed.Picks {
		t.Fatalf("the report is %d by %d and the cloth it gave back is %d by %d",
			assessed.Ends, assessed.Picks, back.Ends, back.Picks)
	}

	histogram, err := assessed.Histogram()
	if err != nil {
		t.Fatalf("Histogram: %v", err)
	}
	covered := 0
	for length, count := range histogram {
		covered += length * count
	}
	if covered != 2*fabric.Cells() {
		t.Fatalf("the histogram covers %d cell(s) and the cloth has %d in each direction",
			covered, fabric.Cells())
	}
	// The end that never interlaces floats over the whole repeat, and the histogram holds it.
	if histogram[fabric.Picks] == 0 {
		t.Fatalf("Histogram = %v, and it holds no float as long as the repeat", histogram)
	}

	worst, drawn := "", ""
	float, line, err := assessed.Worst()
	if err != nil {
		t.Fatalf("Worst: %v", err)
	}
	worst, drawn = float.Describe(), line
	if float.Length != 8 || float.Along != "warp" {
		t.Fatalf("the worst float is %+v", float)
	}
	if drawn != "xxxxxxxx" {
		t.Fatalf("the worst float draws as %q", drawn)
	}
	if !strings.Contains(worst, "warp float of 8") {
		t.Fatalf("Worst = %q", worst)
	}

	explained := assessed.Explain()
	for _, fragment := range []string{
		"8 end(s) by 8 pick(s)", "weft faced", "firmness",
		"xx..xx..", "never interlace", "1 5",
	} {
		if !strings.Contains(explained, fragment) {
			t.Fatalf("Explain = %q, which is missing %q", explained, fragment)
		}
	}

	// A sound cloth answers the same way and says there is no fault.
	plain := mustAssess(t, mustWeave(t, "plain-weave"), DefaultLimit)
	if got := plain.Cloth(); got.Ends != 8 || got.Picks != 8 {
		t.Fatalf("the report gave back a cloth of %d by %d", got.Ends, got.Picks)
	}
	if got := plain.Explain(); !strings.Contains(got, "no fault found") {
		t.Fatalf("Explain = %q", got)
	}
	if _, _, err := plain.Worst(); err != nil {
		t.Fatalf("Worst: %v", err)
	}
}
