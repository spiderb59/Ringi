// Package testgen implements the journey-based test-data generation engine and background worker.
package testgen

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"sync"
	"time"
)

// JobTypeGenerate identifies asynchronous test-data generation jobs in the jobs table.
const JobTypeGenerate = "testdata.generate"

// ErrUnknownPattern is returned when a caller requests a pattern code not registered in Registry.
var ErrUnknownPattern = errors.New("unknown testdata pattern")

// Clock provides current time to domain journeys so steps can be backdated without HTTP spoofing.
type Clock func() time.Time

// RecordedEntity links a generated domain entity ID to a batch and pattern in testdata_records.
type RecordedEntity struct {
	BatchID    string
	Pattern    string
	EntityType string
	EntityID   string
}

// RecordFunc persists a RecordedEntity into the testdata_records ledger.
type RecordFunc func(ctx context.Context, rec RecordedEntity) error

// JourneyContext supplies controlled clock, deterministic RNG, and ledger recording to a Journey.
type JourneyContext struct {
	BatchID  string
	Pattern  string
	Instance int
	Clock    Clock
	RNG      *rand.Rand
	recordFn RecordFunc
}

// Record stamps a generated domain entity into the current batch's ledger.
func (j JourneyContext) Record(ctx context.Context, entityType, entityID string) error {
	return j.recordFn(ctx, RecordedEntity{
		BatchID:    j.BatchID,
		Pattern:    j.Pattern,
		EntityType: entityType,
		EntityID:   entityID,
	})
}

// JourneyFunc executes a named, real-service application state journey (P1-P10).
type JourneyFunc func(ctx context.Context, jctx JourneyContext) error

// Journey defines a named, real-service application state journey (P1-P10).
type Journey struct {
	Code string
	Name string
	Run  JourneyFunc
}

// Registry stores registered journeys in deterministic registration order.
type Registry struct {
	mu       sync.RWMutex
	order    []string
	journeys map[string]Journey
}

// NewRegistry creates an empty journey pattern registry.
func NewRegistry() *Registry {
	return &Registry{
		journeys: make(map[string]Journey),
	}
}

// Register adds or replaces a Journey in the registry.
func (r *Registry) Register(j Journey) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.journeys[j.Code]; !exists {
		r.order = append(r.order, j.Code)
	}
	r.journeys[j.Code] = j
}

// Codes returns all registered pattern codes in registration order.
func (r *Registry) Codes() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]string, len(r.order))
	copy(out, r.order)
	return out
}

// RunRequest describes one batch execution request.
type RunRequest struct {
	BatchID string
	Pattern string
	Count   int
	Seed    int64
}

// RunResult summarizes truthful batch execution counts.
type RunResult struct {
	RegisteredPatterns int            `json:"registered_patterns"`
	ExecutedPatterns   int            `json:"executed_patterns"`
	GeneratedRecords   int            `json:"generated_records"`
	CountsByPattern    map[string]int `json:"counts_by_pattern"`
}

// Engine executes registered journeys using an injected Clock.
type Engine struct {
	registry *Registry
	clock    Clock
}

// NewEngine constructs a journey generation Engine.
func NewEngine(registry *Registry, clock Clock) *Engine {
	if clock == nil {
		clock = time.Now
	}
	return &Engine{registry: registry, clock: clock}
}

// RegisteredCodes returns currently registered pattern codes.
func (e *Engine) RegisteredCodes() []string {
	return e.registry.Codes()
}

// HasPattern reports whether pattern is "all" or a currently registered journey code.
func (e *Engine) HasPattern(pattern string) bool {
	if pattern == "all" {
		return true
	}
	e.registry.mu.RLock()
	defer e.registry.mu.RUnlock()
	_, ok := e.registry.journeys[pattern]
	return ok
}

// Execute runs the requested pattern (or "all") and invokes recordFn for each generated entity.
func (e *Engine) Execute(ctx context.Context, req RunRequest, recordFn RecordFunc) (RunResult, error) {
	if req.Count <= 0 {
		req.Count = 1
	}

	e.registry.mu.RLock()
	totalRegistered := len(e.registry.order)
	var targets []Journey
	if req.Pattern == "all" {
		for _, code := range e.registry.order {
			targets = append(targets, e.registry.journeys[code])
		}
	} else {
		j, ok := e.registry.journeys[req.Pattern]
		if !ok {
			e.registry.mu.RUnlock()
			return RunResult{}, fmt.Errorf("%w: %s", ErrUnknownPattern, req.Pattern)
		}
		targets = append(targets, j)
	}
	e.registry.mu.RUnlock()

	res := RunResult{
		RegisteredPatterns: totalRegistered,
		ExecutedPatterns:   len(targets),
		CountsByPattern:    make(map[string]int),
	}
	if len(targets) == 0 {
		return res, nil
	}

	// #nosec G404 -- deterministic PRNG seeded explicitly for reproducible QA test data.
	rng := rand.New(rand.NewPCG(uint64(req.Seed), uint64(req.Count))) //nolint:gosec // G115: deterministic non-crypto PRNG seed conversion.

	wrappedRecord := func(rctx context.Context, rec RecordedEntity) error {
		if err := recordFn(rctx, rec); err != nil {
			return err
		}
		res.GeneratedRecords++
		res.CountsByPattern[rec.Pattern]++
		return nil
	}

	for _, j := range targets {
		for i := 0; i < req.Count; i++ {
			if err := ctx.Err(); err != nil {
				return res, err
			}
			jctx := JourneyContext{
				BatchID:  req.BatchID,
				Pattern:  j.Code,
				Instance: i,
				Clock:    e.clock,
				RNG:      rng,
				recordFn: wrappedRecord,
			}
			if err := j.Run(ctx, jctx); err != nil {
				return res, fmt.Errorf("run journey %s[%d]: %w", j.Code, i, err)
			}
		}
	}
	return res, nil
}
