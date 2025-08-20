package main

import (
	"context"
	"crypto/rand"
	"fmt"
	"os"
    "log"

	"github.com/libp2p/go-libp2p"
	"github.com/libp2p/go-libp2p/core/crypto"
	"github.com/libp2p/go-libp2p/core/host"
	"github.com/libp2p/go-libp2p/core/protocol"
)

// Protocol IDs
const (
	ChatProtocol = protocol.ID("/chat/1.0.0")
	EchoProtocol = protocol.ID("/echo/1.0.0")
)

type LibP2PNode struct {
	Host   host.Host
	ctx    context.Context
	cancel context.CancelFunc
}

// NewLibP2PNode creates a new libp2p node
func NewLibP2PNode(port int) (*LibP2PNode, error) {
	ctx, cancel := context.WithCancel(context.Background())

	r := rand.Reader

	pk, _, e := crypto.GenerateKeyPairWithReader(crypto.RSA, 2048, r)

	if e != nil {
		cancel()
		return nil, e
	}

	// Create listen address
	listenAddr := fmt.Sprintf("/ip4/0.0.0.0/tcp/%d", port)

	// Create the libp2p host

    h, e := libp2p.New(
        libp2p.ListenAddrStrings(listenAddr),
        libp2p.Identity(pk),
		libp2p.DefaultTransports,
		libp2p.DefaultMuxers,
		libp2p.DefaultSecurity,
    )

    if e != nil {
		cancel()
		return nil, e
	}

    node := &LibP2PNode {
        Host: h,
        ctx:    ctx,
		cancel: cancel,
    }

    return node, nil
}

func main() {
    port := 0 // random port 
    
    if len(os.Args) > 1 {
        fmt.Sscanf(os.Args[1], "%d", &port)
    }

    fmt.Println("Starting libp2p node!")

    node, err := NewLibP2PNode(port)

    if err !=nil {
        log.Fatalf("Failed to create libp2p node: %v", err)
    }
    
    fmt.Println("id:", node.Host.ID())
    //defer node.Close()
}
