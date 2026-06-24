package apify

import "time"

// searchRequest mirrors the provider's documented request body.
// Bool filters default false; omit none of them since the provider's
// schema expects every key present.
type SearchRequest struct {
	FilterBlueVerified    bool     `json:"filter:blue_verified"`
	FilterConsumerVideo   bool     `json:"filter:consumer_video"`
	FilterHasEngagement   bool     `json:"filter:has_engagement"`
	FilterHashtags        bool     `json:"filter:hashtags"`
	FilterImages          bool     `json:"filter:images"`
	FilterLinks           bool     `json:"filter:links"`
	FilterMedia           bool     `json:"filter:media"`
	FilterMentions        bool     `json:"filter:mentions"`
	FilterNativeVideo     bool     `json:"filter:native_video"`
	FilterNativeRetweets  bool     `json:"filter:nativeretweets"`
	FilterNews            bool     `json:"filter:news"`
	FilterProVideo        bool     `json:"filter:pro_video"`
	FilterQuote           bool     `json:"filter:quote"`
	FilterReplies         bool     `json:"filter:replies"`
	FilterSafe            bool     `json:"filter:safe"`
	FilterSpaces          bool     `json:"filter:spaces"`
	FilterTwimg           bool     `json:"filter:twimg"`
	FilterVideos          bool     `json:"filter:videos"`
	FilterVine            bool     `json:"filter:vine"`
	From                  string   `json:"from"`
	IncludeNativeRetweets bool     `json:"include:nativeretweets"`
	Lang                  string   `json:"lang"`
	SearchTerms           []string `json:"searchTerms"`
	TwitterContent        string   `json:"twitterContent"`
	QueryType			 string   `json:"queryType"`
}

type MinimalSearchRequest struct {
	Since          time.Time `json:"since"`
	From           time.Time `json:"from"`
	SearchTerms    []string  `json:"searchTerms"`
	TwitterContent string    `json:"twitterContent"`
}

// searchResponse is a JSON array of tweet objects, per the sample payload.
type SearchResponse []TweetItem

// tweetItem models only the fields we extract. The provider's payload
// has far more (media variants, card metadata, quoted-tweet trees,
// raw GraphQL leftovers) that are noise for sentiment analysis.
type TweetItem struct {
	Type            string    `json:"type"`
	ID              string    `json:"id"`
	URL             string    `json:"url"`
	Text            string    `json:"text"`
	RetweetCount    int       `json:"retweetCount"`
	ReplyCount      int       `json:"replyCount"`
	LikeCount       int       `json:"likeCount"`
	QuoteCount      int       `json:"quoteCount"`
	ViewCount       int       `json:"viewCount"`
	CreatedAt       string    `json:"createdAt"` // e.g. "Sun Jun 21 23:59:59 +0000 2026"
	Lang            string    `json:"lang"`
	BookmarkCount   int       `json:"bookmarkCount"`
	IsReply         bool      `json:"isReply"`
	IsQuote         bool      `json:"isQuote"`
	Author          TweetUser `json:"author"`
	SearchTermIndex int       `json:"searchTermIndex"`
}

type TweetUser struct {
	UserName          string `json:"userName"`
	Name              string `json:"name"`
	ID                string `json:"id"`
	IsVerified        bool   `json:"isVerified"`
	IsBlueVerified    bool   `json:"isBlueVerified"`
	Followers         int    `json:"followers"`
	Following         int    `json:"following"`
	StatusesCount     int    `json:"statusesCount"`
	CreatedAt         string `json:"createdAt"` // account creation date
	PossiblySensitive bool   `json:"possiblySensitive"`
}

// RunStatusResponse is the top-level response from the Apify run-status endpoint.
type RunStatusResponse struct {
	Data RunData `json:"data"`
}



type RunData struct {
	ID                          string         `json:"id"`
	ActID                       string         `json:"actId"`
	UserID                      string         `json:"userId"`
	StartedAt                   time.Time      `json:"startedAt"`
	FinishedAt                  *time.Time     `json:"finishedAt"` // null while the run is still in progress
	Status                      string         `json:"status"`
	Meta                        RunMeta        `json:"meta"`
	Stats                       RunStats       `json:"stats"`
	Options                     RunOptions     `json:"options"`
	BuildID                     string         `json:"buildId"`
	DefaultKeyValueStoreID      string         `json:"defaultKeyValueStoreId"`
	DefaultDatasetID            string         `json:"defaultDatasetId"`
	DefaultRequestQueueID       string         `json:"defaultRequestQueueId"`
	StorageIDs                  StorageIDs     `json:"storageIds"`
	PricingInfo                 PricingInfo    `json:"pricingInfo"`
	ChargedEventCounts          map[string]int `json:"chargedEventCounts"`
	PlatformUsageBillingModel   string         `json:"platformUsageBillingModel"`
	AccountedChargedEventCounts map[string]int `json:"accountedChargedEventCounts"`
	GeneralAccess               string         `json:"generalAccess"`
	BuildNumber                 string         `json:"buildNumber"`
	ContainerURL                string         `json:"containerUrl"`
	UsageTotalUsd               float64        `json:"usageTotalUsd"`
}

type RunMeta struct {
	Origin    string `json:"origin"`
	UserAgent string `json:"userAgent"`
}

type RunStats struct {
	InputBodyLen   int `json:"inputBodyLen"`
	MigrationCount int `json:"migrationCount"`
	RebootCount    int `json:"rebootCount"`
	RestartCount   int `json:"restartCount"`
	ResurrectCount int `json:"resurrectCount"`
	ComputeUnits   int `json:"computeUnits"`
}

type RunOptions struct {
	Build                        string  `json:"build"`
	TimeoutSecs                  int     `json:"timeoutSecs"`
	MemoryMbytes                 int     `json:"memoryMbytes"`
	MaxItems                     int     `json:"maxItems"`
	MaxTotalChargeUsd            float64 `json:"maxTotalChargeUsd"`
	IsMaxTotalChargeUsdSetByUser bool    `json:"isMaxTotalChargeUsdSetByUser"`
	DiskMbytes                   int     `json:"diskMbytes"`
}

type StorageIDs struct {
	KeyValueStores KeyValueStoreIDs `json:"keyValueStores"`
	Datasets       DatasetIDs       `json:"datasets"`
	RequestQueues  RequestQueueIDs  `json:"requestQueues"`
}

type KeyValueStoreIDs struct {
	Default string `json:"default"`
}

type DatasetIDs struct {
	Default string `json:"default"`
}

type RequestQueueIDs struct {
	Default string `json:"default"`
}

type PricingInfo struct {
	MinimalMaxTotalChargeUsd            *float64        `json:"minimalMaxTotalChargeUsd"` // null observed in sample
	PricingModel                        string          `json:"pricingModel"`
	IsPriceChangeNotificationSuppressed bool            `json:"isPriceChangeNotificationSuppressed"`
	ReasonForChange                     string          `json:"reasonForChange"`
	StartedAt                           time.Time       `json:"startedAt"`
	CreatedAt                           time.Time       `json:"createdAt"`
	ApifyMarginPercentage               float64         `json:"apifyMarginPercentage"`
	NotifiedAboutFutureChangeAt         time.Time       `json:"notifiedAboutFutureChangeAt"`
	PricingPerEvent                     PricingPerEvent `json:"pricingPerEvent"`
}

type PricingPerEvent struct {
	ActorChargeEvents map[string]ActorChargeEvent `json:"actorChargeEvents"`
}

type ActorChargeEvent struct {
	EventTitle       string  `json:"eventTitle"`
	EventDescription string  `json:"eventDescription"`
	IsOneTimeEvent   bool    `json:"isOneTimeEvent"`
	IsPrimaryEvent   bool    `json:"isPrimaryEvent"`
	EventPriceUsd    float64 `json:"eventPriceUsd"`
}
