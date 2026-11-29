package anilist

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAuditSDKAniListEmpty200MustNotCertifyEmptyCollection(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusOK) }))
	defer srv.Close()
	c := NewClient(srv.Client(), WithBaseURL(srv.URL))
	rows, _, err := c.MediaList.GetCollection(context.Background(), 123)
	if err == nil {
		t.Fatalf("empty HTTP 200 accepted as complete collection: entries=%d", len(rows))
	}
}
