package middleware

import (
	"slices"

	"github.com/lyzer-px/AREA/server/internal/models"
	"github.com/lyzer-px/AREA/server/internal/usecases"
)

// AdminRole marks an admin operation: it is listed as a role of the operation's security requirements, which
// OpenAPI 3.1 allows for schemes other than OAuth. /docs shows it, and Session reads the same field (3.6).
const AdminRole = "admin"

// AdminOnly is the Security of an admin operation: a session cookie or a bearer token, with the admin role.
var AdminOnly = []map[string][]string{{"session": {AdminRole}}, {"bearer": {AdminRole}}}

// adminOnly lets only admins through an operation whose Security lists AdminRole. user's role is the one read
// from the database for this request, so a demoted admin loses access at once (X11).
func adminOnly(security []map[string][]string, user *models.User) error {
	for _, req := range security {
		for _, roles := range req {
			if slices.Contains(roles, AdminRole) && user.Role != models.RoleAdmin {
				return usecases.Forbidden("admin_only")
			}
		}
	}
	return nil
}
