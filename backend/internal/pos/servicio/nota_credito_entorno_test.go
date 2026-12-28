// Arnés de punta a punta de la Nota de Crédito (T-PC3-07, RF-38, CP-11): pos real + outbox real + fiscal real (facturación,
// emisión con ADR 0039, NC) contra el WSFE falso y un reloj falso. Cobro por Transferencia Manual (cuentas de CUIT
// 20123456786), facturas que salen por el outbox, devolución por el servicio de pos. Nunca ARCA real.
//
// Símbolos nuevos que fija este arnés (los define dev-backend; hay un stub mínimo para que compile):
//
//	pos/dominio.TramoDevolucion{ComprobanteID int64; SinNotaCredito bool}
//	pos/servicio.(*Servicio).ConNotasCredito(NotasCredito) *Servicio      // cableado: ConNotasCredito(posfiscal.Nuevo(svcFiscal))
//	pos/servicio.ResultadoDevolucion{NotasCredito []NotaCreditoCreada; Aviso string}
//	pos/servicio.NotaCreditoCreada{ID, ComprobanteID int64; MontoCentavos dinero.Centavos; Estado string}
//	fiscal/servicio.(*Servicio).ConFacturacionNC(m *ManejadorFacturacion, pub PublicadorOutbox) *Servicio
//	pos/adaptadores/fiscal.(*Adaptador) implementa pos/servicio.NotasCredito
//
// El único lugar que cablea todo eso es nuevoEntornoNC: si dev-backend elige otra forma, se cambia ahí.
package servicio_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"sync/atomic"
	"testing"

	"pos/backend/internal/fiscal/adaptadores/falso"
	fiscalsqlite "pos/backend/internal/fiscal/adaptadores/sqlite"
	fiscalusuarios "pos/backend/internal/fiscal/adaptadores/usuarios"
	"pos/backend/internal/fiscal/certprueba"
	fiscaldominio "pos/backend/internal/fiscal/dominio"
	fiscalservicio "pos/backend/internal/fiscal/servicio"
	poscat "pos/backend/internal/pos/adaptadores/catalogo"
	poscont "pos/backend/internal/pos/adaptadores/contabilidad"
	posfiscal "pos/backend/internal/pos/adaptadores/fiscal"
	pospagos "pos/backend/internal/pos/adaptadores/pagos"
	possqlite "pos/backend/internal/pos/adaptadores/sqlite"
	posusuarios "pos/backend/internal/pos/adaptadores/usuarios"
	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/cifrado"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/registro"
)

// pinGancho envuelve la verificación del PIN y corre un gancho una vez, justo después (entre la lectura previa y la
// transacción de la devolución): sirve para simular un cambio concurrente (V3).
type pinGancho struct {
	dentro   servicio.VerificadorPIN
	gancho   func()
	llamadas atomic.Int64
}

func (p *pinGancho) VerificarDueno(ctx context.Context, accion string, operadorID, dispositivoID int64, pin registro.Secreto) (int64, error) {
	p.llamadas.Add(1)
	id, err := p.dentro.VerificarDueno(ctx, accion, operadorID, dispositivoID, pin)
	if g := p.gancho; err == nil && g != nil {
		p.gancho = nil
		g()
	}
	return id, err
}

type entornoNC struct {
	*entornoTransf
	fsvc    *fiscalservicio.Servicio
	wsfe    *falso.WSFE
	wsaa    *falso.WSAA
	fact    *fiscalservicio.ManejadorFacturacion
	tope    *atomic.Int64
	pin     *pinGancho
	cuenta2 int64 // segunda cuenta de transferencia, del mismo CUIT
	prods   map[string]string
	frepo   *fiscalsqlite.Repositorio // con la clave que sabe abrir los certificados
}

// nuevoEntornoNC arma todo; conPolitica = false deja el cobro sin política de facturación (VentaConfirmada sin «politica»).
func nuevoEntornoNC(t *testing.T, conPolitica bool) *entornoNC {
	t.Helper()
	e := &entornoNC{entornoTransf: nuevoEntornoTransf(t), wsfe: falso.NuevoWSFE(), prods: map[string]string{}}
	e.cuenta2 = e.cuentaMP("MP 2", "segunda.mp", tokenT2, false)
	e.pin = &pinGancho{dentro: posusuarios.Nuevo(e.usu)}
	contAdapt := poscont.Nuevo(e.cont)
	e.pos = servicio.NuevoCompleto(e.base, possqlite.NuevoRepositorio(e.base), contAdapt, poscat.Nuevo(e.cat),
		contAdapt, contAdapt, e.pin, e.outbox, e.reloj, e.aud, true, true, "preguntar", "no_imprimir").
		ConPagos(pospagos.Nuevo(e.pagos)).
		ConCobroQR(pospagos.Nuevo(e.pagos), func() servicio.ConfigQR { return e.cfg }, e.avisos)
	if conPolitica {
		_, e.tope = cablear(e.entornoCobro)
		e.tope.Store(0) // el receptor se guarda en la venta y se copia a cada comprobante
	}

	// Fiscal real: certificado, WSAA y WSFE falsos, emisor y manejadores en el mismo outbox.
	cif, err := cifrado.NuevoCifrador(cifrado.ClaveAleatoria())
	if err != nil {
		t.Fatal(err)
	}
	repo := fiscalsqlite.NuevoRepositorio(e.base, cif)
	e.frepo = repo
	par, err := certprueba.Generar(cuitPruebaA, e.reloj.Ahora().AddDate(0, 0, 200))
	if err != nil {
		t.Fatal(err)
	}
	if err := e.base.EnTransaccion(t.Context(), func(tx db.Ejecutor) error {
		return repo.GuardarCertificado(t.Context(), tx, cuitPruebaA, par.CertPEM, registro.Secreto(par.ClavePEM), par.NotAfter, e.reloj.Ahora())
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := e.base.Escritor().ExecContext(t.Context(), `UPDATE cuit_monotributo SET punto_venta = 1 WHERE cuit = ?`, cuitPruebaA); err != nil {
		t.Fatal(err)
	}
	e.wsaa = falso.NuevoWSAA(e.reloj)
	ta := fiscalservicio.NuevoProveedorTA(e.base, repo, e.wsaa, e.reloj, "falso")
	cli := fiscalservicio.NuevoClienteWSFE(e.base, repo, ta, e.wsfe)
	fiscalservicio.NuevoManejadorEmision(fiscalservicio.NuevoEmisor(e.base, repo, cli, e.reloj)).Registrar(e.outbox)
	e.registrarRepartidor(nil)
	pol, err := fiscaldominio.NuevaPolitica("digitales")
	if err != nil {
		t.Fatal(err)
	}
	e.fact = fiscalservicio.NuevoManejadorFacturacion(e.base, pol, e.outbox, e.reloj)
	e.fact.Registrar(e.outbox)
	e.fsvc = fiscalservicio.Nuevo(e.base, repo, fiscalusuarios.Nuevo(e.usu), e.reloj, e.aud).ConTA(ta).
		ConFacturacionNC(e.fact, e.outbox)
	e.pos.ConNotasCredito(posfiscal.Nuevo(e.fsvc))
	return e
}

// drenar procesa el outbox hasta que no quede nada listo (facturación, emisión, NC).
func (e *entornoNC) drenar() {
	e.t.Helper()
	for i := 0; i < 200 && e.procesar(); i++ {
	}
}

// codigo devuelve el código de producto de un artículo de ese nombre y precio, creándolo la primera vez.
func (e *entornoNC) codigo(nombre string, precio int64) string {
	e.t.Helper()
	if c, ok := e.prods[nombre]; ok {
		return c
	}
	c := "77950000" + string(rune('0'+len(e.prods)/10)) + string(rune('0'+len(e.prods)%10)) + "01"
	e.prepararProducto(nombre, precio, c)
	e.prods[nombre] = c
	return c
}

// ventaNC es una venta confirmada: sus ítems (en orden de escaneo) y su id.
type ventaNC struct {
	ID    int64
	Items []int64
}

type itemNC struct {
	Nombre string
	Precio int64
}

// vender escanea los ítems y cobra con los tramos. Con tramos digitales manda el receptor DNI 30123456 (RN-09).
func (e *entornoNC) vender(items []itemNC, tramos ...dominio.TramoCobro) ventaNC {
	e.t.Helper()
	return e.venderC(false, items, tramos...)
}

// venderC es vender con la marca C (factura también el efectivo y el fiado, RN-04).
func (e *entornoNC) venderC(conC bool, items []itemNC, tramos ...dominio.TramoCobro) ventaNC {
	e.t.Helper()
	var v dominio.Venta
	for _, it := range items {
		v = e.escanear(e.codigo(it.Nombre, it.Precio), 1)
	}
	ped := servicio.CobrarPedido{Tramos: tramos}
	for _, tr := range tramos {
		if e.tope != nil && tr.Medio != dominio.MedioEfectivo && tr.Medio != dominio.MedioFiado {
			ped.Receptor = dni()
		}
	}
	if conC {
		if _, err := e.pos.AlternarFactura(conCaja(e.t), true); err != nil {
			e.t.Fatalf("AlternarFactura: %v", err)
		}
		ped.Receptor = dni()
	}
	res, err := e.pos.CobrarTicket(conCaja(e.t), ped)
	if err != nil {
		e.t.Fatalf("CobrarTicket: %v", err)
	}
	out := ventaNC{ID: res.Venta.ID}
	for _, it := range v.Items {
		out.Items = append(out.Items, it.ID)
	}
	return out
}

var (
	queso = itemNC{"Queso", 300_000} // $3.000
	jamon = itemNC{"Jamón", 700_000} // $7.000
)

func (e *entornoNC) transf(monto int64) dominio.TramoCobro { return e.transfManual(monto) }

func (e *entornoNC) transfEn(cuenta, monto int64) dominio.TramoCobro {
	return dominio.TramoCobro{Medio: dominio.MedioTransferencia, MontoCentavos: dinero.Centavos(monto), CuentaCobroID: &cuenta}
}

// ventaFacturada vende queso + jamón ($10.000) por Transferencia Manual y deja salir la Factura C con su CAE.
func (e *entornoNC) ventaFacturada() ventaNC {
	e.t.Helper()
	v := e.vender([]itemNC{queso, jamon}, e.transf(1_000_000))
	e.drenar()
	return v
}

func (e *entornoNC) devolver(p servicio.DevolverVentaPedido) (servicio.ResultadoDevolucion, error) {
	e.t.Helper()
	if p.Motivo == "" {
		p.Motivo = "Producto vencido"
	}
	p.PIN = registro.Secreto(pinDuenoPrueba)
	return e.pos.RegistrarDevolucion(conCaja(e.t), p)
}

func (e *entornoNC) debeDevolver(p servicio.DevolverVentaPedido) servicio.ResultadoDevolucion {
	e.t.Helper()
	res, err := e.devolver(p)
	if err != nil {
		e.t.Fatalf("RegistrarDevolucion: %v", err)
	}
	return res
}

// debeFallar exige un *dominio.Error con ese código y ese mensaje, y que la devolución no haya dejado nada escrito.
func (e *entornoNC) debeFallar(p servicio.DevolverVentaPedido, codigo, mensaje string) {
	e.t.Helper()
	devs, ncs := e.contar(`SELECT count(*) FROM devolucion`), e.contar(`SELECT count(*) FROM comprobante_fiscal WHERE tipo_cbte = 13`)
	auds := e.contar(`SELECT count(*) FROM log_auditoria WHERE accion = ?`, servicio.AccionDevolucionRegistrada)
	_, err := e.devolver(p)
	var de *dominio.Error
	if !errors.As(err, &de) || de.Codigo != codigo || de.Mensaje != mensaje {
		e.t.Fatalf("error = %v; quiero %s: %q", err, codigo, mensaje)
	}
	if n := e.contar(`SELECT count(*) FROM devolucion`); n != devs {
		e.t.Errorf("devoluciones %d → %d; el rechazo no escribe nada", devs, n)
	}
	if n := e.contar(`SELECT count(*) FROM comprobante_fiscal WHERE tipo_cbte = 13`); n != ncs {
		e.t.Errorf("NC %d → %d; el rechazo no reserva nada", ncs, n)
	}
	if n := e.contar(`SELECT count(*) FROM log_auditoria WHERE accion = ?`, servicio.AccionDevolucionRegistrada); n != auds {
		e.t.Errorf("auditoría de devolución %d → %d", auds, n)
	}
}

// cbteFila es lo que importa de un comprobante guardado.
type cbteFila struct {
	ID       int64
	Tipo     int
	Estado   string
	Monto    int64
	Asoc     int64
	Numero   int64
	CUIT     string
	PV       int
	DocTipo  int
	DocNro   string
	Cond     int
	PagoID   int64
	VentaID  int64
	Intentos int
}

func (e *entornoNC) cbtes(venta int64, tipo int) []cbteFila {
	e.t.Helper()
	filas, err := e.base.Lector().QueryContext(e.t.Context(), `SELECT id, tipo_cbte, estado, monto_centavos, COALESCE(cbte_asociado_id, 0),
		COALESCE(numero, 0), cuit, punto_venta, doc_tipo, doc_nro, condicion_iva_receptor, COALESCE(pago_id, 0), COALESCE(venta_id, 0), intentos
		FROM comprobante_fiscal WHERE venta_id = ? AND tipo_cbte = ? ORDER BY id`, venta, tipo)
	if err != nil {
		e.t.Fatal(err)
	}
	defer filas.Close()
	var out []cbteFila
	for filas.Next() {
		var f cbteFila
		if err := filas.Scan(&f.ID, &f.Tipo, &f.Estado, &f.Monto, &f.Asoc, &f.Numero, &f.CUIT, &f.PV, &f.DocTipo, &f.DocNro, &f.Cond,
			&f.PagoID, &f.VentaID, &f.Intentos); err != nil {
			e.t.Fatal(err)
		}
		out = append(out, f)
	}
	return out
}

func (e *entornoNC) facturas(venta int64) []cbteFila { return e.cbtes(venta, 11) }
func (e *entornoNC) ncs(venta int64) []cbteFila      { return e.cbtes(venta, 13) }

func (e *entornoNC) estadoCbte(id int64) string {
	e.t.Helper()
	var s string
	if err := e.base.Lector().QueryRowContext(e.t.Context(), `SELECT estado FROM comprobante_fiscal WHERE id = ?`, id).Scan(&s); err != nil {
		e.t.Fatal(err)
	}
	return s
}

// sumaNCConCAE es lo que suman las NC FacturadaCAE de una factura.
func (e *entornoNC) sumaNCConCAE(factura int64) int64 {
	e.t.Helper()
	var n int64
	if err := e.base.Lector().QueryRowContext(e.t.Context(), `SELECT COALESCE(SUM(monto_centavos), 0) FROM comprobante_fiscal
		WHERE cbte_asociado_id = ? AND estado = 'FacturadaCAE'`, factura).Scan(&n); err != nil {
		e.t.Fatal(err)
	}
	return n
}

// solicitudes13 son los pedidos de CAE de tipo 13 que recibió el WSFE falso.
func (e *entornoNC) solicitudes13() []fiscaldominio.SolicitudCAE {
	var out []fiscaldominio.SolicitudCAE
	for _, s := range e.wsfe.Solicitudes() {
		if s.CbteTipo == 13 {
			out = append(out, s)
		}
	}
	return out
}

// detalleAuditoria devuelve el detalle JSON de la última DEVOLUCION_REGISTRADA.
func (e *entornoNC) detalleAuditoria() (map[string]any, string) {
	e.t.Helper()
	var raw string
	if err := e.base.Lector().QueryRowContext(e.t.Context(),
		`SELECT detalle_json FROM log_auditoria WHERE accion = ? ORDER BY id DESC LIMIT 1`, servicio.AccionDevolucionRegistrada).Scan(&raw); err != nil {
		e.t.Fatalf("auditoría de la devolución: %v", err)
	}
	var m map[string]any
	if err := json.Unmarshal([]byte(raw), &m); err != nil {
		e.t.Fatal(err)
	}
	return m, raw
}

// ventaEstado lee el estado de la venta.
func (e *entornoNC) ventaEstado(id int64) string {
	e.t.Helper()
	var s sql.NullString
	if err := e.base.Lector().QueryRowContext(e.t.Context(), `SELECT estado FROM venta WHERE id = ?`, id).Scan(&s); err != nil {
		e.t.Fatal(err)
	}
	return s.String
}

func (p *pinGancho) DuenoVerificado(context.Context) bool { return false }
