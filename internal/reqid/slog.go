package reqid

import (
	"context"
	"log/slog"
)

// AttrKey is the canonical structured log attribute key shared across HTTP access logs,
// context-aware application logs, audit metadata, and PostgreSQL query tracer hooks.
const AttrKey = "request_id"

type handlerStep struct {
	group string
	attrs []slog.Attr
}

type slogHandler struct {
	root        slog.Handler
	current     slog.Handler
	steps       []handlerStep
	hasPreBound bool
	hasGroup    bool
}

// NewSlogHandler wraps inner so every context-aware log record (slog.InfoContext, ErrorContext,
// LogAttrs) automatically carries top-level request_id when present in ctx, without duplicating
// an explicit or pre-bound request_id attribute.
func NewSlogHandler(inner slog.Handler) slog.Handler {
	if inner == nil {
		return nil
	}
	return &slogHandler{
		root:    inner,
		current: inner,
	}
}

func (h *slogHandler) Enabled(ctx context.Context, level slog.Level) bool {
	return h.current.Enabled(ctx, level)
}

func (h *slogHandler) Handle(ctx context.Context, rec slog.Record) error {
	id := FromContext(ctx)
	if id == "" || h.hasPreBound {
		return h.current.Handle(ctx, rec)
	}

	if !h.hasGroup {
		alreadyPresent := false
		rec.Attrs(func(a slog.Attr) bool {
			if a.Key == AttrKey {
				alreadyPresent = true
				return false
			}
			return true
		})
		if alreadyPresent {
			return h.current.Handle(ctx, rec)
		}
		cloned := rec.Clone()
		cloned.AddAttrs(slog.String(AttrKey, id))
		return h.current.Handle(ctx, cloned)
	}

	// Child logger uses WithGroup: bind request_id at top level on root, then replay steps.
	rebuilt := h.root.WithAttrs([]slog.Attr{slog.String(AttrKey, id)})
	for _, st := range h.steps {
		if st.group != "" {
			rebuilt = rebuilt.WithGroup(st.group)
		}
		if len(st.attrs) > 0 {
			rebuilt = rebuilt.WithAttrs(st.attrs)
		}
	}
	return rebuilt.Handle(ctx, rec)
}

func (h *slogHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	if len(attrs) == 0 {
		return h
	}
	preBound := h.hasPreBound
	if !h.hasGroup && !preBound {
		for _, a := range attrs {
			if a.Key == AttrKey {
				preBound = true
				break
			}
		}
	}
	copied := make([]slog.Attr, len(attrs))
	copy(copied, attrs)
	nextSteps := make([]handlerStep, len(h.steps), len(h.steps)+1)
	copy(nextSteps, h.steps)
	nextSteps = append(nextSteps, handlerStep{attrs: copied})

	return &slogHandler{
		root:        h.root,
		current:     h.current.WithAttrs(copied),
		steps:       nextSteps,
		hasPreBound: preBound,
		hasGroup:    h.hasGroup,
	}
}

func (h *slogHandler) WithGroup(name string) slog.Handler {
	if name == "" {
		return h
	}
	nextSteps := make([]handlerStep, len(h.steps), len(h.steps)+1)
	copy(nextSteps, h.steps)
	nextSteps = append(nextSteps, handlerStep{group: name})

	return &slogHandler{
		root:        h.root,
		current:     h.current.WithGroup(name),
		steps:       nextSteps,
		hasPreBound: h.hasPreBound,
		hasGroup:    true,
	}
}
