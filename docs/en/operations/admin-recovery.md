# Administrator Recovery Runbook

If all active RBAC administrators are locked out or accidentally removed, operators can recover an existing user account directly from the server binary.

## Command

`ringi admin:recover` works in all environments (`development`, `qa`, and `production`) and requires explicit confirmation via `RECOVER_ADMIN_CONFIRM=yes`:

```bash
RECOVER_ADMIN_CONFIRM=yes ringi admin:recover --email operator@company.example
```

## What It Does

1. Acquires the same transaction-scoped PostgreSQL advisory lock used by admin-reducing operations.
2. Reactivates the user account (`is_active = true`) if it was deactivated.
3. Grants the built-in `admin` role if the user does not already hold it.
4. Clears any active `login_email` failed-login throttle lockout row (`auth_throttles`) for the recovered address in the same transaction so the operator can sign in immediately.
5. **Never** sets, resets, or prints any password.
6. Appends an `admin.recovered` row to `audit_events` with `actor_kind = "system"` in the same transaction.

The command is **idempotent**: running it again on an already-active administrator reports `already_recovered: true` without making redundant mutations.

## Post-Recovery Checklist

1. Confirm the operator can sign in via normal primary password + mandatory 2FA.
2. Review `audit_events` for the `admin.recovered` entry and record the incident ticket reference.
3. Ensure at least two active administrators remain assigned to prevent single-point lockout.
