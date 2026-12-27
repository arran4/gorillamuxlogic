package gorillamuxlogic_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"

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
