package http

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"gin-backend/internal/domain"
	"gin-backend/pkg/response"
)

type UserHandler struct {
	userUsecase domain.UserUsecase
}

func NewUserHandler(r *gin.RouterGroup, us domain.UserUsecase) {
	handler := &UserHandler{
		userUsecase: us,
	}

	// Register routes
	r.GET("/users/:id", handler.GetByID)
}

func (h *UserHandler) GetByID(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		response.Error(c, 400, "Invalid ID format")
		return
	}

	// Call usecase (The Brain)
	user, err := h.userUsecase.GetByID(c.Request.Context(), id)
	if err != nil {
		response.Error(c, 404, err.Error())
		return
	}

	// Return data via standard response
	response.Success(c, 200, "User fetched successfully", user)
}
