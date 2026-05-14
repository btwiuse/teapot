all:
	GOOS=js GOARCH=wasm go build -o ./www/test.wasm .

www:
	cp $$(go env GOROOT)/lib/wasm/* ./www
