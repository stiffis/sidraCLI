NODE_INCLUDE ?= /usr/include/node
GO_SOURCES := $(shell find cmd internal -name '*.go' ! -name '*_test.go')
.PHONY: all build native runtime test
all: build
build: native runtime
native: build/native/sidra.node
build/native/libsidra.a: $(GO_SOURCES) go.mod go.sum
	mkdir -p build/native
	CGO_ENABLED=1 go build -tags embedded -buildmode=c-archive -o $@ ./cmd/sidraCLI
build/native/sidra.node: build/native/libsidra.a engine/native.c
	$(CC) -O2 -Wall -fPIC -shared -I$(NODE_INCLUDE) -Ibuild/native -o $@.tmp engine/native.c build/native/libsidra.a -pthread -ldl -lm
	mv -f $@.tmp $@
runtime:
	@./engine/runtime.sh
test: native
	go test ./...
	node --test engine/test/*.test.cjs
	python3 engine/test/terminal.py
