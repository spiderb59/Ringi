package httpapi

import (
	"go/ast"
	"go/parser"
	"go/token"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/spiderb59/ringi/internal/auth"
	"github.com/spiderb59/ringi/internal/org"
	"github.com/spiderb59/ringi/internal/reason"
)

func TestSentinelMappings_AllReasonsValidAndGenericAuth(t *testing.T) {
	t.Parallel()

	for _, rule := range sentinelMappings {
		if rule.target == nil {
			t.Fatalf("sentinelMappings entry has nil target: %+v", rule)
		}
		if !rule.reason.Valid() {
			t.Fatalf("sentinel %v maps to invalid reason %q", rule.target, rule.reason)
		}
		status, code, rsn, _, _, _ := mapDomainError(rule.target)
		if status != rule.status || code != rule.code || rsn != rule.reason {
			t.Fatalf("mapDomainError(%v) = (%d, %q, %q), want (%d, %q, %q)",
				rule.target, status, code, rsn, rule.status, rule.code, rule.reason)
		}
	}

	// Security: internal auth/session/passkey checks must stay generic unauthenticated.
	genericAuthSentinels := []error{
		auth.ErrUnauthenticated,
		auth.ErrInvalidChallenge,
		auth.ErrChallengeExpired,
		auth.ErrChallengeConsumed,
		auth.ErrInvalidSessionToken,
		auth.ErrSessionExpired,
		auth.ErrSessionRevoked,
		auth.ErrUserInactive,
		auth.ErrPasskeyVerificationFailed,
		auth.ErrPasskeyCloned,
		auth.ErrPasskeyBackupInconsistent,
	}
	for _, err := range genericAuthSentinels {
		status, code, rsn, _, _, _ := mapDomainError(err)
		if status != http.StatusUnauthorized || code != "unauthenticated" || rsn != reason.Unauthenticated {
			t.Fatalf("security regression: %v mapped to (%d, %q, %q), want (401, unauthenticated, unauthenticated)",
				err, status, code, rsn)
		}
	}
}

func TestSentinelMappings_CoversAllExportedDomainErrors(t *testing.T) {
	t.Parallel()

	// Internal-only sentinels that must never cross the HTTP boundary directly.
	internalOnly := map[string]bool{
		"auth.ErrMalformedPasswordHash": true,
	}

	mapped := make(map[string]bool, len(sentinelMappings))
	for _, rule := range sentinelMappings {
		mapped[rule.target.Error()] = true
	}

	// Build exact symbol lookup via known exported sentinel errors.
	symbolMap := map[string]error{
		"auth.ErrUnauthenticated":            auth.ErrUnauthenticated,
		"auth.ErrNotFound":                   auth.ErrNotFound,
		"auth.ErrDuplicateEmail":             auth.ErrDuplicateEmail,
		"auth.ErrDuplicatePasskeyCredential": auth.ErrDuplicatePasskeyCredential,
		"auth.ErrPasskeysUnavailable":        auth.ErrPasskeysUnavailable,
		"auth.ErrPasskeyNotFound":            auth.ErrPasskeyNotFound,
		"auth.ErrNoPasskeysEnrolled":         auth.ErrNoPasskeysEnrolled,
		"auth.ErrPasskeyVerificationFailed":  auth.ErrPasskeyVerificationFailed,
		"auth.ErrPasskeyCloned":              auth.ErrPasskeyCloned,
		"auth.ErrPasskeyBackupInconsistent":  auth.ErrPasskeyBackupInconsistent,
		"auth.ErrInvalidCredentials":         auth.ErrInvalidCredentials,
		"auth.ErrMalformedPasswordHash":      auth.ErrMalformedPasswordHash,
		"auth.ErrInvalidChallenge":           auth.ErrInvalidChallenge,
		"auth.ErrInvalidChallengeKind":       auth.ErrInvalidChallengeKind,
		"auth.ErrChallengeExpired":           auth.ErrChallengeExpired,
		"auth.ErrChallengeConsumed":          auth.ErrChallengeConsumed,
		"auth.ErrInvalidOTP":                 auth.ErrInvalidOTP,
		"auth.ErrChallengeLockedOut":         auth.ErrChallengeLockedOut,
		"auth.ErrResendCooldown":             auth.ErrResendCooldown,
		"auth.ErrResendRateLimited":          auth.ErrResendRateLimited,
		"auth.ErrInvalidAuthMethod":          auth.ErrInvalidAuthMethod,
		"auth.ErrInvalidSessionToken":        auth.ErrInvalidSessionToken,
		"auth.ErrSessionExpired":             auth.ErrSessionExpired,
		"auth.ErrSessionRevoked":             auth.ErrSessionRevoked,
		"auth.ErrUserInactive":               auth.ErrUserInactive,
		"auth.ErrInvalidCSRFToken":           auth.ErrInvalidCSRFToken,
		"auth.ErrAccountThrottled":           auth.ErrAccountThrottled,
		"auth.ErrPasswordConflict":           auth.ErrPasswordConflict,
		"auth.ErrPasswordHashBusy":           auth.ErrPasswordHashBusy,
		"org.ErrConflict":                    org.ErrConflict,
		"org.ErrDuplicateDepartmentCode":     org.ErrDuplicateDepartmentCode,
		"org.ErrDuplicateRoleCode":           org.ErrDuplicateRoleCode,
		"org.ErrInvalidReference":            org.ErrInvalidReference,
		"org.ErrInvalidTier":                 org.ErrInvalidTier,
		"org.ErrSelfReport":                  org.ErrSelfReport,
		"org.ErrManagerNotFound":             org.ErrManagerNotFound,
		"org.ErrInactiveManager":             org.ErrInactiveManager,
		"org.ErrCrossDepartmentManager":      org.ErrCrossDepartmentManager,
		"org.ErrInvalidTierOrder":            org.ErrInvalidTierOrder,
		"org.ErrHierarchyCycle":              org.ErrHierarchyCycle,
		"org.ErrInvalidPrimaryLeader":        org.ErrInvalidPrimaryLeader,
		"org.ErrDepartmentInUse":             org.ErrDepartmentInUse,
		"org.ErrRoleInUse":                   org.ErrRoleInUse,
		"org.ErrSystemRoleProtected":         org.ErrSystemRoleProtected,
		"org.ErrLastActiveAdmin":             org.ErrLastActiveAdmin,
		"org.ErrForbidden":                   org.ErrForbidden,
	}

	fset := token.NewFileSet()
	for _, pkg := range []string{"auth", "org"} {
		dir := filepath.Join("..", pkg)
		dirEntries, err := os.ReadDir(dir)
		if err != nil {
			t.Fatalf("read dir %s: %v", dir, err)
		}
		for _, de := range dirEntries {
			name := de.Name()
			if de.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
				continue
			}
			file, err := parser.ParseFile(fset, filepath.Join(dir, name), nil, 0)
			if err != nil {
				t.Fatalf("parse file %s/%s: %v", dir, name, err)
			}
			for _, decl := range file.Decls {
				gen, ok := decl.(*ast.GenDecl)
				if !ok || gen.Tok != token.VAR {
					continue
				}
				for _, spec := range gen.Specs {
					vs, ok := spec.(*ast.ValueSpec)
					if !ok {
						continue
					}
					for _, ident := range vs.Names {
						if !strings.HasPrefix(ident.Name, "Err") || !ident.IsExported() {
							continue
						}
						key := pkg + "." + ident.Name
						if internalOnly[key] {
							continue
						}
						sym, ok := symbolMap[key]
						if !ok {
							t.Fatalf("exported sentinel %s is neither mapped in sentinelMappings nor in internalOnly", key)
						}
						if !mapped[sym.Error()] {
							t.Fatalf("exported sentinel %s is missing from sentinelMappings", key)
						}
					}
				}
			}
		}
	}
}

func TestMapDomainError_ValidationReasonAndParams(t *testing.T) {
	t.Parallel()

	err := &ValidationError{
		Field:   "password",
		Reason:  reason.TooLong,
		Params:  reason.Params{"max": auth.MaxPasswordRunes},
		Message: "password too long",
	}
	status, code, rsn, _, details, logInternal := mapDomainError(err)
	if status != http.StatusUnprocessableEntity || code != "validation_error" || rsn != reason.TooLong || logInternal {
		t.Fatalf("got (%d, %q, %q, log=%v), want (422, validation_error, too_long, log=false)", status, code, rsn, logInternal)
	}
	wantDetails := []apiErrorDetail{{
		Field:   "password",
		Reason:  reason.TooLong,
		Params:  reason.Params{"max": auth.MaxPasswordRunes},
		Message: "password too long",
	}}
	if diff := cmp.Diff(wantDetails, details); diff != "" {
		t.Fatalf("details mismatch (-want +got):\n%s", diff)
	}

	// Unset Reason defaults to reason.InvalidValue.
	fallback := &org.ValidationError{Field: "code", Message: "bad"}
	_, _, rsn, _, details, _ = mapDomainError(fallback)
	if rsn != reason.InvalidValue || len(details) != 1 || details[0].Reason != reason.InvalidValue {
		t.Fatalf("expected invalid_value fallback, got rsn=%q details=%+v", rsn, details)
	}
}
