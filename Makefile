VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS := -s -w -X main.version=$(VERSION)
BIN     := bin
PLATFORMS := linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64 windows/arm64

.PHONY: all build test race vet fmt-check apidoc apidoc-check languages languages-check lint bench cross wasm dictionaries tessdata sample clean

all: lint test build

build:
	go build -trimpath -ldflags "$(LDFLAGS)" -o $(BIN)/ ./cmd/...

test:
	go test ./...

race:
	go test -race ./...

vet:
	go vet ./...

fmt-check:
	@out="$$(gofmt -l .)"; if [ -n "$$out" ]; then echo "gofmt needed:"; echo "$$out"; exit 1; fi

# The API reference (server/openapi.json, docs/api.md) is written from the
# server's source; apidoc rewrites it after an API change.
apidoc:
	go run ./cmd/interlinea-apidoc

apidoc-check:
	go run ./cmd/interlinea-apidoc -check

# The languages the apps offer are listed once, in langtag/languages.go;
# languages writes the list into the browser client and the desktop app.
languages:
	go run ./langtag/gen

languages-check:
	go run ./langtag/gen -check

lint: fmt-check vet apidoc-check languages-check

bench:
	go test -run "^$$" -bench . -benchmem ./...

cross:
	@for p in $(PLATFORMS); do \
		os=$${p%/*}; arch=$${p#*/}; ext=""; [ "$$os" = windows ] && ext=".exe"; \
		echo "building $$os/$$arch"; \
		GOOS=$$os GOARCH=$$arch CGO_ENABLED=0 go build -trimpath -ldflags "$(LDFLAGS)" \
			-o $(BIN)/interlinea-$$os-$$arch$$ext ./cmd/interlinea || exit 1; \
	done

# The core's file filters for the browser client.
WASM_DIR := web/public/core
wasm:
	mkdir -p $(WASM_DIR)
	GOOS=js GOARCH=wasm go build -trimpath -ldflags "-s -w" -o $(WASM_DIR)/interlinea.wasm ./cmd/interlinea-wasm
	cp "$$(go env GOROOT)/lib/wasm/wasm_exec.js" $(WASM_DIR)/
	# The fonts a PDF is set in, fetched by the page when it makes one.
	mkdir -p $(WASM_DIR)/fonts
	cp typeset/fonts/*.ttf typeset/fonts/OFL.txt $(WASM_DIR)/fonts/

# The spelling dictionaries that come with Interlinea, from the LibreOffice
# dictionaries at DICT_COMMIT: one ZIP file each and an index, in the web
# client's public folder. The release packages copy the folder next to the
# server and the desktop app's core. Fetching needs git and the network;
# the copy is kept in .cache and fetched again only for another commit.
DICT_REPO   := https://github.com/LibreOffice/dictionaries
DICT_COMMIT := 79195b017e6d70151337856c59e7d13d311d6630
DICT_SRC    := .cache/lodict
DICT_DIR    := web/public/dictionaries
dictionaries:
	@if [ "$$(git -C $(DICT_SRC) rev-parse HEAD 2>/dev/null)" != "$(DICT_COMMIT)" ]; then \
		echo "fetching the LibreOffice dictionaries at $(DICT_COMMIT)"; \
		rm -rf $(DICT_SRC) && mkdir -p $(DICT_SRC) && \
		git -C $(DICT_SRC) init -q && \
		git -C $(DICT_SRC) remote add origin $(DICT_REPO) && \
		git -C $(DICT_SRC) sparse-checkout set --no-cone $$(go run ./spell/shelfgen -files) && \
		git -C $(DICT_SRC) fetch -q --depth 1 --filter=blob:none origin $(DICT_COMMIT) && \
		git -C $(DICT_SRC) -c advice.detachedHead=false checkout -q FETCH_HEAD || exit 1; \
	fi
	rm -rf $(DICT_DIR)
	go run ./spell/shelfgen -src $(DICT_SRC) -commit $(DICT_COMMIT) -out $(DICT_DIR)

# The text recognition models that come with Interlinea, for PDFs whose
# pages are pictures: Tesseract's tessdata_fast at TESSDATA_COMMIT, every
# language (335 MB), or those TESSDATA_LANGS names ("eng deu"), with the
# licence and a note of where they come from. The models of whole
# scripts, for languages without one of their own, double the size and
# come only with TESSDATA_SCRIPTS=yes. The release packages copy the
# folder next to the server and the desktop app's core. Fetching needs git and the network; the copy is kept in .cache and
# fetched again only for another commit or other languages.
TESSDATA_REPO    := https://github.com/tesseract-ocr/tessdata_fast
TESSDATA_COMMIT  := 87416418657359cb625c412a48b6e1d6d41c29bd
TESSDATA_LANGS   :=
TESSDATA_SCRIPTS := no
TESSDATA_SRC     := .cache/tessdata
TESSDATA_DIR     := tessdata
TESSDATA_WANT    := $(if $(strip $(TESSDATA_LANGS)),$(foreach l,$(TESSDATA_LANGS),/$(l).traineddata),/*.traineddata) $(if $(filter yes,$(TESSDATA_SCRIPTS)),/script/*.traineddata) /LICENSE
tessdata:
	@if [ "$$(git -C $(TESSDATA_SRC) rev-parse HEAD 2>/dev/null)" != "$(TESSDATA_COMMIT)" ] || \
	    [ "$$(cat $(TESSDATA_SRC)/.want 2>/dev/null)" != "$(TESSDATA_WANT)" ]; then \
		echo "fetching the text recognition models at $(TESSDATA_COMMIT)"; \
		rm -rf $(TESSDATA_SRC) && mkdir -p $(TESSDATA_SRC) && \
		git -C $(TESSDATA_SRC) init -q && \
		git -C $(TESSDATA_SRC) remote add origin $(TESSDATA_REPO) && \
		git -C $(TESSDATA_SRC) sparse-checkout set --no-cone $(TESSDATA_WANT) && \
		git -C $(TESSDATA_SRC) fetch -q --depth 1 --filter=blob:none origin $(TESSDATA_COMMIT) && \
		git -C $(TESSDATA_SRC) -c advice.detachedHead=false checkout -q FETCH_HEAD && \
		echo "$(TESSDATA_WANT)" > $(TESSDATA_SRC)/.want || exit 1; \
	fi
	rm -rf $(TESSDATA_DIR)
	mkdir -p $(TESSDATA_DIR)
	cp $(TESSDATA_SRC)/*.traineddata $(TESSDATA_SRC)/LICENSE $(TESSDATA_DIR)/
	# osd is for the engine Interlinea's Tesseract is built without.
	rm -f $(TESSDATA_DIR)/osd.traineddata
	if [ -d $(TESSDATA_SRC)/script ]; then mkdir -p $(TESSDATA_DIR)/script && cp $(TESSDATA_SRC)/script/*.traineddata $(TESSDATA_DIR)/script/; fi
	printf '%s\n' \
		"The text recognition models of Tesseract, from $(TESSDATA_REPO)" \
		"at commit $(TESSDATA_COMMIT), unchanged: tessdata_fast, the" \
		"integer models of Tesseract 4 and later. They are licensed under the" \
		"Apache License 2.0, in LICENSE. Interlinea reads PDFs whose pages are" \
		"pictures with them, with the model of the source language." > $(TESSDATA_DIR)/README.txt

# The sample lease of the browser client's sample project.
sample:
	go run ./filter/docx/docxtest/mksample web/samples/Mietvertrag_Hofmann_2026.docx
	go run ./cmd/interlinea extract -lang de-DE -json web/samples/Mietvertrag_Hofmann_2026.docx > web/src/editor/hofmann.json

clean:
	rm -rf $(BIN) $(WASM_DIR) $(DICT_DIR) $(TESSDATA_DIR)
