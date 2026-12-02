PLATFORM_RESOURCE_PATH = "./resource/public/admin"
UI_PATH = "./admin-ui"

VERSION = $(shell git describe --tags --always --match='v*')
SED = sed
ifneq ($(shell go env GOOS),windows)
	ifeq ($(shell uname), Darwin)
		SED = gsed
	endif
endif
##   run: Run devinggo for development environment
.PHONY: run
run: dao service
	@echo "******** gf run ********"
	@go mod tidy && go run main.go

# Build binary using configuration from hack/config.yaml.
.PHONY: build
build: cli.install ui.build
	@${SED} -i '/^      version:/s/version:.*/version: ${VERSION}/' hack/config.yaml
	@if [ -f internal/packed/packed.go ]; then rm -rf internal/packed/packed.go; fi
	@go mod tidy
	@gf build -ew

.PHONY: install
install: 
	@echo "******** install ********"
	@go run main.go install

#node package install
.PHONY: ui.install
ui.install: cli.install
	@set -e;\
	cd $(UI_PATH);\
	corepack enable;\
	pnpm install --frozen-lockfile;

#ui build
.PHONY: ui.build
ui.build: ui.install
	@set -e;\
	cd $(UI_PATH);\
	pnpm build:backend;
	@if [ -d $(PLATFORM_RESOURCE_PATH) ]; then rm -rf $(PLATFORM_RESOURCE_PATH); fi
	@mkdir $(PLATFORM_RESOURCE_PATH)
	@if [ -d $(UI_PATH)/apps/backend/dist ]; then cp -rf $(UI_PATH)/apps/backend/dist/* $(PLATFORM_RESOURCE_PATH)/; fi

# Sync project skills from .agents/skills to .claude/skills (Claude Code only reads .claude/skills).
.PHONY: skills
skills:
	@set -e;\
	mkdir -p .claude/skills;\
	for d in .agents/skills/*/; do \
		n=$$(basename "$$d");\
		rm -rf ".claude/skills/$$n";\
		cp -rf "$$d" ".claude/skills/$$n";\
	done;\
	for d in .claude/skills/*/; do \
		n=$$(basename "$$d");\
		if [ ! -d ".agents/skills/$$n" ]; then rm -rf ".claude/skills/$$n"; fi;\
	done

# Verify .claude/skills matches .agents/skills (fails on drift).
.PHONY: skills.check
skills.check:
	@git diff --no-index --exit-code -- .agents/skills .claude/skills

