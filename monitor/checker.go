// Package monitor implements HTTP endpoint monitoring with concurrent checks
// and status change alerting.
package monitor

import (
	"crypto/tls"
	"fmt"
	"net/http"
	"time"
)

// Result holds the outcome of a single HTTP health check.
type Result struct {
	// Name is the human-readable endpoint label.
	Name string

	// URL is the checked address.
	URL string

	// StatusCode is the HTTP response status code, or 0 on connection error.
	StatusCode int

	// ResponseTime is how long the request took.
	ResponseTime time.Duration

	// Healthy is true when the status code matches the expected value.
	Healthy bool

	// Error contains the error message if the check failed at the network level.
	Error string

	// Timestamp is when the check was performed.
	Timestamp time.Time
}

// Check performs a single HTTP health check against the given URL.
// It returns a Result indicating whether the endpoint is healthy.
func Check(name, url, method string, timeout time.Duration, expectStatus int) Result {
	result := Result{
		Name:      name,
		URL:       url,
		Timestamp: time.Now(),
	}

	client := &http.Client{
		Timeout: timeout,
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{
				InsecureSkipVerify: false,
			},
			DisableKeepAlives: true,
		},
		// Do not follow redirects automatically; treat the first response as the result.
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}

	req, err := http.NewRequest(method, url, nil)
	if err != nil {
		result.Error = fmt.Sprintf("invalid request: %v", err)
		return result
	}
	req.Header.Set("User-Agent", "go-httpmon/1.0")

	start := time.Now()
	resp, err := client.Do(req)
	result.ResponseTime = time.Since(start)

	if err != nil {
		result.Error = fmt.Sprintf("request failed: %v", err)
		return result
	}
	defer resp.Body.Close()

	result.StatusCode = resp.StatusCode
	result.Healthy = resp.StatusCode == expectStatus

	if !result.Healthy {
		result.Error = fmt.Sprintf("expected status %d, got %d", expectStatus, resp.StatusCode)
	}

	return result
}
