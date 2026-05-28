package main

import (
	"fmt"
	"log"

	"github.com/btwiuse/wsport"
	"github.com/libp2p/go-libp2p"
	"github.com/libp2p/go-libp2p/core/host"
)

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

func P2P(relayURL string) {
	log.SetFlags(log.LstdFlags | log.Llongfile)
	addr := fmt.Sprintf("%s%s", relayURL, Pathname)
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
