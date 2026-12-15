// RF-41 RN-24 @PC-5 T-PC5-09 dec. 10 y 17: ArchivoBoletas en disco. La foto leída espera en
// <dir>/boletas/pendientes/<token>.<ext> (0600); al confirmar se mueve a <dir>/boletas/<token>.<ext>
// (= compra.archivo_path, relativa a <dir>). Todo en t.TempDir(); la hora se pasa por parámetro.
//
// Firmas que fijan estas pruebas (compras_ia/adaptadores/boletas/disco.go):
//
//	func Nuevo(dirDatos string) *Disco                       // POS_DIR_DATOS; crea boletas/ y pendientes/ en 0700 al usarse
//	func (d *Disco) GuardarPendiente(token, ext string, datos []byte) error // ext "jpg" | "png"
//	func (d *Disco) Ubicar(token string) (Ubicacion, string, error)         // dónde está y su ruta relativa
//	func (d *Disco) Mover(token string) (string, error)                     // idempotente; devuelve "boletas/<token>.<ext>"
//	func (d *Disco) Purgar(ahora time.Time, maxEdad time.Duration, confirmado func(token string) bool) (borradas, movidas int, err error)
//	const SinArchivo, EnPendientes, EnFinal Ubicacion
//	var ErrTokenInvalido, ErrSinArchivo error
//
// Un token es un UUID en minúsculas (guion en los lugares de siempre): cualquier otra cosa es ErrTokenInvalido.
// La purga borra los pendientes de más de maxEdad (estrictamente), mueve en vez de borrar los que
// confirmado(token) dice que ya figuran en una compra, y no toca nada fuera de boletas/pendientes/.
package boletas_test

import (
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"pos/backend/internal/compras_ia/adaptadores/boletas"
)

var ahora = time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)

const (
	tokA = "3f1c9b5e-0000-4000-8000-000000000001"
	tokB = "3f1c9b5e-0000-4000-8000-000000000002"
	tokC = "3f1c9b5e-0000-4000-8000-000000000003"
)

func nuevoDisco(t *testing.T) (*boletas.Disco, string) {
	t.Helper()
	dir := t.TempDir()
	return boletas.Nuevo(dir), dir
}

func envejecer(t *testing.T, ruta string, edad time.Duration) {
	t.Helper()
	mt := ahora.Add(-edad)
	if err := os.Chtimes(ruta, mt, mt); err != nil {
		t.Fatal(err)
	}
}

func existe(ruta string) bool {
	_, err := os.Stat(ruta)
	return err == nil
}

// dec. 10: el pendiente es privado (0600) y está donde dice el plan.
func TestArchivoBoletas_GuardarPendiente(t *testing.T) {
	d, dir := nuevoDisco(t)
	foto := []byte("\xff\xd8\xffFOTO\xff\xd9")
	if err := d.GuardarPendiente(tokA, "jpg", foto); err != nil {
		t.Fatalf("GuardarPendiente: %v", err)
	}
	ruta := filepath.Join(dir, "boletas", "pendientes", tokA+".jpg")
	st, err := os.Stat(ruta)
	if err != nil {
		t.Fatalf("no está el pendiente: %v", err)
	}
	if st.Mode().Perm() != 0o600 {
		t.Errorf("permisos = %o; quiero 600", st.Mode().Perm())
	}
	for _, sub := range []string{"boletas", filepath.Join("boletas", "pendientes")} {
		if s, err := os.Stat(filepath.Join(dir, sub)); err != nil || s.Mode().Perm()&0o077 != 0 {
			t.Errorf("carpeta %s = %v, %v; quiero 0700", sub, s, err)
		}
	}
	got, _ := os.ReadFile(ruta)
	if string(got) != string(foto) {
		t.Errorf("contenido distinto")
	}
	u, rel, err := d.Ubicar(tokA)
	if err != nil || u != boletas.EnPendientes || rel != "boletas/pendientes/"+tokA+".jpg" {
		t.Errorf("Ubicar = %v, %q, %v; quiero EnPendientes", u, rel, err)
	}
	if u, _, err := d.Ubicar(tokB); err != nil || u != boletas.SinArchivo {
		t.Errorf("Ubicar(inexistente) = %v, %v; quiero SinArchivo sin error", u, err)
	}
	if err := d.GuardarPendiente(tokB, "pdf", foto); err == nil {
		t.Error("aceptó la extensión pdf")
	}
	if err := d.GuardarPendiente(tokB, "png", foto); err != nil || !existe(filepath.Join(dir, "boletas", "pendientes", tokB+".png")) {
		t.Errorf("png: %v", err)
	}
}

// dec. 17: mover es idempotente (destino existe y origen no = ok) y deja la ruta relativa de compra.archivo_path.
func TestArchivoBoletas_MoverIdempotente(t *testing.T) {
	d, dir := nuevoDisco(t)
	if err := d.GuardarPendiente(tokA, "png", []byte("\x89PNGdatos")); err != nil {
		t.Fatal(err)
	}
	ruta, err := d.Mover(tokA)
	if err != nil || ruta != "boletas/"+tokA+".png" {
		t.Fatalf("Mover = %q, %v; quiero boletas/%s.png", ruta, err, tokA)
	}
	final := filepath.Join(dir, "boletas", tokA+".png")
	if st, err := os.Stat(final); err != nil || st.Mode().Perm() != 0o600 {
		t.Errorf("destino = %v, %v; quiero 0600", st, err)
	}
	if existe(filepath.Join(dir, "boletas", "pendientes", tokA+".png")) {
		t.Error("el pendiente quedó en su lugar")
	}
	if u, rel, err := d.Ubicar(tokA); err != nil || u != boletas.EnFinal || rel != ruta {
		t.Errorf("Ubicar = %v, %q, %v; quiero EnFinal y %q", u, rel, err, ruta)
	}
	again, err := d.Mover(tokA)
	if err != nil || again != ruta {
		t.Errorf("Mover repetido = %q, %v; quiero %q sin error", again, err, ruta)
	}
	if b, _ := os.ReadFile(final); string(b) != "\x89PNGdatos" {
		t.Error("el contenido cambió al repetir")
	}
	if _, err := d.Mover(tokB); !errors.Is(err, boletas.ErrSinArchivo) {
		t.Errorf("Mover(sin archivo) = %v; quiero ErrSinArchivo", err)
	}
}

// RN-24: un token que no es UUID no sale de la carpeta (nada de «../»).
func TestArchivoBoletas_TokenInvalido(t *testing.T) {
	d, dir := nuevoDisco(t)
	afuera := filepath.Join(filepath.Dir(dir), "robado.jpg")
	for _, tok := range []string{"", "../robado", "../../robado", "a/b", "3f1c9b5e-0000-4000-8000-00000000000g",
		"3F1C9B5E-0000-4000-8000-000000000001", "3f1c9b5e00004000800000000000000001", tokA + ".jpg", tokA + "\x00"} {
		if err := d.GuardarPendiente(tok, "jpg", []byte("x")); !errors.Is(err, boletas.ErrTokenInvalido) {
			t.Errorf("GuardarPendiente(%q) = %v; quiero ErrTokenInvalido", tok, err)
		}
		if _, err := d.Mover(tok); !errors.Is(err, boletas.ErrTokenInvalido) {
			t.Errorf("Mover(%q) = %v; quiero ErrTokenInvalido", tok, err)
		}
		if _, _, err := d.Ubicar(tok); !errors.Is(err, boletas.ErrTokenInvalido) {
			t.Errorf("Ubicar(%q) = %v; quiero ErrTokenInvalido", tok, err)
		}
	}
	if existe(afuera) {
		t.Error("escribió fuera de la carpeta")
	}
}

// dec. 17: la purga borra solo los pendientes de más de 24 h, mueve los confirmados y no toca nada más.
func TestArchivoBoletas_Purga(t *testing.T) {
	d, dir := nuevoDisco(t)
	pend := func(tok string) string { return filepath.Join(dir, "boletas", "pendientes", tok+".jpg") }
	const dia = 24 * time.Hour

	tokViejo, tokReciente, tokConfirmado, tokJusto, tokPorUnSegundo := tokA, tokB, tokC,
		"3f1c9b5e-0000-4000-8000-000000000004", "3f1c9b5e-0000-4000-8000-000000000005"
	for _, tok := range []string{tokViejo, tokReciente, tokConfirmado, tokJusto, tokPorUnSegundo} {
		if err := d.GuardarPendiente(tok, "jpg", []byte("foto-"+tok)); err != nil {
			t.Fatal(err)
		}
	}
	envejecer(t, pend(tokViejo), dia+time.Hour)
	envejecer(t, pend(tokReciente), time.Hour)
	envejecer(t, pend(tokConfirmado), dia+2*time.Hour)
	envejecer(t, pend(tokJusto), dia)
	envejecer(t, pend(tokPorUnSegundo), dia+time.Second)

	// Cosas que la purga no puede tocar.
	finalVieja := filepath.Join(dir, "boletas", "3f1c9b5e-0000-4000-8000-0000000000ff.jpg")
	ajena := filepath.Join(dir, "boletas", "pendientes", "notas.txt")
	foto := filepath.Join(dir, "fotos", "producto.jpg")
	for _, r := range []string{finalVieja, ajena, foto} {
		if err := os.MkdirAll(filepath.Dir(r), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(r, []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
		envejecer(t, r, 10*dia)
	}

	borradas, movidas, err := d.Purgar(ahora, dia, func(tok string) (bool, error) { return tok == tokConfirmado, nil })
	if err != nil || borradas != 2 || movidas != 1 {
		t.Fatalf("Purgar = %d borradas, %d movidas, %v; quiero 2, 1 y sin error", borradas, movidas, err)
	}
	for tok, quiero := range map[string]bool{tokViejo: false, tokPorUnSegundo: false, tokReciente: true, tokJusto: true, tokConfirmado: false} {
		if existe(pend(tok)) != quiero {
			t.Errorf("pendiente %s: existe = %v; quiero %v", tok, existe(pend(tok)), quiero)
		}
	}
	if b, err := os.ReadFile(filepath.Join(dir, "boletas", tokConfirmado+".jpg")); err != nil || string(b) != "foto-"+tokConfirmado {
		t.Errorf("el confirmado no se movió a boletas/: %v", err)
	}
	for _, r := range []string{finalVieja, ajena, foto} {
		if !existe(r) {
			t.Errorf("la purga tocó %s", r)
		}
	}
	// Un error al consultar la compra conserva la foto (no se borra ante la duda).
	if err := d.GuardarPendiente(tokViejo, "jpg", []byte("x")); err != nil {
		t.Fatal(err)
	}
	envejecer(t, pend(tokViejo), dia+time.Hour)
	errLectura := errors.New("base ocupada")
	if b, m, err := d.Purgar(ahora, dia, func(string) (bool, error) { return false, errLectura }); !errors.Is(err, errLectura) || b != 0 || m != 0 || !existe(pend(tokViejo)) {
		t.Errorf("con error de lectura: %d, %d, %v, existe=%v; quiero 0, 0, error y la foto intacta", b, m, err, existe(pend(tokViejo)))
	}
	// Sin la carpeta de pendientes no es un error.
	d2, _ := nuevoDisco(t)
	if b, m, err := d2.Purgar(ahora, dia, func(string) (bool, error) { return false, nil }); err != nil || b != 0 || m != 0 {
		t.Errorf("Purgar sin carpeta = %d, %d, %v", b, m, err)
	}
}

// dec. 17: la purga y el mover comparten candado: un confirmado viejo nunca se pierde.
func TestArchivoBoletas_PurgaYMoverConcurrentes(t *testing.T) {
	d, dir := nuevoDisco(t)
	const n = 40
	toks := make([]string, n)
	for i := range toks {
		toks[i] = "3f1c9b5e-0000-4000-8000-" + padHex(i)
		if err := d.GuardarPendiente(toks[i], "jpg", []byte("foto")); err != nil {
			t.Fatal(err)
		}
		envejecer(t, filepath.Join(dir, "boletas", "pendientes", toks[i]+".jpg"), 48*time.Hour)
	}
	confirmado := func(string) (bool, error) { return true, nil }
	var wg sync.WaitGroup
	errs := make(chan error, 2*n)
	for _, tok := range toks {
		wg.Add(2)
		go func() {
			defer wg.Done()
			if _, err := d.Mover(tok); err != nil {
				errs <- err
			}
		}()
		go func() {
			defer wg.Done()
			if _, _, err := d.Purgar(ahora, 24*time.Hour, confirmado); err != nil {
				errs <- err
			}
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Errorf("error concurrente: %v", err)
	}
	for _, tok := range toks {
		if !existe(filepath.Join(dir, "boletas", tok+".jpg")) {
			t.Errorf("se perdió la foto de %s", tok)
		}
	}
}

func padHex(i int) string {
	const hex = "0123456789abcdef"
	b := []byte("000000000000")
	b[11] = hex[i%16]
	b[10] = hex[(i/16)%16]
	return string(b)
}
