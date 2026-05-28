package main

import (
	"fmt"
	"log"
	"os"

	"github.com/btwiuse/wsport"
	"github.com/libp2p/go-libp2p"
	"github.com/libp2p/go-libp2p/core/host"
)

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

// var RELAY = getEnv("RELAY", "https://hk.k0s.io")
var RELAY = getEnv("RELAY", "https://pub.webtransport.fun")

func newHost(addr string) host.Host {
	host, err := libp2p.New(
		libp2p.Transport(wsport.New),
		wsport.ListenAddrStrings(addr),
	)
	if err != nil {
		log.Fatalln(err)
	}
	return host
}

func P2P() {
	log.SetFlags(log.LstdFlags | log.Llongfile)
	addr := fmt.Sprintf("%s%s", RELAY, Pathname)
	host := newHost(addr)

	fmt.Println("listening addresses:")
	for _, a := range host.Addrs() {
		fmt.Printf("- %s/p2p/%s\n", a, host.ID())
	}

	fmt.Println("registered protocols:")
	for _, protocol := range host.Mux().Protocols() {
		fmt.Println("-", protocol)
	}

	select {}
}
