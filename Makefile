.PHONY: all bim bimt clean install test

# Build flags
LDFLAGS := -s -w
GOFLAGS := -ldflags="$(LDFLAGS)"

# Output directory
BINDIR := bin

all: bim bimt

$(BINDIR):
	mkdir -p $(BINDIR)

bim: $(BINDIR)
	go build $(GOFLAGS) -o $(BINDIR)/bim ./cmd/bim

bimt: $(BINDIR)
	go build $(GOFLAGS) -o $(BINDIR)/bimt ./cmd/bimt

clean:
	rm -rf $(BINDIR)
	go clean ./...

install:
	go install $(GOFLAGS) ./cmd/bim
	go install $(GOFLAGS) ./cmd/bimt

test:
	go test ./...

# Development helpers
fmt:
	go fmt ./...

vet:
	go vet ./...

lint: fmt vet

# Build for multiple platforms
PLATFORMS := linux/amd64 linux/arm64 darwin/amd64 darwin/arm64

release: $(BINDIR)
	@for platform in $(PLATFORMS); do \
		GOOS=$$(echo $$platform | cut -d/ -f1); \
		GOARCH=$$(echo $$platform | cut -d/ -f2); \
		output="$(BINDIR)/bim-$$GOOS-$$GOARCH"; \
		echo "Building $$output..."; \
		GOOS=$$GOOS GOARCH=$$GOARCH go build $(GOFLAGS) -o $$output ./cmd/bim; \
		output="$(BINDIR)/bimt-$$GOOS-$$GOARCH"; \
		echo "Building $$output..."; \
		GOOS=$$GOOS GOARCH=$$GOARCH go build $(GOFLAGS) -o $$output ./cmd/bimt; \
	done
