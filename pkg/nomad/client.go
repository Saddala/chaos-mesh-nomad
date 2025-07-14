/*
Copyright 2023.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package nomad

import (
	"github.com/hashicorp/nomad/api"
)

// Client is a client for the Nomad API.
type Client struct {
	client *api.Client
}

// NewClient creates a new Nomad API client.
func NewClient(address string, token string) (*Client, error) {
	config := api.DefaultConfig()
	config.Address = address
	config.SecretID = token

	client, err := api.NewClient(config)
	if err != nil {
		return nil, err
	}

	return &Client{
		client: client,
	}, nil
}

// GetNodes returns a list of nodes that match the given filter.
func (c *Client) GetNodes(filter string) ([]*api.Node, error) {
	nodes, _, err := c.client.Nodes().List(&api.QueryOptions{Filter: filter})
	if err != nil {
		return nil, err
	}
	return nodes, nil
}

// GetJobs returns a list of jobs that match the given filter.
func (c *Client) GetJobs(filter string) ([]*api.JobListStub, error) {
	jobs, _, err := c.client.Jobs().List(&api.QueryOptions{Filter: filter})
	if err != nil {
		return nil, err
	}
	return jobs, nil
}

// GetAllocations returns a list of allocations that match the given filter.
func (c *Client) GetAllocations(filter string) ([]*api.Allocation, error) {
	allocations, _, err := c.client.Allocations().List(&api.QueryOptions{Filter: filter})
	if err != nil {
		return nil, err
	}
	return allocations, nil
}

// DrainNode drains a node.
func (c *Client) DrainNode(nodeID string, drainSpec api.NodeDrainUpdate) (*api.NodeDrainUpdateResponse, error) {
	resp, _, err := c.client.Nodes().UpdateDrain(nodeID, drainSpec, &api.WriteOptions{})
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// UpdateJobScale updates the scale of a job.
func (c *Client) UpdateJobScale(jobID string, scale int) (*api.JobScaleStatusResponse, error) {
	status, _, err := c.client.Jobs().ScaleStatus(jobID, &api.QueryOptions{})
	if err != nil {
		return nil, err
	}

	for group, counts := range status.TaskGroups {
		target := counts
		target.Count = scale
		status.TaskGroups[group] = target
	}

	resp, _, err := c.client.Jobs().UpdateScale(jobID, status, &api.WriteOptions{})
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// StopJob stops a job.
func (c *Client) StopJob(jobID string) (string, error) {
	evalID, _, err := c.client.Jobs().Deregister(jobID, false, &api.WriteOptions{})
	if err != nil {
		return "", err
	}
	return evalID, nil
}

// StopAllocation stops an allocation.
func (c *Client) StopAllocation(allocID string) error {
	_, err := c.client.Allocations().Stop(allocID, &api.WriteOptions{})
	return err
}
