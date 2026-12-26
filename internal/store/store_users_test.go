package store

import (
	"errors"
	"testing"
	"time"

	"github.com/spiderb59/ringi/internal/auth"
	"github.com/spiderb59/ringi/internal/org"
)

func TestDeactivateUser_AtomicallyRevokesSessionsAndProtectsLastAdmin(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	db, orgSt, authSt := newTestStores(t)
	if err := orgSt.SeedRBAC(ctx); err != nil {
		t.Fatalf("SeedRBAC() error = %v", err)
	}

	dept, err := orgSt.CreateDepartment(ctx, CreateDepartmentInput{
		Code: "hq", NameJA: "本部", NameEN: "HQ", IsActive: true,
	})
	if err != nil {
		t.Fatalf("CreateDepartment() error = %v", err)
	}

	roles, _ := orgSt.ListRoles(ctx)
	var adminRoleID, applicantRoleID string
	for _, r := range roles {
		switch r.Code {
		case "admin":
			adminRoleID = r.ID
		case "applicant":
			applicantRoleID = r.ID
		}
	}

	admin1, err := orgSt.CreateUser(ctx, CreateUserInput{
		Email:         "admin1@ringi.local",
		PasswordHash:  "hash",
		DisplayNameJA: "管理者1",
		DisplayNameEN: "Admin One",
		DepartmentID:  dept.ID,
		Tier:          org.TierDepartmentHead,
		Locale:        "ja",
		IsActive:      true,
		RoleIDs:       []string{adminRoleID},
	})
	if err != nil {
		t.Fatalf("CreateUser(admin1) error = %v", err)
	}

	// Mint an active session for admin1.
	chID1, _ := NewUUID()
	ch1, _, _, err := auth.IssueEmailOTPChallenge(chID1.String(), admin1.ID, func() time.Time { return db.now }, auth.DefaultOTPPolicy())
	if err != nil {
		t.Fatalf("IssueEmailOTPChallenge() error = %v", err)
	}
	if err := authSt.CreateEmailOTPChallenge(ctx, ch1); err != nil {
		t.Fatalf("CreateEmailOTPChallenge() error = %v", err)
	}
	sessID1, _ := NewUUID()
	sess1, rawTok1, err := auth.NewSession(sessID1.String(), admin1.ID, auth.MethodEmailOTP, "test-agent", "127.0.0.1", func() time.Time { return db.now }, auth.DefaultSessionTTL)
	if err != nil {
		t.Fatalf("NewSession() error = %v", err)
	}
	if _, err := authSt.ConsumeChallengeAndCreateSession(ctx, ch1.ID, sess1, dept.ID); err != nil {
		t.Fatalf("ConsumeChallengeAndCreateSession() error = %v", err)
	}

	// 1. Last active admin CANNOT be deactivated, stripped of admin role, or have rbac:manage removed from their role.
	if _, err := orgSt.DeactivateUser(ctx, admin1.ID, admin1.ID); !errors.Is(err, org.ErrLastActiveAdmin) {
		t.Fatalf("DeactivateUser(last admin) error = %v, want %v", err, org.ErrLastActiveAdmin)
	}
	if _, err := orgSt.ReplaceUserRoles(ctx, admin1.ID, []string{applicantRoleID}, admin1.ID); !errors.Is(err, org.ErrLastActiveAdmin) {
		t.Fatalf("ReplaceUserRoles(strip last admin) error = %v, want %v", err, org.ErrLastActiveAdmin)
	}
	if _, err := orgSt.UpdateRole(ctx, UpdateRoleInput{
		ID:          adminRoleID,
		NameJA:      "管理者",
		NameEN:      "Admin",
		Permissions: []org.Permission{org.PermAdminDashboard}, // missing rbac:manage!
		ActorID:     admin1.ID,
	}); !errors.Is(err, org.ErrLastActiveAdmin) {
		t.Fatalf("UpdateRole(strip rbac:manage from last admin role) error = %v, want %v", err, org.ErrLastActiveAdmin)
	}

	// Verify admin1's session is still active after the rejected deactivation attempt.
	loadedSess, userActive, err := authSt.GetSessionByToken(ctx, string(rawTok1))
	if err != nil || !userActive || loadedSess.RevokedAt != nil {
		t.Fatalf("admin1 session should still be active: err=%v userActive=%v revoked=%v", err, userActive, loadedSess.RevokedAt)
	}

	// 2. Add a second active admin so admin1 can now be deactivated.
	admin2, err := orgSt.CreateUser(ctx, CreateUserInput{
		Email:         "admin2@ringi.local",
		PasswordHash:  "hash",
		DisplayNameJA: "管理者2",
		DisplayNameEN: "Admin Two",
		DepartmentID:  dept.ID,
		Tier:          org.TierDepartmentHead,
		Locale:        "ja",
		IsActive:      true,
		RoleIDs:       []string{adminRoleID},
	})
	if err != nil {
		t.Fatalf("CreateUser(admin2) error = %v", err)
	}

	// 3. Atomicity check: if RevokeAllUserSessions fails mid-transaction, DeactivateUser rolls back user deactivation!
	db.failNextOp = "RevokeAllUserSessions"
	if _, err := orgSt.DeactivateUser(ctx, admin1.ID, admin2.ID); err == nil {
		t.Fatal("DeactivateUser() expected simulated RevokeAllUserSessions failure, got nil")
	}
	stillActiveUser, err := orgSt.GetAdminUser(ctx, admin1.ID)
	if err != nil || !stillActiveUser.IsActive {
		t.Fatalf("expected rollback to keep admin1 active: user=%+v err=%v", stillActiveUser, err)
	}

	// 4. Clean DeactivateUser succeeds: marks user inactive, revokes active sessions, and logs admin.user_deactivated.
	revokedCount, err := orgSt.DeactivateUser(ctx, admin1.ID, admin2.ID)
	if err != nil {
		t.Fatalf("DeactivateUser(admin1) error = %v", err)
	}
	if revokedCount != 1 {
		t.Fatalf("revokedCount = %d, want 1", revokedCount)
	}
	deactivated, err := orgSt.GetAdminUser(ctx, admin1.ID)
	if err != nil || deactivated.IsActive {
		t.Fatalf("admin1 should be inactive after DeactivateUser: %+v err=%v", deactivated, err)
	}
	afterSess, afterUserActive, err := authSt.GetSessionByToken(ctx, string(rawTok1))
	if err != nil {
		t.Fatalf("GetSessionByToken() error = %v", err)
	}
	if afterUserActive || afterSess.RevokedAt == nil {
		t.Fatalf("expected session revoked and user inactive: active=%v revokedAt=%v", afterUserActive, afterSess.RevokedAt)
	}

	// 5. UpdateUser with IsActive=false on a non-last-admin user also revokes active sessions atomically,
	// and DeleteRole protects system roles + assigned custom roles.
	customRole, err := orgSt.CreateRole(ctx, CreateRoleInput{
		Code:        "temp_ops",
		NameJA:      "臨時運用",
		NameEN:      "Temp Ops",
		Permissions: []org.Permission{org.PermRequestsReadOwn},
		ActorID:     admin2.ID,
	})
	if err != nil {
		t.Fatalf("CreateRole(temp_ops) error = %v", err)
	}
	member, err := orgSt.CreateUser(ctx, CreateUserInput{
		Email:         "member@ringi.local",
		PasswordHash:  "hash",
		DisplayNameJA: "一般メンバー",
		DisplayNameEN: "Member",
		DepartmentID:  dept.ID,
		Tier:          org.TierEmployee,
		Locale:        "ja",
		IsActive:      true,
		RoleIDs:       []string{customRole.ID},
		ActorID:       admin2.ID,
	})
	if err != nil {
		t.Fatalf("CreateUser(member) error = %v", err)
	}

	// System role cannot be deleted; assigned custom role cannot be deleted.
	if err := orgSt.DeleteRole(ctx, adminRoleID, admin2.ID); !errors.Is(err, org.ErrSystemRoleProtected) {
		t.Fatalf("DeleteRole(system) error = %v, want %v", err, org.ErrSystemRoleProtected)
	}
	if err := orgSt.DeleteRole(ctx, customRole.ID, admin2.ID); !errors.Is(err, org.ErrRoleInUse) {
		t.Fatalf("DeleteRole(assigned custom) error = %v, want %v", err, org.ErrRoleInUse)
	}

	// Mint two sessions for member, test ChangeUserPassword revokes other session only, then UpdateUser(IsActive=false) revokes remaining session.
	mChUUID1, _ := NewUUID()
	mCh1, _, _, _ := auth.IssueEmailOTPChallenge(mChUUID1.String(), member.ID, func() time.Time { return db.now }, auth.DefaultOTPPolicy())
	_ = authSt.CreateEmailOTPChallenge(ctx, mCh1)
	mSessUUID1, _ := NewUUID()
	mSess1, mTok1, _ := auth.NewSession(mSessUUID1.String(), member.ID, auth.MethodEmailOTP, "ua1", "127.0.0.1", func() time.Time { return db.now }, auth.DefaultSessionTTL)
	_, _ = authSt.ConsumeChallengeAndCreateSession(ctx, mCh1.ID, mSess1, dept.ID)

	mChUUID2, _ := NewUUID()
	mCh2, _, _, _ := auth.IssueEmailOTPChallenge(mChUUID2.String(), member.ID, func() time.Time { return db.now }, auth.DefaultOTPPolicy())
	_ = authSt.CreateEmailOTPChallenge(ctx, mCh2)
	mSessUUID2, _ := NewUUID()
	mSess2, mTok2, _ := auth.NewSession(mSessUUID2.String(), member.ID, auth.MethodEmailOTP, "ua2", "127.0.0.1", func() time.Time { return db.now }, auth.DefaultSessionTTL)
	_, _ = authSt.ConsumeChallengeAndCreateSession(ctx, mCh2.ID, mSess2, dept.ID)

	otherRevoked, err := authSt.ChangeUserPassword(ctx, member.ID, mSess1.ID, "hash", "new-argon2id-hash")
	if err != nil || otherRevoked != 1 {
		t.Fatalf("ChangeUserPassword() otherRevoked=%d err=%v, want 1", otherRevoked, err)
	}
	s2AfterPw, _, _ := authSt.GetSessionByToken(ctx, string(mTok2))
	if s2AfterPw.RevokedAt == nil {
		t.Fatal("expected other session mSess2 to be revoked on password change")
	}

	if _, err := orgSt.UpdateUser(ctx, UpdateUserInput{
		ID:            member.ID,
		DisplayNameJA: member.DisplayNameJA,
		DisplayNameEN: member.DisplayNameEN,
		DepartmentID:  dept.ID,
		Tier:          org.TierEmployee,
		IsActive:      false,
		ActorID:       admin2.ID,
	}); err != nil {
		t.Fatalf("UpdateUser(IsActive=false) error = %v", err)
	}
	s1AfterDeactivate, mActive, _ := authSt.GetSessionByToken(ctx, string(mTok1))
	if mActive || s1AfterDeactivate.RevokedAt == nil {
		t.Fatalf("expected UpdateUser(IsActive=false) to revoke remaining session: active=%v revoked=%v", mActive, s1AfterDeactivate.RevokedAt)
	}
}
