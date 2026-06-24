package sentiment

import "time"

// AnalysisRequest is what we send to the ML API: just the post IDs and
// text content. The ML service doesn't need engagement/author metadata —
// that's for Echo's own bot-filter and virality scoring, not sentiment.
type AnalysisRequest struct {
	Posts []PostInput `json:"posts"`
}

type PostMetadata struct {
	Likes                string `json:"likes"`
	Reposts              string `json:"reposts"`
	CommentsCount        string `json:"comments_count"`
	ViewCount            string `json:"view_count"`
	FollowerCount        string `json:"follower_count"`
	FollowingCount       string `json:"following_count"`
	IsVerified           string `json:"is_verified"`
	IsBlueVerified       string `json:"is_blue_verified"`
	AccountAgeDays       string `json:"account_age_days"`
	Upvotes              string `json:"upvotes"`
	UpvoteRatio          string `json:"upvote_ratio"`
	SubredditSubscribers string `json:"subreddit_subscribers"`
	AwardsCount          string `json:"awards_count"`
	ThreadTitle          string `json:"thread_title"`
}

type PostInput struct {
	PostID       string       `json:"post_id"`
	Text         string       `json:"text"`
	Platform     string       `json:"platform"`
	PostMetadata PostMetadata `json:"metadata"`
	CreatedAt    time.Time    `json:"-"`
	PostUrl      string       `json:"-"`
	PostAuthor    string       `json:"-"`
}

// AnalysisResponse mirrors the ML API's documented response shape exactly.
type AnalysisResponse struct {
	Results []Result `json:"results"`
}

type Result struct {
	PostID         string  `json:"post_id"`
	SentimentScore float64 `json:"sentiment_score"`
	Joy            float64 `json:"joy"`
	Anger          float64 `json:"anger"`
	Fear           float64 `json:"fear"`
	Sadness        float64 `json:"sadness"`
	IsSarcastic    bool    `json:"is_sarcastic"`
	IsPotentialBot bool    `json:"is_potential_bot"`
	Language       string  `json:"language"`
	Urgency        string  `json:"urgency"`

	Platform         string `json:"platform"`
	PublicImageScore int    `json:"public_image_score"`
}

// buildRequest extracts exactly what the ML API needs from a batch of
// RawPosts, using ExternalID as PostID so results can be joined back
// to the original mention after the round trip.
func buildRequest(posts []PostInput) AnalysisRequest {
	return AnalysisRequest{Posts: posts}
}
