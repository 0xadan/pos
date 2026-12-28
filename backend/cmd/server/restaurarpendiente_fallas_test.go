// RF-74 RNF-05: fallas al aplicar la copia pedida desde la pantalla: nunca se pierde la base ni queda el POS sin arrancar
// por algo que no tocó nada.
package main

import (
	"encoding/json"
	"errors"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"testing"
	"time"

	"pos/backend/internal/shared/config"
	"pos/backend/internal/shared/usuarios"
)

// confirmada deja una recuperación confirmada y el servidor apagado.
func confirmada(t *testing.T) (recupera, config.Config) {
	t.Helper()
	r, id := conCopia(t)
	s, b := r.preparar(id, pinBueno, fraseCopias)
	var p struct {
		ID string `json:"restauracion_id"`
	}
	if s != 200 || json.Unmarshal(b, &p) != nil {
		t.Fatalf("preparar = %d %s", s, b)
	}
	if s, b := r.confirmar(p.ID, "RECUPERAR"); s != 202 {
		t.Fatalf("confirmar = %d %s", s, b)
	}
	r.esperarApagado()
	cfg, err := config.Cargar(entorno(r.env))
	if err != nil {
		t.Fatal(err)
	}
	return r, cfg
}

func ocupar(t *testing.T, ruta string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(ruta, "ocupada"), 0o700); err != nil {
		t.Fatal(err)
	}
}

func noExiste(ruta string) bool {
	_, err := os.Lstat(ruta)
	return errors.Is(err, fs.ErrNotExist)
}

// Antes de tocar nada, una falla descarta el pedido y se arranca con la base que estaba.
func TestAplicar_FallaAntesDeTocarDescarta(t *testing.T) {
	r, cfg := confirmada(t)
	ahora := time.Now()
	rutaDB := filepath.Join(r.dir, archivoBase)
	ocupar(t, rutaDB+".rollback")
	ocupar(t, rutaDB+".anterior-"+ahora.Format("20060102-150405"))
	if err := aplicarRestauracionPendiente(t.Context(), cfg, "homologacion", slog.New(slog.DiscardHandler), ahora); err != nil {
		t.Fatalf("aplicar = %v; quiero descartar y seguir", err)
	}
	sinStaging(t, r.dir)
	if !r.estaProducto("7799001000028") {
		t.Fatal("se perdió la base que estaba")
	}
}

// Si no se puede dejar anotado el resultado (y con él el aviso de facturación pausada), no se confirma.
func TestAplicar_SinPoderAnotarElResultadoNoSeConfirma(t *testing.T) {
	r, cfg := confirmada(t)
	ocupar(t, filepath.Join(r.dir, archivoRestauracionResultado))
	if err := aplicarRestauracionPendiente(t.Context(), cfg, "homologacion", slog.New(slog.DiscardHandler), time.Now()); err != nil {
		t.Fatal(err)
	}
	if !r.estaProducto("7799001000028") {
		t.Fatal("se confirmó sin poder anotar el resultado")
	}
}

func TestDeshacer_InformaLoQueNoPudoReponer(t *testing.T) {
	dir := t.TempDir()
	viejo, destino := filepath.Join(dir, "x.rollback"), filepath.Join(dir, "x")
	if err := os.WriteFile(viejo, []byte("lo de antes"), 0o600); err != nil {
		t.Fatal(err)
	}
	ocupar(t, destino)
	inst := &instalacion{rutaDB: filepath.Join(dir, "pos.db"), viejos: []respaldo{{destino, viejo}}}
	if err := inst.deshacer(); err == nil {
		t.Fatal("deshacer = nil; quiero el error del rename")
	}
}

// Con la base apartada y sin poder reponerla, no se arranca: arrancar crearía una vacía.
func TestArranque_SinBaseYConLaDeAntesApartadaNoCreaUnaVacia(t *testing.T) {
	env, dir := envBase(t)
	if err := os.WriteFile(filepath.Join(dir, archivoBase+".rollback"), []byte("la base"), 0o600); err != nil {
		t.Fatal(err)
	}
	esperarError(t, env)
	if !noExiste(filepath.Join(dir, archivoBase)) {
		t.Fatal("creó una base vacía")
	}
}

func TestAplicar_MarcaIlegible(t *testing.T) {
	env, dir := envBase(t)
	ruta := filepath.Join(dir, archivoRestauracionPendiente)
	escribir := func() {
		if err := os.WriteFile(ruta, []byte("{a medias"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	// Sin nada apartado, se aparta la marca y se sigue.
	escribir()
	apagar(t, arrancar(t, env))
	if apartadas, _ := filepath.Glob(ruta + ".ilegible-*"); !noExiste(ruta) || len(apartadas) != 1 {
		t.Fatalf("marca no apartada: %v", apartadas)
	}
	// Con un «.rollback» no se sabe en qué quedó: no se arranca.
	escribir()
	if err := os.WriteFile(filepath.Join(dir, archivoBase+".rollback"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	esperarError(t, env)
}

// Una copia descifrada que quedó de antes (apagón) no espera una hora: se borra al arrancar.
func TestArranque_BorraLasCopiasDescifradas(t *testing.T) {
	env, dir := envBase(t)
	ruta := filepath.Join(dir, prefijoStaging+"123")
	ocupar(t, ruta)
	apagar(t, arrancar(t, env))
	if !noExiste(ruta) {
		t.Fatal("quedó la copia descifrada")
	}
}

// actualizar-guardia rechazada (PIN malo) no anula lo pedido desde la pantalla.
func TestActualizarGuardia_RechazadaNoAnulaLaRecuperacion(t *testing.T) {
	r, _ := confirmada(t)
	args := []string{"--estado", filepath.Join(r.dir, "e.fifo"), "--orden", filepath.Join(r.dir, "o.fifo"), "--nueva-version", "1.2.0"}
	var out, errOut bufferSeguro
	err := runActualizarGuardia(t.Context(), entorno(r.env), nuevoLectorFalso(pinMalo, "frase"), args, &out, &errOut)
	if !errors.Is(err, usuarios.ErrPINIncorrecto) {
		t.Fatalf("guardia = %v", err)
	}
	if noExiste(filepath.Join(r.dir, archivoRestauracionPendiente)) {
		t.Fatal("anuló el pedido sin validar")
	}
}
