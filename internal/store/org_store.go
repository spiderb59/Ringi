package store

// OrgStore persists departments, users, tier-label overrides, and managed RBAC roles/permissions.
type OrgStore struct {
	q      storeQueries
	withTx storeTxFunc
}

// NewOrgStore constructs an OrgStore backed by Store.
func NewOrgStore(st *Store) *OrgStore {
	var q storeQueries
	if st != nil {
		q = st.q
	}
	return &OrgStore{
		q:      q,
		withTx: makePoolTxFunc(st),
	}
}

func newOrgStoreWithQueries(q storeQueries, txFn storeTxFunc) *OrgStore {
	return &OrgStore{
		q:      q,
		withTx: txFn,
	}
}
