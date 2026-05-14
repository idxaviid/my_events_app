package handler

import (
	"net/http"

	appuser "rest-api-in-gin/internal/application/user"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	userService *appuser.Service
}

func NewUserHandler(userService *appuser.Service) *UserHandler {
	return &UserHandler{userService: userService}
}

// GetAll returns all users
//
//	@Summary		Returns all users
//	@Description	Returns all users
//	@Tags			users
//	@Accept			json
//	@Produce		json
//	@Success		200	{object}	[]user.User
//	@Router			/api/v1/users [get]
//	@Security		BearerAuth
func (h *UserHandler) GetAll(c *gin.Context) {
	users, err := h.userService.GetAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve users"})
		return
	}
	c.JSON(http.StatusOK, users)
}
