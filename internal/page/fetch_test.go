package page

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestFetchResolvesImagesAfterRedirect(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/blog", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/blog/", http.StatusMovedPermanently)
	})
	mux.HandleFunc("/blog/", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, `<html><body><img src="a.jpg" alt="a"></body></html>`)
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	snap, err := (&HTTPFetcher{Client: srv.Client()}).Fetch(context.Background(), srv.URL+"/blog")
	if err != nil {
		t.Fatal(err)
	}
	if snap.URL != srv.URL+"/blog" {
		t.Errorf("в листе должен остаться присланный адрес: %q", snap.URL)
	}
	if len(snap.Images) != 1 || snap.Images[0].Src != srv.URL+"/blog/a.jpg" {
		t.Errorf("src должен считаться от адреса после перенаправления: %+v", snap.Images)
	}
}
