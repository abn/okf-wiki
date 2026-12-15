.DEFAULT_GOAL := help

IMAGE   ?= ghcr.io/agync/okf-wiki:latest
CONTENT ?= docs
OUT     ?= .scratch/wiki
PORT    ?= 8080
BASE    ?= /wiki/
# THEME is a theme directory layered over the embedded default. Leave it empty to
# use the theme compiled into the binary.
THEME   ?=
BRAND   ?= okf-wiki
SUB     ?= docs
TITLE   ?= Wiki
# SECTIONS renames or orders a directory in the sidebar without changing its
# URL. The adr/ directory is a section id; it reads as Decisions.
SECTIONS ?= adr:Decisions

# $(THEME) is only passed when set, so an empty THEME does not become a
# --theme "" that would resolve the wrong directory.
THEME_FLAG    = $(if $(THEME),--theme $(THEME))
SECTIONS_FLAG = $(if $(SECTIONS),--sections "$(SECTIONS)")

# The project's own wiki opts in to the source archive, which is off by default
# because it puts a second copy of the bundle in the output.
BRANDING   = --brand $(BRAND) --brand-sub $(SUB) --title $(TITLE) --base $(BASE) \
             --bundle $(THEME_FLAG) $(SECTIONS_FLAG)

# Keep the Go build cache inside the workspace (sandbox-friendly).
export GOCACHE ?= $(CURDIR)/.scratch/gocache
# Cloudflare's build image can start on an older Go and fetch the toolchain in
# go.mod when auto switching is allowed.
export GOTOOLCHAIN ?= auto

# The branded copy of the docs published beside the landing page on Cloudflare.
SITE_BASE ?= /docs/
SITE_PORT ?= 8788
# Read from the release manifest so the docs header pill follows the release
# without a second place to bump.
SITE_VERSION = $(shell sed -n 's/.*"[^"]*": *"\([^"]*\)".*/\1/p' .release-please-manifest.json)
SITE_FLAGS = --base $(SITE_BASE) --brand "okf-wiki" --brand-sub docs --title "okf-wiki docs" \
             --version-tag "v$(SITE_VERSION)" \
             --sections "design:Design,usage:Usage,reference:Reference,contribution:Contribution,adr:Decisions,testbed:Test bed" \
             --nav-links "Website=https://okf.agync.dev/,GitHub=https://github.com/agync/okf-wiki" \
             --theme site/build/theme --vendor mermaid --bundle

.PHONY: setup vendor build test vet fmt lint check run render render-themed firefox \
        screenshots social-card container/build container/run container/shell clean help \
        site/vendor site/theme-build site/build site/brand site/serve site/clean

##@ Bootstrap

setup: ## Download Go modules
	go mod download

vendor: ## Build the offline diagram and chart bundles (needs node/npm)
	cd mermaid && npm ci --no-audit --no-fund --legacy-peer-deps
	cd mermaid && npx esbuild entry.js --bundle --format=esm --minify --outfile=mermaid-bundle.min.mjs
	cd mermaid && npx esbuild entry-iife.js --bundle --format=iife --minify --outfile=mermaid-bundle.min.js
	cd mermaid && npx esbuild vega-entry.js --bundle --format=iife --minify --outfile=vega-bundle.min.js
	@printf '\n  mermaid/mermaid-bundle.min.mjs ready (%s)\n' "$$(du -h mermaid/mermaid-bundle.min.mjs | cut -f1)"
	@printf '  mermaid/mermaid-bundle.min.js ready (%s)\n' "$$(du -h mermaid/mermaid-bundle.min.js | cut -f1)"
	@printf '  mermaid/vega-bundle.min.js ready (%s)\n\n' "$$(du -h mermaid/vega-bundle.min.js | cut -f1)"

##@ Development

# ADDR is loopback by default: the wiki has no authentication, so a local dev
# server should not be reachable from the network unless that is asked for.
# ADDR=0.0.0.0 make run publishes it to the LAN.
ADDR   ?= 127.0.0.1:$(PORT)

run: vendor ## Render $(CONTENT) and serve on $(ADDR), opening a browser
	go run ./cmd/okf-wiki serve --content $(CONTENT) --out $(OUT) --addr $(ADDR) --open \
	  $(BRANDING)

render: ## Render $(CONTENT) into $(OUT)
	go run ./cmd/okf-wiki render --content $(CONTENT) --out $(OUT) $(BRANDING)

# Renders the same bundle with a theme directory mounted in, which is the
# workflow the container uses. THEME=path/to/theme make render-themed
render-themed: ## Render $(CONTENT) with THEME=DIR layered over the embedded theme
	@test -n "$(THEME)" || { echo 'usage: make render-themed THEME=DIR'; exit 2; }
	@$(MAKE) --no-print-directory render THEME=$(THEME)

firefox: ## Render $(CONTENT) offline and run the Firefox smoke test (needs Firefox and Selenium)
	@$(MAKE) --no-print-directory vendor
	go run ./cmd/okf-wiki render --content $(CONTENT) --out .scratch/offline --offline $(BRANDING)
	python3 scripts/check-offline-firefox.py .scratch/offline/wiki

# The README images are regenerated from the same bundle the site uses, so a
# change to the theme or the renderer shows up in the next capture.
screenshots: vendor ## Capture the README screenshots (needs Playwright and Chrome)
	python3 scripts/capture-readme-screenshots.py

# The cards are static and checked in, so this runs only when the card, the
# brand mark, or the theme's tokens or fonts change. GitHub takes one image at
# 1280x640; the light and dark pair is kept so a re-skin has both ready.
social-card: ## Render the GitHub social preview cards (needs Chrome)
	python3 scripts/capture-social-card.py

##@ Build & Quality

build: ## Build the okf-wiki binary into bin/
	go build -o bin/okf-wiki ./cmd/okf-wiki

test: ## Run the test suite
	go test ./...

vet: ## Run go vet
	go vet ./...

fmt: ## Format Go sources
	gofmt -w cmd internal

lint: fmt vet ## Format, then vet

check: lint test ## Full gate: format, vet, tests

clean: ## Remove build output and the vendor bundle
	rm -rf bin $(OUT) mermaid/node_modules mermaid/mermaid-bundle.min.mjs mermaid/mermaid-bundle.min.js mermaid/vega-bundle.min.js

##@ Site

site/vendor: ## Ensure the offline diagram and chart bundles exist
	@if [ ! -s mermaid/mermaid-bundle.min.mjs ] || [ ! -s mermaid/mermaid-bundle.min.js ] || [ ! -s mermaid/vega-bundle.min.js ]; then $(MAKE) vendor; fi

site/theme-build: ## Assemble the docs theme layered over the embedded paper theme
	rm -rf site/build/theme
	mkdir -p site/build/theme/assets/fonts
	cp site/theme/theme.json site/theme/head.html site/theme/tokens.wiki.css site/build/theme/
	cp site/theme/assets/fonts.css site/build/theme/assets/
	cp site/brand/mark.svg site/build/theme/assets/brand-mark.svg
	cp site/brand/mark.svg site/build/theme/assets/favicon.svg
	cp -r site/assets/fonts/. site/build/theme/assets/fonts/
	cat site/assets/css/tokens.css site/theme/tokens.wiki.css > site/build/theme/assets/tokens.css

site/build: site/vendor site/theme-build ## Render docs with the branded theme and assemble site/dist
	rm -rf site/build/render site/dist
	mkdir -p site/build/render site/dist/docs site/dist/assets/img
	go run ./cmd/okf-wiki render --content docs --out site/build/render $(SITE_FLAGS)
	cp -r site/build/render/docs/. site/dist/docs/
	cp site/index.html site/404.html site/_headers site/robots.txt site/sitemap.xml site/site.webmanifest site/dist/
	cp site/brand/mark.svg site/dist/favicon.svg
	cp site/brand/favicon-32.png site/brand/apple-touch-icon.png site/dist/
	cp -r site/assets/css site/assets/js site/assets/fonts site/dist/assets/
	cp site/assets/img/og.png site/dist/assets/img/
	chmod -R a+rX site/dist

site/brand: ## Render the landing icons and share card from site/brand (needs Chrome)
	python3 scripts/capture-site-brand.py

site/serve: site/build ## Serve site/dist locally on 127.0.0.1:$(SITE_PORT)
	python3 -m http.server --directory site/dist --bind 127.0.0.1 $(SITE_PORT)

site/clean: ## Remove generated site output
	rm -rf site/build site/dist

##@ Container

container/build: ## Build the container image ($(IMAGE))
	podman build --format docker -f Containerfile -t $(IMAGE) .

container/run: ## Run the image against ./docs (host network, auto-detected content)
	podman run --rm --network=host -v $(CURDIR)/$(CONTENT):$(CURDIR)/$(CONTENT):ro,Z $(IMAGE)

container/shell: ## Open a shell in the built image
	podman run --rm -it --entrypoint /bin/sh $(IMAGE)

##@ Utilities

help: ## Show this help
	@awk 'BEGIN {FS = ":.*##"; printf "\nUsage:\n  make \033[36m<target>\033[0m\n"} \
	  /^[a-zA-Z0-9_/-]+:.*?##/ { printf "  \033[36m%-18s\033[0m %s\n", $$1, $$2 } \
	  /^##@/ { printf "\n\033[1m%s\033[0m\n", substr($$0, 5) }' $(MAKEFILE_LIST)
