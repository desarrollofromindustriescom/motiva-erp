package repository

import (
	"errors"
	"time"

	"golang.org/x/time/rate"
)

const (
	MwTimeoutDuration  time.Duration = 15 * time.Second
	MwExtendedTimeout  time.Duration = 1 * time.Minute
	MwDeadlineDuration time.Duration = MwTimeoutDuration + 30*time.Second
	MwTrustedProxies   int           = 1
	MwMaxRatePerSecond rate.Limit    = 10
	MwMaxRateBurst     int           = 20
	MwBannDuration     time.Duration = 5 * time.Minute
	MwLastIdle         time.Duration = 15 * time.Minute
	MwMaxClients       int           = 10_000
	MwAuthTokenKey     string        = "Bearer"
	MwAuthTokenLength  int           = 64

	// loan requests of one client: how many at once & every how much one comes back
	MwLoanRequestBurst int           = 5
	MwLoanRequestEvery time.Duration = 5 * time.Minute
)

var (
	MwErrInvalidProxies    error = errors.New("Invalid proxies values")
	MwErrUndefinedClientIP error = errors.New("Undefined client ip")
	MwErrProxiesLength     error = errors.New("Proxies length")
)
