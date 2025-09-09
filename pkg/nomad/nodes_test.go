package nomad

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestListNodes(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Fatalf("expected GET, got %s", r.Method)
		}
		if r.URL.Path != "/v1/nodes" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`[{"ID":"n1","Name":"node1"}]`))
	}))
	defer srv.Close()

	c := NewClient(srv.URL, nil, testLogger())
	nodes, err := c.ListNodes(context.Background())
	if err != nil {
		t.Fatalf("ListNodes returned error: %v", err)
	}
	if len(nodes) != 1 || nodes[0].ID != "n1" {
		t.Fatalf("unexpected nodes: %#v", nodes)
	}
}

func TestGetNode(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Fatalf("expected GET, got %s", r.Method)
		}
		if r.URL.Path != "/v1/node/n1" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"ID":"n1","Name":"node1"}`))
	}))
	defer srv.Close()

	c := NewClient(srv.URL, nil, testLogger())
	node, err := c.GetNode(context.Background(), "n1")
	if err != nil {
		t.Fatalf("GetNode returned error: %v", err)
	}
	if node.ID != "n1" {
		t.Fatalf("unexpected node: %#v", node)
	}
}
