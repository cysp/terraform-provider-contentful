package util

import (
	"crypto/rand"
	"math"
	"math/big"
	"net/http"
	"strconv"
	"time"

	"github.com/hashicorp/go-retryablehttp"
)

const (
	rateLimitPostResetFloor             = 100 * time.Millisecond
	rateLimitContentionWindowBase       = 500 * time.Millisecond
	rateLimitContentionWindowMultiplier = 2
	rateLimitContentionWindowMax        = 4 * time.Second
	maxRateLimitResetSecondsForDuration = int64(math.MaxInt64-rateLimitPostResetFloor-rateLimitContentionWindowMax) / int64(time.Second)
)

// ContentfulRateLimitLinearJitterBackoff treats Contentful's valid reset value
// as the earliest retry time, then adds a 100ms floor and bounded exponential
// full jitter for contention. Missing or invalid reset values retain
// retryablehttp's Retry-After and linear-jitter fallback behavior.
func ContentfulRateLimitLinearJitterBackoff(minDelay, maxDelay time.Duration, attemptNum int, resp *http.Response) time.Duration {
	if resp == nil || resp.StatusCode != http.StatusTooManyRequests {
		return retryablehttp.RateLimitLinearJitterBackoff(minDelay, maxDelay, attemptNum, resp)
	}

	resetSeconds, ok := parseContentfulRateLimitReset(resp.Header)
	if !ok || resetSeconds > maxRateLimitResetSecondsForDuration {
		return retryablehttp.RateLimitLinearJitterBackoff(minDelay, maxDelay, attemptNum, resp)
	}

	contentionWindow := contentfulRateLimitContentionWindow(attemptNum)
	jitter := contentfulRateLimitFullJitter(contentionWindow)

	return contentfulRateLimitDelay(resetSeconds, jitter)
}

func parseContentfulRateLimitReset(headers http.Header) (int64, bool) {
	reset := headers.Get("X-Contentful-Ratelimit-Reset")

	//nolint:staticcheck // Directly constructed headers can retain Contentful's noncanonical casing.
	if raw := headers["X-Contentful-RateLimit-Reset"]; reset == "" && len(raw) > 0 {
		reset = raw[0]
	}

	seconds, err := strconv.ParseInt(reset, 10, 64)
	if err != nil || seconds < 0 {
		return 0, false
	}

	return seconds, true
}

func contentfulRateLimitContentionWindow(attemptNum int) time.Duration {
	window := rateLimitContentionWindowBase

	for attemptNum > 0 && window < rateLimitContentionWindowMax {
		window = min(window*rateLimitContentionWindowMultiplier, rateLimitContentionWindowMax)
		attemptNum--
	}

	return window
}

func contentfulRateLimitDelay(resetSeconds int64, jitter time.Duration) time.Duration {
	return time.Duration(resetSeconds)*time.Second + rateLimitPostResetFloor + jitter
}

func contentfulRateLimitFullJitter(window time.Duration) time.Duration {
	randomJitter, err := rand.Int(rand.Reader, big.NewInt(int64(window)))
	if err != nil {
		return 0
	}

	return time.Duration(randomJitter.Int64())
}
