// RF-10 RN-01 RF-77 RF-86 CP-47 @PC-3 HU-08 (T-PC3-04): POST /api/clientes/{id}/pagos con medio digital en modo Manual
// (Transferencia, QR o Tarjeta) bajo servidor.ProtegerOrigen y sesion.Exigir. Importes en centavos ($5.000 = 500.000).
//
//	Entrada: {"monto_centavos":int,"medio"?:"EFECTIVO"|"TRANSFERENCIA"|"QR"|"TARJETA","cuenta_cobro_id"?:int,
//	          "marca_tarjeta"?,"cuotas"?,"lote"?,"cupon"?}  (sin medio = EFECTIVO)
//	201: {cliente, movimiento, pago{medio, cuenta_cobro_id, aprobado_manual, ...}, ...}; 400 datos_invalidos; 409 cupon_repetido
package http_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"path/filepath"
	"strings"
	"testing"

	"pos/backend/internal/contabilidad/adaptadores/falso"
	contabilidadhttp "pos/backend/internal/contabilidad/adaptadores/http"
	"pos/backend/internal/contabilidad/adaptadores/sqlite"
	contabilidaddominio "pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/contabilidad/servicio"
	fiscaldominio "pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/flags"
	"pos/backend/internal/shared/outbox"
	"pos/backend/internal/shared/reloj"
	"pos/backend/internal/shared/servidor"
	"pos/backend/internal/shared/sesion"
	"pos/backend/internal/shared/usuarios"
	"pos/backend/migrations"
)

type apiDigital struct {
	rel *reloj.Falso
	*api
	svc     *servicio.Servicio
	cuenta  int64
	cliente int64
}

func nuevaAPIDigital(t *testing.T) *apiDigital {
	t.Helper()
	return nuevaAPIDigitalConTope(t, 1_000_000_000) // T-PC3-12: tope alto ($10.000.000) que no estorba
}

// nuevaAPIDigitalConTope cablea el receptor del cobro de cuenta (T-PC3-12) con el tope dado (centavos; 0 = apagado).
func nuevaAPIDigitalConTope(t *testing.T, tope int64) *apiDigital {
	t.Helper()
	b, err := db.Abrir(t.Context(), filepath.Join(t.TempDir(), "pos.db"), migrations.Archivos)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })
	r := reloj.NuevoFalso(apertura)
	aud := auditoria.NuevoServicio(r, b, servicio.Acciones()...)
	svc, err := servicio.NuevoConFlags(b, sqlite.NuevoRepositorio(b), falso.NuevoVentas(), r, aud, flags.MasUsados{Cantidad: 16, Dias: 7}, true)
	if err != nil {
		t.Fatal(err)
	}
	svc.ConOutbox(outbox.Nuevo(b, r, slog.New(slog.NewTextHandler(io.Discard, nil))))
	svc.ConReceptorCC(func() dinero.Centavos { return dinero.Centavos(tope) }, fiscaldominio.ExigeIdentificacion,
		func(ctx context.Context, q db.Ejecutor, r contabilidaddominio.ReceptorCC) error {
			err := fiscaldominio.ValidarReceptor(fiscaldominio.Receptor{DocTipo: r.DocTipo, DocNro: r.DocNro, CondicionIVA: r.CondicionIVA}, nil)
			if forma, ok := errors.AsType[*fiscaldominio.ErrReceptor](err); ok {
				return contabilidaddominio.DatosInvalidos(forma.Mensaje)
			}
			return err
		})
	u, _, err := usuarios.NuevoServicio(b, r, nil, aud).AsegurarDueno(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := b.Escritor().ExecContext(t.Context(), "UPDATE usuario SET pin_hash = '$argon2id$prueba' WHERE id = ?", u.ID); err != nil {
		t.Fatal(err)
	}
	// «Hacer factura por este pago» (ADR 0096): el CUIT de prueba está listo para facturar.
	svc.ConCuitsFactura(func(context.Context, db.Ejecutor) ([]string, error) { return []string{"27123456780"}, nil })
	mux := servidor.NuevoMux("v-prueba", contabilidadhttp.Rutas(svc, nil))
	h := servidor.ProtegerOrigen(hostPropio, sesion.Exigir(verificador{}, mux, nil), nil)
	a := &apiDigital{svc: svc, rel: r, api: &api{t: t, h: h, base: b, ventas: falso.NuevoVentas(), dueno: u.ID}}
	a.post("/api/caja/turno/apertura", `{"fondo_fijo_centavos":2000000}`).quiere(t, http.StatusCreated)

	f := db.Fecha(apertura)
	exec := func(q string, args ...any) int64 {
		t.Helper()
		res, err := b.Escritor().ExecContext(t.Context(), q, args...)
		if err != nil {
			t.Fatalf("%s: %v", q, err)
		}
		id, _ := res.LastInsertId()
		return id
	}
	exec(`INSERT INTO cuit_monotributo (cuit, razon_social, activo, created_at, updated_at) VALUES ('27123456780', 'Almacén B', 1, ?, ?)`, f, f)
	a.cuenta = exec(`INSERT INTO cuenta_cobro (cuit, tipo, nombre, admite_transferencia, admite_qr, admite_tarjeta, created_at, updated_at)
		VALUES ('27123456780', 'MANUAL', 'Caja B', 1, 1, 1, ?, ?)`, f, f)
	rCli := a.post("/api/clientes", `{"nombre":"Juan Pérez","limite_centavos":10000000}`).quiere(t, http.StatusCreated)
	var cli struct {
		Cliente struct {
			ID int64 `json:"id"`
		} `json:"cliente"`
	}
	_ = json.Unmarshal(rCli.cuerpo, &cli)
	a.cliente = cli.Cliente.ID
	var turno int64
	if err := b.Lector().QueryRowContext(t.Context(), `SELECT id FROM caja_turno WHERE estado = 'ABIERTO'`).Scan(&turno); err != nil {
		t.Fatal(err)
	}
	exec(`INSERT INTO movimiento_cc (cliente_id, turno_id, usuario_id, tipo, monto_centavos, facturado, fecha_hora, created_at)
		VALUES (?, ?, ?, 'CARGO', 800000, 0, ?, ?)`, a.cliente, turno, u.ID, f, f)
	return a
}

func (a *apiDigital) pagos() string { return fmt.Sprintf("/api/clientes/%d/pagos", a.cliente) }

func (a *apiDigital) contar(q string, args ...any) int {
	a.t.Helper()
	var n int
	if err := a.base.Lector().QueryRowContext(a.t.Context(), q, args...).Scan(&n); err != nil {
		a.t.Fatal(err)
	}
	return n
}

// CP-47: QR Manual de $5.000 sobre un cargo de $8.000: pago manual con la cuenta, imputación facturable y un solo evento.
func TestHTTP_CobroCC_QRManual_CP47(t *testing.T) {
	a := nuevaAPIDigital(t)
	r := a.post(a.pagos(), fmt.Sprintf(`{"clave_solicitud":"k-test","monto_centavos":500000,"medio":"QR","cuenta_cobro_id":%d}`, a.cuenta)).quiere(t, http.StatusCreated)
	if conDecimalesHTTP.Match(r.cuerpo) {
		t.Errorf("respuesta con decimales: %s", r.cuerpo)
	}
	var resp struct {
		Pago struct {
			Medio          string `json:"medio"`
			CuentaCobroID  *int64 `json:"cuenta_cobro_id"`
			AprobadoManual bool   `json:"aprobado_manual"`
			MontoCentavos  int64  `json:"monto_centavos"`
			VueltoCentavos int64  `json:"vuelto_centavos"`
		} `json:"pago"`
		SaldoActualCentavos int64 `json:"saldo_actual_centavos"`
	}
	if err := json.Unmarshal(r.cuerpo, &resp); err != nil {
		t.Fatal(err)
	}
	p := resp.Pago
	if p.Medio != "QR" || p.CuentaCobroID == nil || *p.CuentaCobroID != a.cuenta || !p.AprobadoManual || p.MontoCentavos != 500_000 ||
		p.VueltoCentavos != 0 || resp.SaldoActualCentavos != 300_000 {
		t.Errorf("respuesta = %+v saldo %d; quiero QR manual de la cuenta, 500000, sin vuelto, saldo 300000", p, resp.SaldoActualCentavos)
	}
	if n := a.contar(`SELECT count(*) FROM imputacion_cc WHERE monto_centavos = 500000 AND facturable = 1`); n != 1 {
		t.Errorf("imputaciones facturables = %d; quiero 1", n)
	}
	if n := a.contar(`SELECT count(*) FROM outbox WHERE evento = 'CobroCCFacturacionPedida'`); n != 1 {
		t.Errorf("CobroCCFacturacionPedida = %d; quiero 1", n)
	}
	if n := a.contar(`SELECT count(*) FROM log_auditoria WHERE accion = 'COBRO_DIGITAL_MANUAL'`); n != 1 {
		t.Errorf("COBRO_DIGITAL_MANUAL = %d; quiero 1", n)
	}
}

// Sin medio sigue siendo efectivo: no factura, no publica evento.
func TestHTTP_CobroCC_SinMedioEsEfectivo(t *testing.T) {
	a := nuevaAPIDigital(t)
	a.post(a.pagos(), `{"clave_solicitud":"k-test","monto_centavos":500000}`).quiere(t, http.StatusCreated)
	if n := a.contar(`SELECT count(*) FROM pago WHERE movimiento_cc_id IS NOT NULL AND medio = 'EFECTIVO'`); n != 1 {
		t.Errorf("pagos en efectivo = %d; quiero 1", n)
	}
	if n := a.contar(`SELECT count(*) FROM outbox WHERE evento = 'CobroCCFacturacionPedida'`); n != 0 {
		t.Errorf("eventos = %d; quiero 0", n)
	}
}

// RF-77: tarjeta Manual completa (sin recargo) y el mismo lote y cupón vuelve 409 cupon_repetido.
func TestHTTP_CobroCC_TarjetaManual(t *testing.T) {
	a := nuevaAPIDigital(t)
	cuerpo := fmt.Sprintf(`{"clave_solicitud":"k-test","monto_centavos":300000,"medio":"TARJETA","cuenta_cobro_id":%d,"marca_tarjeta":"VISA","cuotas":3,"lote":"0012","cupon":"000345"}`, a.cuenta)
	a.post(a.pagos(), cuerpo).quiere(t, http.StatusCreated)
	if n := a.contar(`SELECT count(*) FROM pago WHERE medio = 'TARJETA' AND monto_centavos = 300000 AND cuotas = 3`); n != 1 {
		t.Errorf("pago de tarjeta = %d; quiero 1 por 300000 sin recargo", n)
	}
	if cod := a.post(a.pagos(), strings.Replace(cuerpo, "k-test", "k-otro", 1)).quiere(t, http.StatusConflict).codigoError(t); cod != "cupon_repetido" {
		t.Errorf("código = %s; quiero cupon_repetido", cod)
	}
}

// Datos inválidos: 400 y nada escrito (digital sin cuenta, cuenta inexistente, medio desconocido, tarjeta incompleta).
func TestHTTP_CobroCC_DigitalInvalido(t *testing.T) {
	a := nuevaAPIDigital(t)
	malos := []string{
		`{"clave_solicitud":"k-test","monto_centavos":500000,"medio":"QR"}`,
		`{"clave_solicitud":"k-test","monto_centavos":500000,"medio":"QR","cuenta_cobro_id":9999}`,
		`{"clave_solicitud":"k-test","monto_centavos":500000,"medio":"CHEQUE","cuenta_cobro_id":1}`,
		fmt.Sprintf(`{"clave_solicitud":"k-test","monto_centavos":500000,"medio":"TARJETA","cuenta_cobro_id":%d,"marca_tarjeta":"VISA"}`, a.cuenta),
		fmt.Sprintf(`{"clave_solicitud":"k-test","monto_centavos":500000,"medio":"EFECTIVO","cuenta_cobro_id":%d}`, a.cuenta),
	}
	for _, c := range malos {
		if cod := a.post(a.pagos(), c).quiere(t, http.StatusBadRequest).codigoError(t); cod != "datos_invalidos" {
			t.Errorf("%s = %s; quiero datos_invalidos", c, cod)
		}
	}
	if n := a.contar(`SELECT count(*) FROM pago WHERE movimiento_cc_id IS NOT NULL`); n != 0 {
		t.Errorf("pagos = %d; quiero 0", n)
	}
}
