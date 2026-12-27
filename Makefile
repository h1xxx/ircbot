PROG     := ircbot
VERSION  ?= 0.00
BUILDDIR := build
PREFIX   ?= /usr/local
BINDIR   := $(DESTDIR)$(PREFIX)/bin
SYSDDIR  := $(DESTDIR)$(PREFIX)/lib/systemd/system
DOCDIR   := $(DESTDIR)$(PREFIX)/share/doc/$(PROG)

SRC      := $(shell find cmd/ -type f -name '*.go')

# linker flags to inject the version;
# -s -w removes debug info to make binary smaller
LDFLAGS  := -ldflags "-s -w -X main.VERSION=$(VERSION)"

.PHONY: build all install uninstall clean format vet tidy test update

build: $(BUILDDIR)/$(PROG)

all: tidy vet build

$(BUILDDIR)/$(PROG): $(SRC)
	@echo "+ building $(VERSION)..."
	@mkdir -p $(BUILDDIR)
	go build $(LDFLAGS) -o $(BUILDDIR)/$(PROG) ./cmd/$(PROG)

install: $(BUILDDIR)/$(PROG)
	@echo "+ installing to $(BINDIR)..."
	@install -v -d "$(BINDIR)"
	@install -v -m 0755 "$(BUILDDIR)/$(PROG)" "$(BINDIR)/$(PROG)"
	@install -v -d "$(SYSDDIR)"
	@install -v -m 0644 init/ircbot.service "$(SYSDDIR)/"
	@sed -i "s|\/usr\/local|$(PREFIX)|g" "$(SYSDDIR)/ircbot.service"
	@install -v -d "$(DOCDIR)"
	@install -v -m 0644 init/ircbot.conf.example "$(DOCDIR)/"
	@echo "+ done."

uninstall:
	@echo "+ uninstalling from $(DESTDIR)$(PREFIX)..."
	@rm -f "$(BINDIR)/$(PROG)"
	@rm -f "$(SYSDDIR)/ircbot.service"
	@rm -f "$(DOCDIR)/ircbot.conf.example"
	@echo "+ done."

clean:
	@echo "+ cleaning..."
	rm -rf $(BUILDDIR)/*

format:
	@echo "+ formatting..."
	goimports -w .
	go fmt ./...

vet:
	@echo "+ vetting..."
	go vet ./...

tidy:
	@echo "+ tidying modules..."
	go mod tidy

test:
	@echo "+ running tests..."
	go test -v ./...

update:
	@echo "+ updating modules..."
	go get -u ./...
	go mod tidy

