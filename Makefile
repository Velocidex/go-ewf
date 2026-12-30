all:
	go build -o ewfreader ./cmd/*.go

windows:
	GOOS=windows GOARCH=amd64 \
            go build -o ewfreader.exe ./bin/*.go

generate:
	cd parser/ && binparsegen conversion.spec.yaml | gofmt > ewf_gen.go

test: .
	go test -v ./...
