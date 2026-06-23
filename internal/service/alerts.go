package service

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	db "github.com/voxpopuli-inc/sentiment-backend/internal/db/sqlc"
)

type AlertsService struct {
	queries *db.Queries
}

func NewAlertsService(database *db.Queries) *AlertsService {
	return &AlertsService{
		queries: database,
	}
}

func (b *AlertsService) FetchAlerts(ctx context.Context, brandID uuid.UUID) ([]db.Alert, error) {

	return b.queries.GetUnreadAlerts(ctx, brandID)

}

func (b *AlertsService) MarkAlertAsRead(ctx context.Context, alertID uuid.UUID) error {
	return b.queries.MarkAlertRead(ctx, alertID)
}

func (b *AlertsService) ConfigureAlerts(ctx context.Context, brandID uuid.UUID) error {
	// TODO: Implement alert configuration logic

	b.queries.CreateAlertConfig(ctx, db.CreateAlertConfigParams{
		BrandID:              brandID,
		ThresholdDrop:        pgtype.Numeric{},
		TimeWindowMinutes:    120,
		NotificationChannels: make([]byte, 0),
	})
	return nil
}
