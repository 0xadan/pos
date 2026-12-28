// RF-80, RN-23 (auditoría 2026-12-22, A3 y M2): ningún cobro se pierde porque la PC estuvo apagada o porque entraron muchos juntos.
package servicio_test

import (
	"context"
	"testing"
	"time"

	"pos/backend/internal/pagos/dominio"
	"pos/backend/internal/pagos/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/registro"
)

// mpPorFecha responde como Mercado Pago: solo lo de la ventana pedida, y hasta «tope» pagos de una vez (los más nuevos).
type mpPorFecha struct {
	pagos   []dominio.PagoMP // del más nuevo al más viejo
	tope    int
	pedidos int
	fallar  int // número de pedido que falla con err
	err     error
}

func (m *mpPorFecha) BuscarPagos(_ context.Context, _ registro.Secreto, f dominio.FiltroPagos) ([]dominio.PagoMP, error) {
	m.pedidos++
	if m.pedidos == m.fallar {
		return nil, m.err
	}
	var out []dominio.PagoMP
	for _, p := range m.pagos {
		if p.Creado.Before(f.Desde) || p.Creado.After(f.Hasta) {
			continue
		}
		if len(out) == m.tope {
			if f.Completa {
				return nil, dominio.ErrMPLecturaCortada
			}
			break
		}
		out = append(out, p)
	}
	return out, nil
}

func (e *entornoCobros) conMP(m *mpPorFecha) {
	e.t.Helper()
	if _, _, err := e.svc.ConfigurarCobrosCuenta(e.ctx, e.cuentaMP, true, true, pin); err != nil {
		e.t.Fatal(err)
	}
	e.svc.ConPagosMP(m)
}

func (e *entornoCobros) ultimaConsulta() (ultima, estado string) {
	e.t.Helper()
	if err := e.base.Lector().QueryRowContext(e.ctx, `SELECT coalesce(ultima_consulta_en, ''), estado_consulta FROM cobro_recibido_consulta
		WHERE cuenta_cobro_id = ?`, e.cuentaMP).Scan(&ultima, &estado); err != nil {
		e.t.Fatal(err)
	}
	return ultima, estado
}

func TestConsultarCobrosCuenta_PCApagadaVariosDias(t *testing.T) {
	e := nuevoEntornoCobros(t)
	t0 := e.reloj.Ahora()
	m := &mpPorFecha{tope: 150, pagos: []dominio.PagoMP{ingresoCVU(2, 2000, t0.Add(90*time.Hour)), ingresoCVU(1, 1000, t0.Add(2*time.Hour))}}
	e.conMP(m)
	e.consultar()
	if m.pedidos != 1 {
		t.Fatalf("la primera consulta hizo %d pedidos; quiero 1", m.pedidos)
	}
	e.reloj.Avanzar(4 * 24 * time.Hour)
	if got := e.consultar(); len(got) != 2 {
		t.Errorf("cobros = %d; quiero 2 (también el de hace más de 24 h)", len(got))
	}
	if u, estado := e.ultimaConsulta(); u != db.Fecha(e.reloj.Ahora()) || estado != "OK" {
		t.Errorf("última consulta = %s %s; quiero ahora", u, estado)
	}
	antes := m.pedidos
	e.reloj.Avanzar(30 * time.Second)
	if e.consultar(); m.pedidos != antes+1 {
		t.Errorf("la vuelta normal hizo %d pedidos; quiero 1", m.pedidos-antes)
	}
}

func TestConsultarCobrosCuenta_CorteAMitadSigueDesdeAhi(t *testing.T) {
	e := nuevoEntornoCobros(t)
	t0 := e.reloj.Ahora()
	m := &mpPorFecha{tope: 150, pagos: []dominio.PagoMP{ingresoCVU(2, 2000, t0.Add(60*time.Hour)), ingresoCVU(1, 1000, t0.Add(2*time.Hour))}}
	e.conMP(m)
	e.consultar()
	e.reloj.Avanzar(4 * 24 * time.Hour)
	m.fallar, m.err = 3, dominio.ErrMPSinConexion // el segundo tramo
	if got := e.consultar(); len(got) != 1 {
		t.Fatalf("antes del corte = %d cobros; quiero 1", len(got))
	}
	u, estado := e.ultimaConsulta()
	if estado != "SIN_CONEXION" || u >= db.Fecha(t0.Add(48*time.Hour)) {
		t.Fatalf("tras el corte = %s %s; no se puede dar por leído lo que falta", u, estado)
	}
	e.reloj.Avanzar(time.Minute)
	if got := e.consultar(); len(got) != 2 {
		t.Errorf("al volver = %d cobros; quiero 2", len(got))
	}
	if _, estado := e.ultimaConsulta(); estado != "OK" {
		t.Errorf("estado = %s; quiero OK", estado)
	}
}

func TestConsultarCobrosCuenta_MasPagosDeLosQueSeLeenJuntos(t *testing.T) {
	e := nuevoEntornoCobros(t)
	t0 := e.reloj.Ahora()
	m := &mpPorFecha{tope: 10}
	for i := range 95 { // un pico: 95 pagos en unos minutos
		m.pagos = append(m.pagos, ingresoCVU(int64(200-i), 1000+int64(i), t0.Add(-time.Hour-time.Duration(i)*5*time.Second)))
	}
	e.conMP(m)
	e.consultar()
	if n := e.n(`SELECT count(*) FROM cobro_recibido`); n != 95 {
		t.Errorf("cobros = %d; quiero los 95", n)
	}
	if m.pedidos > 80 {
		t.Errorf("hizo %d pedidos; el tramo no vuelve a crecer", m.pedidos)
	}
}

// Más atrás de 30 días no se busca, y un reloj que estuvo adelantado no deja la cuenta sin leer.
func TestConsultarCobrosCuenta_TopeHaciaAtrasYRelojAdelantado(t *testing.T) {
	e := nuevoEntornoCobros(t)
	t0 := e.reloj.Ahora()
	m := &mpPorFecha{tope: 150}
	e.conMP(m)
	e.consultar()
	e.reloj.Avanzar(60 * 24 * time.Hour)
	ahora := e.reloj.Ahora()
	m.pagos = []dominio.PagoMP{ingresoCVU(3, 3000, ahora.Add(-29*24*time.Hour)), ingresoCVU(1, 1000, t0.Add(time.Hour))}
	m.pedidos = 0
	if got := e.consultar(); len(got) != 1 || m.pedidos != 30 {
		t.Errorf("cobros = %d con %d pedidos; quiero 1 con 30", len(got), m.pedidos)
	}
	e.sql(`UPDATE cobro_recibido_consulta SET ultima_consulta_en = ?`, db.Fecha(ahora.Add(48*time.Hour)))
	m.pagos = append([]dominio.PagoMP{ingresoCVU(4, 4000, ahora.Add(-time.Hour))}, m.pagos...)
	if got := e.consultar(); len(got) != 2 {
		t.Errorf("con el reloj corregido = %d cobros; quiero 2", len(got))
	}
}

// B-029: con la conexión lenta (el tope de tiempo ya pasado) y más pagos de los que se leen juntos, cada consulta guarda al
// menos un tramo; si no, la siguiente empieza de cero y nunca avanza.
func TestConsultarCobrosCuenta_ConexionLentaIgualAvanza_B029(t *testing.T) {
	defer servicio.TopeRecorridoCobros(-1)()
	e := nuevoEntornoCobros(t)
	t0 := e.reloj.Ahora()
	m := &mpPorFecha{tope: 10}
	for i := range 25 {
		m.pagos = append(m.pagos, ingresoCVU(int64(200-i), 1000+int64(i), t0.Add(-time.Hour-time.Duration(i)*5*time.Second)))
	}
	e.conMP(m)
	for range 100 {
		e.consultar()
		if e.n(`SELECT count(*) FROM cobro_recibido`) == 25 {
			return
		}
		e.reloj.Avanzar(30 * time.Second)
	}
	t.Errorf("cobros = %d en 100 consultas; quiero 25", e.n(`SELECT count(*) FROM cobro_recibido`))
}
