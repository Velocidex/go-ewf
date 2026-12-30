all:
	go build -o ewfreader ./cmd/*.go

generate:
	cd parser/ && binparsegen conversion.spec.yaml | gofmt > ewf_gen.go

test: .
	go test -v ./...
