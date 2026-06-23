package service

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/spf13/viper"

	"github.com/voxpopuli-inc/sentiment-backend/internal/aggregator"
	db "github.com/voxpopuli-inc/sentiment-backend/internal/db/sqlc"
	"github.com/voxpopuli-inc/sentiment-backend/internal/service/dto"
	"github.com/voxpopuli-inc/sentiment-backend/pkg/config"
	sentiment "github.com/voxpopuli-inc/sentiment-backend/pkg/senitment-ml"
)

type BrandService struct {
	queries *db.Queries
}

func NewBrandService(database *db.Queries) *BrandService {
	return &BrandService{
		queries: database,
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
		if errors.Is(err, sql.ErrNoRows) {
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
		Score:          snapshot.AvgScore.Int.String(),
		MentionCount:   int(snapshot.MentionCount),
		PositiveCount:  int(snapshot.PositiveCount),
		NeutralCount:   int(snapshot.NeutralCount),
		NegativeCount:  int(snapshot.NegativeCount),
		TopKeywords:    snapshot.TopKeywords,
		LastUpdated:    snapshot.SnapshotTime.Time,
	}, nil
}

func (b *BrandService) GetTimeline(ctx context.Context, brandID uuid.UUID, start, end time.Time) ([]db.SentimentSnapshot, error) {
	return b.queries.GetSnapshotsTimeline(ctx, db.GetSnapshotsTimelineParams{
		BrandID:      brandID,
		SnapshotTime: pgtype.Timestamptz{
			Time: start,
		},
		SnapshotTime_2: pgtype.Timestamptz{
			Time: end,
		},
	})
}

func (b *BrandService) GetMentions(ctx context.Context, brandID uuid.UUID, start, end time.Time, limit, offset int32) ([]db.Mention, error) {
	return b.queries.GetMentionsByBrand(ctx, db.GetMentionsByBrandParams{
		BrandID:      brandID,
		CollectedAt:  pgtype.Timestamptz{
			Time: start,
		},
		CollectedAt_2: pgtype.Timestamptz{
			Time: end,
		},
		Limit:        limit,
		Offset:       offset,
	})
}

func (b *BrandService) GetUserBrands(ctx context.Context, userID uuid.UUID) ([]db.Brand, error) {
	return b.queries.GetUserBrands(ctx, userID)
}




func (b *BrandService) TriggerAggregator(ctx context.Context, brandID uuid.UUID, Since string) (any, error) {

	brand, err:= b.queries.GetBrandByID(ctx, brandID)
	if err != nil {
		return nil, err
	}

	var convertedStrings []string
	err = json.Unmarshal(brand.Keywords, &convertedStrings)
	if err != nil {
		fmt.Println("Error unmarshaling:", err)
		return nil, err
	}
	datasetID, err:=aggregator.TriggerApifyRun(ctx, aggregator.FetchParams{
		Keyword: convertedStrings,
	})

	if err != nil {
		return nil, err
	}

	return datasetID, nil
}

func (b *BrandService) GetAggregatorResults(ctx context.Context, datasetID string) (any, error) {
	res, err:= aggregator.GetRunResults(ctx, datasetID)
	if err != nil {
		return nil, err
	}

	st:= sentiment.NewClient(sentiment.Config{
		BaseURL: viper.GetString(config.SENTIMENT_BASE_URL),
	})

	sres, err:= st.Analyze(ctx, res)

		if err != nil {
		return nil, err
	}


	

	//process and save results in DB
}