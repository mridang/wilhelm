.PHONY: default build test lint format format-check docs generate generate-all clean clean-coverage crd-list verify-all

export GO111MODULE=on

GOTESTSUM ?= go tool gotestsum
TEST_FORMAT ?= pkgname-and-test-fails
COVER_DIR := .out/cover
JUNIT_FILE := .out/junit.xml
LCOV_FILE := .out/lcov.info

default: test

build:
	go build ./...

test: clean-coverage
	mkdir -p $(dir $(LCOV_FILE))
	$(GOTESTSUM) --junitfile $(JUNIT_FILE) --format $(TEST_FORMAT) -- -coverpkg=./... -covermode=atomic -coverprofile=$(LCOV_FILE) -count=1 ./...

lint:
	go tool golangci-lint run --verbose

format:
	dprint fmt
	go fmt ./...

format-check:
	dprint check
	test -z "$$(gofmt -s -l .)"

docs:
	go run github.com/johnstarich/go/gopages@v0.1.29 -out build/docs

generate:
	go generate ./...

# Run `go generate` in every wilhelm submodule (root + each CRD pkg).
generate-all: generate
	@for mod in $$(find assert env -name go.mod 2>/dev/null); do \
		dir=$$(dirname $$mod); \
		echo "=> $$dir"; \
		(cd $$dir && go generate ./...) || exit 1; \
	done

# crd-list prints every wilhelm submodule directory (for CI verification).
crd-list:
	@find assert env -name go.mod 2>/dev/null | xargs -n1 dirname | sort

# verify-all builds and lints every wilhelm module (root + every submodule).
verify-all:
	@bash hack/verify-all.sh

clean-coverage:
	rm -rf .out

clean: clean-coverage
	rm -rf build
	git ls-files --others --ignored --exclude-standard --directory | sed 's:/$$::' | while IFS= read -r path; do \
		if git check-attr --all -- "$$path" | grep -q ': clean: keep$$'; then \
			echo "keep $$path"; \
		elif [ "$(DELETE)" = 1 ]; then \
			echo "remove $$path"; rm -rf -- "$$path"; \
		else \
			echo "would remove $$path"; \
		fi; \
	done
