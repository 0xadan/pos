// RF-08 RN-03 RN-12 B-102a: arnés del motor de ventas (intento_cobro) para la tabla común de casos de cobro con QR
// (pagos/casoscobro). El de deudas está en pagos/servicio/tabla_cobro_mp_test.go.
package servicio_test

import (
	"strings"
	"testing"
	"time"

	pagosservicio "pos/backend/internal/pagos/servicio"

	"pos/backend/internal/pagos/casoscobro"
	"pos/backend/internal/pos/dominio"
)

type motorVenta struct {
	e *entornoQR
}

func (m *motorVenta) Iniciar() string {
	if m.e.contar(`SELECT count(*) FROM venta WHERE estado <> 'Confirmada'`) == 0 {
		m.e.escanear("7791111111111", 1)
	}
	_, err := m.e.pos.IniciarCobroQR(conCaja(m.e.t), m.e.pedido())
	return codigoTabla(err)
}

func codigoTabla(err error) string {
	if err == nil {
		return ""
	}
	return codigoPos(err)
}

func (m *motorVenta) Vuelta()                 { m.e.seguir() }
func (m *motorVenta) Avanzar(d time.Duration) { m.e.reloj.Avanzar(d) }

func (m *motorVenta) Verificar() string {
	_, err := m.e.pos.VerificarCobroQR(conCaja(m.e.t))
	return codigoTabla(err)
}

func (m *motorVenta) Cancelar() string {
	_, err := m.e.pos.CancelarCobroQR(conCaja(m.e.t))
	return codigoTabla(err)
}

func (m *motorVenta) PasarAManual() string {
	_, err := m.e.pos.PasarCobroQRAManual(conCaja(m.e.t))
	return codigoTabla(err)
}

func (m *motorVenta) AnotarAMano() {
	m.e.cobrar(dominio.TramoCobro{Medio: dominio.MedioQR, MontoCentavos: casoscobro.Monto, CuentaCobroID: &m.e.cuenta})
}

// Reiniciar arma servicio y espera ante 429 nuevos, como tras un corte.
func (m *motorVenta) Reiniciar() {
	limite := pagosservicio.NuevoControlLimiteMP()
	m.e.pagos.ConControlLimiteMP(limite)
	m.e.reiniciar()
	m.e.pos.ConCoordinadorCuentaMP(limite) // como cmd/server/main.go
}

func (m *motorVenta) SinConexion() bool {
	c, err := m.e.pos.CobroQRActual(conCaja(m.e.t))
	if err != nil {
		m.e.t.Fatal(err)
	}
	return c != nil && c.SinConexion
}

func (m *motorVenta) Intentos() (out []casoscobro.Intento) {
	filas, err := m.e.base.Lector().QueryContext(m.e.t.Context(),
		`SELECT id, estado, external_reference, idempotency_key, vence_en FROM intento_cobro ORDER BY id`)
	if err != nil {
		m.e.t.Fatal(err)
	}
	defer func() { _ = filas.Close() }()
	for filas.Next() {
		var i casoscobro.Intento
		var vence string
		if err := filas.Scan(&i.ID, &i.Estado, &i.Referencia, &i.Clave, &vence); err != nil {
			m.e.t.Fatal(err)
		}
		if i.VenceEn, err = time.Parse(time.RFC3339Nano, vence); err != nil {
			m.e.t.Fatal(err)
		}
		out = append(out, i)
	}
	if err := filas.Err(); err != nil {
		m.e.t.Fatal(err)
	}
	return out
}

func (m *motorVenta) Pagos() int { return m.e.contar(`SELECT count(*) FROM pago`) }

func (m *motorVenta) Facturas() int {
	return m.e.contar(`SELECT count(*) FROM outbox WHERE evento = 'VentaConfirmada'`)
}

func (m *motorVenta) Auditorias(accion string) int {
	return m.e.contar(`SELECT count(*) FROM log_auditoria WHERE accion LIKE '` + accion + `'`)
}

func (m *motorVenta) TardiosPendientes() int {
	p, err := m.e.pos.PagosQRSinCobrar(conCaja(m.e.t))
	if err != nil {
		m.e.t.Fatal(err)
	}
	return len(p)
}

func (m *motorVenta) Ahora() time.Time { return m.e.reloj.Ahora() }

func (m *motorVenta) Cobros() string {
	filas, err := m.e.base.Lector().QueryContext(m.e.t.Context(), `SELECT COALESCE(id_externo, '-'), monto_centavos, medio,
		COALESCE(cuenta_cobro_id, 0), aprobado_manual FROM pago ORDER BY id LIMIT -1 OFFSET ?`, 0)
	if err != nil {
		m.e.t.Fatal(err)
	}
	defer func() { _ = filas.Close() }()
	var out []string
	for filas.Next() {
		var externo, medio string
		var monto, cuenta int64
		var aMano bool
		if err := filas.Scan(&externo, &monto, &medio, &cuenta, &aMano); err != nil {
			m.e.t.Fatal(err)
		}
		out = append(out, casoscobro.FilaPago(externo, monto, medio, cuenta == m.e.cuenta, aMano))
	}
	if err := filas.Err(); err != nil {
		m.e.t.Fatal(err)
	}
	return strings.Join(out, "; ")
}

// Destino es el estado de cada venta.
func (m *motorVenta) Destino() string {
	return m.e.texto(`SELECT COALESCE(group_concat(estado, ' ' ORDER BY id), '') FROM venta`)
}

func TestTablaCobroMP_Venta(t *testing.T) {
	casoscobro.Correr(t, "venta", func(t *testing.T, mp *casoscobro.MP) casoscobro.Motor {
		e := nuevoEntornoQR(t)
		e.pagos.ConOrdenesMP(mp)
		e.cfg.Vencimiento = casoscobro.Vencimiento
		m := &motorVenta{e: e}
		m.Reiniciar()
		return m
	})
}
