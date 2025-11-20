.PHONY: myarena generate

myarena: $(shell find . -name '*.go') go.mod go.sum generate
	go build -o myarena

generate:
	go generate ./...
