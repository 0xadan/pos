// RF-09, RNF-04, RNF-15 @PC-3 (T-PC3-01, tanda 2): TA de WSAA con cache cifrada,
// candado por CUIT y sin reintentos. WSAA falso, SQLite temporal y reloj falso.
//
// Contrato fijado:
//
//	servicio.NuevoProveedorTA(b *db.Base, repo Repositorio, w dominio.WSAA, r reloj.Reloj, entorno string) *ProveedorTA
//	(*ProveedorTA).ObtenerTA(ctx, cuit, servicio string) (dominio.TA, error)
//	servicio.MargenTA = 10 min; el TA sirve mientras ahora < Vence - margen.
//	Repositorio.LeerTA/GuardarTA trabajan con dominio.TAGuardado (valores en claro,
//	cifrados en la base); un TA sin guardar queda en memoria hasta su Vence.
//	Errores: dominio.ErrCuitNoExiste, ErrCuitDeBaja, ErrSinCertificado,
//	ErrHoraDesfasada, ErrTAYaEmitido, ErrWSAANoDisponible (errors.Is).
package servicio_test

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"pos/backend/internal/fiscal/adaptadores/falso"
	"pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/fiscal/fiscaltest"
	"pos/backend/internal/fiscal/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/registro"
)

const wsfe = "wsfe"

func esperarError(t *testing.T, err, quiero error) {
	t.Helper()
	if !errors.Is(err, quiero) {
		t.Fatalf("error = %v; quiero %v", err, quiero)
	}
}

func (f *fx) token(ta dominio.TA) string { return string(ta.Token) }

// fx es un entorno con un CUIT activo que ya tiene certificado.
type fx struct {
	*fiscaltest.Entorno
	cuit string
}

func nuevoFx(t *testing.T) *fx {
	t.Helper()
	e := fiscaltest.Nuevo(t)
	e.ConCertificado(fiscaltest.CuitA)
	return &fx{Entorno: e, cuit: fiscaltest.CuitA}
}

func (f *fx) obtener() dominio.TA {
	f.T.Helper()
	ta, err := f.TA.ObtenerTA(f.Ctx, f.cuit, wsfe)
	if err != nil {
		f.T.Fatal(err)
	}
	return ta
}

func (f *fx) guardado() (dominio.TAGuardado, bool) {
	f.T.Helper()
	var g dominio.TAGuardado
	var ok bool
	if err := f.Base.EnLectura(f.T.Context(), func(q db.Ejecutor) error {
		var err error
		g, ok, err = f.Repo.LeerTA(f.T.Context(), q, f.cuit, wsfe)
		return err
	}); err != nil {
		f.T.Fatal(err)
	}
	return g, ok
}

// RF-09 (Acepta): el TA se reutiliza hasta el vencimiento menos el margen.
func TestTAReutilizaHastaVencer_RF09(t *testing.T) {
	f := nuevoFx(t)
	primero := f.obtener()
	segundo := f.obtener()
	if f.WSAA.Llamadas() != 1 || f.token(primero) != f.token(segundo) {
		t.Fatalf("llamadas = %d, tokens %q y %q; quiero 1 llamada y el mismo TA", f.WSAA.Llamadas(), f.token(primero), f.token(segundo))
	}
	if !primero.Vence.Equal(fiscaltest.Ahora.Add(falso.DuracionTA)) {
		t.Errorf("Vence = %v; quiero ahora + 12 h", primero.Vence)
	}

	// Un minuto antes de entrar al margen de 10 min: todavía se reutiliza.
	f.Reloj.Avanzar(falso.DuracionTA - servicio.MargenTA - time.Minute)
	f.obtener()
	if f.WSAA.Llamadas() != 1 {
		t.Fatalf("llamadas = %d antes del margen; quiero 1", f.WSAA.Llamadas())
	}

	// Justo en Vence − margen ya no sirve: se renueva y el guardado cambia.
	f.Reloj.Avanzar(time.Minute)
	nuevo := f.obtener()
	if f.WSAA.Llamadas() != 2 || f.token(nuevo) == f.token(primero) {
		t.Fatalf("llamadas = %d, token nuevo %q; quiero 2 llamadas y otro TA", f.WSAA.Llamadas(), f.token(nuevo))
	}
	g, ok := f.guardado()
	if !ok || g.Token != f.token(nuevo) || g.Sign != string(nuevo.Sign) {
		t.Errorf("guardado = %+v (%v); quiero el TA renovado", g, ok)
	}
}

// RF-09, RNF-04: el TA sobrevive al reinicio, cifrado y con su tipo propio.
func TestTASobreviveReinicio_RF09_RNF04(t *testing.T) {
	f := nuevoFx(t)
	antes := f.obtener()

	w2 := falso.NuevoWSAA(f.Reloj)
	reiniciado := servicio.NuevoProveedorTA(f.Base, f.Repo, w2, f.Reloj, fiscaltest.EntornoFalso)
	despues, err := reiniciado.ObtenerTA(f.Ctx, f.cuit, wsfe)
	if err != nil {
		t.Fatal(err)
	}
	if w2.Llamadas() != 0 || f.token(despues) != f.token(antes) || string(despues.Sign) != string(antes.Sign) {
		t.Errorf("tras reiniciar: llamadas = %d, token %q, sign %q; quiero 0 y exactamente lo guardado", w2.Llamadas(), f.token(despues), string(despues.Sign))
	}
	g, ok := f.guardado()
	if !ok || g.Token != f.token(antes) || g.Sign != string(antes.Sign) || g.Entorno != fiscaltest.EntornoFalso || g.Huella == "" {
		t.Errorf("guardado = %+v (%v); quiero token, sign, entorno %q y huella", g, ok, fiscaltest.EntornoFalso)
	}

	var cifrado string
	if err := f.Base.Lector().QueryRowContext(t.Context(), `SELECT ta_cifrado FROM cuit_monotributo WHERE cuit = ?`, f.cuit).Scan(&cifrado); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(cifrado, "v1:") || strings.Contains(cifrado, f.token(antes)) || strings.Contains(cifrado, string(antes.Sign)) {
		t.Errorf("ta_cifrado = %q; quiero v1: sin token ni sign en claro", cifrado)
	}
}

// RF-09: un solo loginCms por CUIT aunque lleguen muchos pedidos; dos CUITs no se bloquean.
func TestTACandadoPorCUIT_RF09(t *testing.T) {
	t.Run("diez pedidos, una llamada", func(t *testing.T) {
		f := nuevoFx(t)
		var wg sync.WaitGroup
		tokens := make([]string, 10)
		for i := range tokens {
			wg.Add(1)
			go func() {
				defer wg.Done()
				ta, err := f.TA.ObtenerTA(f.Ctx, f.cuit, wsfe)
				if err != nil {
					t.Error(err)
					return
				}
				tokens[i] = string(ta.Token)
			}()
		}
		wg.Wait()
		if f.WSAA.Llamadas() != 1 {
			t.Fatalf("llamadas = %d; quiero 1", f.WSAA.Llamadas())
		}
		for _, tk := range tokens {
			if tk != tokens[0] {
				t.Fatalf("tokens distintos: %v", tokens)
			}
		}
	})

	t.Run("dos CUITs en paralelo no se bloquean", func(t *testing.T) {
		f := nuevoFx(t)
		parB := f.ConCertificado(fiscaltest.CuitB)
		_ = parB
		credA, ok := leerCred(t, f, fiscaltest.CuitA)
		if !ok {
			t.Fatal("CUIT A sin credencial")
		}
		entroA := make(chan struct{})
		terminoB := make(chan struct{})
		bloqueadoDeMas := make(chan bool, 1)
		f.WSAA.AlLlamar = func(c dominio.Credencial) {
			if !bytes.Equal(c.CertPEM, credA.CertPEM) {
				return
			}
			close(entroA)
			select {
			case <-terminoB:
				bloqueadoDeMas <- false
			case <-time.After(5 * time.Second):
				bloqueadoDeMas <- true
			}
		}
		hechoA := make(chan error, 1)
		go func() {
			_, err := f.TA.ObtenerTA(f.Ctx, fiscaltest.CuitA, wsfe)
			hechoA <- err
		}()
		<-entroA
		if _, err := f.TA.ObtenerTA(f.Ctx, fiscaltest.CuitB, wsfe); err != nil {
			t.Fatal(err)
		}
		close(terminoB)
		if err := <-hechoA; err != nil {
			t.Fatal(err)
		}
		if <-bloqueadoDeMas {
			t.Error("el pedido del CUIT B esperó al del CUIT A: el candado tiene que ser por CUIT")
		}
	})
}

func leerCred(t *testing.T, f *fx, cuit string) (dominio.Credencial, bool) {
	t.Helper()
	var c dominio.Credencial
	var ok bool
	if err := f.Base.EnLectura(t.Context(), func(q db.Ejecutor) error {
		var err error
		c, ok, err = f.Repo.LeerCredencial(t.Context(), q, cuit)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	return c, ok
}

// RF-09, RNF-15: errores claros, sin reintentos; sin red con TA vigente funciona.
func TestTAErrores_RF09_RNF15(t *testing.T) {
	t.Run("hora desfasada sin TA: error claro y una sola llamada", func(t *testing.T) {
		f := nuevoFx(t)
		f.WSAA.HoraDesfasada = true
		_, err := f.TA.ObtenerTA(f.Ctx, f.cuit, wsfe)
		esperarError(t, err, dominio.ErrHoraDesfasada)
		if f.WSAA.Llamadas() != 1 {
			t.Errorf("llamadas = %d; quiero 1 (sin reintentos)", f.WSAA.Llamadas())
		}
	})
	t.Run("alreadyAuthenticated sin TA guardado: error claro y una sola llamada", func(t *testing.T) {
		f := nuevoFx(t)
		f.WSAA.YaEmitido = true
		_, err := f.TA.ObtenerTA(f.Ctx, f.cuit, wsfe)
		esperarError(t, err, dominio.ErrTAYaEmitido)
		if f.WSAA.Llamadas() != 1 {
			t.Errorf("llamadas = %d; quiero 1", f.WSAA.Llamadas())
		}
	})
	t.Run("sin red y sin TA: no disponible", func(t *testing.T) {
		f := nuevoFx(t)
		f.WSAA.Err = dominio.ErrWSAANoDisponible
		_, err := f.TA.ObtenerTA(f.Ctx, f.cuit, wsfe)
		esperarError(t, err, dominio.ErrWSAANoDisponible)
	})
	t.Run("sin red con TA vigente: funciona sin llamar", func(t *testing.T) {
		f := nuevoFx(t)
		primero := f.obtener()
		f.WSAA.Err = dominio.ErrWSAANoDisponible
		f.Reloj.Avanzar(time.Hour)
		if got := f.obtener(); f.token(got) != f.token(primero) || f.WSAA.Llamadas() != 1 {
			t.Errorf("token %q, llamadas %d; quiero el guardado y 1 llamada", f.token(got), f.WSAA.Llamadas())
		}
	})
	t.Run("CUIT sin certificado", func(t *testing.T) {
		f := nuevoFx(t)
		f.Sembrar(fiscaltest.CuitB, true)
		_, err := f.TA.ObtenerTA(f.Ctx, fiscaltest.CuitB, wsfe)
		esperarError(t, err, dominio.ErrSinCertificado)
		if f.WSAA.Llamadas() != 0 {
			t.Errorf("llamadas = %d; quiero 0", f.WSAA.Llamadas())
		}
	})
	t.Run("CUIT inexistente", func(t *testing.T) {
		f := nuevoFx(t)
		_, err := f.TA.ObtenerTA(f.Ctx, "30711111116", wsfe)
		esperarError(t, err, dominio.ErrCuitNoExiste)
	})
}

// RF-09: un TA de otro entorno nunca se usa, ni siquiera sin red.
func TestTAEntornoDistinto_RF09(t *testing.T) {
	f := nuevoFx(t)
	homo := servicio.NuevoProveedorTA(f.Base, f.Repo, f.WSAA, f.Reloj, "homologacion")
	if _, err := homo.ObtenerTA(f.Ctx, f.cuit, wsfe); err != nil {
		t.Fatal(err)
	}
	viejo, _ := f.guardado()

	wProd := falso.NuevoWSAA(f.Reloj)
	wProd.Err = dominio.ErrWSAANoDisponible
	prod := servicio.NuevoProveedorTA(f.Base, f.Repo, wProd, f.Reloj, "produccion")
	_, err := prod.ObtenerTA(f.Ctx, f.cuit, wsfe)
	esperarError(t, err, dominio.ErrWSAANoDisponible)

	wProd.Err = nil
	ta, err := prod.ObtenerTA(f.Ctx, f.cuit, wsfe)
	if err != nil {
		t.Fatal(err)
	}
	g, _ := f.guardado()
	if f.token(ta) == viejo.Token || g.Entorno != "produccion" || g.Token != f.token(ta) {
		t.Errorf("TA %q, guardado %+v; quiero uno nuevo de producción", f.token(ta), g)
	}
}

// RF-09: al reemplazar el certificado el TA guardado se borra (era del certificado anterior):
// sin TA, una renovación fallida da el error de ARCA; una sana guarda el TA con la huella nueva.
func TestTAHuellaDistinta_RF09(t *testing.T) {
	preparar := func(t *testing.T) (*fx, dominio.TA) {
		f := nuevoFx(t)
		viejo := f.obtener()
		f.GuardarPar(f.cuit, fiscaltest.Par(t, f.cuit, 300)) // certificado reemplazado
		f.Reloj.Avanzar(time.Hour)
		return f, viejo
	}
	for _, c := range []struct {
		nombre string
		falla  error
	}{
		{"alreadyAuthenticated", dominio.ErrTAYaEmitido},
		{"sin red", dominio.ErrWSAANoDisponible},
	} {
		t.Run(c.nombre+": no usa el TA del certificado anterior", func(t *testing.T) {
			f, _ := preparar(t)
			f.WSAA.Err = c.falla
			_, err := f.TA.ObtenerTA(f.Ctx, f.cuit, wsfe)
			esperarError(t, err, c.falla)
			if f.WSAA.Llamadas() != 2 {
				t.Errorf("llamadas = %d; quiero 2 (intentó renovar)", f.WSAA.Llamadas())
			}
			if g, ok := f.guardado(); ok {
				t.Errorf("quedó un TA guardado: %+v", g)
			}
		})
	}
	t.Run("renovación sana: guarda el TA con la huella nueva", func(t *testing.T) {
		f, viejo := preparar(t)
		ta := f.obtener()
		cred, _ := leerCred(t, f, f.cuit)
		g, _ := f.guardado()
		if f.token(ta) == f.token(viejo) || g.Huella != cred.Huella || cred.Huella == "" {
			t.Errorf("token %q, huella guardada %q, huella del certificado %q", f.token(ta), g.Huella, cred.Huella)
		}
	})
}

// repoSinGuardar hace fallar GuardarTA.
type repoSinGuardar struct{ servicio.Repositorio }

func (repoSinGuardar) GuardarTA(context.Context, db.Ejecutor, string, string, dominio.TAGuardado, time.Time) error {
	return errors.New("disco lleno")
}

// RF-09: si el guardado falla tras loginCms, el TA queda en memoria hasta Vence.
func TestTAEmitidoNoGuardado_RF09(t *testing.T) {
	f := nuevoFx(t)
	p := servicio.NuevoProveedorTA(f.Base, repoSinGuardar{f.Repo}, f.WSAA, f.Reloj, fiscaltest.EntornoFalso)
	primero, err := p.ObtenerTA(f.Ctx, f.cuit, wsfe)
	if err != nil {
		t.Fatalf("el TA se emitió: no tiene que dar error por no poder guardarlo: %v", err)
	}
	segundo, err := p.ObtenerTA(f.Ctx, f.cuit, wsfe)
	if err != nil || f.WSAA.Llamadas() != 1 || f.token(segundo) != f.token(primero) {
		t.Errorf("segundo = %q, %v, llamadas %d; quiero el mismo TA y 1 llamada", f.token(segundo), err, f.WSAA.Llamadas())
	}
	if _, ok := f.guardado(); ok {
		t.Error("el guardado falló: no tiene que haber TA guardado")
	}
	// Al vencer el TA en memoria se pide otro.
	f.Reloj.Avanzar(falso.DuracionTA)
	if _, err := p.ObtenerTA(f.Ctx, f.cuit, wsfe); err != nil || f.WSAA.Llamadas() != 2 {
		t.Errorf("tras vencer: error %v, llamadas %d; quiero 2", err, f.WSAA.Llamadas())
	}
}

// RF-09: dentro del margen de 10 min, la renovación fallida usa el TA hasta su Vence real.
func TestTARenovacionFallidaUsaHastaVence_RF09(t *testing.T) {
	for _, c := range []struct {
		nombre string
		falla  error
	}{
		{"sin red", dominio.ErrWSAANoDisponible},
		{"alreadyAuthenticated", dominio.ErrTAYaEmitido},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			f := nuevoFx(t)
			original := f.obtener()
			f.WSAA.Err = c.falla
			f.Reloj.Avanzar(falso.DuracionTA - 5*time.Minute) // dentro del margen
			ta := f.obtener()
			if f.token(ta) != f.token(original) || f.WSAA.Llamadas() != 2 {
				t.Errorf("token %q, llamadas %d; quiero el TA original tras 1 intento de renovación", f.token(ta), f.WSAA.Llamadas())
			}
			f.Reloj.Avanzar(5*time.Minute + time.Second) // ya venció
			_, err := f.TA.ObtenerTA(f.Ctx, f.cuit, wsfe)
			esperarError(t, err, c.falla)
		})
	}
}

// RF-09: un CUIT dado de baja no pide TA ni recibe certificado ni prueba conexión.
func TestCuitDeBajaRechazado_RF09(t *testing.T) {
	e := fiscaltest.Nuevo(t)
	par := fiscaltest.Par(t, fiscaltest.CuitA, 200)
	e.Sembrar(fiscaltest.CuitA, true)
	e.GuardarPar(fiscaltest.CuitA, par)
	e.SQL(`UPDATE cuit_monotributo SET activo = 0, deleted_at = ? WHERE cuit = ?`, "2026-12-11T15:00:00.000Z", fiscaltest.CuitA)

	_, err := e.TA.ObtenerTA(e.Ctx, fiscaltest.CuitA, wsfe)
	esperarError(t, err, dominio.ErrCuitDeBaja)
	if e.WSAA.Llamadas() != 0 {
		t.Errorf("llamadas = %d; quiero 0", e.WSAA.Llamadas())
	}
	_, err = e.Svc.CargarCertificado(e.Ctx, fiscaltest.CuitA, par.CertPEM, registro.Secreto(par.ClavePEM), fiscaltest.PIN, false)
	esperarError(t, err, dominio.ErrCuitDeBaja)
	_, err = e.Svc.ProbarConexion(e.Ctx, fiscaltest.CuitA)
	esperarError(t, err, dominio.ErrCuitDeBaja)
	if e.WSAA.Llamadas() != 0 {
		t.Errorf("llamadas = %d tras probar; quiero 0", e.WSAA.Llamadas())
	}
}

// RF-09 (menor de T-PC3-01): el TA que quedó en memoria también lleva la huella del certificado:
// si el certificado se reemplazó, no se usa ni como respaldo ante un fallo de WSAA.
func TestTAMemoriaHuella_RF09(t *testing.T) {
	for _, c := range []struct {
		nombre string
		falla  error
	}{
		{"sin red", dominio.ErrWSAANoDisponible},
		{"alreadyAuthenticated", dominio.ErrTAYaEmitido},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			f := nuevoFx(t)
			p := servicio.NuevoProveedorTA(f.Base, repoSinGuardar{f.Repo}, f.WSAA, f.Reloj, fiscaltest.EntornoFalso)
			viejo, err := p.ObtenerTA(f.Ctx, f.cuit, wsfe)
			if err != nil {
				t.Fatal(err)
			}
			f.GuardarPar(f.cuit, fiscaltest.Par(t, f.cuit, 300)) // certificado reemplazado
			f.WSAA.Err = c.falla
			ta, err := p.ObtenerTA(f.Ctx, f.cuit, wsfe)
			esperarError(t, err, c.falla)
			if f.token(ta) == f.token(viejo) {
				t.Errorf("devolvió el TA en memoria del certificado anterior (%q)", f.token(ta))
			}
			if f.WSAA.Llamadas() != 2 {
				t.Errorf("llamadas = %d; quiero 2 (intentó renovar)", f.WSAA.Llamadas())
			}
		})
	}
}
