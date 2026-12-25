# A built checkout of https://github.com/hebcal/hebcal-leyning, the TypeScript
# package this module follows.
LEYNING_DIR := ../hebcal-leyning

# A checkout with the @hebcal/triennial npm package installed.
TRIENNIAL_DIR := ../readings-svc/node_modules/@hebcal/triennial

# One Hebrew year of each of the fourteen kinds.
GOLDEN_YEARS := 5780 5781 5782 5784 5785 5786 5787 5788 5789 5790 5795 5797 5803 5812

TRIENNIAL_YEARS := 5745-5803

.PHONY: test sync data golden triennial

test:
	go vet ./...
	go test ./...

# Brings in the TypeScript packages' data, records their answers, and compares
# this module's with them.
sync: data golden triennial test
	@git status --short data testdata triennial

data:
	cp $(LEYNING_DIR)/src/aliyot.json $(LEYNING_DIR)/src/holiday-readings.json \
		$(LEYNING_DIR)/src/numverses.json $(LEYNING_DIR)/po/he.po data/

golden:
	cd $(LEYNING_DIR) && npm ci --silent && npm run --silent build
	node testdata/golden.mjs $(LEYNING_DIR) $(GOLDEN_YEARS) > testdata/golden.jsonl
	gzip -9nf testdata/golden.jsonl

triennial:
	node triennial/testdata/golden.mjs $(TRIENNIAL_DIR) data > triennial/triennial.json
	node triennial/testdata/golden.mjs $(TRIENNIAL_DIR) haft > triennial/triennial-haft.json
	node triennial/testdata/golden.mjs $(TRIENNIAL_DIR) golden $(TRIENNIAL_YEARS) > triennial/testdata/golden.jsonl
	gzip -9nf triennial/testdata/golden.jsonl
