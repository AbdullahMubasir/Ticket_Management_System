package services

import (
	"database/sql"
	"fmt"
	"ticket-management-system/models"
)

type NotificationService struct{}

func NewNotificationService() *NotificationService {
	return &NotificationService{}
}

func (s *NotificationService) CreateNotification(
	db *sql.DB,
	userID int,
	ticketID int64,
	title string,
	message string,
	notificationType string,
) error {

	_, err := db.Exec(
		`
		EXEC sp_CreateNotification
			@UserId=@p1,
			@TicketId=@p2,
			@Title=@p3,
			@Message=@p4,
			@NotificationType=@p5
		`,
		userID,
		ticketID,
		title,
		message,
		notificationType,
	)

	return err
}

func (s *NotificationService) GetNotifications(
	db *sql.DB,
	userID int,
) ([]models.Notification, error) {

	rows, err := db.Query(`
		EXEC sp_GetNotifications
			@UserId = @p1
	`, userID)

	if err != nil {

		return nil,
			fmt.Errorf(
				"failed to get notifications: %w",
				err,
			)
	}

	defer rows.Close()

	var notifications []models.Notification

	for rows.Next() {

		var notification models.Notification

		var readAt sql.NullTime

		err := rows.Scan(

			&notification.NotificationID,

			&notification.TicketID,

			&notification.Title,

			&notification.Message,

			&notification.NotificationType,

			&notification.IsRead,

			&notification.CreatedAt,

			&readAt,
		)

		if err != nil {

			return nil,
				fmt.Errorf(
					"failed to scan notification: %w",
					err,
				)
		}

		if readAt.Valid {

			notification.ReadAt =
				&readAt.Time

		}

		notifications = append(
			notifications,
			notification,
		)
	}

	if err := rows.Err(); err != nil {

		return nil,
			fmt.Errorf(
				"failed to iterate notifications: %w",
				err,
			)
	}

	return notifications, nil
}

func (s *NotificationService) MarkNotificationRead(
	db *sql.DB,
	notificationID int,
) error {

	_, err := db.Exec(`

		EXEC sp_MarkNotificationRead

			@NotificationId = @p1

	`,
		notificationID,
	)

	if err != nil {

		return fmt.Errorf(
			"failed to mark notification as read: %w",
			err,
		)
	}

	return nil
}
