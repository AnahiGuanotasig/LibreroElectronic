package adapters

import (
	"fmt"
	"sync"
)

type AuditoriaCanal struct {
	eventos chan string
	wg      sync.WaitGroup
}

func NuevaAuditoriaCanal(buffer int) *AuditoriaCanal {
	if buffer <= 0 {
		buffer = 16
	}
	a := &AuditoriaCanal{
		eventos: make(chan string, buffer),
	}
	a.wg.Add(1)
	go a.procesarEventos()
	return a
}

func (a *AuditoriaCanal) procesarEventos() {
	defer a.wg.Done()
	for ev := range a.eventos {
		fmt.Println("[AUDITORIA]", ev)
	}
}

func (a *AuditoriaCanal) EnviarEvento(evento string) {
	select {
	case a.eventos <- evento:
	default:
		fmt.Println("[AUDITORIA-BUFFER-LLENO]", evento)
	}
}

func (a *AuditoriaCanal) Cerrar() {
	close(a.eventos)
	a.wg.Wait()
}
