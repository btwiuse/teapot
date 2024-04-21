all:
	GOOS=js GOARCH=wasm go build -o ./www/test.wasm .

www:
	cp -r /usr/lib/go/misc/wasm ./www
