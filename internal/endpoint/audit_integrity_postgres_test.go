package endpoint_test

import (
	"context"
	"testing"

	"github.com/spiderb59/ringi/internal/reqid"
	"github.com/spiderb59/ringi/internal/testgen"
)

func TestTestdataAuditEventsPropagateRequestID(t *testing.T) {
	t.Parallel()
	stack := newEndpointStack(t)

	wantReqID := reqid.New()
	ctx := reqid.WithID(context.Background(), wantReqID)

	out, err := stack.coord.EnqueueGenerate(ctx, testgen.GenerateTestdataInput{
		Pattern: "all",
		Count:   1,
		Seed:    42,
	})
	if err != nil {
		t.Fatalf("EnqueueGenerate() error = %v", err)
	}

	var gotReqID string
	if err := stack.pool.QueryRow(ctx, `
		SELECT COALESCE(request_id::text, '')
		FROM audit_events
		WHERE event_type = 'testdata.generate_triggered'
		  AND entity_id = $1::uuid
		LIMIT 1
	`, out.BatchID).Scan(&gotReqID); err != nil {
		t.Fatalf("query audit_events: %v", err)
	}
	if gotReqID != wantReqID {
		t.Fatalf("audit_events.request_id = %q, want %q", gotReqID, wantReqID)
	}
}
