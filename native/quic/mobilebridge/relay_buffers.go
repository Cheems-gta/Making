package mobilebridge

import "io"

const relayBufferSize = 32 * 1024
const relayIdleBuffers = 8

// relayBufferPool belongs to one tunnel. Only idle buffers are retained, and
// active copies never share a buffer. It is reclaimed with the tunnel.
type relayBufferPool struct {
	idle chan *[relayBufferSize]byte
}

func newRelayBufferPool() *relayBufferPool {
	return &relayBufferPool{idle: make(chan *[relayBufferSize]byte, relayIdleBuffers)}
}

func (p *relayBufferPool) copyStream(dst io.Writer, src io.Reader) (int64, error) {
	// Preserve io.Copy's optimized interfaces and nil-pool behavior.
	if p == nil {
		return io.Copy(dst, src)
	}
	if _, ok := src.(io.WriterTo); ok {
		return io.Copy(dst, src)
	}
	if _, ok := dst.(io.ReaderFrom); ok {
		return io.Copy(dst, src)
	}
	var b *[relayBufferSize]byte
	select {
	case b = <-p.idle:
	default:
		b = new([relayBufferSize]byte)
	}
	defer func() {
		// Never retain application payloads in idle pooled buffers.
		clear(b[:])
		select {
		case p.idle <- b:
		default:
		}
	}()
	return io.CopyBuffer(dst, src, b[:])
}
