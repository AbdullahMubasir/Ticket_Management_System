package handlers

import (
	"net/http"
	"strconv"
	"ticket-management-system/database"
	"ticket-management-system/models"
	"ticket-management-system/services"

	"github.com/gin-gonic/gin"
)

type NotificationHandler struct {
	notificationService *services.NotificationService
}

func NewNotificationHandler(
	notificationService *services.NotificationService,
) *NotificationHandler {

	return &NotificationHandler{
		notificationService: notificationService,
	}
}

func (h *NotificationHandler) GetNotifications(
	c *gin.Context,
) {

	userIDValue, exists := c.Get("userID")

	if !exists {

		c.JSON(
			http.StatusUnauthorized,
			models.ErrorResponse{
				Success: false,
				Error: models.Error{
					Code:    "UNAUTHORIZED",
					Message: "User not authenticated",
				},
			},
		)

		return
	}

	userID := userIDValue.(int)

	notifications, err :=
		h.notificationService.GetNotifications(
			database.DB,
			userID,
		)

	if err != nil {

		c.JSON(
			http.StatusInternalServerError,
			models.ErrorResponse{
				Success: false,
				Error: models.Error{
					Code:    "GET_NOTIFICATIONS_FAILED",
					Message: err.Error(),
				},
			},
		)

		return
	}

	c.JSON(
		http.StatusOK,
		models.SuccessResponse{
			Success: true,
			Data:    notifications,
		},
	)
}

func (h *NotificationHandler) MarkNotificationRead(
	c *gin.Context,
) {

	notificationIDParam :=
		c.Param("notificationID")

	notificationID, err :=
		strconv.Atoi(notificationIDParam)

	if err != nil {

		c.JSON(
			http.StatusBadRequest,
			models.ErrorResponse{
				Success: false,
				Error: models.Error{
					Code:    "INVALID_ID",
					Message: "Invalid notification ID",
				},
			},
		)

		return
	}

	err =
		h.notificationService.MarkNotificationRead(
			database.DB,
			notificationID,
		)

	if err != nil {

		c.JSON(
			http.StatusInternalServerError,
			models.ErrorResponse{
				Success: false,
				Error: models.Error{
					Code:    "MARK_NOTIFICATION_FAILED",
					Message: err.Error(),
				},
			},
		)

		return
	}

	c.JSON(
		http.StatusOK,
		models.SuccessResponse{
			Success: true,
			Data: gin.H{
				"message": "Notification marked as read",
			},
		},
	)
}
