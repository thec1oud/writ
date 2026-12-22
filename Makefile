# Makefile — the single entry point for checking this repository. Run `make` or
# `make help` for the list of targets.
#
# One Makefile, at the root, and none anywhere else (ADR 0005): the Go code is
# three modules in one workspace, and `go` reaches all of their packages from
# here, so per-directory makefiles would only give a new developer more than one
# place to look. Whoever opens this repository types `make help` once and sees
# the whole contract.
#
# Nothing in this file touches a server, a cloud resource or the git remote.
#
# Targets land with the code they drive, so that no target here is one that
# does not work. What is still to come is listed at the foot of the file.

SHELL := /usr/bin/env bash
.SHELLFLAGS := -eu -o pipefail -c
MAKEFLAGS += --warn-undefined-variables --no-builtin-rules
.DEFAULT_GOAL := help

# GNU Make 4.0 or newer is required (ADR 0006). macOS still ships GNU Make 3.81
# as /usr/bin/make, where .SHELLFLAGS above is silently ignored: recipes would
# run without -e and without pipefail, and a command failing in the middle of a
# recipe would pass unnoticed. Fail loudly instead, and say what to install.
ifeq ($(filter 4.% 5.%,$(MAKE_VERSION)),)
$(error GNU Make 4.0 or newer is required, found $(MAKE_VERSION). \
On macOS: brew install make, then use `gmake` instead of `make`.)
endif

# ---------------------------------------------------------------------------
# Configuration
# ---------------------------------------------------------------------------

GO        ?= go
GOFLAGS   ?=
BUILD_DIR ?= build

# Pinned development tools are built here. abspath so that `go -C tools build
# -o ...` lands in the right place whether BUILD_DIR is relative or absolute.
TOOLS_BIN := $(abspath $(BUILD_DIR))/tools

# The modules that ship, as `go` package patterns. `./...` stops at a nested
# module, so each one is named; the workspace lets one command take all of them.
# tools/ is left out on purpose: it has no packages of its own.
GO_PACKAGES := ./... ./sdk/...

# Every module, for the commands that work on one module at a time.
MODULES := . sdk tools

# macOS has no sha256sum; it ships shasum. Both take the same arguments and
# print the same "<hash>  <name>" format.
SHA256 := $(shell command -v sha256sum >/dev/null 2>&1 && echo 'sha256sum' || echo 'shasum -a 256')

# Parsed from go.mod, so there is one source of truth for the minimum Go version.
REQUIRED_GO := $(shell sed -n 's/^go \([0-9][0-9.]*\).*/\1/p' go.mod)

# shellcheck is not written in Go, so it cannot live in tools/go.mod with the
# linter. It is pinned instead as an upstream release archive whose checksum is
# recorded in tools/shellcheck.sha256 (ADR 0007).
SHELLCHECK_VERSION ?= v0.11.0
SHELLCHECK_SUMS    := tools/shellcheck.sha256
# uname -m says arm64 on macOS and aarch64 on Linux for the same CPU; upstream
# names its archives aarch64 for both.
SHELLCHECK_PLATFORM := $(shell uname -s | tr 'A-Z' 'a-z').$(shell uname -m | sed 's/^arm64$$/aarch64/')
SHELLCHECK_ASSET    := shellcheck-$(SHELLCHECK_VERSION).$(SHELLCHECK_PLATFORM).tar.gz
SHELLCHECK_URL      := https://github.com/koalaman/shellcheck/releases/download/$(SHELLCHECK_VERSION)/$(SHELLCHECK_ASSET)

# Each pinned tool is installed under a name that carries a hash of its pin,
# and build/tools/<tool> is a symlink to it (ADRs 0007, 0043). A target with no
# prerequisites is up to date while its file exists, so make reinstalls a tool
# when, and only when, the content of its pin changes. Depending on the pin
# files themselves would compare modification times, which git does not keep:
# every checkout or pull that rewrote them reinstalled the tools, and so did
# every CI run, cache or no cache. Earlier pins stay installed, so moving
# between branches with different pins reinstalls nothing; `make clean`
# removes them.
GOLANGCI_LINT_PIN := $(shell cat tools/go.mod tools/go.sum | $(SHA256) | cut -c1-16)
SHELLCHECK_PIN    := $(shell { echo '$(SHELLCHECK_ASSET)'; cat $(SHELLCHECK_SUMS); } | $(SHA256) | cut -c1-16)
ifneq ($(words $(GOLANGCI_LINT_PIN) $(SHELLCHECK_PIN)),2)
$(error Could not hash the tool pins with `$(SHA256)`.)
endif
GOLANGCI_LINT := $(TOOLS_BIN)/golangci-lint-$(GOLANGCI_LINT_PIN)
SHELLCHECK    := $(TOOLS_BIN)/shellcheck-$(SHELLCHECK_PIN)

# Points build/tools/$(1) at the pinned file $(2), for editors and for running
# a tool by hand. Recipes run the pinned file itself. Relative, so the link
# survives moving the repository.
link-tool = ln -sf '$(notdir $(2))' '$(TOOLS_BIN)/$(1)'

# Seconds a download may take before it fails. Every network call in a recipe
# is bounded, so a stalled link fails with a message instead of hanging.
DOWNLOAD_TIMEOUT ?= 600

# Every shell script in the repository: the git hooks, and anything under
# scripts/ once something is there. Listed by path rather than found by
# extension, because a hook has no extension.
SHELL_FILES := $(wildcard .githooks/pre-push .githooks/lib/*.sh scripts/*.sh)

# ---------------------------------------------------------------------------
# Help
# ---------------------------------------------------------------------------

.PHONY: help
help: ## List the available targets
	@printf '\nwrit — make targets\n\n'
	@grep -hE '^[a-zA-Z0-9_%-]+:.*## ' $(MAKEFILE_LIST) \
		| sort \
		| awk 'BEGIN { FS = ":.*## " } { printf "  %-16s %s\n", $$1, $$2 }'
	@printf '\n'

# ---------------------------------------------------------------------------
# Test
# ---------------------------------------------------------------------------

.PHONY: test
test: ## Run the tests of every module
	$(GO) test $(GOFLAGS) -race -count=1 $(GO_PACKAGES)

.PHONY: cover
cover: ## Run the tests with a coverage profile in build/coverage.out
	@mkdir -p $(BUILD_DIR)
	$(GO) test $(GOFLAGS) -race -count=1 -covermode=atomic \
		-coverprofile=$(BUILD_DIR)/coverage.out $(GO_PACKAGES)
	@$(GO) tool cover -func=$(BUILD_DIR)/coverage.out | tail -1

# The spec's JSON Schema is generated from its Go types and committed
# (ADR 0033). The test that checks the committed copy rewrites it when given
# -update, so the generator is imported by that test alone (ADR 0054).
.PHONY: generate
generate: ## Regenerate the committed files made from the code (the spec's schema)
	$(GO) test $(GOFLAGS) -count=1 -run '^TestSchema$$' ./internal/spec -update

# A drafted behaviour is a skipped test whose skip reason starts "drafted:"
# (ADR 0009).
.PHONY: drafts
drafts: ## List the behaviours drafted as tests but not implemented yet
	@found=$$(grep -rn --include='*_test.go' --exclude-dir=build --exclude-dir=.git \
		-e 't.Skip("drafted:' . || true); \
	if [ -z "$$found" ]; then \
		echo 'make: no drafted behaviours.'; \
	else \
		printf '%s\n' "$$found" | sed -E 's|^\./||; s|:[0-9]+:[[:space:]]*t\.Skip\("drafted: (.*)"\)$$|  \1|'; \
		printf '%s\n' "$$found" | wc -l | awk '{ print $$1 " drafted behaviour(s)." }'; \
	fi

# ---------------------------------------------------------------------------
# Format, vet, tidy, lint
# ---------------------------------------------------------------------------

.PHONY: fmt
fmt: ## Format the Go code in place
	gofmt -s -w .

.PHONY: fmt-check
fmt-check: ## Fail if any Go file is not formatted
	@unformatted=$$(gofmt -s -l .); \
	if [ -n "$$unformatted" ]; then \
		echo 'make: these files need gofmt -s -w:'; \
		echo "$$unformatted"; \
		exit 1; \
	fi

.PHONY: vet
vet: ## Run go vet over every module
	$(GO) vet $(GOFLAGS) $(GO_PACKAGES)

.PHONY: tidy
tidy: ## Bring every module's go.mod and go.sum in line with its imports
	@for module in $(MODULES); do \
		echo "go -C $$module mod tidy"; \
		$(GO) -C "$$module" mod tidy; \
	done

.PHONY: tidy-check
tidy-check: ## Fail if any module's go.mod or go.sum would change
	@for module in $(MODULES); do \
		echo "go -C $$module mod tidy -diff"; \
		$(GO) -C "$$module" mod tidy -diff; \
	done

.PHONY: lint
lint: lint-go lint-shell ## Run every linter

# Runs from the repository root so that the patterns name the shipping modules.
# That is why the linter is built to a path rather than run through
# `go -C tools tool`, which would carry tools/ along as the working directory.
.PHONY: lint-go
lint-go: $(GOLANGCI_LINT) ## Lint the Go code with the pinned golangci-lint
	@$(call link-tool,golangci-lint,$(GOLANGCI_LINT))
	$(GOLANGCI_LINT) run $(GO_PACKAGES)

.PHONY: lint-shell
lint-shell: $(SHELLCHECK) ## Lint the shell scripts with the pinned shellcheck
	@$(call link-tool,shellcheck,$(SHELLCHECK))
	$(SHELLCHECK) $(SHELL_FILES)

.PHONY: vuln
vuln: ## Check every module's dependencies against the Go vulnerability database
	@if command -v govulncheck >/dev/null 2>&1; then \
		govulncheck $(GO_PACKAGES); \
	else \
		echo 'make: skipping vuln — govulncheck is not installed (CI pins and installs it).'; \
	fi

# ---------------------------------------------------------------------------
# Pinned tools (ADR 0007)
# ---------------------------------------------------------------------------

.PHONY: tools
tools: $(GOLANGCI_LINT) $(SHELLCHECK) ## Install the pinned development tools into build/tools
	@$(call link-tool,golangci-lint,$(GOLANGCI_LINT))
	@$(call link-tool,shellcheck,$(SHELLCHECK))
	@for tool in golangci-lint shellcheck; do \
		printf '  %-16s %s\n' "$$tool" 'pinned, installed'; \
	done

# Built from the tools module. No prerequisites: the name carries the pin. Built
# to a temporary name and renamed, so an interrupted build never leaves a file
# that looks installed.
$(GOLANGCI_LINT):
	@mkdir -p $(TOOLS_BIN)
	@printf '  %-16s %s\n' 'golangci-lint' 'building from the tools module, takes a minute'
	@$(GO) -C tools build -o '$@.tmp' github.com/golangci/golangci-lint/v2/cmd/golangci-lint
	@mv -f '$@.tmp' '$@'
	@$(call link-tool,golangci-lint,$@)

# Fetched rather than built, and never installed unless its checksum matches the
# one recorded in the repository. A mismatch is a failure, never a warning.
# No prerequisites: the name carries the pin.
$(SHELLCHECK):
	@mkdir -p $(TOOLS_BIN)
	@expected=$$(awk -v f='$(SHELLCHECK_ASSET)' '$$2 == f { print $$1 }' $(SHELLCHECK_SUMS)); \
	if [ -z "$$expected" ]; then \
		echo 'make: no recorded checksum for $(SHELLCHECK_ASSET).'; \
		echo '      This platform is not pinned in $(SHELLCHECK_SUMS). Add it there.'; \
		exit 1; \
	fi; \
	tmp=$$(mktemp -d); \
	trap 'rm -rf "$$tmp"' EXIT; \
	printf '  %-16s %s' 'shellcheck' 'fetching $(SHELLCHECK_VERSION) $(SHELLCHECK_PLATFORM)'; \
	curl -sSfL --connect-timeout 20 --max-time $(DOWNLOAD_TIMEOUT) --retry 2 \
		-o "$$tmp/$(SHELLCHECK_ASSET)" '$(SHELLCHECK_URL)' || { \
		printf '\n'; \
		echo 'make: could not fetch $(SHELLCHECK_ASSET) within $(DOWNLOAD_TIMEOUT)s.'; \
		echo '      On a slow link, raise it: make tools DOWNLOAD_TIMEOUT=1800'; \
		exit 1; \
	}; \
	actual=$$($(SHA256) "$$tmp/$(SHELLCHECK_ASSET)" | awk '{ print $$1 }'); \
	if [ "$$actual" != "$$expected" ]; then \
		printf '\n'; \
		echo 'make: checksum mismatch for $(SHELLCHECK_ASSET) — refusing to install it.'; \
		echo "      expected $$expected"; \
		echo "      actual   $$actual"; \
		exit 1; \
	fi; \
	tar -xzf "$$tmp/$(SHELLCHECK_ASSET)" -C "$$tmp" 'shellcheck-$(SHELLCHECK_VERSION)/shellcheck'; \
	install -m 0755 "$$tmp/shellcheck-$(SHELLCHECK_VERSION)/shellcheck" '$@.tmp'; \
	mv -f '$@.tmp' '$@'; \
	$(call link-tool,shellcheck,$@); \
	printf ' ok, checksum verified\n'

# ---------------------------------------------------------------------------
# Setup (ADR 0008)
# ---------------------------------------------------------------------------

# The one command to run after cloning, and again after a pull that changes the
# tooling. Idempotent, needs no sudo, installs nothing outside this directory,
# and behaves the same on macOS and Linux. It needs network access the first
# time, for the module downloads and the pinned shellcheck archive.
.PHONY: setup
setup: preflight hooks deps tools ## Prepare a fresh clone (idempotent)
	@printf '\nsetup: ready. Run `make check` to verify the tree.\n\n'

.PHONY: preflight
preflight: ## Verify the required toolchain is present and new enough
	@printf '\npreflight\n'
	@for cmd in git go curl tar awk sed install; do \
		command -v "$$cmd" >/dev/null 2>&1 || { \
			printf '  %-16s %s\n' "$$cmd" 'MISSING — required'; \
			exit 1; \
		}; \
	done
	@printf '  %-16s %s\n' 'make' '$(MAKE_VERSION)'
	@# Compared field by field in awk rather than with `sort -V`, which BSD sort
	@# on macOS does not have.
	@have=$$($(GO) env GOVERSION | sed 's/^go//'); \
	awk -v have="$$have" -v want='$(REQUIRED_GO)' 'BEGIN { \
		n = split(have, h, "."); split(want, w, "."); \
		for (i = 1; i <= 3; i++) { \
			hi = (i <= n ? h[i] + 0 : 0); wi = w[i] + 0; \
			if (hi > wi) exit 0; \
			if (hi < wi) exit 1; \
		} \
		exit 0 }' || { \
		printf '  %-16s %s\n' 'go' "$$have — too old, needs $(REQUIRED_GO) or newer (https://go.dev/dl/)"; \
		exit 1; \
	}; \
	printf '  %-16s %s\n' 'go' "$$have (needs $(REQUIRED_GO)+)"

.PHONY: hooks
hooks: ## Point git at .githooks, which refuses direct pushes to master and dev
	@printf '\nhooks\n'
	@if git rev-parse --git-dir >/dev/null 2>&1; then \
		git config core.hooksPath .githooks; \
		printf '  %-16s %s\n' 'core.hooksPath' "$$(git config core.hooksPath)"; \
	else \
		printf '  %-16s %s\n' 'core.hooksPath' 'skipped — not a git working tree'; \
	fi

.PHONY: deps
deps: ## Download the Go dependencies of every module
	@printf '\ndeps\n'
	@for module in $(MODULES); do \
		$(GO) -C "$$module" mod download; \
	done
	@printf '  %-16s %s\n' 'go mod download' '$(MODULES)'

# ---------------------------------------------------------------------------
# The gate
# ---------------------------------------------------------------------------

# The one command to run before opening a pull request, and the one CI runs.
# Ordered cheapest first, so it fails fast.
.PHONY: check
check: fmt-check vet tidy-check lint test ## Everything that must pass before a pull request

.PHONY: clean
clean: ## Remove the build/ and dist/ output trees
	rm -rf $(BUILD_DIR) dist

# ---------------------------------------------------------------------------
# Not here yet
# ---------------------------------------------------------------------------
#
# These land with the code they drive, not before:
#
#   build / build-<name>   once there is a main package at cmd/<name>
#   test-integration       once there is a contract between two components
#                          to test (ADR 0010)
#   doctor                 once something optional is worth reporting, such as
#                          Docker for container-backed tests
#   dist                   once there is a release to make, and writ's own
#                          artifact format to make it in
