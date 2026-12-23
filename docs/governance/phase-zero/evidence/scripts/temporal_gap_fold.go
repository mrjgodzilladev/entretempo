package main

import (
	"fmt"
	"time"
)

func main() {
	ny, _ := time.LoadLocation("America/New_York")
	lis, _ := time.LoadLocation("Europe/Lisbon")
	ktm, _ := time.LoadLocation("Asia/Kathmandu")

	fmt.Println("== gap: New York 2026-03-08 02:30 (does not exist) ==")
	t := time.Date(2026, 3, 8, 2, 30, 0, 0, ny)
	fmt.Println("go normalizes to:", t.Format(time.RFC3339), "utc:", t.UTC().Format(time.RFC3339))

	fmt.Println("== fold: New York 2026-11-01 01:30 (ambiguous) ==")
	t2 := time.Date(2026, 11, 1, 1, 30, 0, 0, ny)
	fmt.Println("go picks:", t2.Format(time.RFC3339), "utc:", t2.UTC().Format(time.RFC3339))

	fmt.Println("== gap: Lisbon 2026-03-29 01:30 (does not exist) ==")
	t3 := time.Date(2026, 3, 29, 1, 30, 0, 0, lis)
	fmt.Println("go normalizes to:", t3.Format(time.RFC3339), "utc:", t3.UTC().Format(time.RFC3339))

	fmt.Println("== fractional offset ==")
	fmt.Println("kathmandu:", time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC).In(ktm).Format(time.RFC3339))
}
