# P2P Node with Golang and libp2p

A simple peer-to-peer (P2P) node built in **Go** using the [libp2p](https://libp2p.io/) networking stack.  
This node can connect to peers, exchange messages, and form part of a distributed network.

---

## 🚀 Features
- Peer discovery via mDNS (local network)
- Direct peer connections using multiaddresses
- Bidirectional messaging
- Configurable listen address & port
- Logging for incoming and outgoing messages

---

## 📦 Requirements
- [Go 1.21+](https://go.dev/dl/)
- Git
- Internet or local network access for peers

---

## 📥 Installation

```bash
# Clone the repository
git clone https://github.com/yourusername/p2p-node-go.git
cd p2p-node-go

# Install dependencies
go mod tidy
