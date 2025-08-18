package versions

import (
    "fmt"
    "github.com/libp2p/go-libp2p"
)

func main() {
    // start a libp2p node with default settings

    // listen on specific port
    var uri = libp2p.ListenAddrStrings("/ip4/127.0.0.1/tcp/2000")

    node, err := libp2p.New(uri) // or skip uri 
    if err != nil {
        panic(err)
    }

    // print the node's listening addresses
    fmt.Println("Listen addresses:", node.Addrs())

    // shut the node down
    if err := node.Close(); err != nil {
        panic(err)
    }
}