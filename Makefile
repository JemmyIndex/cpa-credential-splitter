.PHONY: test build clean

test:
	go test ./...

build:
	go build -buildmode=c-shared -o cpa-credential-splitter.dll ./cmd/cpa-credential-splitter

clean:
	Remove-Item -Force -ErrorAction SilentlyContinue cpa-credential-splitter.dll, cpa-credential-splitter.h
