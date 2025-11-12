package handler

import (
	"net/http"
	"strconv"
	"test_DN/internal/service"

	"github.com/labstack/echo/v4"
)

type UserHandler struct {
	Service *service.UserService
}

func (h *UserHandler) GetStatus(c echo.Context) error {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "invalid user id"})
	}
	user, err := h.Service.GetUserStatus(c.Request().Context(), id)
	if err != nil || user == nil {
		return c.JSON(http.StatusNotFound, echo.Map{"error": "user not found"})
	}
	return c.JSON(http.StatusOK, user)
}

func (h *UserHandler) GetLeaderboard(c echo.Context) error {
	users, err := h.Service.GetLeaderboard(c.Request().Context())
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "error fetching leaderboard"})
	}
	return c.JSON(http.StatusOK, users)
}

func (h *UserHandler) CompleteTask(c echo.Context) error {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "invalid user id"})
	}

	var req struct {
		Task string `json:"task"`
	}
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "invalid request"})
	}

	reward, err := h.Service.CompleteTask(c.Request().Context(), id, req.Task)
	if err != nil {
		return c.JSON(http.StatusNotFound, echo.Map{"error": "task not found"})
	}
	return c.JSON(http.StatusOK, echo.Map{"reward": reward})
}

func (h *UserHandler) AddReferrer(c echo.Context) error {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "invalid user id"})
	}

	var req struct {
		ReferrerID int64 `json:"referrer_id"`
	}
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "invalid request"})
	}

	err = h.Service.AddReferrer(c.Request().Context(), id, req.ReferrerID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "could not set referrer"})
	}
	return c.JSON(http.StatusOK, echo.Map{"success": true})
}
