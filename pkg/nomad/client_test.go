package nomad

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-logr/logr"
)

func testLogger() logr.Logger {
	return logr.Discard()
}

func TestSubmitJob(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Fatalf("expected POST, got %s", r.Method)
		}
		if r.URL.Path != "/v1/jobs" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	c := NewClient(srv.URL, nil, testLogger())
	err := c.SubmitJob(context.Background(), &Job{ID: "abc", Name: "test"})
	if err != nil {
		t.Fatalf("SubmitJob returned error: %v", err)
	}
}

func TestSubmitJob_Error(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte("boom"))
	}))
	defer srv.Close()

	c := NewClient(srv.URL, nil, testLogger())
	err := c.SubmitJob(context.Background(), &Job{ID: "abc", Name: "test"})
	if err == nil {
		t.Fatalf("expected error, got nil")
	}
}

func TestGetJob(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Fatalf("expected GET, got %s", r.Method)
		}
		if r.URL.Path != "/v1/job/abc" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		_, _ = w.Write([]byte(`{"ID":"abc","Name":"test"}`))
	}))
	defer srv.Close()

	c := NewClient(srv.URL, nil, testLogger())
	job, err := c.GetJob(context.Background(), "abc")
	if err != nil {
		t.Fatalf("GetJob returned error: %v", err)
	}
	if job.ID != "abc" {
		t.Fatalf("unexpected job: %+v", job)
	}
}

func TestGetJob_Error(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	c := NewClient(srv.URL, nil, testLogger())
	_, err := c.GetJob(context.Background(), "abc")
	if err == nil {
		t.Fatalf("expected error, got nil")
	}
}

func TestListJobs(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Fatalf("expected GET, got %s", r.Method)
		}
		if r.URL.Path != "/v1/jobs" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		_, _ = w.Write([]byte(`[{"ID":"1","Name":"a"},{"ID":"2","Name":"b"}]`))
	}))
	defer srv.Close()

	c := NewClient(srv.URL, nil, testLogger())
	jobs, err := c.ListJobs(context.Background())
	if err != nil {
		t.Fatalf("ListJobs returned error: %v", err)
	}
	if len(jobs) != 2 {
		t.Fatalf("expected 2 jobs, got %d", len(jobs))
	}
}

func TestListJobs_Error(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	c := NewClient(srv.URL, nil, testLogger())
	_, err := c.ListJobs(context.Background())
	if err == nil {
		t.Fatalf("expected error, got nil")
	}
}

func TestDeleteJob(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete {
			t.Fatalf("expected DELETE, got %s", r.Method)
		}
		if r.URL.Path != "/v1/job/abc" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	c := NewClient(srv.URL, nil, testLogger())
	err := c.DeleteJob(context.Background(), "abc")
	if err != nil {
		t.Fatalf("DeleteJob returned error: %v", err)
	}
}

func TestDeleteJob_Error(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	c := NewClient(srv.URL, nil, testLogger())
	err := c.DeleteJob(context.Background(), "abc")
	if err == nil {
		t.Fatalf("expected error, got nil")
	}
}
