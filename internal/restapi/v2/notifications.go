package v2

import (
	"context"
	"net/http"
	"time"

	"windshift/internal/models"
)

type notificationCursorValue struct {
	Timestamp     time.Time `json:"timestamp"`
	ID            int       `json:"id"`
	TimestampText string    `json:"timestamp_text,omitempty"`
}

type notificationPage struct {
	Notifications []models.Notification `json:"notifications"`
	NextCursor    string                `json:"next_cursor,omitempty"`
	HasMore       bool                  `json:"has_more"`
}

func registerNotificationRoutes(builder *routeBuilder, inbox notificationInbox) {
	builder.Read("/notifications", AuthAuthenticated, []string{"notifications:read"}, listNotifications(inbox))
}

func listNotifications(inbox notificationInbox) readOperation[notificationPage] {
	return func(r *http.Request) (notificationPage, error) {
		user, err := principal(r)
		if err != nil {
			return notificationPage{}, err
		}
		limit, err := parsePositiveInt(r, "page_size", 50, 100)
		if err != nil {
			return notificationPage{}, err
		}
		var cursor notificationCursorValue
		if raw := r.URL.Query().Get("cursor"); raw != "" {
			if err := decodeOpaqueCursor("notifications", raw, &cursor); err != nil || cursor.ID <= 0 || cursor.Timestamp.IsZero() {
				return notificationPage{}, newError(http.StatusBadRequest, "invalid_request", "cursor is invalid")
			}
		}
		var result []models.Notification
		var hasMore bool
		if cursorInbox, ok := inbox.(notificationCursorInbox); ok {
			result, hasMore, err = cursorInbox.ListVisibleNotificationsForCursor(r.Context(), user.ID, limit, cursor.Timestamp, cursor.ID, cursor.TimestampText)
		} else {
			result, hasMore, err = inbox.ListVisibleNotifications(r.Context(), user.ID, limit, cursor.Timestamp, cursor.ID)
		}
		if err != nil {
			return notificationPage{}, internalError(err)
		}
		next := ""
		if len(result) > 0 {
			last := result[len(result)-1]
			next = encodeOpaqueCursor("notifications", notificationCursorValue{Timestamp: last.Timestamp, ID: last.ID, TimestampText: last.TimestampText})
		}
		return notificationPage{Notifications: result, NextCursor: next, HasMore: hasMore}, nil
	}
}

type notificationInbox interface {
	ListVisibleNotifications(context.Context, int, int, time.Time, int) ([]models.Notification, bool, error)
}

type notificationCursorInbox interface {
	ListVisibleNotificationsForCursor(context.Context, int, int, time.Time, int, string) ([]models.Notification, bool, error)
}
