package aggregator

import (
	"context"
	"time"
)

// Platform identifies which social/news source a post came from.
type Platform string

const (
	PlatformReddit  Platform = "reddit"
	PlatformX       Platform = "x"
	PlatformYouTube Platform = "youtube"
	PlatformTikTok  Platform = "tiktok"
	PlatformNews    Platform = "news"
)

// RawPost is the normalized unit every platform fetcher must produce.
// Everything platform-specific (vote ratios, retweet counts, subreddit
// names, etc.) gets flattened into this shape before it leaves the
// aggregator layer. The sentiment/NLP service downstream only ever
// sees this struct, never platform-specific JSON.
type RawPost struct {
	Platform     Platform  `json:"platform"`
	ExternalID   string    `json:"external_id"`   // platform's native post ID, for de-duping
	Content      string    `json:"content"`       // body text used for sentiment analysis
	Author       string    `json:"author"`        // username/handle, "" if deleted/unknown
	URL          string    `json:"url"`            // permalink back to the source post
	CreatedAt    time.Time `json:"created_at"`
	Virality     Virality  `json:"virality"`
	AuthorMeta   AuthorMeta `json:"author_meta"`
	Keyword      string    `json:"keyword"`        // which tracked keyword surfaced this post
}

// Virality holds engagement signals. Not every platform has every field;
// fetchers leave irrelevant fields at zero rather than faking values.
type Virality struct {
	Score    int `json:"score"`     // upvotes, likes — platform's primary engagement number
	Comments int `json:"comments"`  // reply/comment count
	Shares   int `json:"shares"`    // retweets/reposts, 0 if not applicable
	Views    int `json:"views"`     // impression/view count, 0 if not applicable
}

// AuthorMeta holds signals about the poster, separate from Virality
// (which is about the post). The bot/fake-review filter described in
// Echo's spec consumes these — verified status and follower count are
// classic bot-detection inputs that don't belong mixed into engagement.
type AuthorMeta struct {
	IsVerified       bool `json:"is_verified"`        // legacy/blue-check verification, platform-dependent meaning
	IsBlueVerified   bool `json:"is_blue_verified"`    // paid verification tier, where the platform distinguishes it
	FollowerCount    int  `json:"follower_count"`
	FollowingCount   int  `json:"following_count"`
	AccountAgeKnown  bool `json:"account_age_known"`   // false if the platform didn't supply a creation date
}

// FetchParams is what a subscriber's tracked keyword search compiles down to.
type FetchParams struct {
	Keyword []string
	Limit   int       // max posts to return, fetcher clamps to its own ceiling
	Since   time.Time // only return posts created after this (zero value = no floor)
}

// SourceFetcher is the contract for pulling posts from one platform.
// Swapping X for a paid third-party provider, or adding TikTok later,
// means writing a new implementation of this interface — nothing else
// in the pipeline changes.
type SourceFetcher interface {
	Platform() Platform
	Fetch(ctx context.Context, params FetchParams) ([]RawPost, error)
}