.PHONY: check hugo-check html-lint frontend-lint go-check go-lint lint format docker-check clean

check: hugo-check html-lint frontend-lint go-check

hugo-check:
	hugo -s site --minify --gc --panicOnWarning
	@python3 -c 'import glob, json, re; [json.loads(m) for f in glob.glob("site/public/**/*.html", recursive=True) for m in re.findall(r"<script type=\"application/ld\+json\">(.*?)</script>", open(f).read(), re.S)]'

html-lint:
	npm --prefix site run lint:html

frontend-lint:
	npm --prefix site run lint

format:
	npm --prefix site run format
	gofmt -s -w cmd internal

lint: frontend-lint html-lint go-lint

go-lint:
	gofmt -s -l cmd internal | (! grep .)
	go vet ./cmd/... ./internal/...
	@if command -v golangci-lint >/dev/null 2>&1; then \
		golangci-lint run ./cmd/... ./internal/...; \
	else \
		echo "INFO: golangci-lint not installed locally (enforced in GitHub Actions CI)."; \
	fi

go-check: go-lint
	go test -race -cover ./cmd/... ./internal/...

docker-check:
	docker compose config -q
	docker compose up --build -d --wait
	curl -fsS http://localhost:8080/healthz
	docker compose down

clean:
	rm -rf site/public
