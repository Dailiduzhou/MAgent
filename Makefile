.PHONY: fmt fmt-check vet test build lint check

fmt:
	gofmt -w .

fmt-check:
	@test -z "$$(gofmt -l .)" || (echo "以下文件需要格式化:" && gofmt -l . && exit 1)

build:
	go build ./...

vet:
	go vet ./...

test:
	go test -race ./...

lint:
	@if command -v golangci-lint >/dev/null 2>&1; then \
		golangci-lint run ./...; \
	else \
		echo "golangci-lint 未安装，跳过 lint（建议通过 brew install golangci-lint 安装）"; \
	fi

check: fmt-check build vet test
