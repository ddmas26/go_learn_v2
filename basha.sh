echo "Hello, World! starting the following commands"

echo "fmt ..."
go fmt ./...

echo "vet ..."
go vet ./...

echo "test ..."
go test -v ./...
