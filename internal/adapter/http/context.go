package handler

import (
	domainuser "rest-api-in-gin/internal/domain/user"

	"github.com/gin-gonic/gin"
)

func getUserFromContext(c *gin.Context) *domainuser.User {
	val, exists := c.Get("user")
	if !exists {
		return &domainuser.User{}
	}
	user, ok := val.(*domainuser.User)
	if !ok {
		return &domainuser.User{}
	}
	return user
}
