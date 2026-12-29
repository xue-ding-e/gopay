GO ?= go

.PHONY: prepare fmt-check mod-verify vet test race build ci fuzz

# Only the explicit prepare step may download public dependencies.
prepare:
	$(GO) mod download
	$(GO) mod verify

fmt-check mod-verify vet test race build ci:
	GOPROXY=off GOWORK=off GOTOOLCHAIN=local $(GO) run -mod=readonly ./internal/paycheck $@

FUZZTIME ?= 10s

fuzz:
	GOPROXY=off GOWORK=off GOTOOLCHAIN=local $(GO) test -mod=readonly -run=^$$ -fuzz=FuzzJSONBoundaryNoPanic -fuzztime=$(FUZZTIME) ./internal/paywire
	GOPROXY=off GOWORK=off GOTOOLCHAIN=local $(GO) test -mod=readonly -run=^$$ -fuzz=FuzzFormBoundaryNoPanic -fuzztime=$(FUZZTIME) ./internal/paywire
	GOPROXY=off GOWORK=off GOTOOLCHAIN=local $(GO) test -mod=readonly -run=^$$ -fuzz=FuzzDecodeEnvelopeNoPanic -fuzztime=$(FUZZTIME) ./yeepay
	GOPROXY=off GOWORK=off GOTOOLCHAIN=local $(GO) test -mod=readonly -run=^$$ -fuzz=FuzzRefundInfoNoPanic -fuzztime=$(FUZZTIME) ./huiju
	GOPROXY=off GOWORK=off GOTOOLCHAIN=local $(GO) test -mod=readonly -run=^$$ -fuzz=FuzzFlexStringNoPanic -fuzztime=$(FUZZTIME) ./huiju
	GOPROXY=off GOWORK=off GOTOOLCHAIN=local $(GO) test -mod=readonly -run=^$$ -fuzz=FuzzHuifuResponseNoPanic -fuzztime=$(FUZZTIME) ./huifu
	GOPROXY=off GOWORK=off GOTOOLCHAIN=local $(GO) test -mod=readonly -run=^$$ -fuzz=FuzzDecryptResponseDataNoPanic -fuzztime=$(FUZZTIME) ./shouxinyi
