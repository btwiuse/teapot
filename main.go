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
	"github.com/webteleport/webteleport/transport/websocket"
	"github.com/webteleport/webteleport/transport/webtransport"
	"github.com/webteleport/webteleport"
)

var Pathname = "/teapot"

func main() {
	// WebSocket()
	// WebTransport()
	// Auto("https://pub.webtransport.fun")
	Auto("https://hk.k0s.io:444")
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

func WebSocket() {
        ctx := context.TODO()
        addr := fmt.Sprintf("wss://pub.webtransport.fun%s?x-websocket-upgrade=1", Pathname)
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

func WebTransport() {
	ctx := context.TODO()
	addr := fmt.Sprintf("https://hk.k0s.io:443%s?x-webtransport-upgrade=1", Pathname)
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

func test() {
	println(os.Getenv("hi"))
	println("hi")
	ctx := context.TODO()
	addr := "wss://ufo.k0s.io?x-websocket-upgrade=1"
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
