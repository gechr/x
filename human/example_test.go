package human_test

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/gechr/x/human"
)

func ExampleFormatDuration() {
	fmt.Println(human.FormatDuration(90 * time.Second))
	fmt.Println(human.FormatDuration(2*time.Hour + 15*time.Minute))
	fmt.Println(human.FormatDuration(400 * 24 * time.Hour))
	fmt.Println(human.FormatDuration(50 * time.Millisecond))
	fmt.Println(human.FormatDuration(5200 * time.Millisecond))
	// Output:
	// 1m30s
	// 2h15m
	// 1y5w
	// 50ms
	// 5.2s
}

// ParseDuration is the inverse of [human.FormatDuration], accepting the y, w,
// d, h, m, s, ms, µs, and ns units that function emits.
func ExampleParseDuration() {
	d, _ := human.ParseDuration("2h15m")
	fmt.Println(d)
	d, _ = human.ParseDuration("1w2d")
	fmt.Println(d)
	d, _ = human.ParseDuration("-1m30s")
	fmt.Println(d)
	// Output:
	// 2h15m0s
	// 216h0m0s
	// -1m30s
}

// ContractHome leaves paths outside the home directory untouched.
func ExampleContractHome() {
	home, _ := os.UserHomeDir()
	fmt.Println(human.ContractHome(filepath.Join(home, "projects", "x")))
	fmt.Println(human.ContractHome("/etc/hosts"))
	// Output:
	// ~/projects/x
	// /etc/hosts
}

func ExampleFormatIECBytes() {
	fmt.Println(human.FormatIECBytes(512))
	fmt.Println(human.FormatIECBytes(1536))
	fmt.Println(human.FormatIECBytes(5 * human.GiB))
	// Output:
	// 512 B
	// 1.50 KiB
	// 5.00 GiB
}

func ExampleParseByteSize() {
	fmt.Printf("%.0f\n", human.ParseByteSize("1.5 GB"))
	fmt.Printf("%.0f\n", human.ParseByteSize("27.61 MiB"))
	// Output:
	// 1500000000
	// 28951183
}

func ExamplePluralize() {
	fmt.Println(human.Pluralize(1, "file", "files"))
	fmt.Println(human.Pluralize(3, "file", "files"))
	// Output:
	// 1 file
	// 3 files
}

func ExampleFormatNumberCompact() {
	fmt.Println(human.FormatNumberCompact(950))
	fmt.Println(human.FormatNumberCompact(1500))
	fmt.Println(human.FormatNumberCompact(999999))
	fmt.Println(human.FormatNumberCompact(3400000000))
	// Output:
	// 950
	// 1.5K
	// 1M
	// 3.4B
}

func ExampleFormatOrdinal() {
	fmt.Println(human.FormatOrdinal(1))
	fmt.Println(human.FormatOrdinal(22))
	fmt.Println(human.FormatOrdinal(113))
	// Output:
	// 1st
	// 22nd
	// 113th
}

func ExampleFormatRelativeTime() {
	fmt.Println(human.FormatRelativeTime(time.Now().Add(-30 * time.Second)))
	fmt.Println(human.FormatRelativeTime(time.Now().Add(-50 * time.Minute)))
	fmt.Println(human.FormatRelativeTime(time.Now().Add(-36 * time.Hour)))
	fmt.Println(human.FormatRelativeTime(time.Now().Add(14 * 24 * time.Hour)))
	// Output:
	// 30 seconds ago
	// 1 hour ago
	// 2 days ago
	// in 2 weeks
}

func ExampleWithNow() {
	now := time.Date(2024, time.June, 1, 12, 0, 0, 0, time.UTC)
	fmt.Println(human.FormatRelativeTime(now.Add(-3*time.Hour), human.WithNow(now)))
	// Output:
	// 3 hours ago
}

func ExampleWithNowThreshold() {
	now := time.Date(2024, time.June, 1, 12, 0, 0, 0, time.UTC)
	opts := []human.RelativeTimeOption{human.WithNow(now), human.WithNowThreshold(time.Minute)}
	fmt.Println(human.FormatRelativeTime(now.Add(-40*time.Second), opts...))
	fmt.Println(human.FormatRelativeTime(now.Add(-2*time.Minute), opts...))
	// Output:
	// now
	// 2 minutes ago
}

func ExampleWithCompact() {
	now := time.Date(2024, time.June, 1, 12, 0, 0, 0, time.UTC)
	opts := []human.RelativeTimeOption{human.WithNow(now), human.WithCompact()}
	fmt.Println(human.FormatRelativeTime(now.Add(-90*time.Minute), opts...))
	fmt.Println(human.FormatRelativeTime(now.Add(3*24*time.Hour), opts...))
	// Output:
	// 2h ago
	// in 3d
}

func ExampleWithCalendar() {
	now := time.Date(2024, time.June, 5, 8, 0, 0, 0, time.UTC)
	opts := []human.RelativeTimeOption{human.WithNow(now), human.WithCalendar()}
	fmt.Println(human.FormatRelativeTime(now.Add(-21*time.Hour), opts...))
	fmt.Println(human.FormatRelativeTime(now.Add(-29*time.Hour), opts...))
	fmt.Println(human.FormatRelativeTime(now.Add(-33*time.Hour), opts...))
	fmt.Println(human.FormatRelativeTime(now.Add(22*time.Hour), opts...))
	// Output:
	// 21 hours ago
	// yesterday
	// 2 days ago
	// tomorrow
}

func ExampleFormatNumber() {
	fmt.Println(human.FormatNumber(1234567, ","))
	fmt.Println(human.FormatNumber(1234567, "."))
	fmt.Println(human.FormatNumber(1234567, " "))
	fmt.Println(human.FormatNumber(-42, ","))
	// Output:
	// 1,234,567
	// 1.234.567
	// 1 234 567
	// -42
}

func ExampleFormatSIBytes() {
	fmt.Println(human.FormatSIBytes(512))
	fmt.Println(human.FormatSIBytes(1500))
	fmt.Println(human.FormatSIBytes(5 * human.GB))
	// Output:
	// 512 B
	// 1.50 KB
	// 5.00 GB
}

func ExamplePlural() {
	fmt.Println(human.Plural(1, "file", "files"))
	fmt.Println(human.Plural(3, "file", "files"))
	// Output:
	// file
	// files
}
