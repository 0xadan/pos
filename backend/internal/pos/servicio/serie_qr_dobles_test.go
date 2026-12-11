// RF-08, RN-03, RN-12, CP-21, CP-36 @PC-2 (T-PC2-08): dobles de la serie de cobros QR.
// El decorador envuelve el puerto OrdenesMP (el falso real, con reloj falso) y solo agrega
// lo que el falso no hace: registrar el orden de llamadas, fijar un PagoID repetido, hacer
// fallar CancelarOrden y simular una orden que sigue pendiente aunque haya vencido.
package servicio_test

import (
	"context"
	"strings"
	"sync"
	"testing"

	pagosfalso "pos/backend/internal/pagos/adaptadores/falso"
	pagosdominio "pos/backend/internal/pagos/dominio"
	pospagos "pos/backend/internal/pos/adaptadores/pagos"
	"pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/registro"
)

type dobleOrdenes struct {
	base pagosdominio.OrdenesMP

	mu           sync.Mutex
	log          []string                     // "crear|ref", "consultar|id", "cancelar|id"
	pedidos      []pagosdominio.PedidoOrdenQR // en el orden en que llegaron
	pagoFijo     string                       // si no está vacío, toda orden processed lleva este PagoID
	pendiente    bool                         // la orden nunca vence sola: sigue "created" hasta cancelarla o pagarla
	errCancelar  error                        // CancelarOrden falla con este error
	pagaAlCancel bool                         // tras un CancelarOrden fallido, la orden queda processed (carrera RN-03)
	pagadas      map[string]bool
	canceladas   map[string]bool
	limite       *pagosdominio.LimiteMP // ConsultarOrden responde 429
	limiteCancel *pagosdominio.LimiteMP // CancelarOrden responde 429
}

func nuevoDoble(base pagosdominio.OrdenesMP) *dobleOrdenes {
	return &dobleOrdenes{base: base, pagadas: map[string]bool{}, canceladas: map[string]bool{}}
}

func (d *dobleOrdenes) fijar(f func()) { d.mu.Lock(); defer d.mu.Unlock(); f() }

// traducir deja que una cuenta tenga un usuario de MP propio ("TEST-usuario-<n>-vence-...") y que el falso
// la trate como la que nunca paga ("TEST-qr-vence-"), porque el falso decide por prefijo del token.
func traducir(tk registro.Secreto) registro.Secreto {
	if strings.Contains(string(tk), "-vence-") {
		return registro.Secreto("TEST-qr-vence-" + string(tk))
	}
	return tk
}

func (d *dobleOrdenes) CrearOrdenQR(ctx context.Context, tk registro.Secreto, p pagosdominio.PedidoOrdenQR) (pagosdominio.OrdenMP, error) {
	d.mu.Lock()
	d.log = append(d.log, "crear|"+p.ReferenciaExterna)
	d.pedidos = append(d.pedidos, p)
	d.mu.Unlock()
	o, err := d.base.CrearOrdenQR(ctx, traducir(tk), p)
	if err == nil {
		o = d.ajustar(o)
	}
	return o, err
}

func (d *dobleOrdenes) ConsultarOrden(ctx context.Context, tk registro.Secreto, id string) (pagosdominio.OrdenMP, error) {
	d.mu.Lock()
	d.log = append(d.log, "consultar|"+id)
	lim := d.limite
	d.mu.Unlock()
	if lim != nil {
		return pagosdominio.OrdenMP{}, lim
	}
	o, err := d.base.ConsultarOrden(ctx, traducir(tk), id)
	if err == nil {
		o = d.ajustar(o)
	}
	return o, err
}

func (d *dobleOrdenes) CancelarOrden(ctx context.Context, tk registro.Secreto, id, clave string) error {
	d.mu.Lock()
	d.log = append(d.log, "cancelar|"+id)
	if d.limiteCancel != nil {
		lim := d.limiteCancel
		d.mu.Unlock()
		return lim
	}
	if d.errCancelar != nil {
		if d.pagaAlCancel {
			d.pagadas[id] = true
		}
		err := d.errCancelar
		d.mu.Unlock()
		return err
	}
	if d.pendiente {
		d.canceladas[id] = true
		d.mu.Unlock()
		return nil
	}
	d.mu.Unlock()
	return d.base.CancelarOrden(ctx, traducir(tk), id, clave)
}

func (d *dobleOrdenes) ajustar(o pagosdominio.OrdenMP) pagosdominio.OrdenMP {
	d.mu.Lock()
	defer d.mu.Unlock()
	switch {
	case d.pagadas[o.ID]:
		o.Status, o.PagoID = "processed", "PAYCARRERA"+o.ID
	case d.canceladas[o.ID]:
		o.Status, o.PagoID = "canceled", ""
	case d.pendiente:
		o.Status, o.PagoID = "created", ""
	}
	if o.Status == "processed" && d.pagoFijo != "" {
		o.PagoID = d.pagoFijo
	}
	return o
}

// opsDe devuelve las operaciones registradas sobre una orden ("consultar", "cancelar").
func (d *dobleOrdenes) opsDe(id string) []string {
	d.mu.Lock()
	defer d.mu.Unlock()
	var out []string
	for _, s := range d.log {
		if op, resto, ok := cortar(s); ok && resto == id {
			out = append(out, op)
		}
	}
	return out
}

func (d *dobleOrdenes) cantidad(op string) int {
	d.mu.Lock()
	defer d.mu.Unlock()
	n := 0
	for _, s := range d.log {
		if o, _, _ := cortar(s); o == op {
			n++
		}
	}
	return n
}

// entornoSerie es el entorno del QR con el Mercado Pago falso REAL (reloj falso) y el decorador delante.
type entornoSerie struct {
	*entornoQR
	fake *pagosfalso.OrdenesMP
	dob  *dobleOrdenes
}

// nuevoEntornoSerieQR es la variante de nuevoEntornoQR de T-PC2-08: no usa el stub mpOrdenes.
func nuevoEntornoSerieQR(t *testing.T) *entornoSerie {
	t.Helper()
	e := nuevoEntornoQR(t)
	fake := pagosfalso.NuevasOrdenesMP(e.reloj)
	dob := nuevoDoble(fake)
	e.pagos.ConOrdenesMP(dob)
	return &entornoSerie{entornoQR: e, fake: fake, dob: dob}
}

// reiniciarConPagos arma el servicio sobre la misma base con el puerto de pagos envuelto.
func (e *entornoSerie) reiniciarConPagos(envolver func(servicio.PagosQR) servicio.PagosQR) {
	e.t.Helper()
	e.reiniciar()
	e.pos.ConCobroQR(envolver(pospagos.Nuevo(e.pagos)), func() servicio.ConfigQR { return e.cfg }, e.avisos)
}

// sinChequeoPagoUsado deja pasar siempre PagoExternoUsado: deja solo el índice UNIQUE como defensa.
type sinChequeoPagoUsado struct{ servicio.PagosQR }

func (sinChequeoPagoUsado) PagoExternoUsado(context.Context, db.Ejecutor, string) (bool, error) {
	return false, nil
}

// agregarCuentaConToken da de alta otra cuenta QR con el token indicado (comportamiento del falso por prefijo).
func (e *entornoSerie) agregarCuentaConToken(token registro.Secreto, alias string) int64 {
	e.t.Helper()
	ctx, pinD := conCaja(e.t), registro.Secreto(pinDuenoPrueba)
	c, err := e.pagos.CrearCuenta(ctx, pagosdominio.DatosCuentaCobro{CUIT: "20123456786", Tipo: pagosdominio.TipoCuentaManual,
		Nombre: alias, Alias: &alias, AdmiteQR: true}, pinD)
	if err != nil {
		e.t.Fatal(err)
	}
	if _, err := e.pagos.ConectarMP(ctx, c.ID, token, pinD); err != nil {
		e.t.Fatal(err)
	}
	if _, err := e.pagos.ElegirCajaMP(ctx, c.ID, "S1", "CAJA1", pinD); err != nil {
		e.t.Fatal(err)
	}
	return c.ID
}
