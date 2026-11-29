package anilist

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGraphQLResponseMustCarryDataOrErrors(t *testing.T) {
	for _, body := range []string{"", "  ", "null", "{}", `{"data":null}`, `{"data":`} {
		t.Run(body, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, body) }))
			defer srv.Close()
			c := NewClient(srv.Client(), WithBaseURL(srv.URL))
			if _, _, err := c.MediaList.GetCollection(context.Background(), 1); err == nil {
				t.Fatal("invalid GraphQL response accepted")
			}
		})
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"data":{"MediaListCollection":{"lists":[]}}}`)
	}))
	defer srv.Close()
	c := NewClient(srv.Client(), WithBaseURL(srv.URL))
	if rows, _, err := c.MediaList.GetCollection(context.Background(), 1); err != nil || len(rows) != 0 {
		t.Fatalf("valid empty collection rejected: %+v %v", rows, err)
	}
}
