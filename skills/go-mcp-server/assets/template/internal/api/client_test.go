package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func TestReadsRetryWritesDoNot(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()
	c, err := New("Bearer t", srv.URL)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := c.Get(context.Background(), "items", nil); err == nil {
		t.Fatal("want error on 500")
	}
	if got := hits.Swap(0); got != maxRetries+1 {
		t.Errorf("GET attempts = %d, want %d", got, maxRetries+1)
	}
	if _, err := c.Write(context.Background(), http.MethodPost, "items", nil, map[string]any{"x": 1}); err == nil {
		t.Fatal("want error on 500")
	}
	if got := hits.Load(); got != 1 {
		t.Errorf("POST attempts = %d, want exactly 1", got)
	}
}

func TestPathCannotEscapeBase(t *testing.T) {
	c, _ := New("t", "https://api.example.com/v1/")
	for _, p := range []string{"../admin", "https://evil.example/x"} {
		if _, err := c.resolve(p, nil); err == nil {
			t.Errorf("resolve(%q) should fail", p)
		}
	}
	u, err := c.resolve("/items/7", Query{"q": "a b", "skip": nil})
	if err != nil || u.String() != "https://api.example.com/v1/items/7?q=a+b" {
		t.Errorf("resolve = %v, %v", u, err)
	}
}

func TestBearerPrefixAndUnwrap(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer abc" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.Write([]byte(`{"data":{"id":7}}`))
	}))
	defer srv.Close()
	c, _ := New("bearer abc", srv.URL)
	got, err := GetAs[struct{ ID int }](context.Background(), c, "items/7", nil)
	if err != nil || got.ID != 7 {
		t.Errorf("GetAs = %+v, %v", got, err)
	}
}
