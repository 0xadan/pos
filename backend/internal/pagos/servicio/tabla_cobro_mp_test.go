// RF-08 RF-21 RN-03 RN-12 B-102a: arnés del motor de deudas (intento_cobro_cc) para la tabla común de casos de cobro
// con QR (pagos/casoscobro). El de ventas está en pos/servicio/tabla_cobro_mp_test.go.
package servicio_test

import (
	"errors"
	"fmt"
	"testing"
	"time"

	contabilidaddominio "pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/pagos/casoscobro"
	"pos/backend/internal/pagos/servicio"
	"pos/backend/internal/shared/sesion"

	"pos/backend/internal/contabilidad/adaptadores/integrados"
	contabilidad "pos/backend/internal/contabilidad/servicio"
)

type motorDeuda struct {
	e       *entornoCierre
	cliente int64
	ids     int
	previos int // filas de pago que ya había (la del fiado)
}

func codigoDeuda(err error) string {
	if err == nil {
		return ""
	}
	if x, ok := errors.AsType[*contabilidaddominio.Error](err); ok {
		return x.Codigo
	}
	return err.Error()
}

func (m *motorDeuda) Iniciar() string {
	m.ids++
	clave := fmt.Sprintf("tabla-%d", m.ids)
	_, _, err := m.e.cont.IniciarCobroIntegrado(m.e.ctx, m.cliente, contabilidaddominio.PedidoCobroCC{Medio: "QR",
		MontoCentavos: casoscobro.Monto, CuentaCobroID: &m.e.cuentaMP, ClaveSolicitud: &clave})
	return codigoDeuda(err)
}

func (m *motorDeuda) Vuelta() {
	m.e.t.Helper()
	if err := m.e.cont.VueltaCobrosIntegrados(m.e.ctx); err != nil {
		m.e.t.Fatal(err)
	}
}

func (m *motorDeuda) Avanzar(d time.Duration) { m.e.reloj.Avanzar(d) }

func (m *motorDeuda) ultimo() contabilidad.VistaCobroCC {
	v, _, err := m.e.cont.CobroIntegradoDelCliente(m.e.ctx, m.cliente)
	if err != nil {
		m.e.t.Fatal(err)
	}
	return v
}

func (m *motorDeuda) Verificar() string {
	_, err := m.e.cont.VerificarCobroIntegrado(m.e.ctx, m.cliente, m.ultimo().ID)
	return codigoDeuda(err)
}

func (m *motorDeuda) Cancelar() string {
	_, err := m.e.cont.CancelarCobroIntegrado(m.e.ctx, m.cliente, m.ultimo().ID)
	return codigoDeuda(err)
}

func (m *motorDeuda) PasarAManual() string {
	_, err := m.e.cont.PasarCobroIntegradoAManual(sesion.ConDispositivo(m.e.ctx, sesion.Dispositivo{ID: 1, Nombre: "Caja PC", Tipo: "CAJA"}),
		m.cliente, m.ultimo().ID)
	return codigoDeuda(err)
}

func (m *motorDeuda) AnotarAMano() {
	clave := "tabla-a-mano"
	m.e.pagarCuenta(m.cliente, contabilidaddominio.PedidoCobroCC{Medio: "QR", MontoCentavos: casoscobro.Monto,
		CuentaCobroID: &m.e.cuentaMP, ClaveSolicitud: &clave})
}

// Reiniciar arma de nuevo lo que vive en memoria (marcas, candados y espera ante 429).
func (m *motorDeuda) Reiniciar() {
	m.e.limite = servicio.NuevoControlLimiteMP()
	m.e.svc.ConControlLimiteMP(m.e.limite)
	m.e.cont.ConCobrosIntegrados(integrados.Nuevo(m.e.svc), m.e.limite, func() contabilidad.ConfigIntegrado {
		return contabilidad.ConfigIntegrado{QR: true, Vencimiento: casoscobro.Vencimiento}
	}, nil)
}

func (m *motorDeuda) SinConexion() bool { return m.ultimo().SinConexion }

func (m *motorDeuda) Intentos() (out []casoscobro.Intento) {
	filas, err := m.e.base.Lector().QueryContext(m.e.ctx,
		`SELECT id, estado, external_reference, idempotency_key FROM intento_cobro_cc ORDER BY id`)
	if err != nil {
		m.e.t.Fatal(err)
	}
	defer func() { _ = filas.Close() }()
	for filas.Next() {
		var i casoscobro.Intento
		if err := filas.Scan(&i.ID, &i.Estado, &i.Referencia, &i.Clave); err != nil {
			m.e.t.Fatal(err)
		}
		out = append(out, i)
	}
	if err := filas.Err(); err != nil {
		m.e.t.Fatal(err)
	}
	return out
}

func (m *motorDeuda) Pagos() int { return int(m.e.n(`SELECT count(*) FROM pago`)) - m.previos }

func (m *motorDeuda) Facturas() int {
	return int(m.e.n(`SELECT count(*) FROM outbox WHERE evento = 'CobroCCFacturacionPedida'`))
}

func (m *motorDeuda) Auditorias(accion string) int {
	return int(m.e.n(`SELECT count(*) FROM log_auditoria WHERE accion LIKE ?`, accion))
}

func (m *motorDeuda) TardiosPendientes() int {
	return int(m.e.n(`SELECT count(*) FROM intento_cobro_cc WHERE tardio = 'PENDIENTE'`))
}

func TestTablaCobroMP_Deuda(t *testing.T) {
	casoscobro.Correr(t, "cuenta", func(t *testing.T, mp *casoscobro.MP) casoscobro.Motor {
		e := nuevoEntornoCierre(t)
		e.conCobroQR()
		e.svc.ConOrdenesMP(mp)
		m := &motorDeuda{e: e, cliente: e.cliente("Marta G.")}
		e.fiar(m.cliente, 900, 2*casoscobro.Monto, false)
		m.previos = m.Pagos()
		m.Reiniciar()
		return m
	})
}
