# soundline: build, test, and check soundline's own CLAIMS. Every Go command uses the local
# toolchain only, so it never downloads one. Go's own per-user build cache is used; inside a
# sandbox that cannot write it, set GOCACHE to a folder of your own (never a shared one such as
# /tmp/gocache).

GO        := GOTOOLCHAIN=local go
BIN       := bin/soundline
PLATFORMS := darwin/amd64 darwin/arm64 linux/amd64 linux/arm64

.PHONY: build test fmt fmt-check vet lint claims page page-check check cross e2e dist links vulncheck demo demo-check clean

build:
	$(GO) build -trimpath -o $(BIN) ./cmd/soundline

test:
	$(GO) test ./...

fmt:
	gofmt -w .

fmt-check:
	@out="$$(gofmt -l .)"; if [ -n "$$out" ]; then echo "run make fmt; these files are not gofmt-clean:"; echo "$$out"; exit 1; fi

vet:
	$(GO) vet ./...

# The syntax of soundline's own CLAIMS and of each example's, without running anything.
lint: build
	$(BIN) lint
	@for f in examples/*/CLAIMS; do $(BIN) lint --file "$$f" || exit 1; done

# soundline's own CLAIMS: every claim, limit, count and skip, and GREEN.md current. It runs the
# examples' checks too, so it needs python3 and Node.js 22 or later beside Go.
claims: build
	$(BIN) check

# Rewrite GREEN.md and each example's page from their CLAIMS files.
page: build
	$(BIN) page
	@for f in examples/*/CLAIMS; do $(BIN) page --file "$$f" || exit 1; done

page-check: build
	$(BIN) page --check
	@for f in examples/*/CLAIMS; do $(BIN) page --check --file "$$f" || exit 1; done

check: fmt-check vet test build lint page-check claims

cross:
	@for p in $(PLATFORMS); do \
		os=$${p%/*}; arch=$${p#*/}; \
		echo "build dist/soundline-$$os-$$arch"; \
		CGO_ENABLED=0 GOOS=$$os GOARCH=$$arch $(GO) build -trimpath -o dist/soundline-$$os-$$arch ./cmd/soundline || exit 1; \
	done

# Not part of check. e2e builds and runs the program end to end; dist takes VERSION from the
# environment or the command line; vulncheck downloads govulncheck, so it needs the network.
GOVULNCHECK_VERSION = v1.10.0

e2e:
	sh scripts/e2e.sh

dist:
	sh scripts/dist.sh

links:
	sh scripts/links.sh

# The demo in examples/demo, in a temporary directory (a few seconds once Go has its build cache).
# demo-check fails when its output differs from examples/demo/transcript.txt; CI runs it.
demo:
	bash examples/demo/run.sh

demo-check:
	sh scripts/demo-check.sh

vulncheck:
	$(GO) run golang.org/x/vuln/cmd/govulncheck@$(GOVULNCHECK_VERSION) ./...

clean:
	rm -rf bin dist
