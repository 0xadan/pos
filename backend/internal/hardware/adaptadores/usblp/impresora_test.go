// RNF-05 RF-39 (T-PC1-17, ADR 0018): adaptador real de la Epson TM-T20II por
// usblp (ESC/POS crudo, sin CUPS). Nunca abre el dispositivo real: las pruebas
// usan rutas en t.TempDir() y FIFOs, que se comportan como el dispositivo
// (un solo abridor, escritura que se traba si nadie lee).
//
// Contrato que asumen estas pruebas (backend/internal/hardware/adaptadores/usblp):
//
//	const LimitePorDefecto = 5 * time.Second
//	func Nueva(ruta string, limite time.Duration) *Impresora // limite 0 = LimitePorDefecto
//	func (*Impresora) Enviar(ctx context.Context, datos []byte) error // implementa servicio.Impresora
//
// Abre sin bloquear, escribe con deadline y espera el drenaje antes de Close;
// un mutex hace que dos envíos no se mezclen. Errores:
//   - no existe, sin permiso, ocupada, sin dispositivo, o venció sin escribir
//     ningún byte → servicio.ErrNoEnviado (además envuelve la causa del SO:
//     fs.ErrNotExist, fs.ErrPermission…, para el mensaje de prueba-impresora);
//   - escritura parcial o falla después de empezar → servicio.ErrIncierto.
package usblp_test

import (
	"bytes"
	"context"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"pos/backend/internal/hardware/adaptadores/usblp"
	"pos/backend/internal/hardware/servicio"
)

var _ servicio.Impresora = (*usblp.Impresora)(nil)

const limitePrueba = 100 * time.Millisecond

// conTope corre f y falla si tarda más de 5 s (la escritura nunca tiene que trabar la caja).
func conTope(t *testing.T, f func() error) error {
	t.Helper()
	fin := make(chan error, 1)
	go func() { fin <- f() }()
	select {
	case err := <-fin:
		return err
	case <-time.After(5 * time.Second):
		t.Fatal("Enviar se trabó más de 5 s")
		return nil
	}
}

func fifo(t *testing.T) string {
	t.Helper()
	ruta := filepath.Join(t.TempDir(), "lp0")
	if err := syscall.Mkfifo(ruta, 0o600); err != nil {
		t.Skipf("no se pudo crear un FIFO: %v", err)
	}
	return ruta
}

// abrirLector abre el lado de lectura sin bloquear (así el adaptador puede abrir para escribir).
func abrirLector(t *testing.T, ruta string) *os.File {
	t.Helper()
	f, err := os.OpenFile(ruta, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = f.Close() })
	return f
}

// abrirEscritorExtra mantiene un escritor abierto para que el lector no vea EOF entre envíos.
func abrirEscritorExtra(t *testing.T, ruta string) int {
	t.Helper()
	fd, err := syscall.Open(ruta, syscall.O_WRONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = syscall.Close(fd) })
	return fd
}

// leerN lee exactamente n bytes del lector.
func leerN(t *testing.T, f *os.File, n int) <-chan []byte {
	t.Helper()
	out := make(chan []byte, 1)
	go func() {
		buf := make([]byte, n)
		if _, err := io.ReadFull(f, buf); err != nil {
			t.Errorf("leer %d bytes: %v", n, err)
		}
		out <- buf
	}()
	return out
}

func repetido(b byte, n int) []byte { return bytes.Repeat([]byte{b}, n) }

// RNF-05 RF-39
func TestUsblp_Errores(t *testing.T) {
	ticket := []byte("\x1b@\x1bt\x13Almac\x82n La Esquina\n\x1dVB\x00")

	t.Run("ruta inexistente: ErrNoEnviado y fs.ErrNotExist, sin crear nada", func(t *testing.T) {
		ruta := filepath.Join(t.TempDir(), "epson-pos")
		err := conTope(t, func() error { return usblp.Nueva(ruta, limitePrueba).Enviar(t.Context(), ticket) })
		if !errors.Is(err, servicio.ErrNoEnviado) || !errors.Is(err, fs.ErrNotExist) || errors.Is(err, servicio.ErrIncierto) {
			t.Fatalf("err = %v; quiero ErrNoEnviado + fs.ErrNotExist", err)
		}
		if _, err := os.Stat(ruta); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("Enviar creó %s (err=%v)", ruta, err)
		}
	})

	t.Run("sin permiso: ErrNoEnviado y fs.ErrPermission", func(t *testing.T) {
		if os.Geteuid() == 0 {
			t.Skip("como root no hay error de permiso")
		}
		ruta := filepath.Join(t.TempDir(), "epson-pos")
		if err := os.WriteFile(ruta, nil, 0o400); err != nil {
			t.Fatal(err)
		}
		err := conTope(t, func() error { return usblp.Nueva(ruta, limitePrueba).Enviar(t.Context(), ticket) })
		if !errors.Is(err, servicio.ErrNoEnviado) || !errors.Is(err, fs.ErrPermission) {
			t.Fatalf("err = %v; quiero ErrNoEnviado + fs.ErrPermission", err)
		}
	})

	t.Run("archivo común (ruta mal configurada): ErrNoEnviado sin escribir", func(t *testing.T) {
		ruta := filepath.Join(t.TempDir(), "epson-pos")
		if err := os.WriteFile(ruta, nil, 0o600); err != nil {
			t.Fatal(err)
		}
		err := conTope(t, func() error { return usblp.Nueva(ruta, limitePrueba).Enviar(t.Context(), ticket) })
		if !errors.Is(err, servicio.ErrNoEnviado) || errors.Is(err, servicio.ErrIncierto) {
			t.Fatalf("err = %v; quiero ErrNoEnviado", err)
		}
		if !strings.Contains(err.Error(), "no es un dispositivo") {
			t.Fatalf("err = %q; quiero un mensaje claro (no es un dispositivo)", err)
		}
		if b, _ := os.ReadFile(ruta); len(b) != 0 {
			t.Fatalf("escribió %d bytes en un archivo común", len(b))
		}
	})

	t.Run("directorio: ErrNoEnviado", func(t *testing.T) {
		err := conTope(t, func() error { return usblp.Nueva(t.TempDir(), limitePrueba).Enviar(t.Context(), ticket) })
		if !errors.Is(err, servicio.ErrNoEnviado) {
			t.Fatalf("err = %v; quiero ErrNoEnviado", err)
		}
	})

	t.Run("FIFO sin lector (impresora desconectada): ErrNoEnviado sin trabarse", func(t *testing.T) {
		ruta := fifo(t)
		err := conTope(t, func() error { return usblp.Nueva(ruta, limitePrueba).Enviar(t.Context(), ticket) })
		if !errors.Is(err, servicio.ErrNoEnviado) {
			t.Fatalf("err = %v; quiero ErrNoEnviado", err)
		}
	})

	t.Run("envío completo: el lector recibe los bytes exactos", func(t *testing.T) {
		ruta := fifo(t)
		lector := abrirLector(t, ruta)
		abrirEscritorExtra(t, ruta)
		recibido := leerN(t, lector, len(ticket))
		if err := conTope(t, func() error { return usblp.Nueva(ruta, time.Second).Enviar(t.Context(), ticket) }); err != nil {
			t.Fatalf("Enviar: %v", err)
		}
		select {
		case got := <-recibido:
			if !bytes.Equal(got, ticket) {
				t.Fatalf("recibido = %q; quiero %q", got, ticket)
			}
		case <-time.After(5 * time.Second):
			t.Fatal("el lector no recibió el ticket")
		}
	})

	t.Run("venció sin escribir ningún byte (impresora sin papel): ErrNoEnviado", func(t *testing.T) {
		ruta := fifo(t)
		abrirLector(t, ruta) // abierto pero no lee
		fd := abrirEscritorExtra(t, ruta)
		// Llena el caño hasta que no entra ni un byte.
		for _, tam := range []int{4096, 1} {
			for {
				if _, err := syscall.Write(fd, repetido('x', tam)); err != nil {
					break
				}
			}
		}
		inicio := time.Now()
		err := conTope(t, func() error { return usblp.Nueva(ruta, limitePrueba).Enviar(t.Context(), []byte("hola")) })
		if !errors.Is(err, servicio.ErrNoEnviado) || errors.Is(err, servicio.ErrIncierto) {
			t.Fatalf("err = %v; quiero ErrNoEnviado", err)
		}
		if d := time.Since(inicio); d < limitePrueba {
			t.Fatalf("volvió en %v; quiero que espere el límite (%v)", d, limitePrueba)
		}
	})

	t.Run("venció a mitad de la escritura: ErrIncierto", func(t *testing.T) {
		ruta := fifo(t)
		abrirLector(t, ruta) // abierto pero no lee: entra solo lo que cabe en el caño
		err := conTope(t, func() error {
			return usblp.Nueva(ruta, limitePrueba).Enviar(t.Context(), repetido('y', 1<<20))
		})
		if !errors.Is(err, servicio.ErrIncierto) || errors.Is(err, servicio.ErrNoEnviado) {
			t.Fatalf("err = %v; quiero ErrIncierto", err)
		}
	})

	t.Run("dos envíos en paralelo no se mezclan", func(t *testing.T) {
		ruta := fifo(t)
		lector := abrirLector(t, ruta)
		abrirEscritorExtra(t, ruta)
		const n = 200 * 1024 // más grande que el caño: sin mutex se intercalan
		recibido := leerN(t, lector, 2*n)
		imp := usblp.Nueva(ruta, 5*time.Second)
		var wg sync.WaitGroup
		for _, b := range []byte{'A', 'B'} {
			wg.Go(func() {
				if err := imp.Enviar(t.Context(), repetido(b, n)); err != nil {
					t.Errorf("Enviar %c: %v", b, err)
				}
			})
		}
		wg.Wait()
		select {
		case got := <-recibido:
			ab := append(repetido('A', n), repetido('B', n)...)
			ba := append(repetido('B', n), repetido('A', n)...)
			if !bytes.Equal(got, ab) && !bytes.Equal(got, ba) {
				t.Fatal("los dos envíos salieron intercalados")
			}
		case <-time.After(10 * time.Second):
			t.Fatal("el lector no recibió los dos envíos")
		}
	})

	t.Run("contexto cancelado antes de abrir: ErrNoEnviado", func(t *testing.T) {
		ruta := fifo(t)
		abrirLector(t, ruta)
		ctx, cancelar := context.WithCancel(t.Context())
		cancelar()
		err := conTope(t, func() error { return usblp.Nueva(ruta, time.Second).Enviar(ctx, ticket) })
		if !errors.Is(err, servicio.ErrNoEnviado) {
			t.Fatalf("err = %v; quiero ErrNoEnviado", err)
		}
	})

	if usblp.LimitePorDefecto != 5*time.Second {
		t.Fatalf("LimitePorDefecto = %v; quiero 5s", usblp.LimitePorDefecto)
	}
}

// Presente solo mira el dispositivo: no lo abre ni le escribe.
func TestPresente_RF39(t *testing.T) {
	dir := t.TempDir()
	fifo := filepath.Join(dir, "lp")
	if err := syscall.Mkfifo(fifo, 0o600); err != nil {
		t.Fatal(err)
	}
	comun := filepath.Join(dir, "archivo")
	if err := os.WriteFile(comun, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if !usblp.Presente(fifo) || usblp.Presente(comun) || usblp.Presente(filepath.Join(dir, "no-esta")) {
		t.Error("Presente: quiero solo el dispositivo o la FIFO")
	}
}
