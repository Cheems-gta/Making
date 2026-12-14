package mobilebridge

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"
)

func TestTunnelDiagnosticsIgnoreCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	m := &tunnelMetrics{}
	m.diagnostic.Store("")
	h := &vpnFlowHandler{ctx: ctx, metrics: m}
	h.recordError("TCP 建连", context.DeadlineExceeded)
	want := "TCP 建连：等待节点响应超时"
	if got := m.diagnostic.Load().(string); got != want {
		t.Fatalf("diagnostic = %q, want %q", got, want)
	}
	h.recordError("UDP 发送", fmt.Errorf("wrapped: %w", context.Canceled))
	if got := m.diagnostic.Load().(string); got != want {
		t.Fatalf("cancellation replaced diagnostic: %q", got)
	}
	cancel()
	h.recordError("UDP 发送", io.ErrClosedPipe)
	if got := m.diagnostic.Load().(string); got != want {
		t.Fatalf("shutdown replaced diagnostic: %q", got)
	}
}

func TestTunnelDiagnosticsSanitizeActiveErrors(t *testing.T) {
	m := &tunnelMetrics{}
	m.diagnostic.Store("")
	h := &vpnFlowHandler{ctx: context.Background(), metrics: m}
	h.recordError("TCP 下行", errors.New("private-test-marker"))
	got := m.diagnostic.Load().(string)
	if got != "TCP 下行：节点或协议转发失败" || strings.Contains(got, "private-test-marker") {
		t.Fatalf("unexpected diagnostic: %q", got)
	}
	h.recordError("TCP 下行", io.ErrUnexpectedEOF)
	if got := m.diagnostic.Load().(string); got != "TCP 下行：节点提前关闭连接" {
		t.Fatalf("unexpected EOF diagnostic: %q", got)
	}
}

func TestTunnelDiagnosticsRepeatedError(t *testing.T) {
	m := &tunnelMetrics{}
	m.diagnostic.Store("")
	h := &vpnFlowHandler{ctx: context.Background(), metrics: m}
	for i := 0; i < 10; i++ {
		h.recordError("TCP 建连", context.DeadlineExceeded)
	}
	if got := m.diagnostic.Load().(string); got != "TCP 建连：等待节点响应超时" {
		t.Fatalf("repeated diagnostic: %q", got)
	}
	h.recordError("UDP 发送", context.DeadlineExceeded)
	if got := m.diagnostic.Load().(string); got != "UDP 发送：等待节点响应超时" {
		t.Fatalf("changed stage: %q", got)
	}
	h.recordError("UDP 发送", io.EOF)
	if got := m.diagnostic.Load().(string); got != "UDP 发送：节点提前关闭连接" {
		t.Fatalf("changed reason: %q", got)
	}
}

func BenchmarkTunnelDiagnosticsRepeatedError(b *testing.B) {
	m := &tunnelMetrics{}
	m.diagnostic.Store("")
	h := &vpnFlowHandler{ctx: context.Background(), metrics: m}
	h.recordError("TCP 建连", context.DeadlineExceeded)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		h.recordError("TCP 建连", context.DeadlineExceeded)
	}
}
