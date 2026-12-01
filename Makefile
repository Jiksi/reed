.PHONY: build test check-readonly

build:
	go build -o bin/reed ./cmd/reed

test:
	go test ./...

check-readonly:
	@! grep -rnE 'SendMessage|SendChatPresence|SendPresence|MarkRead|SetStatusMessage|RevokeMessage|BuildReaction|UpdateGroup|SendFBMessage' --include=*.go ./internal ./cmd \
	 && echo "OK: read-only" || (echo "FAIL: ditemukan fungsi kirim/ubah" && exit 1)
