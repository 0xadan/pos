// RN-10, RN-11, RF-09, RNF-04, CP-23 @PC-3 (T-PC3-02, tanda 3): ClienteWSFE (CUIT + punto de venta + TA + puerto WSFE).
// WSAA y WSFE falsos, SQLite temporal, reloj falso.
//
// Contrato fijado (stubs sin lógica en wsfe.go):
//
//	servicio.NuevoClienteWSFE(b *db.Base, repo Repositorio, ta *ProveedorTA, w dominio.WSFE) *ClienteWSFE
//	(*ClienteWSFE).UltimoAutorizado(ctx, cuit, cbteTipo) (int64, error)
//	(*ClienteWSFE).SolicitarCAE(ctx, cuit, s) (RespuestaCAE, error)   // fija s.PtoVta con el del CUIT
//	(*ClienteWSFE).ConsultarComprobante(ctx, cuit, cbteTipo, nro) (ComprobanteARCA, bool, error)
//	(*ClienteWSFE).CondicionesIVAReceptor(ctx, cuit, clase) ([]CondicionIVA, error)
//	(*ProveedorTA).InvalidarTA(ctx, cuit) (reemplazado bool, err error): pide TA nuevo bajo el candado y
//	  reemplaza solo si WSAA lo entrega; si no, conserva el guardado y devuelve (false, errorDeWSAA). Nunca borra.
//	Orden: Validar() -> CUIT activo y punto de venta (dominio.ErrSinPuntoVenta, 409) -> TA -> WSFE.
//	601 (ErrCUITNoIncluida): sin tocar el TA ni reintentar. 600 (ErrTARechazado): InvalidarTA; lecturas
//	  reintentan UNA vez solo si hubo reemplazo; SolicitarCAE nunca reintenta. Si WSAA no entrega TA nuevo,
//	  se devuelve ErrTARechazado y el TA guardado queda intacto.
package servicio_test

import (
	"errors"
	"strings"
	"testing"

	"pos/backend/internal/fiscal/adaptadores/falso"
	"pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/fiscal/fiscaltest"
	"pos/backend/internal/fiscal/servicio"
	"pos/backend/internal/shared/dinero"
)

type fw struct {
	*fx
	w *falso.WSFE
	c *servicio.ClienteWSFE
}

const puntoVenta = 3

func nuevoFw(t *testing.T) *fw {
	t.Helper()
	f := nuevoFx(t)
	f.SQL(`UPDATE cuit_monotributo SET punto_venta = ? WHERE cuit = ?`, puntoVenta, f.cuit)
	w := falso.NuevoWSFE()
	return &fw{fx: f, w: w, c: servicio.NuevoClienteWSFE(f.Base, f.Repo, f.TA, w)}
}

func (f *fw) pedido(nro int64) dominio.SolicitudCAE {
	return dominio.NuevaFacturaC(0, nro, fiscaltest.Ahora, 99, 0, dinero.Centavos(150000), 0)
}

func (f *fw) tokenGuardado() string {
	g, _ := f.guardado()
	return g.Token
}

func sinSecretos(t *testing.T, f *fw) {
	t.Helper()
	g, _ := f.guardado()
	for _, s := range []string{g.Token, g.Sign} {
		if s != "" && strings.Contains(f.Logs.String(), s) {
			t.Errorf("los logs llevan un secreto del TA: %q", s)
		}
	}
}

// RN-11, CP-23: Validar corre antes de cualquier E/S (ni base de TA, ni WSAA, ni WSFE).
func TestClienteWSFE_ValidaAntesDeES_CP23(t *testing.T) {
	f := nuevoFw(t)
	sin := f.pedido(1)
	sin.CondicionIVAReceptorId = 0
	_, err := f.c.SolicitarCAE(f.Ctx, f.cuit, sin)
	esperarError(t, err, dominio.ErrFaltaCondicionIVA)
	otro := f.pedido(1)
	otro.CbteTipo = 13
	_, err = f.c.SolicitarCAE(f.Ctx, f.cuit, otro)
	esperarError(t, err, dominio.ErrTipoNoSoportado)
	if f.WSAA.Llamadas() != 0 || f.w.Llamadas() != 0 {
		t.Errorf("WSAA %d, WSFE %d llamadas; quiero 0 y 0", f.WSAA.Llamadas(), f.w.Llamadas())
	}
	if _, ok := f.guardado(); ok {
		t.Error("se pidió un TA para un pedido inválido")
	}
}

// RF-09: usa el TA del CUIT y su punto de venta; reutiliza el TA entre llamadas.
func TestClienteWSFE_UsaTAyPuntoVenta_RF09(t *testing.T) {
	f := nuevoFw(t)
	r, err := f.c.SolicitarCAE(f.Ctx, f.cuit, f.pedido(1))
	if err != nil || len(r.CAE) != 14 {
		t.Fatalf("CAE %q, error %v", r.CAE, err)
	}
	if n, err := f.c.UltimoAutorizado(f.Ctx, f.cuit, 11); err != nil || n != 1 {
		t.Fatalf("último = %d, %v; quiero 1 en el punto de venta del CUIT", n, err)
	}
	if _, ok, err := f.c.ConsultarComprobante(f.Ctx, f.cuit, 11, 1); err != nil || !ok {
		t.Errorf("consultar 1 = %v, %v", ok, err)
	}
	if _, err := f.c.CondicionesIVAReceptor(f.Ctx, f.cuit, "C"); err != nil {
		t.Error(err)
	}
	s, au := f.w.Solicitudes(), f.w.Auths()
	if len(s) != 1 || s[0].PtoVta != puntoVenta || s[0].CondicionIVAReceptorId != 5 {
		t.Errorf("solicitudes %+v; quiero PtoVta %d y condición 5", s, puntoVenta)
	}
	if len(au) != 4 || au[0].CUIT != f.cuit || string(au[0].Token) != f.tokenGuardado() || au[3].Token != au[0].Token {
		t.Errorf("auths %+v; quiero el TA guardado del CUIT en las 4 llamadas", au)
	}
	if f.WSAA.Llamadas() != 1 {
		t.Errorf("WSAA llamadas = %d; quiero 1 (el TA se reutiliza)", f.WSAA.Llamadas())
	}
}

// RF-09: sin punto de venta cargado no se pide TA ni se llama a ARCA (409).
func TestClienteWSFE_SinPuntoVenta_SinTA(t *testing.T) {
	f := nuevoFw(t)
	f.SQL(`UPDATE cuit_monotributo SET punto_venta = NULL WHERE cuit = ?`, f.cuit)
	_, err := f.c.SolicitarCAE(f.Ctx, f.cuit, f.pedido(1))
	esperarError(t, err, dominio.ErrSinPuntoVenta)
	_, err = f.c.UltimoAutorizado(f.Ctx, f.cuit, 11)
	esperarError(t, err, dominio.ErrSinPuntoVenta)
	if f.WSAA.Llamadas() != 0 || f.w.Llamadas() != 0 {
		t.Errorf("WSAA %d, WSFE %d llamadas; quiero 0 y 0", f.WSAA.Llamadas(), f.w.Llamadas())
	}
}

// RF-09, RNF-13: sin red y sin TA guardado falla rápido con el error de WSAA y sin llamar a WSFE.
func TestClienteWSFE_SinRedSinTA(t *testing.T) {
	f := nuevoFw(t)
	f.WSAA.Err = dominio.ErrWSAANoDisponible
	_, err := f.c.SolicitarCAE(f.Ctx, f.cuit, f.pedido(1))
	esperarError(t, err, dominio.ErrWSAANoDisponible)
	if f.WSAA.Llamadas() != 1 || f.w.Llamadas() != 0 {
		t.Errorf("WSAA %d, WSFE %d llamadas; quiero 1 y 0", f.WSAA.Llamadas(), f.w.Llamadas())
	}
}

// RF-09: un CUIT dado de baja o inexistente no llama a WSFE.
func TestClienteWSFE_CuitInactivo(t *testing.T) {
	f := nuevoFw(t)
	_, err := f.c.UltimoAutorizado(f.Ctx, fiscaltest.CuitB, 11)
	esperarError(t, err, dominio.ErrCuitNoExiste)
	if f.w.Llamadas() != 0 {
		t.Errorf("WSFE llamadas = %d; quiero 0", f.w.Llamadas())
	}
}

// 601: el CUIT no está en el TA; renovar no lo arregla. TA intacto, 0 pedidos nuevos a WSAA, sin reintento.
func TestClienteWSFE_601_NoInvalida(t *testing.T) {
	f := nuevoFw(t)
	f.obtener()
	original := f.tokenGuardado()
	for _, op := range []struct {
		nombre string
		hacer  func() error
	}{
		{"SolicitarCAE", func() error { _, e := f.c.SolicitarCAE(f.Ctx, f.cuit, f.pedido(1)); return e }},
		{"UltimoAutorizado", func() error { _, e := f.c.UltimoAutorizado(f.Ctx, f.cuit, 11); return e }},
	} {
		t.Run(op.nombre, func(t *testing.T) {
			antes := f.w.Llamadas()
			f.w.Err = dominio.ErrCUITNoIncluida
			esperarError(t, op.hacer(), dominio.ErrCUITNoIncluida)
			f.w.Err = nil
			if f.w.Llamadas()-antes != 1 || f.WSAA.Llamadas() != 1 || f.tokenGuardado() != original {
				t.Errorf("WSFE +%d, WSAA %d, token %q; quiero 1 llamada, 1 pedido a WSAA y el TA intacto",
					f.w.Llamadas()-antes, f.WSAA.Llamadas(), f.tokenGuardado())
			}
		})
	}
	sinSecretos(t, f)
}

// 600 en una lectura: renueva el TA y reintenta una sola vez; con WSAA que no entrega, TA intacto y sin reintento.
func TestClienteWSFE_TA600_Conservador(t *testing.T) {
	t.Run("lectura con WSAA sano: renueva y reintenta una vez", func(t *testing.T) {
		f := nuevoFw(t)
		f.obtener()
		viejo := f.tokenGuardado()
		f.w.TARechazadoVeces = 1
		if _, err := f.c.UltimoAutorizado(f.Ctx, f.cuit, 11); err != nil {
			t.Fatalf("error %v; quiero éxito tras renovar", err)
		}
		au := f.w.Auths()
		if f.WSAA.Llamadas() != 2 || len(au) != 2 || string(au[1].Token) == viejo || string(au[1].Token) != f.tokenGuardado() {
			t.Errorf("WSAA %d, auths %d, guardado %q (viejo %q); quiero 2, 2 y el reintento con el TA nuevo guardado",
				f.WSAA.Llamadas(), len(au), f.tokenGuardado(), viejo)
		}
		sinSecretos(t, f)
	})
	t.Run("lectura: un solo reintento aunque vuelva el 600", func(t *testing.T) {
		f := nuevoFw(t)
		f.obtener()
		f.w.TARechazadoVeces = 2
		_, err := f.c.UltimoAutorizado(f.Ctx, f.cuit, 11)
		esperarError(t, err, dominio.ErrTARechazado)
		if f.w.Llamadas() != 2 || f.WSAA.Llamadas() != 2 {
			t.Errorf("WSFE %d, WSAA %d llamadas; quiero 2 y 2", f.w.Llamadas(), f.WSAA.Llamadas())
		}
	})
	for _, c := range []struct {
		nombre string
		falla  error
	}{
		{"alreadyAuthenticated", dominio.ErrTAYaEmitido},
		{"WSAA sin red", dominio.ErrWSAANoDisponible},
	} {
		t.Run("lectura con "+c.nombre+": TA guardado intacto y sin reintento", func(t *testing.T) {
			f := nuevoFw(t)
			f.obtener()
			original := f.tokenGuardado()
			f.WSAA.Err = c.falla
			f.w.TARechazadoVeces = 1
			_, err := f.c.UltimoAutorizado(f.Ctx, f.cuit, 11)
			esperarError(t, err, dominio.ErrTARechazado)
			if g, ok := f.guardado(); !ok || g.Token != original {
				t.Errorf("TA guardado %+v; quiero el original %q (no se borra sin reemplazo)", g, original)
			}
			if f.w.Llamadas() != 1 || f.WSAA.Llamadas() != 2 {
				t.Errorf("WSFE %d, WSAA %d llamadas; quiero 1 y 2 (un intento de reemplazo)", f.w.Llamadas(), f.WSAA.Llamadas())
			}
		})
	}
	t.Run("SolicitarCAE nunca reintenta", func(t *testing.T) {
		f := nuevoFw(t)
		f.obtener()
		f.w.TARechazadoVeces = 1
		_, err := f.c.SolicitarCAE(f.Ctx, f.cuit, f.pedido(1))
		esperarError(t, err, dominio.ErrTARechazado)
		if f.w.Llamadas() != 1 || len(f.w.Solicitudes()) != 1 {
			t.Errorf("WSFE %d llamadas, %d solicitudes; quiero 1 y 1 (sin reintento)", f.w.Llamadas(), len(f.w.Solicitudes()))
		}
		// La caja decide el reintento (T-PC3-03): una nueva solicitud sale y emite el número 1.
		r, err := f.c.SolicitarCAE(f.Ctx, f.cuit, f.pedido(1))
		if err != nil || len(r.CAE) != 14 {
			t.Errorf("nueva solicitud: CAE %q, error %v", r.CAE, err)
		}
	})
}

// RF-09: InvalidarTA es conservador: reemplaza solo si WSAA entrega uno; nunca borra el guardado.
func TestInvalidarTA_Conservador_RF09(t *testing.T) {
	t.Run("WSAA sano: reemplaza y guarda", func(t *testing.T) {
		f := nuevoFx(t)
		viejo := f.token(f.obtener())
		ok, err := f.TA.InvalidarTA(f.Ctx, f.cuit)
		g, _ := f.guardado()
		if !ok || err != nil || g.Token == viejo || f.WSAA.Llamadas() != 2 {
			t.Errorf("reemplazado %v, error %v, guardado %q (viejo %q), WSAA %d; quiero true, TA nuevo guardado y 2 llamadas",
				ok, err, g.Token, viejo, f.WSAA.Llamadas())
		}
	})
	for _, falla := range []error{dominio.ErrTAYaEmitido, dominio.ErrWSAANoDisponible} {
		t.Run("WSAA falla: conserva el guardado ("+falla.Error()[:12]+")", func(t *testing.T) {
			f := nuevoFx(t)
			viejo := f.token(f.obtener())
			f.WSAA.Err = falla
			ok, err := f.TA.InvalidarTA(f.Ctx, f.cuit)
			esperarError(t, err, falla)
			if g, hay := f.guardado(); ok || !hay || g.Token != viejo {
				t.Errorf("reemplazado %v, guardado %+v; quiero false y el TA original %q", ok, g, viejo)
			}
			// Y el TA vigente sigue sirviendo sin otro pedido a WSAA.
			f.WSAA.Err = nil
			if f.token(f.obtener()) != viejo || f.WSAA.Llamadas() != 2 {
				t.Errorf("el TA original ya no sirve (WSAA %d llamadas)", f.WSAA.Llamadas())
			}
		})
	}
	t.Run("sin certificado o CUIT inexistente no llama a WSAA", func(t *testing.T) {
		f := nuevoFx(t)
		if _, err := f.TA.InvalidarTA(f.Ctx, fiscaltest.CuitB); !errors.Is(err, dominio.ErrCuitNoExiste) {
			t.Errorf("error %v; quiero ErrCuitNoExiste", err)
		}
		if f.WSAA.Llamadas() != 0 {
			t.Errorf("WSAA llamadas = %d; quiero 0", f.WSAA.Llamadas())
		}
	})
}
