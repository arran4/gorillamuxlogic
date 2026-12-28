# Gorilla Mux Logic

Combine Gorilla Mux matchers with `And` (all must match), `Or` (at least one must match), and `Not` (invert a match).

## Usage

Match a `/catalog` request when it has a `q` or `category` parameter, but not
when it has a `preview` parameter:

```go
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
```

For example, `/catalog?q=go` reaches the handler, but `/catalog?q=go&preview`
does not. Run the [complete example](example_test.go) to try four requests
in memory:

```sh
go test -run '^Example$' -v .
```

For more examples, run the [basic](examples/basic/main.go) and
[advanced](examples/advanced/main.go) programs to see matching and
non-matching requests, or start the [local server](examples/main.go):

```sh
go run ./examples/basic
go run ./examples/advanced
go run ./examples
```

## License

This project is licensed under the [MIT License](LICENSE).

## Edge Cases and Nil Policies

The combinators have specific behavior regarding empty and `nil` inputs to ensure predictable operation:

- `And()` with zero matchers returns a matcher that always returns `true`.
  - **Warning**: If you are dynamically constructing an authorization or filtering slice, be careful. An accidentally empty slice passed to `And()` acts as a "match-all" and will allow all requests to proceed.
- `Or()` with zero matchers returns a matcher that always returns `false`.
- `nil` matchers provided to `And`, `Or`, or `Not` are considered programmer errors. Passing a `nil` `mux.MatcherFunc` will cause an immediate panic during route construction time, pinpointing the invalid matcher, rather than failing intermittently later during request processing.

## Go Version Compatibility

- **Minimum Supported Version:** Go 1.21.
- **Currently Tested Versions:** Go 1.21, Go 1.26 (oldstable), and Go 1.27 (stable).
- **Static Analysis (vet):** Only runs on the latest stable version (Go 1.27).
- **Release Verification:** The release gate in CI explicitly requires the success of tests across the entire version matrix before publishing.

## Installation

To add this package to your project, run:

```
go get github.com/arran4/gorillamuxlogic
```
