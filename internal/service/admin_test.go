package service

import "testing"

func TestReportPeriodIncludesWholeLastDay(t *testing.T) {
	p, err := ParseReportPeriod("2026-12-01", "2026-12-13")
	if err != nil || p.Start != "2026-12-01 00:00:00" || p.Until != "2026-12-14 00:00:00" {
		t.Fatalf("invalid period: %+v, %v", p, err)
	}
	for _, dates := range [][2]string{{"2026-12-14", "2026-12-13"}, {"2026-02-30", ""}, {"", "not-a-date"}} {
		if _, err := ParseReportPeriod(dates[0], dates[1]); err == nil {
			t.Fatalf("accepted invalid dates: %v", dates)
		}
	}
}
