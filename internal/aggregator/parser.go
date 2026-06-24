package aggregator

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/voxpopuli-inc/sentiment-backend/pkg/apify"
	"github.com/voxpopuli-inc/sentiment-backend/pkg/config"
	sentiment "github.com/voxpopuli-inc/sentiment-backend/pkg/senitment-ml"
)

// Provider's createdAt format: "Sun Jun 21 23:59:59 +0000 2026"
const createdAtLayout = "Mon Jan 02 15:04:05 -0700 2006"

// parseSearchResponse converts the provider's tweet array into RawPosts.
// Pure function, no I/O — easy to unit test against fixture JSON like
// the sample payload you pasted in.
func parseSearchResponse(items apify.SearchResponse) []sentiment.PostInput {
	posts := make([]sentiment.PostInput, 0, len(items))

	for _, item := range items {
		content := strings.TrimSpace(item.Text)
		if content == "" {
			continue // nothing meaningful to analyze (rare, but defensive)
		}

		post := sentiment.PostInput{
			PostID:   item.ID,
			Text:     content,
			Platform: "x",
			PostMetadata: sentiment.PostMetadata{
				Likes:                strconv.Itoa(item.LikeCount),
				Reposts:              strconv.Itoa(item.RetweetCount),
				CommentsCount:        strconv.Itoa(item.ReplyCount),
				ViewCount:            strconv.Itoa(item.ViewCount),
				FollowerCount:        strconv.Itoa(item.Author.Followers),
				FollowingCount:       strconv.Itoa(item.Author.Following),
				IsVerified:           boolToString(item.Author.IsVerified),
				IsBlueVerified:       boolToString(item.Author.IsBlueVerified),
				AccountAgeDays:       "nil",
				Upvotes:              "",
				UpvoteRatio:          "",
				SubredditSubscribers: "",
				AwardsCount:          "",
				ThreadTitle:          "",
			},
			CreatedAt: parseCreatedAt(item.CreatedAt),
			PostUrl:    item.URL,
			PostAuthor: item.Author.UserName,
		}

		posts = append(posts, post)
	}

	return posts
}

func boolToString(b bool) string {
	if b == true {
		return "true"
	} else {
		return "false"
	}
}

// parseCreatedAt falls back to "now" rather than dropping the post if
// the provider's date format ever drifts — losing a timestamp's
// precision is better than losing the post entirely.
func parseCreatedAt(raw string) time.Time {
	t, err := time.Parse(createdAtLayout, raw)
	if err != nil {
		return time.Now().UTC()
	}
	return t.UTC()
}

func filterSince(posts []sentiment.PostInput, since time.Time) []sentiment.PostInput {
	if since.IsZero() {
		return posts
	}
	out := posts[:0]
	for _, p := range posts {
		if p.CreatedAt.After(since) {
			out = append(out, p)
		}
	}
	return out
}

func applyLimit(posts []sentiment.PostInput, limit int) []sentiment.PostInput {
	if limit <= 0 || limit >= len(posts) {
		return posts
	}
	return posts[:limit]
}

func TriggerApifyRun(ctx context.Context, params FetchParams) (string, error) {
	// TODO: Implement this function

	viper := config.GetViper()

	fetcher := apify.NewFetcher(apify.Config{
		BaseURL: viper.GetString(config.APIFY_X_BASE_URL),
		APIKey:  viper.GetString(config.APIFY_TOKEN),
	})

	runData, err := fetcher.CreateRun(ctx, apify.MinimalSearchRequest{
		Since:       params.Since,
		SearchTerms: params.Keyword,
	})

	if err != nil {
		fmt.Println("Error creating Apify run:", err)
		return "", err
	}

	return runData.StorageIDs.Datasets.Default, nil
}

func GetRunResults(ctx context.Context, datasetID string) ([]sentiment.PostInput, error) {
	viper := config.GetViper()

	fetcher := apify.NewFetcher(apify.Config{
		BaseURL: viper.GetString(config.APIFY_X_BASE_URL),
		APIKey:  viper.GetString(config.APIFY_TOKEN),
	})

	sr, err := fetcher.GetRunResultDataset(ctx, datasetID)

	if err != nil {
		fmt.Println("Error getting run result dataset:", err)
		return nil, err
	}

	posts := parseSearchResponse(sr)
	return posts, nil
}
