package store

// OrgStore persists departments, users, tier-label overrides, and managed RBAC roles/permissions.
type OrgStore struct {
	q      unit2Queries
	withTx unit2TxFunc
}

// NewOrgStore constructs an OrgStore backed by Store.
func NewOrgStore(st *Store) *OrgStore {
	var q unit2Queries
	if st != nil {
		q = st.q
	}
	return &OrgStore{
		q:      q,
		withTx: makePoolTxFunc(st),
	}
}

func newOrgStoreWithQueries(q unit2Queries, txFn unit2TxFunc) *OrgStore {
	return &OrgStore{
		q:      q,
		withTx: txFn,
	}
}
