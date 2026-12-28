package gorillamuxlogic_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/arran4/gorillamuxlogic"
	"github.com/gorilla/mux"
)

func Example() {
	hasParam := func(name string) mux.MatcherFunc {
		return func(r *http.Request, _ *mux.RouteMatch) bool {
			return r.URL.Query().Has(name)
		}
	}

	// Match searches by text or category, except in preview mode.
	router := mux.NewRouter()
	router.HandleFunc("/catalog", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}).MatcherFunc(gorillamuxlogic.And(
		gorillamuxlogic.Or(hasParam("q"), hasParam("category")),
		gorillamuxlogic.Not(hasParam("preview")),
	))

	for _, target := range []string{
		"/catalog?q=go",
		"/catalog?category=books",
		"/catalog",
		"/catalog?q=go&preview",
	} {
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, target, nil))
		fmt.Println(target, rec.Code)
	}
	// Output:
	// /catalog?q=go 204
	// /catalog?category=books 204
	// /catalog 404
	// /catalog?q=go&preview 404
}

func TestReadmeExample(t *testing.T) {
	read := func(path string) string {
		t.Helper()
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return strings.ReplaceAll(string(data), "\r\n", "\n")
	}

	// The first Go block in the README is an excerpt of Example.
	_, after, _ := strings.Cut(read("readme.md"), "```go\n")
	snippet, _, ok := strings.Cut(after, "\n```")
	source := strings.ReplaceAll(read("example_test.go"), "\n\t", "\n")
	if !ok || snippet == "" || !strings.Contains(source, "\n"+snippet+"\n") {
		t.Fatal("keep the README usage snippet in sync with Example in example_test.go")
	}
}
