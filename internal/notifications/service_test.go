package notifications

import (
	"errors"
	"testing"

	wailsnotifications "github.com/wailsapp/wails/v3/pkg/services/notifications"
)

func TestUnreadyServiceGuardsCalls(t *testing.T) {
	svc := &Service{} // Not initialized (ready == false, svc == nil)

	if svc.IsNotificationAvailable() {
		t.Fatal("IsNotificationAvailable() = true before startup")
	}
	if err := svc.CleanupNotifications(); err != nil {
		t.Fatalf("CleanupNotifications() when unready returned %v", err)
	}

	if ok, err := svc.RequestNotificationAuthorization(); ok || !errors.Is(err, errUnavailable) {
		t.Fatalf("RequestNotificationAuthorization() = (%v, %v), want (false, errUnavailable)", ok, err)
	}
	if ok, err := svc.CheckNotificationAuthorization(); ok || !errors.Is(err, errUnavailable) {
		t.Fatalf("CheckNotificationAuthorization() = (%v, %v), want (false, errUnavailable)", ok, err)
	}
	if err := svc.SendNotification(wailsnotifications.NotificationOptions{ID: "1", Title: "t"}); !errors.Is(err, errUnavailable) {
		t.Fatalf("SendNotification() = %v, want errUnavailable", err)
	}
	if err := svc.SendNotificationWithActions(wailsnotifications.NotificationOptions{ID: "1", Title: "t"}); !errors.Is(err, errUnavailable) {
		t.Fatalf("SendNotificationWithActions() = %v, want errUnavailable", err)
	}
	if err := svc.UpdateNotification(wailsnotifications.NotificationOptions{ID: "1", Title: "t"}); !errors.Is(err, errUnavailable) {
		t.Fatalf("UpdateNotification() = %v, want errUnavailable", err)
	}
	if err := svc.RegisterNotificationCategory(wailsnotifications.NotificationCategory{ID: "c"}); !errors.Is(err, errUnavailable) {
		t.Fatalf("RegisterNotificationCategory() = %v, want errUnavailable", err)
	}
	if err := svc.RemoveNotificationCategory("c"); !errors.Is(err, errUnavailable) {
		t.Fatalf("RemoveNotificationCategory() = %v, want errUnavailable", err)
	}
	if err := svc.RemoveAllPendingNotifications(); !errors.Is(err, errUnavailable) {
		t.Fatalf("RemoveAllPendingNotifications() = %v, want errUnavailable", err)
	}
	if err := svc.RemovePendingNotification("1"); !errors.Is(err, errUnavailable) {
		t.Fatalf("RemovePendingNotification() = %v, want errUnavailable", err)
	}
	if err := svc.RemoveAllDeliveredNotifications(); !errors.Is(err, errUnavailable) {
		t.Fatalf("RemoveAllDeliveredNotifications() = %v, want errUnavailable", err)
	}
	if err := svc.RemoveDeliveredNotification("1"); !errors.Is(err, errUnavailable) {
		t.Fatalf("RemoveDeliveredNotification() = %v, want errUnavailable", err)
	}
	if err := svc.RemoveNotification("1"); !errors.Is(err, errUnavailable) {
		t.Fatalf("RemoveNotification() = %v, want errUnavailable", err)
	}
}
