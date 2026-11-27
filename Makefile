# Tools
GO_BIN := $(shell which go)
BUN_BIN := $(shell which bun)
# The generator version pinned in go.mod, not whatever `templ` happens to be on PATH.
TEMPL_VERSION := $(shell $(GO_BIN) list -m -f '{{.Version}}' github.com/a-h/templ)
TEMPL_BIN := $(GO_BIN) run github.com/a-h/templ/cmd/templ@$(TEMPL_VERSION)
AIR_BIN := $(shell which air)

# Project info
PROJECT_NAME := $(shell basename $(CURDIR))
STATIC_DIR := static

# Build configuration
BUILD_DIR := build
MAIN_GO := cmd/main.go

PROD_BINARY := $(BUILD_DIR)/$(PROJECT_NAME)

# Simple color scheme
CYAN := \033[36m
DIM := \033[2m
RESET := \033[0m
CHECK := ✓
ARROW := →

.PHONY: build serve watch clean help templ css deploy

templ:
	@printf "\n$(CYAN)Generating templ files$(RESET)\n"
	@$(TEMPL_BIN) generate
	@printf "$(CHECK) Templ files generated\n"

css:
	@printf "\n$(CYAN)Generating CSS$(RESET)\n"
	@tailwindcss -i $(STATIC_DIR)/css/input.css -o $(STATIC_DIR)/css/styles.css --minify
	@printf "$(CHECK) CSS generated\n"

build: templ css
	@printf "\n$(CYAN)Building project$(RESET)\n"
	@$(GO_BIN) build -o $(BUILD_DIR)/main $(MAIN_GO)
	@printf "$(CHECK) Build complete\n"

watch:
	@printf "\n$(CYAN)Watching for changes$(RESET)\n"
	@tailwindcss -i $(STATIC_DIR)/css/input.css -o $(STATIC_DIR)/css/styles.css --watch=always &
	@$(AIR_BIN)

serve: templ css
	@printf "\n$(CYAN)Starting server$(RESET)\n"
	@$(GO_BIN) run $(MAIN_GO)

clean:
	@printf "\n$(CYAN)Cleaning build files$(RESET)\n"
	@rm -rf $(BUILD_DIR)
	@find . -type f -name "*_templ.go" -delete
	@printf "$(CHECK) Clean complete\n"

deploy: clean templ css
	@printf "\n$(CYAN)Building production binary$(RESET)\n"
	@GOOS=linux GOARCH=amd64 $(GO_BIN) build -ldflags="-s -w" -o $(PROD_BINARY) $(MAIN_GO)
	@printf "$(CHECK) Production build complete: $(PROD_BINARY)\n"

help:
	@printf "\n$(CYAN)Available commands$(RESET)\n"
	@printf "$(DIM)────────────────────────────────────$(RESET)\n"
	@printf "  make build$(RESET)         $(ARROW) Build project\n"
	@printf "  make watch$(RESET)         $(ARROW) Watch for changes\n"
	@printf "  make serve$(RESET)         $(ARROW) Start server\n"
	@printf "  make templ$(RESET)         $(ARROW) Generate templ files\n"
	@printf "  make css$(RESET)           $(ARROW) Generate CSS\n"	@printf "  make clean$(RESET)         $(ARROW) Clean build files\n"
	@printf "  make deploy$(RESET)        $(ARROW) Production build\n"
