# go-httpmon

Fast, concurrent HTTP endpoint monitor for your terminal. Written in pure Go with zero external dependencies.

## Features

- Monitor multiple URLs concurrently with goroutines
- Color-coded terminal output (green = up, red = down)
- Response time tracking with min/avg/max statistics
- Alerts on status change (up to down, down to up)
- JSON config file support for complex setups
- One-shot mode with exit codes for CI/CD pipelines
- Configurable check interval, timeout, and expected status codes
- Uses only the Go standard library

## Installation

```bash
go install github.com/josedasilva11/go-httpmon@latest
```

Or build from source:

```bash
git clone https://github.com/josedasilva11/go-httpmon.git
cd go-httpmon
go build -o go-httpmon .
```

## Usage

### Monitor a single URL

```bash
go-httpmon https://example.com
```

### Monitor multiple URLs

```bash
go-httpmon https://example.com https://api.example.com https://status.example.com
```

### Custom interval and timeout

```bash
go-httpmon -i 5s -t 3s https://example.com
```

### Use a config file

```bash
go-httpmon -config endpoints.json
```

### CI/CD mode (check once and exit)

```bash
go-httpmon -once https://production.example.com
echo $?  # 0 = all up, 1 = something down
```

### Example output

```
 go-httpmon - HTTP Endpoint Monitor
 Monitoring 3 endpoint(s) every 10s
────────────────────────────────────────────────────────────

── Round 1 ─ 14:32:05 ──

  [GREEN] UP   https://example.com             23ms   [200]
  [GREEN] UP   https://api.example.com          45ms   [200]
  [RED] DOWN   https://bad.example.com         5001ms  request failed: context deadline exceeded

── Round 2 ─ 14:32:15 ──

  [GREEN] UP   https://example.com             19ms   [200]
  [GREEN] UP   https://api.example.com          38ms   [200]
  [RED] DOWN   https://bad.example.com         5002ms  request failed: context deadline exceeded

  *** ALERT: https://bad.example.com is now RECOVERED ***

── Round 3 ─ 14:32:25 ──

  [GREEN] UP   https://example.com             21ms   [200]
  [GREEN] UP   https://api.example.com          41ms   [200]
  [GREEN] UP   https://bad.example.com          52ms   [200]

────────────────────────────────────────────────────────────
 Summary
────────────────────────────────────────────────────────────

  https://example.com
    Uptime:   100.0% (3/3 checks)
    Latency:  avg=21ms  min=19ms  max=23ms

  https://api.example.com
    Uptime:   100.0% (3/3 checks)
    Latency:  avg=41ms  min=38ms  max=45ms

  https://bad.example.com
    Uptime:   33.3% (1/3 checks)
    Latency:  avg=1685ms  min=52ms  max=5002ms
```

## CLI Flags

| Flag | Shorthand | Default | Description |
|------|-----------|---------|-------------|
| `--config` | `-c` | | Path to JSON config file |
| `--interval` | `-i` | `10s` | Check interval (e.g. `5s`, `1m`) |
| `--timeout` | `-t` | `5s` | HTTP request timeout |
| `--method` | `-m` | `GET` | HTTP method (`GET`, `HEAD`, `POST`) |
| `--expect` | `-e` | `200` | Expected HTTP status code |
| `--once` | | `false` | Check once and exit (CI/CD mode) |
| `--version` | `-v` | | Print version and exit |

## Configuration File

Create a JSON file with your endpoints:

```json
{
  "interval": "15s",
  "timeout": "5s",
  "endpoints": [
    {
      "url": "https://example.com",
      "name": "Main Site"
    },
    {
      "url": "https://api.example.com/health",
      "name": "API Health",
      "method": "GET",
      "timeout": "3s",
      "expect_status": 200
    },
    {
      "url": "https://staging.example.com",
      "name": "Staging",
      "expect_status": 200
    }
  ]
}
```

Then run:

```bash
go-httpmon -c endpoints.json
```

## Exit Codes

| Code | Meaning |
|------|---------|
| `0` | All endpoints are healthy |
| `1` | One or more endpoints are down |

Use with CI/CD:

```bash
go-httpmon -once https://production.example.com || notify-team "Production is down!"
```

## License

MIT
