export PATH := $(CURDIR)/.tools/go/bin:$(PATH)
.PHONY: test demo build-windows build-linux
test:
	go test ./...
demo:
	go run ./cmd/astrocontroller --demo
build-linux:
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o dist/astrocontroller ./cmd/astrocontroller
build-windows:
	GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -o dist/AstroController.exe ./cmd/astrocontroller

.PHONY: build-android
build-android:
	bash scripts/build-android.sh
