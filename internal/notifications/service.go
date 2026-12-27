package notifications

import (
	"context"
	"errors"
	"log/slog"
	"sync"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/services/notifications"
)

var errUnavailable = errors.New("notifications not available")

// Notifications are optional. A missing desktop notification service must
// not prevent the UI from starting (e.g. macOS without a .app bundle).
type Service struct {
	svc   *notifications.NotificationService
	mu    sync.Mutex
	ready bool
}

func New() *Service {
	return &Service{svc: notifications.New()}
}

func (n *Service) ServiceStartup(ctx context.Context, opts application.ServiceOptions) error {
	if err := n.initialize(ctx, opts); err != nil {
		slog.Warn("Notifications unavailable", "error", err)
	}
	return nil
}

func (n *Service) ServiceShutdown() error { return n.CleanupNotifications() }

func (n *Service) InitializeNotifications() error {
	return n.initialize(application.Get().Context(), application.ServiceOptions{})
}

func (n *Service) initialize(ctx context.Context, opts application.ServiceOptions) error {
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.ready {
		return nil
	}
	err := n.svc.ServiceStartup(ctx, opts)
	n.ready = err == nil
	return err
}

func (n *Service) CleanupNotifications() error {
	n.mu.Lock()
	defer n.mu.Unlock()
	if !n.ready {
		return nil
	}
	n.ready = false
	return n.svc.ServiceShutdown()
}

func (n *Service) IsNotificationAvailable() bool {
	n.mu.Lock()
	defer n.mu.Unlock()
	return n.ready
}

func (n *Service) ensureReady() error {
	if !n.IsNotificationAvailable() {
		return errUnavailable
	}
	return nil
}

func (n *Service) RequestNotificationAuthorization() (bool, error) {
	if err := n.ensureReady(); err != nil {
		return false, err
	}
	return n.svc.RequestNotificationAuthorization()
}

func (n *Service) CheckNotificationAuthorization() (bool, error) {
	if err := n.ensureReady(); err != nil {
		return false, err
	}
	return n.svc.CheckNotificationAuthorization()
}

func (n *Service) SendNotification(options notifications.NotificationOptions) error {
	if err := n.ensureReady(); err != nil {
		return err
	}
	return n.svc.SendNotification(options)
}

func (n *Service) SendNotificationWithActions(options notifications.NotificationOptions) error {
	if err := n.ensureReady(); err != nil {
		return err
	}
	return n.svc.SendNotificationWithActions(options)
}

func (n *Service) UpdateNotification(options notifications.NotificationOptions) error {
	if err := n.ensureReady(); err != nil {
		return err
	}
	return n.svc.UpdateNotification(options)
}

func (n *Service) RegisterNotificationCategory(category notifications.NotificationCategory) error {
	if err := n.ensureReady(); err != nil {
		return err
	}
	return n.svc.RegisterNotificationCategory(category)
}

func (n *Service) RemoveNotificationCategory(categoryID string) error {
	if err := n.ensureReady(); err != nil {
		return err
	}
	return n.svc.RemoveNotificationCategory(categoryID)
}

func (n *Service) RemoveAllPendingNotifications() error {
	if err := n.ensureReady(); err != nil {
		return err
	}
	return n.svc.RemoveAllPendingNotifications()
}

func (n *Service) RemovePendingNotification(identifier string) error {
	if err := n.ensureReady(); err != nil {
		return err
	}
	return n.svc.RemovePendingNotification(identifier)
}

func (n *Service) RemoveAllDeliveredNotifications() error {
	if err := n.ensureReady(); err != nil {
		return err
	}
	return n.svc.RemoveAllDeliveredNotifications()
}

func (n *Service) RemoveDeliveredNotification(identifier string) error {
	if err := n.ensureReady(); err != nil {
		return err
	}
	return n.svc.RemoveDeliveredNotification(identifier)
}

func (n *Service) RemoveNotification(identifier string) error {
	if err := n.ensureReady(); err != nil {
		return err
	}
	return n.svc.RemoveNotification(identifier)
}
