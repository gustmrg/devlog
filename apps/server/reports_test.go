package main

import (
	"testing"
	"time"
)

func TestSplitAcrossMidnightPreservesRoundedAmount(t *testing.T) {
	zone, e := time.LoadLocation("America/Sao_Paulo")
	if e != nil {
		t.Fatal(e)
	}
	parts := slicesByDay(segment{Start: "2026-11-20T02:59:00.000000000Z", End: "2026-11-20T03:01:00.000000000Z", Billable: true, Rate: 30}, zone)
	if len(parts) != 2 || parts[0].Day != "2026-11-19" || parts[1].Day != "2026-11-20" || parts[0].Minutes != 1 || parts[1].Minutes != 1 || parts[0].Amount+parts[1].Amount != 1 {
		t.Fatal(parts)
	}
}
