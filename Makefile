.PHONY: build build-server build-web test check-readonly

build-server:
	cd apps/server && go build -o ../../bin/reed ./cmd/reed

build-web:
	cd apps/web && pnpm install && pnpm run build

build: build-server build-web

test:
	cd apps/server && go test ./...

check-readonly:
	@! grep -rnE 'SendMessage|SendChatPresence|SendPresence|MarkRead|SetStatusMessage|RevokeMessage|BuildReaction|UpdateGroup|SendFBMessage' --include=*.go ./apps/server/internal ./apps/server/cmd \
	 && echo "OK: read-only" || (echo "FAIL: send/mutation function found" && exit 1)
