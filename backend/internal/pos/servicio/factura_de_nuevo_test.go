package servicio_test

import (
	"errors"
	"testing"

	fiscalsqlite "pos/backend/internal/fiscal/adaptadores/sqlite"
	"pos/backend/internal/fiscal/certprueba"
	fiscaldominio "pos/backend/internal/fiscal/dominio"
	fiscalservicio "pos/backend/internal/fiscal/servicio"
	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/shared/cifrado"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/registro"
)

// «Facturar de nuevo» con el receptor o el CUIT corregidos (RF-38, RN-09, RN-16, ADR 0109; auditoría I31).

// ventaCAnulada vende un queso en efectivo con «C» (DNI 30123456) y anula la factura entera.
func (e *entornoFiado) ventaCAnulada() int64 {
	e.t.Helper()
	v := e.venderC(true, []itemNC{queso}, dominio.TramoCobro{Medio: dominio.MedioEfectivo, MontoCentavos: queso300, EfectivoRecibidoCentavos: cent(300_000)})
	e.drenar()
	e.anular(v.ID, 0)
	return v.ID
}

const queso300 = dinero.Centavos(300_000)

func deNuevo(r *fiscaldominio.Receptor, cuit string) fiscalservicio.PedidoFacturaDeNuevo {
	return fiscalservicio.PedidoFacturaDeNuevo{PIN: registro.Secreto(pinDuenoPrueba), Receptor: r, CUIT: cuit}
}

func (e *entornoFiado) emisorYReceptor(id int64) (cuit string, tipo int, doc string, cond int) {
	e.t.Helper()
	if err := e.base.Lector().QueryRowContext(e.t.Context(), `SELECT cuit, doc_tipo, doc_nro, condicion_iva_receptor
		FROM comprobante_fiscal WHERE id = ?`, id).Scan(&cuit, &tipo, &doc, &cond); err != nil {
		e.t.Fatal(err)
	}
	return
}

// habilitarCuitB deja el segundo CUIT listo para facturar.
func (e *entornoFiado) habilitarCuitB() {
	e.t.Helper()
	cif, err := cifrado.NuevoCifrador(cifrado.ClaveAleatoria())
	if err != nil {
		e.t.Fatal(err)
	}
	par, err := certprueba.Generar(cuitPruebaB, e.reloj.Ahora().AddDate(0, 0, 200))
	if err != nil {
		e.t.Fatal(err)
	}
	e.sql(`INSERT INTO cuit_monotributo (cuit, razon_social, created_at, updated_at) SELECT ?, 'Segundo', created_at, updated_at
		FROM cuit_monotributo WHERE cuit = ? ON CONFLICT DO NOTHING`, cuitPruebaB, cuitPruebaA)
	if err := e.base.EnTransaccion(e.t.Context(), func(tx db.Ejecutor) error {
		return fiscalsqlite.NuevoRepositorio(e.base, cif).GuardarCertificado(e.t.Context(), tx, cuitPruebaB, par.CertPEM,
			registro.Secreto(par.ClavePEM), par.NotAfter, e.reloj.Ahora())
	}); err != nil {
		e.t.Fatal(err)
	}
	e.sql(`UPDATE cuit_monotributo SET punto_venta = 7 WHERE cuit = ?`, cuitPruebaB)
}

func (e *entornoFiado) sql(q string, args ...any) {
	e.t.Helper()
	if _, err := e.base.Escritor().ExecContext(e.t.Context(), q, args...); err != nil {
		e.t.Fatal(err)
	}
}

func codigoFiscal(err error) string {
	var de *fiscaldominio.Error
	if errors.As(err, &de) {
		return de.Codigo
	}
	return ""
}

func TestFacturarDeNuevo_ConElReceptorCorregido(t *testing.T) {
	e := nuevoEntornoFiado(t)
	v := e.ventaCAnulada()

	// Un documento mal escrito no sale.
	if _, err := e.fsvc.FacturarDeNuevoVenta(conCaja(t), v, deNuevo(&fiscaldominio.Receptor{DocTipo: 96, DocNro: "12", CondicionIVA: 5}, "")); codigoFiscal(err) != fiscaldominio.CodigoDatosInvalidos {
		t.Fatalf("documento inválido: %v", err)
	}
	r, err := e.fsvc.FacturarDeNuevoVenta(conCaja(t), v, deNuevo(&fiscaldominio.Receptor{DocTipo: 96, DocNro: "27999888", CondicionIVA: 5}, ""))
	if err != nil {
		t.Fatal(err)
	}
	e.drenar()
	if _, tipo, doc, _ := e.emisorYReceptor(r.ComprobanteID); tipo != 96 || doc != "27999888" || e.estadoCbte(r.ComprobanteID) != "FacturadaCAE" {
		t.Fatalf("salió con %d %s (%s)", tipo, doc, e.estadoCbte(r.ComprobanteID))
	}
	if n := e.contar(`SELECT count(*) FROM log_auditoria WHERE accion = 'FACTURA_C_DE_NUEVO' AND json_extract(detalle_json, '$.corrigio_receptor') = 1
		AND detalle_json NOT LIKE '%27999888%'`); n != 1 {
		t.Fatalf("auditoría = %d", n)
	}

	// Anulada también esa, sin corregir nada sale como la última y no como la primera.
	if _, err := e.fsvc.NotaCreditoVenta(conCaja(t), v, r.ComprobanteID, fiscalservicio.PedidoNCVenta{
		Motivo: "Otra vez", PIN: registro.Secreto(pinDuenoPrueba), Clave: "nc-2"}); err != nil {
		t.Fatal(err)
	}
	e.drenar()
	op, err := e.fsvc.OpcionesFacturaDeNuevo(conCaja(t), v)
	if err != nil || op.Receptor.DocNroEnmascarado != "*****888" || op.CUIT != cuitPruebaA || op.MontoCentavos != queso300 {
		t.Fatalf("opciones = %+v, %v", op, err)
	}
	r2, err := e.fsvc.FacturarDeNuevoVenta(conCaja(t), v, deNuevo(nil, ""))
	if err != nil || r2.Repetida {
		t.Fatalf("tercera = %+v, %v", r2, err)
	}
	if _, _, doc, _ := e.emisorYReceptor(r2.ComprobanteID); doc != "27999888" {
		t.Fatalf("copió el documento %s", doc)
	}
}

func TestFacturarDeNuevo_ConOtroCuit(t *testing.T) {
	e := nuevoEntornoFiado(t)
	v := e.ventaCAnulada()
	if _, err := e.fsvc.FacturarDeNuevoVenta(conCaja(t), v, deNuevo(nil, cuitPruebaB)); codigoFiscal(err) != "cuit_factura_invalido" {
		t.Fatalf("CUIT sin certificado: %v", err)
	}
	e.habilitarCuitB()
	// El segundo CUIT factura un solo rubro, que no es el de la venta: hay que confirmarlo (RN-16).
	e.sql(`INSERT INTO cuit_rubro (cuit, rubro_id, created_at) SELECT ?, r.id, r.created_at FROM rubro r
		WHERE r.deleted_at IS NULL AND r.id NOT IN (SELECT rubro_id FROM item_venta WHERE venta_id = ? AND rubro_id IS NOT NULL) LIMIT 1`, cuitPruebaB, v)
	op, err := e.fsvc.OpcionesFacturaDeNuevo(conCaja(t), v)
	if err != nil || len(op.Cuits) != 2 {
		t.Fatalf("opciones = %+v, %v", op, err)
	}
	for _, c := range op.Cuits {
		if (len(c.RubrosFaltan) > 0) != (c.CUIT == cuitPruebaB) {
			t.Fatalf("rubros que faltan = %+v", op.Cuits)
		}
	}
	p := deNuevo(nil, cuitPruebaB)
	if _, err := e.fsvc.FacturarDeNuevoVenta(conCaja(t), v, p); codigoFiscal(err) != "rubro_no_habilitado_c" {
		t.Fatalf("rubro no habilitado: %v", err)
	}
	p.RubroConfirmado = true
	r, err := e.fsvc.FacturarDeNuevoVenta(conCaja(t), v, p)
	if err != nil {
		t.Fatal(err)
	}
	if cuit, _, doc, _ := e.emisorYReceptor(r.ComprobanteID); cuit != cuitPruebaB || doc != "30123456" {
		t.Fatalf("salió con %s y %s", cuit, doc)
	}
	if n := e.contar(`SELECT count(*) FROM comprobante_fiscal WHERE id = ? AND punto_venta = 7`, r.ComprobanteID); n != 1 {
		t.Fatal("tiene que llevar el punto de venta del CUIT elegido")
	}
	if n := e.contar(`SELECT count(*) FROM log_auditoria WHERE accion = 'RUBRO_CONFIRMADO' AND entidad_id = ?`, v); n != 1 {
		t.Fatalf("RUBRO_CONFIRMADO = %d", n)
	}
}

// RN-09: a Consumidor Final sin documento no se vuelve a facturar desde el tope congelado; con el documento, sí.
func TestFacturarDeNuevo_DesdeElTopePideElDocumento(t *testing.T) {
	e := nuevoEntornoFiado(t)
	e.tope.Store(300_000)
	v := e.ventaCAnulada()
	e.sql(`DROP TRIGGER comprobante_fiscal_inmutable`)
	e.sql(`UPDATE comprobante_fiscal SET doc_tipo = 99, doc_nro = '0' WHERE venta_id = ? AND tipo_cbte = 11`, v)
	if _, err := e.fsvc.FacturarDeNuevoVenta(conCaja(t), v, deNuevo(nil, "")); !errors.Is(err, fiscaldominio.ErrReceptorRequerido) {
		t.Fatalf("sin receptor: %v", err)
	}
	if _, err := e.fsvc.FacturarDeNuevoVenta(conCaja(t), v, deNuevo(&fiscaldominio.Receptor{DocTipo: 96, DocNro: "27999888", CondicionIVA: 5}, "")); err != nil {
		t.Fatal(err)
	}
}

// RF-38, ADR 0109: rechazada y descartada la corrección, no vuelve a ofrecerse el dato que falló sino el de la anulada.
func TestFacturarDeNuevo_LaDescartadaNoEsLaUltima(t *testing.T) {
	e := nuevoEntornoFiado(t)
	v := e.ventaCAnulada()
	e.wsfe.Rechazar(10015)
	r, err := e.fsvc.FacturarDeNuevoVenta(conCaja(t), v, deNuevo(&fiscaldominio.Receptor{DocTipo: 96, DocNro: "27999888", CondicionIVA: 5}, ""))
	if err != nil {
		t.Fatal(err)
	}
	e.drenar()
	if _, err := e.fsvc.Descartar(conCaja(t), r.ComprobanteID, fiscalservicio.PedidoDescarte{PIN: registro.Secreto(pinDuenoPrueba), Motivo: "DNI mal"}); err != nil {
		t.Fatal(err)
	}
	op, err := e.fsvc.OpcionesFacturaDeNuevo(conCaja(t), v)
	if err != nil || op.Receptor.DocNroEnmascarado != "*****456" || op.MontoCentavos != queso300 {
		t.Fatalf("opciones = %+v, %v; quiero el documento de la anulada", op, err)
	}
}
