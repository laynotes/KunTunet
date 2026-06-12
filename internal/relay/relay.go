package relay

import (
	"io"
	"net"
	"sync"
)

type Stats struct {
	AToB uint64
	BToA uint64
}

func CopyBidirectional(a, b net.Conn) {
	_ = CopyBidirectionalStats(a, b)
}

func CopyBidirectionalStats(a, b net.Conn) Stats {
	var wg sync.WaitGroup
	var stats Stats
	wg.Add(2)

	go func() {
		defer wg.Done()
		n, _ := io.Copy(a, b)
		stats.BToA = uint64(n)
		closeWrite(a)
	}()

	go func() {
		defer wg.Done()
		n, _ := io.Copy(b, a)
		stats.AToB = uint64(n)
		closeWrite(b)
	}()

	wg.Wait()
	_ = a.Close()
	_ = b.Close()
	return stats
}

func closeWrite(conn net.Conn) {
	if tcp, ok := conn.(*net.TCPConn); ok {
		_ = tcp.CloseWrite()
		return
	}
	_ = conn.Close()
}
