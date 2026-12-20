SWEEP?=global
TEST?=$$(go list ./...)

default: build

build: fmtcheck
	go install

fmt:
	@echo "==> Fixing source code with gofmt..."
	gofmt -w -s .

fmtcheck:
	@echo "==> Checking source code against gofmt..."
	@sh -c "'$(CURDIR)/scripts/gofmtcheck.sh'"

# Formats the examples and regenerates docs/ from templates/, examples/ and the provider schema.
generate:
	go generate ./...

lint:
	@echo "==> Checking source code against linters..."
	@golangci-lint run ./...

vulncheck:
	go run golang.org/x/vuln/cmd/govulncheck@latest ./...

sweep:
	@echo "WARNING: This will destroy infrastructure. Use only in development accounts."
	go test ./internal/provider -v -sweep=$(SWEEP) -sweep-run=$(SWEEPARGS) -timeout 60m

test: fmtcheck
	go test -count=1 $(TESTARGS) -timeout=120s $(TEST)

# Run acceptance tests
testacc: fmtcheck
	TF_ACC=1 go test -count=1 $(TEST) -v $(TESTARGS) -timeout 120m

.PHONY: default build fmt fmtcheck generate lint vulncheck sweep test testacc
