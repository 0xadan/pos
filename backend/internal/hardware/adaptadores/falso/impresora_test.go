// RNF-05 (CLAUDE.md "Hardware"): FakeImpresora para desarrollo y pruebas
// (T-PC1-17). Nunca toca la impresora real: guarda cada envío en memoria y,
// con ruta, lo agrega a un archivo (<POS_DIR_DATOS>/impresora-falsa.bin en
// `make dev`), creado recién en el primer envío, con 0600. Las fallas se
// programan en cola: cada Enviar consume una (nil = éxito); un envío fallido
// no escribe nada.
//
// Contrato que asumen estas pruebas (backend/internal/hardware/adaptadores/falso):
//
//	func NuevaImpresora(ruta string) *Impresora // "" = solo memoria
//	func (*Impresora) Enviar(ctx context.Context, datos []byte) error // implementa servicio.Impresora
//	func (*Impresora) FallarProximos(errs ...error)
//	func (*Impresora) Envios() [][]byte // copias de los envíos que salieron, en orden
//	func (*Impresora) Intentos() int    // llamadas a Enviar, con o sin falla
package falso_test

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"pos/backend/internal/hardware/adaptadores/falso"
	"pos/backend/internal/hardware/servicio"
)

var _ servicio.Impresora = (*falso.Impresora)(nil)

// RNF-05
func TestFake_ArchivoYFallas(t *testing.T) {
	pulso := []byte{0x1B, 0x70, 0x00, 25, 250}
	ticket := []byte("\x1b@\x1bt\x13Almac\x82n\n\x1dVB\x00")

	t.Run("memoria: guarda copias en orden", func(t *testing.T) {
		imp := falso.NuevaImpresora("")
		datos := append([]byte(nil), pulso...)
		if err := imp.Enviar(t.Context(), datos); err != nil {
			t.Fatal(err)
		}
		datos[0] = 'X' // quien llama reusa su buffer: lo guardado no cambia
		if err := imp.Enviar(t.Context(), ticket); err != nil {
			t.Fatal(err)
		}
		envios := imp.Envios()
		if len(envios) != 2 || !bytes.Equal(envios[0], pulso) || !bytes.Equal(envios[1], ticket) {
			t.Fatalf("Envios = %q; quiero [pulso, ticket]", envios)
		}
		envios[1][0] = 'Y'
		if !bytes.Equal(imp.Envios()[1], ticket) {
			t.Fatal("Envios devolvió el slice interno")
		}
		if imp.Intentos() != 2 {
			t.Fatalf("Intentos = %d; quiero 2", imp.Intentos())
		}
	})

	t.Run("archivo: se crea en el primer envío, 0600, y agrega", func(t *testing.T) {
		ruta := filepath.Join(t.TempDir(), "impresora-falsa.bin")
		imp := falso.NuevaImpresora(ruta)
		if _, err := os.Stat(ruta); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("el archivo existe antes del primer envío (err=%v)", err)
		}
		if err := imp.Enviar(t.Context(), pulso); err != nil {
			t.Fatal(err)
		}
		if err := imp.Enviar(t.Context(), ticket); err != nil {
			t.Fatal(err)
		}
		got, err := os.ReadFile(ruta)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(got, append(append([]byte(nil), pulso...), ticket...)) {
			t.Fatalf("archivo = %q", got)
		}
		st, err := os.Stat(ruta)
		if err != nil {
			t.Fatal(err)
		}
		if st.Mode().Perm() != 0o600 {
			t.Fatalf("permisos = %v; quiero 0600", st.Mode().Perm())
		}
		// Una impresora nueva sobre el mismo archivo sigue agregando (reinicio de make dev).
		if err := falso.NuevaImpresora(ruta).Enviar(t.Context(), pulso); err != nil {
			t.Fatal(err)
		}
		if got, _ := os.ReadFile(ruta); !bytes.HasSuffix(got, append(append([]byte(nil), ticket...), pulso...)) {
			t.Fatalf("tras reabrir = %q", got)
		}
	})

	t.Run("fallas programadas en cola: no escriben y se consumen de a una", func(t *testing.T) {
		ruta := filepath.Join(t.TempDir(), "impresora-falsa.bin")
		imp := falso.NuevaImpresora(ruta)
		imp.FallarProximos(servicio.ErrNoEnviado, nil, servicio.ErrIncierto)

		if err := imp.Enviar(t.Context(), pulso); !errors.Is(err, servicio.ErrNoEnviado) {
			t.Fatalf("1.º = %v; quiero ErrNoEnviado", err)
		}
		if _, err := os.Stat(ruta); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("una falla creó el archivo (err=%v)", err)
		}
		if err := imp.Enviar(t.Context(), ticket); err != nil {
			t.Fatalf("2.º = %v; quiero éxito (nil en la cola)", err)
		}
		if err := imp.Enviar(t.Context(), pulso); !errors.Is(err, servicio.ErrIncierto) {
			t.Fatalf("3.º = %v; quiero ErrIncierto", err)
		}
		if err := imp.Enviar(t.Context(), pulso); err != nil {
			t.Fatalf("4.º = %v; quiero éxito (cola vacía)", err)
		}
		if imp.Intentos() != 4 || len(imp.Envios()) != 2 {
			t.Fatalf("Intentos = %d, Envios = %d; quiero 4 y 2", imp.Intentos(), len(imp.Envios()))
		}
		got, _ := os.ReadFile(ruta)
		if !bytes.Equal(got, append(append([]byte(nil), ticket...), pulso...)) {
			t.Fatalf("archivo = %q; quiero solo los envíos que salieron", got)
		}
	})

	t.Run("segura en paralelo", func(t *testing.T) {
		imp := falso.NuevaImpresora(filepath.Join(t.TempDir(), "impresora-falsa.bin"))
		var wg sync.WaitGroup
		for range 20 {
			wg.Go(func() {
				if err := imp.Enviar(t.Context(), ticket); err != nil {
					t.Error(err)
				}
			})
		}
		wg.Wait()
		if imp.Intentos() != 20 || len(imp.Envios()) != 20 {
			t.Fatalf("Intentos = %d, Envios = %d; quiero 20", imp.Intentos(), len(imp.Envios()))
		}
	})
}
