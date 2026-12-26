package httpapi

import (
	"github.com/spiderb59/ringi/internal/auth"
	"github.com/spiderb59/ringi/internal/org"
)

type authCompleteResp struct {
	Authenticated bool        `json:"authenticated"`
	AuthMethod    auth.Method `json:"auth_method"`
}

type userDirectoryResp struct {
	ID            string   `json:"id"`
	DisplayNameJA string   `json:"display_name_ja"`
	DisplayNameEN string   `json:"display_name_en"`
	DepartmentID  string   `json:"department_id"`
	Tier          org.Tier `json:"department_tier"`
}

func toUserDirectoryResp(u org.UserDirectoryItem) userDirectoryResp {
	return userDirectoryResp{
		ID:            u.ID,
		DisplayNameJA: u.DisplayNameJA,
		DisplayNameEN: u.DisplayNameEN,
		DepartmentID:  u.DepartmentID,
		Tier:          u.Tier,
	}
}
