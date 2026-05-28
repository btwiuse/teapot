package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"

	ws "github.com/coder/websocket"

	"github.com/webteleport/utils"
	"github.com/webteleport/webteleport"
	"github.com/webteleport/webteleport/transport/websocket"
	"github.com/webteleport/webteleport/transport/webtransport"
)

var Pathname = "/teapot"

var RELAY = getEnv(
	"RELAY",
	"https://hk.k0s.io:444",
	// "https://pub.webtransport.fun"
)

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func main() {
	// P2P(RELAY)
	// WebSocket(RELAY)
	// WebTransport(RELAY)
	// Auto(RELAY)
	Auto(RELAY)
}

func Auto(relayURL string) {
	ctx := context.TODO()
	addr := relayURL + Pathname
	ln, err := webteleport.Listen(ctx, addr)
	if err != nil {
		println("listen failed")
		return
	}
	log.Println("https://" + ln.Addr().String())
	mux := http.NewServeMux()
	mux.HandleFunc("/", teapot)
	http.Serve(ln, utils.GinLoggerMiddleware(mux))
}

func WebSocket(relayURL string) {
	ctx := context.TODO()
	addr := fmt.Sprintf("%s%s?x-websocket-upgrade=1", relayURL, Pathname)
	ln, err := websocket.Listen(ctx, addr)
	if err != nil {
		println("listen ws failed")
		return
	}
	log.Println("https://" + ln.Addr().String())
	mux := http.NewServeMux()
	mux.HandleFunc("/", teapot)
	http.Serve(ln, utils.GinLoggerMiddleware(mux))
}

func WebTransport(relayURL string) {
	ctx := context.TODO()
	addr := fmt.Sprintf("%s%s?x-webtransport-upgrade=1", relayURL, Pathname)
	ln, err := webtransport.Listen(ctx, addr)
	if err != nil {
		log.Println("listen wt failed:", err)
		return
	}
	log.Println("https://" + ln.Addr().String())
	mux := http.NewServeMux()
	mux.HandleFunc("/", teapot)
	http.Serve(ln, utils.GinLoggerMiddleware(mux))
}

func teapot(w http.ResponseWriter, r *http.Request) {
	http.Error(w, http.StatusText(418), 418)
}

func test(relayURL string) {
	println(os.Getenv("hi"))
	println("hi")
	ctx := context.TODO()
	addr := relayURL + "?x-websocket-upgrade=1"
	get(addr)
	wsconn, _, err := ws.Dial(ctx, addr, nil)
	if err != nil {
		println("ws dial error")
		return
	}
	conn := ws.NetConn(ctx, wsconn, ws.MessageBinary)
	io.Copy(os.Stdout, conn)
	println("hi")
	select {}
}

func get(addr string) {
	req, err := http.NewRequest("GET", "addr", nil)
	req.Header.Add("js.fetch:mode", "cors")
	if err != nil {
		fmt.Println(err)
		return
	}
}
