package httpapi

import (
	"context"
	"math"
	"net"
	"net/http"
	"net/netip"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/labstack/echo/v5"
	"golang.org/x/time/rate"
)

// RateLimitTier classifies routes into independent token-bucket budgets.
type RateLimitTier string

// Closed rate-limit tier constants.
const (
	RateLimitTierAuth     RateLimitTier = "auth"
	RateLimitTierMutation RateLimitTier = "mutation"
	RateLimitTierRead     RateLimitTier = "read"
)

// Named rate-limiter policy constants (rule B).
const (
	DefaultAuthRatePerMinute     = 10
	DefaultAuthBurst             = 20
	DefaultMutationRatePerMinute = 60
	DefaultMutationBurst         = 30
	DefaultReadRatePerMinute     = 300
	DefaultReadBurst             = 100

	rateLimitCleanupInterval = 10 * time.Minute
	rateLimitIdleTTL         = 30 * time.Minute
	rateLimitMaxEntries      = 100_000
)

// RateLimitConfig configures the in-process tiered token-bucket rate limiter.
// Trade-off: limits are per-instance in memory; A3's PostgreSQL throttle serves as
// the multi-instance backstop for authentication endpoints.
type RateLimitConfig struct {
	Enabled           bool
	AuthPerMinute     int
	AuthBurst         int
	MutationPerMinute int
	MutationBurst     int
	ReadPerMinute     int
	ReadBurst         int
	TrustedProxies    []netip.Prefix
	MaxEntries        int
	IdleTTL           time.Duration
	CleanupInterval   time.Duration
	Clock             func() time.Time
}

type tierBucket struct {
	limit    rate.Limit
	burst    int
	overflow *rate.Limiter
}

type rateLimitEntry struct {
	limiter  *rate.Limiter
	lastSeen time.Time
}

// RateLimiter enforces per-tier token-bucket limits with bounded memory and idle eviction.
type RateLimiter struct {
	enabled         bool
	tiers           map[RateLimitTier]*tierBucket
	trustedProxies  []netip.Prefix
	maxEntries      int
	idleTTL         time.Duration
	cleanupInterval time.Duration
	clock           func() time.Time

	mu         sync.Mutex
	entries    map[string]*rateLimitEntry
	routeTiers map[string]RateLimitTier
}

func (rl *RateLimiter) recordRouteTier(method, path string, tier RateLimitTier) {
	if rl == nil {
		return
	}
	rl.mu.Lock()
	if rl.routeTiers == nil {
		rl.routeTiers = make(map[string]RateLimitTier)
	}
	rl.routeTiers[method+" "+path] = tier
	rl.mu.Unlock()
}

// route records the rate-limit tier for method+groupPrefix+path and registers the route
// on group with the tier middleware appended after any caller-supplied guards.
func (rl *RateLimiter) route(
	group *echo.Group,
	groupPrefix string,
	method string,
	path string,
	tier RateLimitTier,
	handler echo.HandlerFunc,
	middleware ...echo.MiddlewareFunc,
) {
	rl.recordRouteTier(method, groupPrefix+path, tier)
	mws := make([]echo.MiddlewareFunc, 0, len(middleware)+1)
	mws = append(mws, middleware...)
	mws = append(mws, rl.Middleware(tier))
	_ = group.Add(method, path, handler, mws...)
}

// RouteTier returns the rate-limit tier recorded for method+path at route registration time.
func (rl *RateLimiter) RouteTier(method, path string) (RateLimitTier, bool) {
	if rl == nil {
		return "", false
	}
	rl.mu.Lock()
	tier, ok := rl.routeTiers[method+" "+path]
	rl.mu.Unlock()
	return tier, ok
}

// NewRateLimiter constructs a RateLimiter with safe defaults.
func NewRateLimiter(cfg RateLimitConfig) *RateLimiter {
	authPerMin := cfg.AuthPerMinute
	if authPerMin <= 0 {
		authPerMin = DefaultAuthRatePerMinute
	}
	authBurst := cfg.AuthBurst
	if authBurst <= 0 {
		authBurst = DefaultAuthBurst
	}
	mutPerMin := cfg.MutationPerMinute
	if mutPerMin <= 0 {
		mutPerMin = DefaultMutationRatePerMinute
	}
	mutBurst := cfg.MutationBurst
	if mutBurst <= 0 {
		mutBurst = DefaultMutationBurst
	}
	readPerMin := cfg.ReadPerMinute
	if readPerMin <= 0 {
		readPerMin = DefaultReadRatePerMinute
	}
	readBurst := cfg.ReadBurst
	if readBurst <= 0 {
		readBurst = DefaultReadBurst
	}
	maxEntries := cfg.MaxEntries
	if maxEntries <= 0 {
		maxEntries = rateLimitMaxEntries
	}
	idleTTL := cfg.IdleTTL
	if idleTTL <= 0 {
		idleTTL = rateLimitIdleTTL
	}
	cleanupInterval := cfg.CleanupInterval
	if cleanupInterval <= 0 {
		cleanupInterval = rateLimitCleanupInterval
	}
	clock := cfg.Clock
	if clock == nil {
		clock = time.Now
	}

	makeBucket := func(perMin, burst int) *tierBucket {
		lim := rate.Limit(float64(perMin) / 60.0)
		return &tierBucket{
			limit:    lim,
			burst:    burst,
			overflow: rate.NewLimiter(lim, burst),
		}
	}

	return &RateLimiter{
		enabled: cfg.Enabled,
		tiers: map[RateLimitTier]*tierBucket{
			RateLimitTierAuth:     makeBucket(authPerMin, authBurst),
			RateLimitTierMutation: makeBucket(mutPerMin, mutBurst),
			RateLimitTierRead:     makeBucket(readPerMin, readBurst),
		},
		trustedProxies:  append([]netip.Prefix(nil), cfg.TrustedProxies...),
		maxEntries:      maxEntries,
		idleTTL:         idleTTL,
		cleanupInterval: cleanupInterval,
		clock:           clock,
		entries:         make(map[string]*rateLimitEntry),
	}
}

// StartCleanup periodically removes entries idle longer than IdleTTL until ctx is cancelled.
// Goroutine lifetime is strictly bounded by ctx.
func (rl *RateLimiter) StartCleanup(ctx context.Context) {
	if rl == nil || !rl.enabled {
		return
	}
	go func() {
		ticker := time.NewTicker(rl.cleanupInterval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case now := <-ticker.C:
				rl.Cleanup(now)
			}
		}
	}()
}

// Cleanup deletes entries that have been idle strictly longer than idleTTL as of now.
func (rl *RateLimiter) Cleanup(now time.Time) int {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	removed := 0
	for k, entry := range rl.entries {
		if now.Sub(entry.lastSeen) > rl.idleTTL {
			delete(rl.entries, k)
			removed++
		}
	}
	return removed
}

// EntryCount returns the current number of tracked limiter entries.
func (rl *RateLimiter) EntryCount() int {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	return len(rl.entries)
}

// Middleware returns an Echo middleware enforcing the given tier's rate limit.
func (rl *RateLimiter) Middleware(tier RateLimitTier) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			if rl == nil || !rl.enabled {
				return next(c)
			}
			key := rl.keyForRequest(c, tier)
			allowed, retryAfter := rl.allow(tier, key)
			if !allowed {
				c.Response().Header().Set("Retry-After", strconv.Itoa(retryAfter))
				return echo.NewHTTPError(http.StatusTooManyRequests, "too many requests")
			}
			return next(c)
		}
	}
}

func (rl *RateLimiter) allow(tier RateLimitTier, key string) (bool, int) {
	bucket, ok := rl.tiers[tier]
	if !ok {
		return true, 0
	}
	now := rl.clock()
	mapKey := string(tier) + ":" + key

	rl.mu.Lock()
	entry, exists := rl.entries[mapKey]
	var lim *rate.Limiter
	if exists {
		entry.lastSeen = now
		lim = entry.limiter
	} else if len(rl.entries) >= rl.maxEntries {
		// Hard cap reached: share one overflow limiter so IP-spray attacks cannot OOM the map.
		lim = bucket.overflow
	} else {
		lim = rate.NewLimiter(bucket.limit, bucket.burst)
		rl.entries[mapKey] = &rateLimitEntry{
			limiter:  lim,
			lastSeen: now,
		}
	}
	rl.mu.Unlock()

	res := lim.ReserveN(now, 1)
	if !res.OK() {
		return false, 1
	}
	delay := res.DelayFrom(now)
	if delay > 0 {
		res.CancelAt(now)
		secs := int(math.Ceil(delay.Seconds()))
		if secs < 1 {
			secs = 1
		}
		return false, secs
	}
	return true, 0
}

func (rl *RateLimiter) keyForRequest(c *echo.Context, tier RateLimitTier) string {
	if tier == RateLimitTierAuth {
		return "ip:" + rl.clientIP(c.Request())
	}
	if p, ok := principalFromContext(c.Request().Context()); ok && p.UserID != "" {
		return "user:" + p.UserID
	}
	return "ip:" + rl.clientIP(c.Request())
}

// clientIP returns the direct RemoteAddr IP unless it falls inside TrustedProxies,
// in which case it walks X-Forwarded-For from right to left skipping trusted proxies.
// Raw X-Forwarded-For is never trusted from untrusted callers.
// IPv6 addresses (excluding IPv4-mapped IPv6) are normalized to their /64 prefix.
func (rl *RateLimiter) clientIP(r *http.Request) string {
	direct := parseRemoteAddrIP(r.RemoteAddr)
	if !direct.IsValid() {
		return "unknown"
	}
	if !rl.isTrustedProxy(direct) {
		return rateLimitIPKey(direct)
	}

	xff := r.Header.Get(echo.HeaderXForwardedFor)
	if xff == "" {
		return rateLimitIPKey(direct)
	}
	parts := strings.Split(xff, ",")
	for i := len(parts) - 1; i >= 0; i-- {
		candidate, err := netip.ParseAddr(strings.TrimSpace(parts[i]))
		if err != nil {
			continue
		}
		candidate = candidate.Unmap()
		if !rl.isTrustedProxy(candidate) {
			return rateLimitIPKey(candidate)
		}
	}
	return rateLimitIPKey(direct)
}

func rateLimitIPKey(addr netip.Addr) string {
	addr = addr.Unmap()
	if addr.Is6() {
		return netip.PrefixFrom(addr, 64).Masked().String()
	}
	return addr.String()
}

func (rl *RateLimiter) isTrustedProxy(addr netip.Addr) bool {
	if !addr.IsValid() || len(rl.trustedProxies) == 0 {
		return false
	}
	addr = addr.Unmap()
	for _, pfx := range rl.trustedProxies {
		if pfx.Contains(addr) {
			return true
		}
	}
	return false
}

func parseRemoteAddrIP(remoteAddr string) netip.Addr {
	if remoteAddr == "" {
		return netip.Addr{}
	}
	host := remoteAddr
	if h, _, err := net.SplitHostPort(remoteAddr); err == nil {
		host = h
	}
	addr, err := netip.ParseAddr(strings.TrimSpace(host))
	if err != nil {
		return netip.Addr{}
	}
	return addr.Unmap()
}
