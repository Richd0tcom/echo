package service

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"

	"github.com/google/uuid"


	db "github.com/voxpopuli-inc/sentiment-backend/internal/db/sqlc"
	"github.com/voxpopuli-inc/sentiment-backend/internal/service/dto"
)

type BrandService struct {
	queries *db.Queries
}

func NewBrandService(database *sql.DB) *BrandService {
	return &BrandService{
		queries: db.New(database),
	}
}

func (b *BrandService) CreateBrand(ctx context.Context, userID uuid.UUID, name string, keywords []string) (db.Brand, error) {

	jsonKeywords, err := json.Marshal(keywords)
	if err != nil {
		return db.Brand{}, err
	}
	return b.queries.CreateBrand(ctx, db.CreateBrandParams{
		UserID:   userID,
		Name:     name,
		Keywords: json.RawMessage(jsonKeywords),
	})
}

func (b *BrandService) GetBrandSentiment(ctx context.Context, brandID uuid.UUID) (*dto.BrandSentimentResponse, error) {
	// Get latest snapshot
	snapshot, err := b.queries.GetLatestSnapshot(ctx, brandID)
	if err != nil {
		if err == sql.ErrNoRows {
			return &dto.BrandSentimentResponse{
				Score:          "0",
				MentionCount:   0,
				PositiveCount:  0,
				NeutralCount:   0,
				NegativeCount:  0,
			}, nil
		}
		return nil, err
	}

	return &dto.BrandSentimentResponse{
		Score:          snapshot.AvgScore,
		MentionCount:   int(snapshot.MentionCount),
		PositiveCount:  int(snapshot.PositiveCount),
		NeutralCount:   int(snapshot.NeutralCount),
		NegativeCount:  int(snapshot.NegativeCount),
		TopKeywords:    snapshot.TopKeywords,
		LastUpdated:    snapshot.SnapshotTime,
	}, nil
}

func (b *BrandService) GetTimeline(ctx context.Context, brandID uuid.UUID, start, end time.Time) ([]db.SentimentSnapshot, error) {
	return b.queries.GetSnapshotsTimeline(ctx, db.GetSnapshotsTimelineParams{
		BrandID:      brandID,
		SnapshotTime: start,
		SnapshotTime_2: end,
	})
}

func (b *BrandService) GetMentions(ctx context.Context, brandID uuid.UUID, start, end time.Time, limit, offset int32) ([]db.Mention, error) {
	return b.queries.GetMentionsByBrand(ctx, db.GetMentionsByBrandParams{
		BrandID:      brandID,
		CollectedAt:  start,
		CollectedAt_2: end,
		Limit:        limit,
		Offset:       offset,
	})
}

