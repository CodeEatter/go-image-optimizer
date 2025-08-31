# go install github.com/tc-hib/go-winres@latest
# go-winres init 
go-winres make --arch="amd64,arm64"
go generate ./...
GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o ./bin/image-optimizer-linux-amd64
GOOS=linux GOARCH=arm64 go build -ldflags="-s -w" -o ./bin/image-optimizer-linux-arm64
GOOS=windows GOARCH=amd64 go build -ldflags="-s -w" -o ./image-optimizer-windows-amd64.exe
GOOS=windows GOARCH=arm64 go build -ldflags="-s -w" -o ./image-optimizer-windows-arm64.exe
mv ./image-optimizer-windows-amd64.exe ./bin/image-optimizer-windows-amd64.exe
mv ./image-optimizer-windows-arm64.exe ./bin/image-optimizer-windows-arm64.exe
GOOS=darwin GOARCH=amd64 go build -ldflags="-s -w" -o ./bin/image-optimizer-darwin-amd64
GOOS=darwin GOARCH=arm64 go build -ldflags="-s -w" -o ./bin/image-optimizer-darwin-arm64