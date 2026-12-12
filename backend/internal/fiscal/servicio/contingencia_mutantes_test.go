// RN-19 7.4 ADR-0045 @PC-3 (T-PC3-08): pruebas que matan mutantes de la contingencia fiscal: borde de la ventana de
// omitidos (30 días) y chequeo de estado dentro de la transacción del destrabe REENCOLADO.
package servicio_test

import (
	"errors"
	"runtime"
	"strings"
	"testing"
	"time"

	fiscalusuarios "pos/backend/internal/fiscal/adaptadores/usuarios"
	"pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/fiscal/fiscaltest"
	"pos/backend/internal/fiscal/servicio"
	"pos/backend/internal/shared/reloj"
)

// omitidoCreado deja una venta con un pago omitido (RN-09) y devuelve su evento ya cerrado.
func (c *ct) omitidoCreado() {
	c.T.Helper()
	v := c.NuevaVentaConPagos(fiscaltest.PagoFx{Medio: "TRANSFERENCIA", Monto: 1_300_000, Cuit: cuitB})
	c.pedirVenta(v.ID, map[string]any{"tope_centavos": topeOmitir})
	c.procesar()
}

// RN-19 7.4 ADR-0045: la ventana de omitidos es de 30 días justos: a 29 d 23 h entra, a 30 d 1 h no.
func TestPendientesListado_VentanaOmitidos30Dias(t *testing.T) {
	c := nuevoCt(t)
	c.omitidoCreado()
	c.Reloj.Avanzar(29*24*time.Hour + 23*time.Hour)
	if o := c.pendientes().Omitidos; len(o) != 1 {
		t.Fatalf("a 29 d 23 h omitidos = %+v; quiero 1", o)
	}
	c.Reloj.Avanzar(2 * time.Hour) // 30 d 1 h
	if o := c.pendientes().Omitidos; len(o) != 0 {
		t.Errorf("a 30 d 1 h omitidos = %+v; quiero 0", o)
	}
}

// relojGancho corre `gancho` una sola vez, en la primera lectura de la hora hecha desde destrabarBajoCandado (que es
// después de la lectura del comprobante y antes de la transacción): simula que otro proceso lo resolvió en el medio.
type relojGancho struct {
	*reloj.Falso
	gancho func()
}

func (r *relojGancho) Ahora() time.Time {
	if r.gancho != nil {
		pcs := make([]uintptr, 12)
		n := runtime.Callers(2, pcs)
		fr := runtime.CallersFrames(pcs[:n])
		for {
			f, more := fr.Next()
			if strings.Contains(f.Function, "destrabarBajoCandado") {
				g := r.gancho
				r.gancho = nil
				g()
				break
			}
			if !more {
				break
			}
		}
	}
	return r.Falso.Ahora()
}

// RN-19 7.4 ADR-0045: el destrabe REENCOLADO vuelve a leer el estado dentro de la transacción. Si el comprobante se
// facturó entre la lectura y la transacción, no encola otro evento ni audita.
func TestDestrabar_ReencoladoSeResolvioEnElMedio(t *testing.T) {
	c := nuevoCt(t)
	id := c.nuevo(0, dniBueno) // sin número, mismo PV: la decisión es REENCOLADO
	g := &relojGancho{Falso: c.Reloj}
	g.gancho = func() { c.Facturar(id, 1) }
	svc := servicio.Nuevo(c.Base, c.Repo, fiscalusuarios.Nuevo(c.Usu), g, c.Aud).
		ConContingencia(c.emi, servicio.NuevoManejadorFacturacion(c.Base, mustPolitica(t), c.o, c.Reloj), c.o)
	_, err := svc.Destrabar(c.Ctx, id, servicio.PedidoDestrabe{PIN: fiscaltest.PIN, Motivo: "Se trabó la serie"})
	if !errors.Is(err, dominio.ErrNoTrabado) {
		t.Fatalf("Destrabar = %v; quiero ErrNoTrabado", err)
	}
	if g.gancho != nil {
		t.Fatal("el gancho no corrió: la prueba no simuló la carrera")
	}
	c.exigirEstado(id, "FacturadaCAE")
	if n := c.emisionesDe(id); n != 0 {
		t.Errorf("eventos de emisión = %d; quiero 0", n)
	}
	c.sinAuditoria(servicio.AccionSerieDestrabada)
}
