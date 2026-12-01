package main

import (
	"context"
	"time"
)

// wallDeadline faz o papel do context.WithDeadline, mas olhando o relógio de
// parede a cada tick.
//
// O timer do WithDeadline usa o relógio monotônico, que para enquanto o PC está
// suspenso. Com ele, um link de 30 min com o notebook dormindo 40 min no meio
// continuava valendo bem depois do horário mostrado na tela. Aqui, quando o PC
// acorda, o próximo tick já vê que passou da hora.
//
// O contexto vencido tem context.DeadlineExceeded como causa (context.Cause).
func wallDeadline(parent context.Context, deadline time.Time, tick time.Duration) (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithCancelCause(parent)
	deadline = deadline.Round(0) // Round(0) tira a leitura monotônica: a comparação usa o relógio de parede
	go func() {
		t := time.NewTicker(tick)
		defer t.Stop()
		for {
			if !time.Now().Round(0).Before(deadline) {
				cancel(context.DeadlineExceeded)
				return
			}
			select {
			case <-ctx.Done():
				return
			case <-t.C:
			}
		}
	}()
	return ctx, func() { cancel(context.Canceled) }
}
