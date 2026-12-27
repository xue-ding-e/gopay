GO ?= go
GOFMT ?= gofmt

.PHONY: fmt-check mod-verify vet test race build ci

fmt-check:
	@test -z "$$($(GOFMT) -l $$(find huiju huifu shouxinyi yeepay -type f -name '*.go'))"

mod-verify:
	$(GO) mod download
	$(GO) mod verify
	$(GO) list -mod=readonly ./... >/dev/null

vet:
	$(GO) vet -mod=readonly ./...

test:
	$(GO) test -mod=readonly -count=1 ./...

race:
	$(GO) test -mod=readonly -race -count=1 ./...

build:
	$(GO) build -mod=readonly ./...

ci: mod-verify fmt-check vet test race build
