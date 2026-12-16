.PHONY: build build-web test check-readonly

build-web:
	cd web && npm install && npm run build

build: build-web
	go build -o bin/reed ./cmd/reed

test:
	go test ./...

check-readonly:
	@! grep -rnE 'SendMessage|SendChatPresence|SendPresence|MarkRead|SetStatusMessage|RevokeMessage|BuildReaction|UpdateGroup|SendFBMessage' --include=*.go ./internal ./cmd \
	 && echo "OK: read-only" || (echo "FAIL: send/mutation function found" && exit 1)
