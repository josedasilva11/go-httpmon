package monitor

import (
	"fmt"
	"strings"
	"time"
)

// ANSI color codes for terminal output.
const (
	colorReset  = "\033[0m"
	colorRed    = "\033[31m"
	colorGreen  = "\033[32m"
	colorYellow = "\033[33m"
	colorCyan   = "\033[36m"
	colorBold   = "\033[1m"
	colorDim    = "\033[2m"
)

// StatusChange represents a transition from one health state to another.
type StatusChange struct {
	Name     string
	URL      string
	WasUp    bool
	IsUp     bool
	Duration time.Duration
}

// PrintHeader prints the startup banner.
func PrintHeader(endpoints int, interval time.Duration) {
	fmt.Println()
	fmt.Printf("%s%s go-httpmon%s - HTTP Endpoint Monitor%s\n", colorBold, colorCyan, colorReset+colorCyan, colorReset)
	fmt.Printf("%s Monitoring %d endpoint(s) every %s%s\n", colorDim, endpoints, interval, colorReset)
	fmt.Println(strings.Repeat("─", 60))
	fmt.Println()
}

// PrintResult displays a single check result with color coding.
func PrintResult(r Result) {
	status := fmt.Sprintf("%s%s ✓ UP %s", colorBold, colorGreen, colorReset)
	if !r.Healthy {
		status = fmt.Sprintf("%s%s ✗ DOWN%s", colorBold, colorRed, colorReset)
	}

	latency := formatDuration(r.ResponseTime)

	fmt.Printf("  %s  %-30s  %s%s%s",
		status,
		truncate(r.Name, 30),
		colorDim,
		latency,
		colorReset,
	)

	if r.StatusCode > 0 {
		fmt.Printf("  [%d]", r.StatusCode)
	}

	if !r.Healthy && r.Error != "" {
		fmt.Printf("  %s%s%s", colorRed, r.Error, colorReset)
	}

	fmt.Println()
}

// PrintStatusChange displays an alert when an endpoint changes state.
func PrintStatusChange(sc StatusChange) {
	var arrow, color string
	if sc.IsUp {
		arrow = "▲ RECOVERED"
		color = colorGreen
	} else {
		arrow = "▼ DOWN"
		color = colorRed
	}

	fmt.Printf("\n  %s%s%s *** ALERT: %s is now %s%s ***%s\n\n",
		colorBold, color, "",
		sc.Name,
		arrow,
		color,
		colorReset,
	)
}

// PrintRoundSeparator prints a visual separator between check rounds.
func PrintRoundSeparator(round int, t time.Time) {
	fmt.Printf("\n%s── Round %d ─ %s ──%s\n\n",
		colorDim,
		round,
		t.Format("15:04:05"),
		colorReset,
	)
}

// Stats holds aggregate statistics for an endpoint.
type Stats struct {
	Name         string
	TotalChecks  int
	UpCount      int
	DownCount    int
	AvgResponse  time.Duration
	MinResponse  time.Duration
	MaxResponse  time.Duration
	TotalLatency time.Duration
}

// PrintSummary displays final statistics for all monitored endpoints.
func PrintSummary(stats map[string]*Stats) {
	fmt.Println()
	fmt.Println(strings.Repeat("─", 60))
	fmt.Printf("%s%s Summary%s\n", colorBold, colorCyan, colorReset)
	fmt.Println(strings.Repeat("─", 60))

	for _, s := range stats {
		if s.TotalChecks == 0 {
			continue
		}

		upPct := float64(s.UpCount) / float64(s.TotalChecks) * 100
		avg := s.TotalLatency / time.Duration(s.TotalChecks)

		color := colorGreen
		if upPct < 100 {
			color = colorYellow
		}
		if upPct < 50 {
			color = colorRed
		}

		fmt.Printf("\n  %s%s%s\n", colorBold, s.Name, colorReset)
		fmt.Printf("    Uptime:   %s%.1f%%%s (%d/%d checks)\n", color, upPct, colorReset, s.UpCount, s.TotalChecks)
		fmt.Printf("    Latency:  avg=%s  min=%s  max=%s\n",
			formatDuration(avg),
			formatDuration(s.MinResponse),
			formatDuration(s.MaxResponse),
		)
	}

	fmt.Println()
	fmt.Println(strings.Repeat("─", 60))
}

// formatDuration formats a duration in a human-friendly way.
func formatDuration(d time.Duration) string {
	switch {
	case d < time.Millisecond:
		return fmt.Sprintf("%.0fus", float64(d.Microseconds()))
	case d < time.Second:
		return fmt.Sprintf("%dms", d.Milliseconds())
	default:
		return fmt.Sprintf("%.2fs", d.Seconds())
	}
}

// truncate shortens a string to maxLen, appending "..." if truncated.
func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	if maxLen <= 3 {
		return s[:maxLen]
	}
	return s[:maxLen-3] + "..."
}
