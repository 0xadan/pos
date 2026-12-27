// RNF-15 (fechas en UTC): el puerto Reloj devuelve siempre UTC y el reloj
// falso permite probar sin la hora real. T-PC1-03 (a).
package reloj_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"pos/backend/internal/shared/reloj"
)

var art = time.FixedZone("ART", -3*60*60)

// RNF-15: el reloj real da la hora en UTC.
func TestSistema_EnUTC(t *testing.T) {
	var r reloj.Reloj = reloj.Sistema{}
	a := r.Ahora()
	if a.IsZero() {
		t.Fatal("Sistema.Ahora() devolvió la hora cero")
	}
	if a.Location() != time.UTC {
		t.Errorf("Sistema.Ahora() en %v; quiero UTC", a.Location())
	}
}

// RNF-15: el falso arranca donde se le dice, en UTC, y no avanza solo.
func TestFalso_ParadoYEnUTC(t *testing.T) {
	inicio := time.Date(2026, 11, 29, 21, 30, 0, 0, art) // 2026-11-30 00:30 UTC
	f := reloj.NuevoFalso(inicio)
	var r reloj.Reloj = f

	a := r.Ahora()
	if !a.Equal(inicio) {
		t.Errorf("Ahora() = %v; quiero %v", a, inicio)
	}
	if a.Location() != time.UTC {
		t.Errorf("Ahora() en %v; quiero UTC aunque el inicio venga en ART", a.Location())
	}
	if a.Day() != 30 || a.Hour() != 0 || a.Minute() != 30 {
		t.Errorf("Ahora() = %v; quiero 2026-11-30 00:30 UTC", a)
	}
	if b := r.Ahora(); !b.Equal(a) {
		t.Errorf("el reloj falso avanzó solo: %v → %v", a, b)
	}
}

// RNF-15: Avanzar suma exactamente lo pedido (las esperas del outbox se prueban así).
func TestFalso_Avanzar(t *testing.T) {
	inicio := time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)
	f := reloj.NuevoFalso(inicio)

	f.Avanzar(2 * time.Second)
	if got, want := f.Ahora(), inicio.Add(2*time.Second); !got.Equal(want) {
		t.Errorf("después de Avanzar(2s) = %v; quiero %v", got, want)
	}
	f.Avanzar(10 * time.Minute)
	if got, want := f.Ahora(), inicio.Add(2*time.Second+10*time.Minute); !got.Equal(want) {
		t.Errorf("después de Avanzar(10m) = %v; quiero %v", got, want)
	}
	f.Avanzar(1500 * time.Microsecond)
	if got, want := f.Ahora(), inicio.Add(2*time.Second+10*time.Minute+1500*time.Microsecond); !got.Equal(want) {
		t.Errorf("después de Avanzar(1,5ms) = %v; quiero %v", got, want)
	}
	if f.Ahora().Location() != time.UTC {
		t.Errorf("después de avanzar quedó en %v; quiero UTC", f.Ahora().Location())
	}
}

// RNF-15: el falso se usa desde el worker y la prueba a la vez; no pierde avances.
func TestFalso_Concurrente(t *testing.T) {
	inicio := time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)
	f := reloj.NuevoFalso(inicio)

	var wg sync.WaitGroup
	for range 10 {
		wg.Add(2)
		go func() {
			defer wg.Done()
			for range 100 {
				f.Avanzar(time.Millisecond)
			}
		}()
		go func() {
			defer wg.Done()
			for range 100 {
				_ = f.Ahora()
			}
		}()
	}
	wg.Wait()

	if got, want := f.Ahora(), inicio.Add(time.Second); !got.Equal(want) {
		t.Errorf("después de 1000 avances de 1 ms = %v; quiero %v", got, want)
	}
}

// PC-5 H7: ZonaAR es única, es Buenos Aires y corta el día a las 03:00 UTC.
func TestZonaAR_Unica(t *testing.T) {
	z := reloj.ZonaAR()
	if z != reloj.ZonaAR() {
		t.Fatal("ZonaAR devuelve zonas distintas")
	}
	if z.String() != reloj.NombreZonaAR {
		t.Fatalf("zona = %q", z.String())
	}
	casos := []struct {
		utc  time.Time
		dia  int
		hora int
	}{
		{time.Date(2026, 12, 16, 2, 59, 59, 0, time.UTC), 15, 23},
		{time.Date(2026, 12, 16, 3, 0, 0, 0, time.UTC), 16, 0},
		{time.Date(2026, 7, 1, 3, 0, 0, 0, time.UTC), 1, 0},
	}
	for _, c := range casos {
		l := c.utc.In(z)
		if l.Day() != c.dia || l.Hour() != c.hora {
			t.Errorf("%v en AR = %v", c.utc, l)
		}
	}
}

// B-063: nadie más carga la zona ni arma el UTC−3 fijo; todos usan ZonaAR.
func TestZonaAR_UnicaFuente(t *testing.T) {
	err := filepath.WalkDir("../..", func(ruta string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(ruta, ".go") || strings.HasSuffix(ruta, "_test.go") ||
			filepath.Dir(ruta) == "../../shared/reloj" {
			return err
		}
		b, err := os.ReadFile(ruta)
		if err != nil {
			return err
		}
		for _, copia := range []string{`LoadLocation("America/Argentina`, `FixedZone("ART"`} {
			if strings.Contains(string(b), copia) {
				t.Errorf("%s tiene su propia zona (%s)", ruta, copia)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
