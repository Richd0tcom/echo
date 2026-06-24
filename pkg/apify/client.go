package apify


import (
	"strings"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

)

const ( 
	
	defaultBaseURL = "https://api.example-x-provider.com/v1/search" // replace with the provider's real endpoint

	XActorEndpoint = "actors/kaitoeasyapi~twitter-x-data-tweet-scraper-pay-per-result-cheapest/runs"
	XActorDatasetEndpoint = "/datasets/%s/items"

)

// Config holds connection details for the third-party provider.
type Config struct {
	BaseURL string // override for testing; defaults to the provider's documented endpoint
	APIKey  string // sent however the provider's docs specify (header shown below — adjust to match)
}

// Fetcher implements aggregator.SourceFetcher against the paid X data provider.
type Fetcher struct {
	httpClient *http.Client
	baseURL    string
	apiKey     string
}

func NewFetcher(cfg Config) *Fetcher {
	baseURL := cfg.BaseURL
	if baseURL == "" {
		baseURL = defaultBaseURL
	}
	return &Fetcher{
		httpClient: &http.Client{Timeout: 45 * time.Second},
		baseURL:    baseURL,
		apiKey:     cfg.APIKey,
	}
}

// func (f *Fetcher) Platform() aggregator.Platform {
// 	return aggregator.PlatformX
// }


// Fetch builds the provider's request body dynamically from FetchParams —
// this is the "user provides keywords, we search on their behalf" path.
// Time window defaults to the last 24h ending now if Since is zero;
// callers driving a polling loop should always set Since explicitly.
func (f *Fetcher) CreateRun(ctx context.Context, params MinimalSearchRequest) (RunData, error) {

	reqBody := buildRequestBody(params)

	payload, err := json.Marshal(reqBody)
	if err != nil {
		return RunData{}, fmt.Errorf("x fetch: marshal request: %w", err)
	}

	url:= buildRunUrl(f.baseURL, f.apiKey)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(payload))
	if err != nil {
		return RunData{}, fmt.Errorf("x fetch: build request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")


	resp, err := f.httpClient.Do(req)
	if err != nil {
		return RunData{}, fmt.Errorf("x fetch: request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusTooManyRequests {
		return RunData{}, fmt.Errorf("x fetch: rate limited (429)")
	}
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return RunData{}, fmt.Errorf("x fetch: unexpected status %d", resp.StatusCode)
	}

	var rd RunStatusResponse
	if err := json.NewDecoder(resp.Body).Decode(&rd); err != nil {
		return RunData{}, fmt.Errorf("x fetch: decode response: %w", err)
	}

	return rd.Data, nil
}

func buildRunUrl(baseURL, apiKey string) string {
	return  baseURL + XActorEndpoint + "?token=" + apiKey
}

func buildDatasetEndpoint(baseUrl, apiKey, datasetID string) string {
	return baseUrl + fmt.Sprintf(XActorDatasetEndpoint, datasetID) + "?token=" + apiKey
}
	
func (f *Fetcher) GetRunResultDataset(ctx context.Context, datasetID string) (SearchResponse, error) {

	url:= buildDatasetEndpoint(f.baseURL, f.apiKey, datasetID)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("x fetch: build request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")


	resp, err := f.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("x fetch: request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusTooManyRequests {
		return nil, fmt.Errorf("x fetch: rate limited (429)")
	}
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return nil, fmt.Errorf("x fetch: unexpected status %d", resp.StatusCode)
	}

	var sr SearchResponse
	if err := json.NewDecoder(resp.Body).Decode(&sr); err != nil {
		return nil, fmt.Errorf("x fetch: decode response: %w", err)
	}

	return sr, nil
}

// buildRequestBody translates our generic FetchParams into the provider's
// specific schema. Filters are left at their safe defaults (no media-only,
// no replies-only, etc.) since Echo wants the broadest organic signal;
// expose these as Config fields later if a brand wants to tune them.
func buildRequestBody(params MinimalSearchRequest) SearchRequest {
	since := params.Since
	until := time.Now().UTC()
	if since.IsZero() {
		fmt.Println("since is zero ", params.Since)
		since = until.Add(-24 * time.Hour)
	}
	var searchparams strings.Builder

	searchparams.WriteString("(")

	for _, term := range params.SearchTerms {
		if term == "" {
			continue
		}
		searchparams.WriteString(term + " ")
		searchparams.WriteString("OR ")
	}

	searchparams.WriteString(")")

	dateClause := fmt.Sprintf("%s since:%s until:%s",
		searchparams.String(),
		since.UTC().Format("2006-01-02_15:04:05_UTC"),
		until.Format("2006-01-02_15:04:05_UTC"),
	)

	fmt.Println("Search params:", dateClause)

	return SearchRequest{
		// all filter:* fields intentionally left false — broadest organic capture
		From:                  "",
		IncludeNativeRetweets: false,
		Lang:                  "en",
		SearchTerms:           []string{dateClause},
		QueryType:             "Latest",
	}
}

