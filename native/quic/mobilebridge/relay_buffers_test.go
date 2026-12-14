package mobilebridge

import (
	"bytes"
	"errors"
	"io"
	"sync"
	"testing"
)

type relayReaderOnly struct{ io.Reader }
type relayWriterOnly struct{ io.Writer }
type relayRejectWriter struct{}

func (relayRejectWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }

func TestRelayBufferPoolCopyAndClear(t *testing.T) {
	p := newRelayBufferPool()
	payload := bytes.Repeat([]byte("test-payload"), 6000)
	var dst bytes.Buffer
	n, err := p.copyStream(relayWriterOnly{&dst}, relayReaderOnly{bytes.NewReader(payload)})
	if err != nil || n != int64(len(payload)) || !bytes.Equal(dst.Bytes(), payload) {
		t.Fatalf("copy: n=%d err=%v", n, err)
	}
	if len(p.idle) != 1 {
		t.Fatal("idle buffer was not returned")
	}
	b := <-p.idle
	for _, v := range b {
		if v != 0 {
			t.Fatal("idle buffer contains payload")
		}
	}
	p.idle <- b
	if _, err := p.copyStream(relayRejectWriter{}, relayReaderOnly{bytes.NewReader(payload)}); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("write error lost: %v", err)
	}
	if len(p.idle) != 1 {
		t.Fatal("failed copy leaked buffer")
	}
}

func TestRelayBufferPoolConcurrentCopies(t *testing.T) {
	p := newRelayBufferPool()
	var wg sync.WaitGroup
	for i := 0; i < 32; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			payload := bytes.Repeat([]byte{byte(i + 1)}, 70000)
			var dst bytes.Buffer
			n, err := p.copyStream(relayWriterOnly{&dst}, relayReaderOnly{bytes.NewReader(payload)})
			if err != nil || n != int64(len(payload)) || !bytes.Equal(dst.Bytes(), payload) {
				t.Errorf("copy %d: n=%d err=%v", i, n, err)
			}
		}(i)
	}
	wg.Wait()
	if len(p.idle) > relayIdleBuffers {
		t.Fatal("idle pool exceeds cap")
	}
}

func BenchmarkRelayCopy(b *testing.B) {
	payload := bytes.Repeat([]byte{1}, 4096)
	for _, pooled := range []bool{false, true} {
		name := "standard"
		if pooled {
			name = "pooled"
		}
		b.Run(name, func(b *testing.B) {
			var p *relayBufferPool
			if pooled {
				p = newRelayBufferPool()
			}
			b.ReportAllocs()
			b.SetBytes(int64(len(payload)))
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				n, err := p.copyStream(relayWriterOnly{io.Discard}, relayReaderOnly{bytes.NewReader(payload)})
				if n != int64(len(payload)) || err != nil {
					b.Fatal(n, err)
				}
			}
		})
	}
}
