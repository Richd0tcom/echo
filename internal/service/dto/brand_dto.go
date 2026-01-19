package dto

import "time"


type BrandSentimentResponse struct {
	Score          string          `json:"score"`
	MentionCount   int             `json:"mention_count"`
	PositiveCount  int             `json:"positive_count"`
	NeutralCount   int             `json:"neutral_count"`
	NegativeCount  int             `json:"negative_count"`
	TopKeywords    any          `json:"top_keywords"`
	LastUpdated    time.Time       `json:"last_updated"`
}