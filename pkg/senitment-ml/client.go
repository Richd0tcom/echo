package sentiment

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

// Config holds connection details for your sentiment ML API.
type Config struct {
	BaseURL string // e.g. "https://ml.internal.echo.app/v1/analyze"
}

// Client sends RawPosts to the ML API and returns structured sentiment results.
type Client struct {
	httpClient *http.Client
	baseURL    string
}

func NewClient(cfg Config) *Client {
	return &Client{
		httpClient: &http.Client{}, // sentiment inference can be slower than a simple fetch
		baseURL:    cfg.BaseURL,
	}
}

// Analyze sends a batch of posts for sentiment scoring. Batch rather
// than one-call-per-post — both for ML API efficiency and so a single
// polling cycle's results come back as one unit to persist.
func (c *Client) Analyze(ctx context.Context, posts []PostInput) ([]Result, error) {
	if len(posts) == 0 {
		return nil, nil
	}

	fmt.Println("Inspecting posts before sending to sentiment ML API:")
	// for i := 0; i < len(posts)/ 4; i++ {
	// 	fmt.Println("  - PostID:", posts[i].PostID)
	// 	fmt.Println("    post:", posts[i])
	// }

	p := posts[:100]

	reqBody := buildRequest(p)

	fmt.Println("sending request to sentiment ML API with", len(p), "posts")
	payload, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("sentiment analyze: marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL, bytes.NewReader(payload))
	if err != nil {
		return nil, fmt.Errorf("sentiment analyze: build request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("sentiment analyze: request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return nil, fmt.Errorf("sentiment analyze: unexpected status %d", resp.StatusCode)
	}

	var ar AnalysisResponse
	if err := json.NewDecoder(resp.Body).Decode(&ar); err != nil {
		return nil, fmt.Errorf("sentiment analyze: decode response: %w", err)
	}

	return ar.Results, nil
}