package main

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestWallDeadlineJaVencido(t *testing.T) {
	ctx, cancel := wallDeadline(context.Background(), time.Now().Add(-time.Minute), time.Hour)
	defer cancel()
	select {
	case <-ctx.Done():
	case <-time.After(time.Second):
		t.Fatal("prazo já vencido e o contexto não terminou")
	}
	if !errors.Is(context.Cause(ctx), context.DeadlineExceeded) {
		t.Errorf("causa = %v, queria DeadlineExceeded", context.Cause(ctx))
	}
}

func TestWallDeadlineVenceNaHora(t *testing.T) {
	start := time.Now()
	ctx, cancel := wallDeadline(context.Background(), start.Add(100*time.Millisecond), 10*time.Millisecond)
	defer cancel()
	select {
	case <-ctx.Done():
	case <-time.After(2 * time.Second):
		t.Fatal("o contexto não terminou depois do prazo")
	}
	if d := time.Since(start); d < 100*time.Millisecond {
		t.Errorf("terminou antes do prazo: %v", d)
	}
	if !errors.Is(context.Cause(ctx), context.DeadlineExceeded) {
		t.Errorf("causa = %v, queria DeadlineExceeded", context.Cause(ctx))
	}
}

func TestWallDeadlineCanceladoNaMao(t *testing.T) {
	ctx, cancel := wallDeadline(context.Background(), time.Now().Add(time.Hour), 10*time.Millisecond)
	cancel() // como o Ctrl+C
	<-ctx.Done()
	if errors.Is(context.Cause(ctx), context.DeadlineExceeded) {
		t.Error("cancelado na mão não pode aparecer como link expirado")
	}
}
