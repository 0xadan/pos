package servicio_test

import (
	"errors"
	"slices"
	"testing"
	"time"

	"pos/backend/internal/pagos/dominio"
	"pos/backend/internal/pagos/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

// pagoAnotado siembra un pago de una venta propia (ticket = id) con los datos pedidos.
func (e *entornoCobros) pagoAnotado(id int64, medio string, cuenta, monto, manual int64, idExterno any, fecha time.Time) {
	e.t.Helper()
	f := db.Fecha(fecha)
	e.sql(`INSERT INTO venta (id, numero_ticket, turno_id, usuario_id, dispositivo_id, fecha_hora, estado, created_at)
		VALUES (?, ?, 1, 1, 1, ?, 'Confirmada', ?)`, id, id, f, f)
	e.sql(`INSERT INTO pago (id, venta_id, turno_id, cuenta_cobro_id, medio, monto_centavos, estado, aprobado_manual, id_externo, created_at)
		VALUES (?, ?, 1, ?, ?, ?, 'APROBADO', ?, ?, ?)`, id, id, cuenta, medio, monto, manual, idExterno, f)
}

// RF-81 RN-23 (T-NUE-101): qué pagos anotados a mano hacen dudar al «Facturar»: monto igual hasta 7 días antes, y
// monto cercano (10 % o $ 500) solo el mismo día, de cualquier medio digital y de cualquier cuenta.
func TestPagosAnotadosPosibles_RN23(t *testing.T) {
	e := nuevoEntornoCobros(t)
	e.sinClavesAjenas()
	const monto = 1_000_000
	pagado := e.reloj.Ahora() // 12:00 en Buenos Aires
	otra, mp := e.manualID, e.cuentaMP
	hoy := pagado.Add(2 * time.Hour)
	casos := []struct {
		nombre        string
		medio         string
		cuenta, monto int64
		manual        int64
		idExterno     any
		fecha         time.Time
		quiero        bool
	}{
		{"transferencia igual de la misma cuenta", "TRANSFERENCIA", mp, monto, 1, nil, hoy, true},
		{"QR igual de otra cuenta, 6 días antes", "QR", otra, monto, 1, nil, pagado.AddDate(0, 0, -6), true},
		{"igual, 8 días antes", "QR", otra, monto, 1, nil, pagado.AddDate(0, 0, -8), false},
		{"tarjeta a mano en el borde del margen", "TARJETA", otra, monto + 100_000, 1, nil, hoy, true},
		{"cercano por abajo, a la mañana del mismo día", "TARJETA", otra, monto - 100_000, 1, nil, pagado.Add(-11 * time.Hour), true},
		{"pasa el margen por un centavo", "QR", mp, monto + 100_001, 1, nil, hoy, false},
		{"cercano, el día anterior", "QR", mp, monto + 1, 1, nil, pagado.Add(-13 * time.Hour), false},
		{"con id externo", "QR", mp, monto, 1, "mp:1", hoy, false},
		{"integrado", "QR", mp, monto, 0, nil, hoy, false},
		{"efectivo", "EFECTIVO", mp, monto, 1, nil, hoy, false},
		{"ya unido a un cobro", "TRANSFERENCIA", mp, monto, 1, nil, hoy, false},
	}
	var quiero []int64
	for i, c := range casos {
		id := int64(i + 1)
		e.pagoAnotado(id, c.medio, c.cuenta, c.monto, c.manual, c.idExterno, c.fecha)
		if c.quiero {
			quiero = append(quiero, id)
		}
	}
	unido := e.cobroEn(dominio.CobroRecibidoARevisar, dominio.TipoCobroTransferenciaCVU, "1", monto, pagado)
	e.sql(`UPDATE cobro_recibido SET pago_id = ? WHERE id = ?`, len(casos), unido)

	cobro := dominio.CobroRecibido{Monto: monto, FechaPago: pagado}
	b := dominio.BusquedaDe(cobro, pagado.Add(5*time.Hour), dominio.ConfigCobrosRecibidosPorDefecto())
	lista, err := e.repo.PagosAnotadosPosibles(e.ctx, e.base.Lector(), b)
	if err != nil {
		t.Fatal(err)
	}
	var got []int64
	for _, p := range lista {
		got = append(got, p.PagoID)
	}
	slices.Sort(got)
	if !slices.Equal(got, quiero) {
		for i, c := range casos {
			if slices.Contains(got, int64(i+1)) != c.quiero {
				t.Errorf("%s: quiero %v", c.nombre, c.quiero)
			}
		}
	}
}

// RF-81 RN-21 RN-23 (T-NUE-101): «Facturar» pide el PIN, lista los candidatos y con confirmar factura y audita.
func TestFacturarAMano_PINyCandidatos_RN21(t *testing.T) {
	e := nuevoEntornoCobros(t)
	e.sinClavesAjenas()
	pub := e.conFacturacion()
	e.activarFacturacion()
	ahora := e.reloj.Ahora()
	e.pagoAnotado(1, "TARJETA", e.manualID, 105_000, 1, nil, ahora)
	f := db.Fecha(ahora)
	e.sql(`INSERT INTO comprobante_fiscal (venta_id, pago_id, cuit, punto_venta, tipo_cbte, doc_tipo, doc_nro, condicion_iva_receptor,
		monto_centavos, estado, intentos, created_at, updated_at) VALUES (1, 1, '20111111112', 3, 11, 99, '0', 5, 105000, 'PendienteCAE', 0, ?, ?)`, f, f)
	id := e.cobroEn(dominio.CobroRecibidoARevisar, dominio.TipoCobroTransferenciaCVU, "8001", 100_000, ahora)

	if err := e.svc.FacturarCobroAMano(e.ctx, id, true, ""); err == nil || len(pub.eventos) != 0 {
		t.Fatalf("sin PIN = %v con %d pedidos; quiero rechazo", err, len(pub.eventos))
	}
	if err := e.svc.FacturarCobroAMano(e.ctx, id, true, "0000"); err == nil || len(pub.eventos) != 0 {
		t.Fatalf("PIN malo = %v; quiero rechazo", err)
	}
	err := e.svc.FacturarCobroAMano(e.ctx, id, false, pin)
	var anotado *dominio.PagoAnotadoError
	if !errors.As(err, &anotado) || !errors.Is(err, dominio.ErrCobroYaAnotado) || len(anotado.Candidatos) != 1 {
		t.Fatalf("sin confirmar = %v; quiero PagoAnotadoError con un candidato", err)
	}
	c := anotado.Candidatos[0]
	if c.VentaTicket == nil || *c.VentaTicket != 1 || c.Medio != "TARJETA" || c.Monto != dinero.Centavos(105_000) || c.Cuenta == "" || c.DeCuenta || c.Factura == nil || c.Factura.Estado != "PendienteCAE" || c.Factura.Numero != nil {
		t.Errorf("candidato = %+v", c)
	}
	if e.auditorias(servicio.AccionCobroFacturadoManual) != 0 {
		t.Error("el aviso no tiene que auditar un pedido")
	}
	if err := e.svc.FacturarCobroAMano(e.ctx, id, true, pin); err != nil || len(pub.eventos) != 1 {
		t.Fatalf("confirmado = %v con %d pedidos; quiero uno", err, len(pub.eventos))
	}
	if n := e.n(`SELECT count(*) FROM log_auditoria WHERE accion = ? AND autorizado_por IS NOT NULL
		AND json_extract(detalle_json, '$.pago_anotado') = 1 AND json_extract(detalle_json, '$.pagos_posibles[0]') = 1
		AND json_extract(detalle_json, '$.motivos[0]') = 'pago_anotado'`,
		servicio.AccionCobroFacturadoManual); n != 1 {
		t.Errorf("auditorías con autorización y candidatos = %d; quiero 1", n)
	}
}

// RF-80 RNF-10 (T-NUE-101): el margen se lee de cobros_recibidos.json; sin las claves vale el valor por defecto.
func TestConfigCobrosRecibidos_Margen(t *testing.T) {
	for _, c := range []struct {
		json   string
		pb     int64
		fijo   dinero.Centavos
		valido bool
	}{
		{`{"intervalo_s":30}`, 1_000, 50_000, true},
		{`{"intervalo_s":30,"monto_cercano_pb":0,"monto_cercano_centavos":0}`, 0, 0, true},
		{`{"intervalo_s":30,"monto_cercano_pb":10001}`, 0, 0, false},
		{`{"intervalo_s":30,"monto_cercano_centavos":-1}`, 0, 0, false},
	} {
		got, err := servicio.DecodificarConfigCobrosRecibidos([]byte(c.json))
		if (err == nil) != c.valido || (c.valido && (got.MontoCercanoPB != c.pb || got.MontoCercanoCentavos != c.fijo)) {
			t.Errorf("%s: %+v, %v", c.json, got, err)
		}
	}
}
