// Package usblp es el adaptador real de la Epson TM-T20II por usblp: ESC/POS
// crudo sobre /dev/epson-pos (regla udev sobre /dev/usb/lp0), sin CUPS
// (RNF-05, ADR 0018). Nunca traba la caja: abre sin bloquear, escribe con un
// límite de tiempo y espera el drenaje antes de cerrar.
package usblp

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sync"
	"syscall"
	"time"

	"pos/backend/internal/hardware/servicio"
)

// LimitePorDefecto es cuánto puede tardar un envío (abrir, escribir y drenar).
const LimitePorDefecto = 5 * time.Second

// Impresora manda los bytes al dispositivo. Un mutex hace que dos envíos no
// se mezclen.
type Impresora struct {
	mu     sync.Mutex
	ruta   string
	limite time.Duration
}

var _ servicio.Impresora = (*Impresora)(nil)

// Nueva arma el adaptador; limite 0 (o negativo) = LimitePorDefecto.
func Nueva(ruta string, limite time.Duration) *Impresora {
	if limite <= 0 {
		limite = LimitePorDefecto
	}
	return &Impresora{ruta: ruta, limite: limite}
}

// Enviar escribe datos en el dispositivo. Errores:
//   - no existe, sin permiso, ocupada, sin dispositivo, contexto cancelado o
//     venció sin escribir ningún byte → servicio.ErrNoEnviado (envuelve
//     también la causa del sistema operativo);
//   - escritura parcial, o falla después de escribir (drenaje) → servicio.ErrIncierto.
func (i *Impresora) Enviar(ctx context.Context, datos []byte) (err error) {
	i.mu.Lock()
	defer i.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return noEnviado(err)
	}
	plazo := time.Now().Add(i.limite)
	if d, ok := ctx.Deadline(); ok && d.Before(plazo) {
		plazo = d
	}

	// O_NONBLOCK: una FIFO sin lector o un dispositivo ausente fallan enseguida
	// (ENXIO, ENODEV, EBUSY) en vez de trabar; sin O_CREATE nunca crea la ruta.
	f, err := os.OpenFile(i.ruta, os.O_WRONLY|syscall.O_NONBLOCK|syscall.O_NOCTTY, 0)
	if err != nil {
		return noEnviado(err)
	}
	defer f.Close()
	// Solo un dispositivo de caracteres (usblp) o una FIFO: un archivo común
	// (ruta mal configurada) se llenaría sin imprimir nada.
	info, err := f.Stat()
	if err != nil {
		return noEnviado(err)
	}
	if m := info.Mode(); m&os.ModeCharDevice == 0 && m&os.ModeNamedPipe == 0 {
		return noEnviado(fmt.Errorf("%s no es un dispositivo de impresora (%s)", i.ruta, m.Type()))
	}
	if err := f.SetWriteDeadline(plazo); err != nil && !errors.Is(err, os.ErrNoDeadline) {
		return noEnviado(err)
	}
	// Si se cancela el contexto (apagado), la escritura vence enseguida.
	detener := context.AfterFunc(ctx, func() { _ = f.SetWriteDeadline(time.Unix(1, 0)) })
	defer detener()

	n, err := f.Write(datos)
	if err != nil {
		if n == 0 {
			return noEnviado(err)
		}
		return incierto(fmt.Errorf("escribió %d de %d bytes: %w", n, len(datos), err))
	}
	// usblp corta la última transferencia al cerrar si todavía está en curso:
	// se espera a que el dispositivo vuelva a aceptar escritura.
	if err := drenar(f, plazo); err != nil {
		return incierto(fmt.Errorf("esperar que la impresora termine: %w", err))
	}
	return nil
}

// Presente dice si la impresora está conectada: mira el dispositivo sin abrirlo ni escribirle (udev borra
// /dev/epson-pos al desenchufarla).
func Presente(ruta string) bool {
	info, err := os.Stat(ruta)
	return err == nil && info.Mode()&(os.ModeCharDevice|os.ModeNamedPipe) != 0
}

func noEnviado(err error) error { return fmt.Errorf("%w: %w", servicio.ErrNoEnviado, err) }

func incierto(err error) error { return fmt.Errorf("%w: %w", servicio.ErrIncierto, err) }
