package service

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/voxpopuli-inc/sentiment-backend/internal/aggregator"
	db "github.com/voxpopuli-inc/sentiment-backend/internal/db/sqlc"
	"github.com/voxpopuli-inc/sentiment-backend/internal/service/dto"
	"github.com/voxpopuli-inc/sentiment-backend/pkg/config"
	sentiment "github.com/voxpopuli-inc/sentiment-backend/pkg/senitment-ml"
)

type BrandService struct {
	queries *db.Queries
	pool    *pgxpool.Pool
}

func NewBrandService(database *db.Queries, pool *pgxpool.Pool) *BrandService {
	return &BrandService{
		queries: database,
		pool:    pool,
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

func (b *BrandService) GetBrandByID(ctx context.Context, brandID uuid.UUID) (db.Brand, error) {
	return b.queries.GetBrandByID(ctx, brandID)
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
	m, err := b.queries.GetMentionsByBrand(ctx, db.GetMentionsByBrandParams{
		BrandID:      brandID,
		CollectedAt:  pgtype.Timestamptz{
			Time: start,
			Valid: true,
		},
		CollectedAt_2: pgtype.Timestamptz{
			Time: end,
			Valid: true,
		},
		Limit:        limit,
		Offset:       offset,
	})

	if err != nil {
		fmt.Println("Error fetching mentions:", err)
		return nil, err
	}

	return m, nil
}

func (b *BrandService) GetUserBrands(ctx context.Context, userID uuid.UUID) ([]db.Brand, error) {
	return b.queries.GetUserBrands(ctx, userID)
}




func (b *BrandService) TriggerAggregator(ctx context.Context, brandID uuid.UUID, Since string) (string, error) {

	brand, err:= b.queries.GetBrandByID(ctx, brandID)
	if err != nil {
		fmt.Println("Error getting brand:", err)
		return "", err
	}

	var convertedStrings []string
	err = json.Unmarshal(brand.Keywords, &convertedStrings)
	if err != nil {
		fmt.Println("Error unmarshaling:", err)
		return "", err
	}

	parsedSince, err := time.Parse(time.RFC3339, Since)
	if err != nil {
		fmt.Println("Error parsing since:", err)
		return "", err
	}
	datasetID, err:=aggregator.TriggerApifyRun(ctx, aggregator.FetchParams{
		Since: parsedSince,
		Keyword: convertedStrings,
	})

	if err != nil {
		fmt.Println("Error running Apify actor:", err)
		return "", err
	}

	return datasetID, nil
}

func (b *BrandService) GetAggregatorResults(ctx context.Context, brandID uuid.UUID, datasetID string) (any, error) {

	fmt.Println("Fetching results for datasetID:", datasetID)
	// Fetch raw posts from aggregator
	res, err := aggregator.GetRunResults(ctx, datasetID)
	
	if err != nil {
		fmt.Println("Error fetching run results:", err)
		return nil, fmt.Errorf("failed to get aggregator results: %w", err)
	}

	if len(res) == 0 {
		return map[string]interface{}{
			"success":         true,
			"message":         "no posts to process",
			"mentions_count":  0,
			"sentiments_count": 0,
		}, nil
	}

	viper := config.GetViper()

	// Analyze sentiment from ML service
	st := sentiment.NewClient(sentiment.Config{
		BaseURL: viper.GetString(config.SENTIMENT_BASE_URL),
	})

	sres, err := st.Analyze(ctx, res)
	if err != nil {
		fmt.Println("Error analyzing sentiment:", err)
		return nil, fmt.Errorf("failed to analyze sentiment: %w", err)
	}

	fmt.Println("Sentiment analysis results:")



	fmt.Println("Begin transaction")

	// Begin transaction using pool
	tx, err := b.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		fmt.Println("Error beginning transaction:", err)
		return nil, fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	txQueries := b.queries.WithTx(tx)



	// Build batch insert parameters for mentions
	mentionParams, postIDToMentionID, err := b.buildMentionBatchParams(ctx, res, brandID)
	if err != nil {
		fmt.Println("Error building mention batch params:", err)
		return nil, fmt.Errorf("failed to build mention batch params: %w", err)
	}
	if len(mentionParams) == 0 {
		return map[string]interface{}{
			"success":         true,
			"message":         "no valid posts after filtering",
			"mentions_count":  0,
			"sentiments_count": 0,
		}, nil
	}


	_ , err = txQueries.CreateMentionsMany(ctx, mentionParams)
	if err != nil {
		fmt.Println("Error creating mentions:", err)
		if err := tx.Rollback(ctx); err != nil {
			fmt.Println("Error rolling back transaction:", err)
			return nil, fmt.Errorf("failed to create mentions: %w", err)
		}
		return nil, fmt.Errorf("failed to create mentions: %w", err)
	}

	// Build batch insert parameters for sentiments
	sentimentParams := b.buildSentimentBatchParams(sres, postIDToMentionID)

	_, err = txQueries.CreateSentimentsMany(ctx, sentimentParams)
	if err != nil {
		fmt.Println("Error creating sentiments:", err)
		if err := tx.Rollback(ctx); err != nil {
			return nil, fmt.Errorf("failed to rollback after sentiment insert error: %w", err)
		}
		return nil, fmt.Errorf("failed to create sentiments: %w", err)
	}

	// Calculate sentiment statistics
	stats := b.calculateSentimentStats(sentimentParams)

	// Get top keywords from mentions
	// topKeywords := b.extractTopKeywords(mentions)

	// Create sentiment snapshot
	snapshotParams := db.CreateSentimentSnapshotParams{
		BrandID:       brandID,
		AvgScore:      pgtype.Numeric{Int: big.NewInt(int64(stats.AvgScore * 100)), Exp: -2, Valid: true},
		MentionCount:  int32(len(mentionParams)),
		PositiveCount: int32(stats.PositiveCount),
		NeutralCount:  int32(stats.NeutralCount),
		NegativeCount: int32(stats.NegativeCount),
		TopKeywords:   nil, //TODO: Convert topKeywords to JSONB if needed
		SnapshotTime:  pgtype.Timestamptz{Time: time.Now().UTC(), Valid: true},
	}

	_, err = txQueries.CreateSentimentSnapshot(ctx, snapshotParams)
	if err != nil {
		fmt.Println("Error creating sentiment snapshot:", err)
		if err := tx.Rollback(ctx); err != nil {
			return nil, fmt.Errorf("failed to rollback after snapshot insert error: %w", err)
		}
		return nil, fmt.Errorf("failed to create sentiment snapshot: %w", err)
	}

	// Commit transaction
	if err := tx.Commit(ctx); err != nil {
		fmt.Println("Error committing transaction:", err)
		return nil, fmt.Errorf("failed to commit transaction: %w", err)
	}

	return map[string]interface{}{
		"success":         true,
		"message":         "aggregator results processed successfully",
		"mentions_count":  len(mentionParams),
		"sentiments_count": len(sentimentParams),
		"avg_score":       stats.AvgScore,
		"positive_count":  stats.PositiveCount,
		"neutral_count":   stats.NeutralCount,
		"negative_count":  stats.NegativeCount,
	}, nil
}

type MentionBatchParam struct {
	BrandID         uuid.UUID
	Source          string
	SourceID        string
	Author          *string
	Content         string
	URL             *string
	EngagementScore *int32
	PostedAt        pgtype.Timestamptz
}

type SentimentBatchParam struct {
	MentionID   uuid.UUID
	Score       pgtype.Numeric
	Emotions    []byte
	IsSarcastic *bool
	Confidence  pgtype.Numeric
}

type SentimentStats struct {
	AvgScore      float64
	PositiveCount int
	NeutralCount  int
	NegativeCount int
}

// buildMentionBatchParams converts aggregator posts to batch insert parameters
func (b *BrandService) buildMentionBatchParams(ctx context.Context, posts []sentiment.PostInput, brandID uuid.UUID) ([]db.CreateMentionsManyParams, map[string]uuid.UUID, error) {
	params := make([]db.CreateMentionsManyParams, 0, len(posts))
	postIDToMentionID := make(map[string]uuid.UUID)

	for _, post := range posts {
		engagementScore := int32(0)
		if post.PostMetadata.Likes != "" && post.PostMetadata.Likes != "0" {
			if val, err := strconv.ParseInt(post.PostMetadata.Likes, 10, 32); err == nil {
				engagementScore += int32(val)
			}
		}
		if post.PostMetadata.Reposts != "" {
			if val, err := strconv.ParseInt(post.PostMetadata.Reposts, 10, 32); err == nil {
				engagementScore += int32(val)
			}
		}

		idToInsert := uuid.New()
		postIDToMentionID[post.PostID] = idToInsert

		params = append(params, db.CreateMentionsManyParams{
			ID:              idToInsert,
			BrandID:         brandID,
			Source:          post.Platform,
			SourceID:        post.PostID,
			Author:          nil, //TODO: Extract author from PostInput if available
			Content:         post.Text,
			Url:             nil,
			EngagementScore: &engagementScore,
			PostedAt:        pgtype.Timestamptz{Time: post.CreatedAt, Valid: true},
		})
	}

	return params, postIDToMentionID, nil
}


// buildSentimentBatchParams converts ML results to batch insert parameters
func (b *BrandService) buildSentimentBatchParams(mlResults []sentiment.Result, postIDToMentionID map[string]uuid.UUID) []db.CreateSentimentsManyParams {
	params := make([]db.CreateSentimentsManyParams, 0, len(mlResults))

	for _, result := range mlResults {
		mentionID, exists := postIDToMentionID[result.PostID]
		if !exists {
			continue // Skip if mention wasn't found/created
		}

		// Convert sentiment score (0-1 typically from ML) to 0-100 scale
		score := result.SentimentScore * 100.0
		if score < 0 {
			score = 0
		} else if score > 100 {
			score = 100
		}

		// Build emotions JSON
		emotionsMap := map[string]float64{
			"joy":     result.Joy,
			"anger":   result.Anger,
			"fear":    result.Fear,
			"sadness": result.Sadness,
		}
		emotionsJSON, _ := json.Marshal(emotionsMap)

		// Confidence calculation (average of emotion scores)
		avgEmotionScore := (result.Joy + result.Anger + result.Fear + result.Sadness) / 4.0
		confidence := pgtype.Numeric{
			Int:   big.NewInt(int64(avgEmotionScore * 100)),
			Exp:   -2,
			Valid: true,
		}

		idToInsert := uuid.New()
		params = append(params, db.CreateSentimentsManyParams{
			ID:          idToInsert,
			MentionID:   mentionID,
			Score:       pgtype.Numeric{Int: big.NewInt(int64(score * 100)), Exp: -2, Valid: true},
			Emotions:    emotionsJSON,
			IsSarcastic: &result.IsSarcastic,
			Confidence:  confidence,
		})
	}

	return params
}

// calculateSentimentStats computes aggregated statistics from sentiments
func (b *BrandService) calculateSentimentStats(sentiments []db.CreateSentimentsManyParams) SentimentStats {
	if len(sentiments) == 0 {
		return SentimentStats{}
	}

	var sumScore float64
	positiveCount := 0
	neutralCount := 0
	negativeCount := 0

	for _, s := range sentiments {
		// Extract score value from pgtype.Numeric
		scoreFloat := float64(s.Score.Int.Int64()) / 100.0

		sumScore += scoreFloat

		// Categorize sentiment
		if scoreFloat >= 60 {
			positiveCount++
		} else if scoreFloat >= 40 {
			neutralCount++
		} else {
			negativeCount++
		}
	}

	return SentimentStats{
		AvgScore:      sumScore / float64(len(sentiments)),
		PositiveCount: positiveCount,
		NeutralCount:  neutralCount,
		NegativeCount: negativeCount,
	}
}

// extractTopKeywords extracts the most common keywords/sources from mentions
func (b *BrandService) extractTopKeywords(mentions []db.CreateMentionsManyParams) []byte {
	sourceCount := make(map[string]int)

	for _, m := range mentions {
		sourceCount[m.Source]++
	}

	// Convert to JSON
	topKeywords, _ := json.Marshal(sourceCount)
	return topKeywords
}