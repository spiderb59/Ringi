# Zero-Downtime Expand/Contract Pattern

## Step-by-Step Sequence

1. **Expand migration**: Add new nullable column (or new table) without dropping the old column.
2. **Application v1 -> v2**: Write to both old and new columns; read from new with fallback to old.
3. **Backfill**: Populate existing rows in batches (`UPDATE ... WHERE new_col IS NULL LIMIT ...` or keyset pagination).
4. **Contract migration**: Add `NOT NULL` / `CHECK` (`NOT VALID` then `VALIDATE CONSTRAINT` in Postgres to avoid long table locks) and drop the old column after v1 pods are gone.

## Sources

- `docs/decisions.md` (D3)
- `pressly/goose` Documentation (`pressly.github.io/goose`)
