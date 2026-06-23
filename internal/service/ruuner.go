package service

// import (
// 	"context"
// 	"fmt"

// 	"echo/internal/aggregator"
// 	"echo/internal/sentiment"
// )

// // Runner ties a SourceFetcher and the sentiment Client together for one
// // polling cycle. db is left as an interface here — swap in your actual
// // sqlc *db.Queries (or a thin wrapper around it).
// type Runner struct {
// 	fetcher   aggregator.SourceFetcher
// 	sentiment *sentiment.Client
// 	db        Store
// }

// // Store is the subset of sqlc-generated methods this pipeline needs.
// // Implement against your real db.Queries; names are illustrative —
// // match them to whatever your .sql files actually generate.
// type Store interface {
// 	InsertMention(ctx context.Context, brandID string, post aggregator.RawPost) (mentionID string, err error)
// 	InsertSentiment(ctx context.Context, mentionID string, result sentiment.Result) error
// }

// func NewRunner(fetcher aggregator.SourceFetcher, sc *sentiment.Client, store Store) *Runner {
// 	return &Runner{fetcher: fetcher, sentiment: sc, db: store}
// }

// // Run executes one fetch -> analyze -> persist cycle for a single brand's keyword.
// func (r *Runner) Run(ctx context.Context, brandID string, params aggregator.FetchParams) error {
// 	posts, err := r.fetcher.Fetch(ctx, params)
// 	if err != nil {
// 		return fmt.Errorf("pipeline: fetch: %w", err)
// 	}
// 	if len(posts) == 0 {
// 		return nil
// 	}

// 	results, err := r.sentiment.Analyze(ctx, posts)
// 	if err != nil {
// 		return fmt.Errorf("pipeline: sentiment analyze: %w", err)
// 	}

// 	// Index results by PostID (== RawPost.ExternalID) so we can join
// 	// each post back to its sentiment score after the round trip.
// 	resultByID := make(map[string]sentiment.Result, len(results))
// 	for _, res := range results {
// 		resultByID[res.PostID] = res
// 	}

// 	for _, post := range posts {
// 		mentionID, err := r.db.InsertMention(ctx, brandID, post)
// 		if err != nil {
// 			return fmt.Errorf("pipeline: insert mention %s: %w", post.ExternalID, err)
// 		}

// 		res, ok := resultByID[post.ExternalID]
// 		if !ok {
// 			continue // ML API didn't return a result for this post; skip rather than fail the whole batch
// 		}
// 		if err := r.db.InsertSentiment(ctx, mentionID, res); err != nil {
// 			return fmt.Errorf("pipeline: insert sentiment for mention %s: %w", mentionID, err)
// 		}
// 	}

// 	return nil
// }