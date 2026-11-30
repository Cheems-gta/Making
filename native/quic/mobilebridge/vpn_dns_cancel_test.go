package mobilebridge

import (
	"context"
	"io"
	"net"
	"testing"
	"time"
)

type dnsCancellationBackend struct{ stream io.ReadWriteCloser }

func (b dnsCancellationBackend) OpenTCP(context.Context, string, int) (io.ReadWriteCloser, error) {
	return b.stream, nil
}

func TestDNSOverTCPCancelsBlockedRead(t *testing.T) {
	client, peer := net.Pipe()
	defer client.Close()
	defer peer.Close()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	_ = peer.SetDeadline(time.Now().Add(2 * time.Second))
	done := make(chan error, 1)
	go func() {
		_, err := dnsOverTCP(ctx, dnsCancellationBackend{client}, make([]byte, 12))
		done <- err
	}()
	if _, err := io.ReadFull(peer, make([]byte, 14)); err != nil {
		t.Fatal(err)
	}
	cancel()
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("canceled DNS unexpectedly succeeded")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("DNS fallback remained blocked after cancellation")
	}
}
