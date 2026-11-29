package main

import (
	"testing"

	"github.com/quoihv-3696/public-service-management-system/backend/internal/config"
	"github.com/quoihv-3696/public-service-management-system/backend/internal/models"
	"github.com/quoihv-3696/public-service-management-system/backend/internal/services"
	"github.com/quoihv-3696/public-service-management-system/backend/internal/testutil"
	"github.com/quoihv-3696/public-service-management-system/events/mailer"
)

// EMAIL_TRANSPORT chọn đúng bản gửi: queue → API không gửi gì cho thông báo, memory → NotificationEmailer (cần outbox).
func TestNewNotificationDelivery_ByTransport(t *testing.T) {
	db := testutil.DB(t)
	outbox := services.NewEmailOutbox(&mailer.FakeMailer{})
	t.Cleanup(outbox.Wait)
	citizen := &models.Citizen{Email: "an@example.com", EmailNotifications: true}

	queue := newNotificationDelivery(config.Config{EmailTransport: config.EmailTransportQueue, AppBaseURL: "http://app.test"}, db, outbox)
	if _, ok := queue.(*services.QueueNotificationDelivery); !ok || !queue.WillEmail(citizen) || !queue.AutoReturnEnabled() {
		t.Errorf("queue = %T", queue)
	}
	memory := newNotificationDelivery(config.Config{EmailTransport: config.EmailTransportMemory, AppBaseURL: "http://app.test"}, db, outbox)
	if _, ok := memory.(*services.NotificationEmailer); !ok || !memory.WillEmail(citizen) || !memory.AutoReturnEnabled() {
		t.Errorf("memory = %T", memory)
	}
}
