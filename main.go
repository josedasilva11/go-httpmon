// go-httpmon is a CLI tool for monitoring HTTP endpoints concurrently.
//
// Usage:
//
//	go-httpmon [flags] [url...]
//	go-httpmon -config endpoints.json
//	go-httpmon https://example.com https://api.example.com
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/josedasilva11/go-httpmon/config"
	"github.com/josedasilva11/go-httpmon/monitor"
)

const version = "1.0.0"

func main() {
	os.Exit(run())
}

func run() int {
	// CLI flags
	var (
		configFile  string
		interval    time.Duration
		timeout     time.Duration
		method      string
		expectCode  int
		showVersion bool
		oneShot     bool
	)

	flag.StringVar(&configFile, "config", "", "path to JSON config file")
	flag.StringVar(&configFile, "c", "", "path to JSON config file (shorthand)")
	flag.DurationVar(&interval, "interval", 10*time.Second, "check interval (e.g. 5s, 1m)")
	flag.DurationVar(&interval, "i", 10*time.Second, "check interval (shorthand)")
	flag.DurationVar(&timeout, "timeout", 5*time.Second, "HTTP request timeout (e.g. 3s, 10s)")
	flag.DurationVar(&timeout, "t", 5*time.Second, "HTTP request timeout (shorthand)")
	flag.StringVar(&method, "method", "GET", "HTTP method (GET, HEAD, POST)")
	flag.StringVar(&method, "m", "GET", "HTTP method (shorthand)")
	flag.IntVar(&expectCode, "expect", 200, "expected HTTP status code")
	flag.IntVar(&expectCode, "e", 200, "expected HTTP status code (shorthand)")
	flag.BoolVar(&showVersion, "version", false, "print version and exit")
	flag.BoolVar(&showVersion, "v", false, "print version and exit (shorthand)")
	flag.BoolVar(&oneShot, "once", false, "check once and exit (useful for CI/CD)")

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: go-httpmon [flags] [url...]\n\n")
		fmt.Fprintf(os.Stderr, "Monitor HTTP endpoints and report their status.\n\n")
		fmt.Fprintf(os.Stderr, "Examples:\n")
		fmt.Fprintf(os.Stderr, "  go-httpmon https://example.com\n")
		fmt.Fprintf(os.Stderr, "  go-httpmon -i 5s https://api.example.com https://example.com\n")
		fmt.Fprintf(os.Stderr, "  go-httpmon -c endpoints.json\n")
		fmt.Fprintf(os.Stderr, "  go-httpmon -once https://example.com  # CI/CD mode\n\n")
		fmt.Fprintf(os.Stderr, "Flags:\n")
		flag.PrintDefaults()
	}

	flag.Parse()

	if showVersion {
		fmt.Printf("go-httpmon v%s\n", version)
		return 0
	}

	// Build endpoint list from either config file or CLI args.
	var endpoints []config.ParsedEndpoint

	if configFile != "" {
		cfg, err := config.Load(configFile)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return 1
		}

		parsed, err := config.ParseEndpoints(cfg, timeout)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return 1
		}
		endpoints = parsed

		// Override interval from config if not explicitly set on CLI.
		cfgInterval, err := config.ParseInterval(cfg, interval)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return 1
		}
		interval = cfgInterval
	} else {
		urls := flag.Args()
		if len(urls) == 0 {
			fmt.Fprintf(os.Stderr, "Error: provide at least one URL or use -config\n\n")
			flag.Usage()
			return 1
		}

		for _, u := range urls {
			// Add scheme if missing for convenience.
			if !strings.HasPrefix(u, "http://") && !strings.HasPrefix(u, "https://") {
				u = "https://" + u
			}
			endpoints = append(endpoints, config.ParsedEndpoint{
				URL:          u,
				Name:         u,
				Method:       strings.ToUpper(method),
				Timeout:      timeout,
				ExpectStatus: expectCode,
			})
		}
	}

	// Create and run the monitor.
	mon := monitor.New(endpoints, interval)

	if oneShot {
		// Run a single check round then exit.
		ctx, cancel := context.WithCancel(context.Background())
		// We'll cancel after the first round completes via a goroutine trick:
		// Run in a goroutine and cancel immediately after first round.
		go func() {
			// Give enough time for one round to complete.
			time.Sleep(100 * time.Millisecond)
			cancel()
		}()
		mon.Run(ctx)

		if mon.HasDown() {
			return 1
		}
		return 0
	}

	// Continuous monitoring mode - handle graceful shutdown.
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-sigCh
		fmt.Println("\n\nShutting down...")
		cancel()
	}()

	mon.Run(ctx)

	if mon.HasDown() {
		return 1
	}
	return 0
}
