package middleware

import (
	"strings"

	"acna-server/internal/services"
	"acna-server/internal/utils"

	"github.com/gin-gonic/gin"
)

const (
	ctxUserID = "userID"
	ctxRole   = "role"
)

func AuthRequired(jwtSvc *services.JWTService) gin.HandlerFunc {
	return func(c *gin.Context) {
		auth := c.GetHeader("Authorization")
		if auth == "" {
			utils.Error(c, 401, "missing authorization")
			c.Abort()
			return
		}
		parts := strings.SplitN(auth, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			utils.Error(c, 401, "invalid authorization format")
			c.Abort()
			return
		}

		claims, err := jwtSvc.Parse(parts[1])
		if err != nil {
			utils.Error(c, 401, "invalid token")
			c.Abort()
			return
		}

		c.Set(ctxUserID, claims.UserID)
		c.Set(ctxRole, claims.Role)
		c.Next()
	}
}

func CurrentUserID(c *gin.Context) int {
	v, _ := c.Get(ctxUserID)
	id, _ := v.(int)
	return id
}

func CurrentRole(c *gin.Context) string {
	v, _ := c.Get(ctxRole)
	role, _ := v.(string)
	return role
}

func RequireRoles(c *gin.Context, roles ...string) bool {
	current := CurrentRole(c)
	for _, role := range roles {
		if current == role {
			return true
		}
	}
	utils.Error(c, 403, "permission denied")
	return false
}
