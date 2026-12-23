// RF-74, RN-19, RN-21 @PC-3 (auditoría 2026-12-22; ADR 0085): una factura detenida al restaurar que ya estaba en ARCA se cierra
// con el número que encontró el Dueño, solo si ARCA la tiene igual.
package servicio_test

import (
	"errors"
	"testing"
	"time"

	"pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/fiscal/fiscaltest"
	"pos/backend/internal/fiscal/servicio"
	"pos/backend/internal/shared/dinero"
)

func (c *ct) detenida() int64 {
	c.T.Helper()
	id := c.nuevo(0, dniBueno)
	c.eventoEmisionCon(id, "PENDIENTE", servicio.EmisionDetenida, 0, "")
	return id
}

func (c *ct) enARCA(nro, monto int64, fecha time.Time) {
	c.w.EmitirPorFuera(cuitA, dominio.NuevaFacturaC(pvFz, nro, fecha, 96, dniBueno, dinero.Centavos(monto), 5))
}

func (c *ct) recuperar(id, numero int64) (servicio.ResultadoDestrabe, error) {
	return c.svc.Destrabar(c.Ctx, id, servicio.PedidoDestrabe{PIN: fiscaltest.PIN, Motivo: "Estaba en ARCA", NumeroARCA: numero})
}

func TestRecuperarDetenida_AdoptaElCAE(t *testing.T) {
	c := nuevoCt(t)
	id := c.detenida()
	c.enARCA(7, 150000, fiscaltest.Ahora)
	c.Reloj.Avanzar(48 * time.Hour)
	r, err := c.recuperar(id, 7)
	if err != nil || r.Resultado != "FACTURADO" || r.Comprobante.CAE == "" {
		t.Fatalf("recuperar = (%+v, %v); quiero FACTURADO con CAE", r, err)
	}
	f := c.fila(id)
	if f.Estado != "FacturadaCAE" || f.Numero == nil || *f.Numero != 7 || f.Fecha == nil || *f.Fecha != fiscaltest.Ahora.Format("2006-01-02") {
		t.Errorf("fila = %+v; quiero FacturadaCAE n.º 7 con la fecha de ARCA", f)
	}
	if as := c.auditorias(servicio.AccionSerieDestrabada); len(as) != 1 || as[0].Autorizado == nil ||
		as[0].Detalle["resultado"] != "FACTURADO" || as[0].Detalle["recuperada"] != true || as[0].Detalle["numero"] != float64(7) {
		t.Errorf("auditoría = %+v; quiero una, autorizada, FACTURADO, recuperada y n.º 7", as)
	}
	c.procesar() // el evento que estaba detenido se cierra sin volver a pedir CAE
	if n := c.esp.nSolicitudes(); n != 0 {
		t.Errorf("SolicitarCAE = %d veces; quiero 0", n)
	}
	if _, err := c.recuperar(id, 7); err == nil {
		t.Error("recuperar dos veces no dio error")
	}
}

func TestRecuperarDetenida_Rechaza(t *testing.T) {
	ayer := fiscaltest.Ahora.Add(-24 * time.Hour)
	for _, tc := range []struct {
		nombre   string
		preparar func(c *ct) (id, numero int64)
		quiero   error
	}{
		{"no está en ARCA", func(c *ct) (int64, int64) { return c.detenida(), 7 }, dominio.ErrNumeroNoEsta},
		{"otro monto", func(c *ct) (int64, int64) { c.enARCA(7, 99999, fiscaltest.Ahora); return c.detenida(), 7 }, dominio.ErrOtraFactura},
		{"anterior a la venta", func(c *ct) (int64, int64) { c.enARCA(7, 150000, ayer); return c.detenida(), 7 }, dominio.ErrOtraFactura},
		{"número de otra factura del sistema", func(c *ct) (int64, int64) {
			otra := c.nuevo(0, dniBueno)
			if err := c.emi.Emitir(c.Ctx, otra); err != nil {
				t.Fatal(err)
			}
			return c.detenida(), *c.fila(otra).Numero
		}, dominio.ErrNumeroUsado},
		{"no está detenida", func(c *ct) (int64, int64) { c.enARCA(7, 150000, fiscaltest.Ahora); return c.nuevo(0, dniBueno), 7 }, dominio.ErrNoDetenida},
	} {
		t.Run(tc.nombre, func(t *testing.T) {
			c := nuevoCt(t)
			id, numero := tc.preparar(c)
			if _, err := c.recuperar(id, numero); !errors.Is(err, tc.quiero) {
				t.Fatalf("recuperar = %v; quiero %v", err, tc.quiero)
			}
			if f := c.fila(id); f.Estado != "PendienteCAE" || f.Numero != nil {
				t.Errorf("fila = %+v; no tenía que cambiar", f)
			}
			c.sinAuditoria(servicio.AccionSerieDestrabada)
		})
	}
}
