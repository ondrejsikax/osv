MY_MODULES = github.com/(ondrejsikavibe|sikalabsvibe)/

# Fetch my modules directly from GitHub, the Go proxy can return an outdated @latest
export GOPRIVATE = github.com/ondrejsikavibe/*,github.com/sikalabsvibe/*

# Use SSH for my private repositories, git has no credentials for HTTPS
export GIT_CONFIG_COUNT = 1
export GIT_CONFIG_KEY_0 = url.git@github.com:ondrejsikavibe/.insteadOf
export GIT_CONFIG_VALUE_0 = https://github.com/ondrejsikavibe/

.PHONY: update-my-deps
update-my-deps:
	go get $$(go list -m -f '{{if not (or .Main .Indirect)}}{{.Path}}@latest{{end}}' all | grep -E '^$(MY_MODULES)')
	go mod tidy
