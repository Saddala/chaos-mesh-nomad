package nomad

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/go-logr/logr"
)

// Job represents a minimal Nomad job used for registration and queries.
// This structure can be extended with additional fields as needed.
type Job struct {
	ID   string `json:"ID"`
	Name string `json:"Name"`
}

// Client interacts with the Nomad Jobs API.
type Client struct {
	baseURL    string
	httpClient *http.Client
	logger     logr.Logger
}

// NewClient returns a Client configured with the given base URL. If httpClient is nil,
// http.DefaultClient will be used. The baseURL should point to the Nomad server, for example:
// "http://127.0.0.1:4646".
func NewClient(baseURL string, httpClient *http.Client, logger logr.Logger) *Client {
	if httpClient == nil {
		httpClient = http.DefaultClient
	}
	return &Client{
		baseURL:    strings.TrimRight(baseURL, "/"),
		httpClient: httpClient,
		logger:     logger,
	}
}

// SubmitJob registers or updates a Nomad job via the /v1/jobs endpoint.
func (c *Client) SubmitJob(ctx context.Context, job *Job) error {
	if job == nil {
		return fmt.Errorf("job cannot be nil")
	}
	payload, err := json.Marshal(job)
	if err != nil {
		return fmt.Errorf("marshal job: %w", err)
	}
	url := fmt.Sprintf("%s/v1/jobs", c.baseURL)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("submit job: status %d: %s", resp.StatusCode, string(body))
	}

	c.logger.Info("job submitted", "id", job.ID)
	return nil
}

// GetJob fetches a job by ID from /v1/job/{id}.
func (c *Client) GetJob(ctx context.Context, id string) (*Job, error) {
	if id == "" {
		return nil, fmt.Errorf("id cannot be empty")
	}
	url := fmt.Sprintf("%s/v1/job/%s", c.baseURL, id)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("get job: status %d: %s", resp.StatusCode, string(body))
	}

	var job Job
	if err := json.NewDecoder(resp.Body).Decode(&job); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}
	return &job, nil
}

// ListJobs retrieves all jobs from /v1/jobs.
func (c *Client) ListJobs(ctx context.Context) ([]Job, error) {
	url := fmt.Sprintf("%s/v1/jobs", c.baseURL)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("list jobs: status %d: %s", resp.StatusCode, string(body))
	}

	var jobs []Job
	if err := json.NewDecoder(resp.Body).Decode(&jobs); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}
	return jobs, nil
}

// DeleteJob deregisters a job from /v1/job/{id}.
func (c *Client) DeleteJob(ctx context.Context, id string) error {
	if id == "" {
		return fmt.Errorf("id cannot be empty")
	}
	url := fmt.Sprintf("%s/v1/job/%s", c.baseURL, id)
	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, url, nil)
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("delete job: status %d: %s", resp.StatusCode, string(body))
	}

	c.logger.Info("job deleted", "id", id)
	return nil
}
