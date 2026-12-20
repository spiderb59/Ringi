package store

import (
	"time"

	"github.com/spiderb59/ringi/internal/auth"
)

// AuthStore persists 2FA challenges, WebAuthn credentials, post-2FA sessions, and auth audit events.
type AuthStore struct {
	q      unit2Queries
	withTx unit2TxFunc
	clock  auth.Clock
}

// NewAuthStore constructs an AuthStore backed by Store and an injected Clock.
func NewAuthStore(st *Store, clock auth.Clock) *AuthStore {
	if clock == nil {
		clock = time.Now
	}
	var q unit2Queries
	if st != nil {
		q = st.q
	}
	return &AuthStore{
		q:      q,
		withTx: makePoolTxFunc(st),
		clock:  clock,
	}
}

func newAuthStoreWithQueries(q unit2Queries, txFn unit2TxFunc, clock auth.Clock) *AuthStore {
	if clock == nil {
		clock = time.Now
	}
	return &AuthStore{
		q:      q,
		withTx: txFn,
		clock:  clock,
	}
}
