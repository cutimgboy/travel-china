package importing

import "testing"

func TestParseOpeningPeriods(t *testing.T) {
	periods, ok := parseOpeningPeriods("周一至周日 11:00-14:00, 18:00-02:00")
	if !ok || len(periods) != 2 {
		t.Fatalf("parseOpeningPeriods() = %#v, %t", periods, ok)
	}
	if periods[0].ClosesNextDay || !periods[1].ClosesNextDay || periods[1].WeekdayScope != "all" {
		t.Fatalf("unexpected periods: %#v", periods)
	}
	if _, ok := parseOpeningPeriods("周一至周日 24:00-02:00"); ok {
		t.Fatal("24:00 must be rejected")
	}
}
