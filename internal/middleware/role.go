package middleware

import (
	"strings"
	"sync"

	"concert-go/internal/repository"
	"concert-go/internal/util"

	"github.com/gin-gonic/gin"
)

// RequireRole ensures the authenticated user has one of the permitted role names fetched from DB and cached in memory
func RequireRole(roleRepo repository.RoleRepository, allowedRoles ...string) gin.HandlerFunc {
	allowedSet := make(map[string]struct{}, len(allowedRoles))
	for _, role := range allowedRoles {
		allowedSet[strings.ToUpper(strings.TrimSpace(role))] = struct{}{}
	}

	var (
		mu    sync.RWMutex
		cache = make(map[int]string)
	)

	return func(c *gin.Context) {
		session, ok := GetUserSession(c)
		if !ok || session == nil {
			util.RespondUnauthorized(c, "Unauthorized")
			c.Abort()
			return
		}

		if session.RoleID == nil {
			util.RespondForbidden(c, "Access denied: user has no assigned role")
			c.Abort()
			return
		}

		roleID := *session.RoleID
		mu.RLock()
		roleName, hit := cache[roleID]
		mu.RUnlock()

		if !hit {
			role, err := roleRepo.FindByID(c.Request.Context(), roleID)
			if err != nil || role == nil {
				util.RespondForbidden(c, "Access denied: role not found")
				c.Abort()
				return
			}
			roleName = strings.ToUpper(strings.TrimSpace(role.Name))
			mu.Lock()
			cache[roleID] = roleName
			mu.Unlock()
		}

		if _, permitted := allowedSet[roleName]; permitted {
			c.Next()
			return
		}

		util.RespondForbidden(c, "Access denied: insufficient permissions")
		c.Abort()
	}
}
