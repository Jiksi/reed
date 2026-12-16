.PHONY: build build-web build-landing build-docs build-site test check-readonly

build-web:
	cd apps/web && npm install && npm run build

build-landing:
	cd apps/landing && npm install && npm run build

build-docs:
	cd apps/docs && npm install && npm run build

build-site: build-landing build-docs
	rm -rf dist-site
	mkdir -p dist-site/docs
	cp -R apps/landing/dist/* dist-site/
	cp -R apps/docs/dist/* dist-site/docs/

build: build-web
	go build -o bin/reed ./cmd/reed

test:
	go test ./...

check-readonly:
	@! grep -rnE 'SendMessage|SendChatPresence|SendPresence|MarkRead|SetStatusMessage|RevokeMessage|BuildReaction|UpdateGroup|SendFBMessage' --include=*.go ./internal ./cmd \
	 && echo "OK: read-only" || (echo "FAIL: send/mutation function found" && exit 1)
