.PHONY: build install clean docker

build:
	GOARCH=wasm GOOS=js go build -o web/app.wasm .
	go build -o revue .

install:
	GOARCH=wasm GOOS=js go build -o web/app.wasm .
	go install .

clean:
	rm -f revue web/app.wasm

docker:
	docker build -t revue .
