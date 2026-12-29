// T-AND1-01 tanda 1: el código de un solo uso, en memoria (RF-23, CP-103, P6).
//
// Contrato:
//
//	NuevosCodigos(r reloj.Reloj) *Codigos
//	type CodigoVigente struct{ Codigo registro.Secreto; VenceEn time.Time }
//	(*Codigos) Nuevo() CodigoVigente              // reemplaza al anterior
//	(*Codigos) VenceEn() (time.Time, bool)        // false: no hay código que sirva
//	(*Codigos) Anular()
//	(*Codigos) Usar(codigo registro.Secreto, alta func() error) error
//	    // ErrCodigoInvalido sin llamar a alta; si alta falla devuelve su error y el código sigue
package sesion_test

import (
	"errors"
	"regexp"
	"testing"
	"time"

	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/reloj"
	"pos/backend/internal/shared/sesion"
)

// otroCodigo es un código de 6 números distinto del bueno.
func otroCodigo(c registro.Secreto) registro.Secreto {
	b := []byte(c)
	b[0] = '0' + (b[0]-'0'+1)%10
	return registro.Secreto(b)
}

func nada() error { return nil }

// RF-23 CP-103: 6 números; vale 10 minutos, y a las 10:00 exactas ya no.
func TestCodigo_Vigencia(t *testing.T) {
	casos := []struct {
		nombre string
		pasa   time.Duration
		vale   bool
	}{
		{"recién", 0, true},
		{"9:59.999", 10*time.Minute - time.Millisecond, true},
		{"10:00", 10 * time.Minute, false},
		{"10:01", 10*time.Minute + time.Second, false},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			r := reloj.NuevoFalso(inicio)
			cs := sesion.NuevosCodigos(r)
			v := cs.Nuevo()
			if !regexp.MustCompile(`^[0-9]{6}$`).MatchString(string(v.Codigo)) {
				t.Fatalf("el código no son 6 números: largo %d", len(v.Codigo))
			}
			if !v.VenceEn.Equal(inicio.Add(10 * time.Minute)) {
				t.Errorf("VenceEn = %v", v.VenceEn)
			}
			r.Avanzar(c.pasa)
			if _, hay := cs.VenceEn(); hay != c.vale {
				t.Errorf("VenceEn hay = %v; quiero %v", hay, c.vale)
			}
			llamadas := 0
			err := cs.Usar(v.Codigo, func() error { llamadas++; return nil })
			if c.vale && (err != nil || llamadas != 1) {
				t.Errorf("err = %v, altas %d", err, llamadas)
			}
			if !c.vale && (!errors.Is(err, sesion.ErrCodigoInvalido) || llamadas != 0) {
				t.Errorf("err = %v, altas %d; quiero ErrCodigoInvalido sin alta", err, llamadas)
			}
		})
	}
}

// CP-103: un solo uso.
func TestCodigo_UnSoloUso(t *testing.T) {
	cs := sesion.NuevosCodigos(reloj.NuevoFalso(inicio))
	v := cs.Nuevo()
	if err := cs.Usar(v.Codigo, nada); err != nil {
		t.Fatal(err)
	}
	if err := cs.Usar(v.Codigo, nada); !errors.Is(err, sesion.ErrCodigoInvalido) {
		t.Errorf("segundo uso = %v", err)
	}
	if _, hay := cs.VenceEn(); hay {
		t.Error("un código usado sigue figurando vigente")
	}
}

// CP-103: si el alta no se guardó, el código no se gasta.
func TestCodigo_AltaFallidaNoLoQuema(t *testing.T) {
	cs := sesion.NuevosCodigos(reloj.NuevoFalso(inicio))
	v := cs.Nuevo()
	falla := errors.New("no se guardó")
	if err := cs.Usar(v.Codigo, func() error { return falla }); !errors.Is(err, falla) {
		t.Fatalf("err = %v; quiero el del alta", err)
	}
	if err := cs.Usar(v.Codigo, nada); err != nil {
		t.Errorf("después de un alta fallida = %v", err)
	}
}

// P6: 4 errores y el correcto entra; 5 lo anulan. Pedir otro arranca la cuenta de nuevo.
func TestCodigo_Intentos(t *testing.T) {
	for _, c := range []struct {
		errores int
		vale    bool
	}{{4, true}, {5, false}} {
		cs := sesion.NuevosCodigos(reloj.NuevoFalso(inicio))
		v := cs.Nuevo()
		for range c.errores {
			if err := cs.Usar(otroCodigo(v.Codigo), nada); !errors.Is(err, sesion.ErrCodigoInvalido) {
				t.Fatalf("código malo = %v", err)
			}
		}
		err := cs.Usar(v.Codigo, nada)
		if c.vale != (err == nil) {
			t.Errorf("%d errores: err = %v; quiero vale=%v", c.errores, err, c.vale)
		}
		nuevo := cs.Nuevo()
		for range 4 {
			_ = cs.Usar(otroCodigo(nuevo.Codigo), nada)
		}
		if err := cs.Usar(nuevo.Codigo, nada); err != nil {
			t.Errorf("%d errores previos: el código nuevo = %v", c.errores, err)
		}
	}
}

// P6: pedir otro anula el anterior; anular no deja ninguno; reiniciar el servidor tampoco.
func TestCodigo_ReemplazoAnulacionYReinicio(t *testing.T) {
	r := reloj.NuevoFalso(inicio)
	cs := sesion.NuevosCodigos(r)
	viejo := cs.Nuevo()
	nuevo := cs.Nuevo()
	for nuevo.Codigo == viejo.Codigo {
		nuevo = cs.Nuevo()
	}
	if err := cs.Usar(viejo.Codigo, nada); !errors.Is(err, sesion.ErrCodigoInvalido) {
		t.Errorf("el anterior = %v", err)
	}
	if err := sesion.NuevosCodigos(r).Usar(nuevo.Codigo, nada); !errors.Is(err, sesion.ErrCodigoInvalido) {
		t.Errorf("proceso nuevo = %v", err)
	}
	cs.Anular()
	cs.Anular() // haya o no código
	if err := cs.Usar(nuevo.Codigo, nada); !errors.Is(err, sesion.ErrCodigoInvalido) {
		t.Errorf("anulado = %v", err)
	}
	if err := sesion.NuevosCodigos(r).Usar("", nada); !errors.Is(err, sesion.ErrCodigoInvalido) {
		t.Errorf("sin código pedido, vacío = %v", err)
	}
}
