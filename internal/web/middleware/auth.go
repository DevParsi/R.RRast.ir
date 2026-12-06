package middleware

import (
	"net/http"

	"github.com/alexedwards/scs/v2"
	"github.com/gin-gonic/gin"
)

func RequireAuth(sessionManager *scs.SessionManager) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !sessionManager.Exists(c.Request.Context(), "userID") {
			c.Redirect(http.StatusSeeOther, "/login")
			c.Abort()
			return
		}

		userID := sessionManager.GetInt64(c.Request.Context(), "userID")

		c.Set("userID", userID)
		c.Next()
	}
}
