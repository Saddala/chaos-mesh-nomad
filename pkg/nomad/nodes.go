package nomad

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// Node represents a Nomad node.
type Node struct {
	ID   string `json:"ID"`
	Name string `json:"Name"`
}

// GetNode fetches a node by ID from /v1/node/{id}.
func (c *Client) GetNode(ctx context.Context, id string) (*Node, error) {
	if id == "" {
		return nil, fmt.Errorf("id cannot be empty")
	}
	url := fmt.Sprintf("%s/v1/node/%s", c.baseURL, id)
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
		return nil, fmt.Errorf("get node: status %d: %s", resp.StatusCode, string(body))
	}

	var node Node
	if err := json.NewDecoder(resp.Body).Decode(&node); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}
	return &node, nil
}

// ListNodes retrieves all nodes from /v1/nodes.
func (c *Client) ListNodes(ctx context.Context) ([]Node, error) {
	url := fmt.Sprintf("%s/v1/nodes", c.baseURL)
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
		return nil, fmt.Errorf("list nodes: status %d: %s", resp.StatusCode, string(body))
	}

	var nodes []Node
	if err := json.NewDecoder(resp.Body).Decode(&nodes); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}
	return nodes, nil
}
