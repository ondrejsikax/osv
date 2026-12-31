MY_MODULES = github.com/(ondrejsikavibe|sikalabsvibe)/

# Fetch my modules directly from GitHub, the Go proxy can return an outdated @latest
export GOPRIVATE = github.com/ondrejsikavibe/*,github.com/sikalabsvibe/*

.PHONY: update-my-deps
update-my-deps:
	go get $$(go list -m -f '{{if not (or .Main .Indirect)}}{{.Path}}@latest{{end}}' all | grep -E '^$(MY_MODULES)')
	go mod tidy
