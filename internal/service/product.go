package service

import (
	"context"

	"github.com/google/uuid"

	db "github.com/voxpopuli-inc/sentiment-backend/internal/db/sqlc"
)

type ProductsService struct {
	queries *db.Queries
}

func NewProductsService(database *db.Queries) *AlertsService {
	return &AlertsService{
		queries: database,
	}
}

func (b *BrandService) FetchProductMatches(ctx context.Context, brandID uuid.UUID) ([]db.GetProductMatchesRow, error) {

	return b.queries.GetProductMatches(ctx, db.GetProductMatchesParams{
		UserID: brandID,
	})

}

func (b *BrandService) MarkAlertAsRead(ctx context.Context, alertID uuid.UUID) error {
	return b.queries.MarkAlertRead(ctx, alertID)
}
