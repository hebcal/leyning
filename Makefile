# A built checkout of https://github.com/hebcal/hebcal-leyning, the TypeScript
# package this module follows.
LEYNING_DIR := ../hebcal-leyning

# One Hebrew year of each of the fourteen kinds.
GOLDEN_YEARS := 5780 5781 5782 5784 5785 5786 5787 5788 5789 5790 5795 5797 5803 5812

.PHONY: test sync data golden

test:
	go vet ./...
	go test ./...

# Brings in the TypeScript package's data, records its answers, and compares
# this module's with them.
sync: data golden test
	@git status --short data testdata

data:
	cp $(LEYNING_DIR)/src/aliyot.json $(LEYNING_DIR)/src/holiday-readings.json \
		$(LEYNING_DIR)/src/numverses.json $(LEYNING_DIR)/po/he.po data/

golden:
	cd $(LEYNING_DIR) && npm ci --silent && npm run --silent build
	node testdata/golden.mjs $(LEYNING_DIR) $(GOLDEN_YEARS) > testdata/golden.jsonl
	gzip -9nf testdata/golden.jsonl
