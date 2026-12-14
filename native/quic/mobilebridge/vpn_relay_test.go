package mobilebridge

import (
 "context"
 "io"
 "net"
 "testing"
 "time"
)

func TestRelayDelayedChunksAndCancellation(t *testing.T) {
 ctx, cancel := context.WithCancel(context.Background())
 defer cancel()
 client, local := net.Pipe()
 remote, server := net.Pipe()
 defer client.Close()
 defer local.Close()
 defer remote.Close()
 defer server.Close()
 _ = client.SetDeadline(time.Now().Add(3*time.Second))
 _ = server.SetDeadline(time.Now().Add(3*time.Second))
 h := &vpnFlowHandler{ctx:ctx, metrics:resetTunnelDiagnostics(), relayBuffers:newRelayBufferPool()}
 done := make(chan struct{})
 go func(){ defer close(done); h.relayTCP(local, remote) }()
 for _, chunk := range []string{"first", "second", "third"} {
  result := make(chan error,1)
  go func(s string){ _,err:=server.Write([]byte(s)); result<-err }(chunk)
  b:=make([]byte,len(chunk))
  if _,err:=io.ReadFull(client,b);err!=nil || string(b)!=chunk {t.Fatalf("stream chunk %q: %v",b,err)}
  if err:=<-result;err!=nil {t.Fatal(err)}
  time.Sleep(20*time.Millisecond)
 }
 if h.metrics.down.Load()!=16 { t.Fatalf("incorrect download count: %d",h.metrics.down.Load()) }
 cancel()
 select { case <-done: case <-time.After(2*time.Second):t.Fatal("relay did not stop after tunnel cancellation") }
}
