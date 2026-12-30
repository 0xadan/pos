// RF-54 RN-16 CP-28 @PC-3 (T-PC3-05, ronda 2): el JSON de POST /api/caja/ticket/cobrar con `rubros_confirmados` (ids de
// cuenta), `rubros_confirmados_c` (CUIT de la C) y el `confirmo_rubro` viejo, que vale solo para las cuentas de los tramos.
package http_test

import (
	"context"
	"net/http"
	"strconv"
	"testing"
	"time"

	"pos/backend/internal/pos/dominio"
	posservicio "pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

// cuentasDeTabla es un puerto Pagos mínimo que lee las cuentas de la tabla cuenta_cobro (sin terminal de tarjeta).
type cuentasDeTabla struct{}

func (cuentasDeTabla) ObtenerCuenta(ctx context.Context, q db.Ejecutor, id int64) (dominio.CuentaCobro, bool, error) {
	c := dominio.CuentaCobro{ID: id, Activo: true}
	err := q.QueryRowContext(ctx, `SELECT cuit, tipo, nombre, admite_transferencia, admite_qr, admite_tarjeta FROM cuenta_cobro WHERE id = ?`, id).
		Scan(&c.CUIT, &c.Tipo, &c.Nombre, &c.AdmiteTransferencia, &c.AdmiteQR, &c.AdmiteTarjeta)
	return c, err == nil, nil
}

func (cuentasDeTabla) CobrarTarjeta(context.Context, posservicio.PedidoTerminalTarjeta) (posservicio.RespuestaTerminalTarjeta, error) {
	return posservicio.RespuestaTerminalTarjeta{}, nil
}

func (cuentasDeTabla) TransferenciasParecidas(context.Context, db.Ejecutor, int64, dinero.Centavos, time.Time, bool) ([]dominio.TransferenciaParecida, error) {
	return nil, nil
}

func (cuentasDeTabla) EsperaEleccion(context.Context, db.Ejecutor, string) (bool, error) {
	return false, nil
}

func TestHTTPCobrar_Ronda2_RubrosConfirmados(t *testing.T) {
	pagoA := func(cuenta int64) string {
		return `"pagos":[{"medio":"TRANSFERENCIA","monto_centavos":250000,"cuenta_cobro_id":` + strconv.FormatInt(cuenta, 10) + `}]`
	}
	t.Run("cuenta sin el rubro: 409 y con rubros_confirmados abre", func(t *testing.T) {
		a, cuentaA, _ := aptitudBase(t, 1_000_000_000, &fiscalAptitud{})
		if st, b := a.post("/api/caja/ticket/cobrar", `{`+pagoA(cuentaA)+`}`); st != http.StatusConflict || a.codigoErr(b) != "rubro_no_habilitado" {
			t.Fatalf("sin confirmar = %d %s; quiero 409 rubro_no_habilitado", st, b)
		}
		if st, b := a.post("/api/caja/ticket/cobrar", `{`+pagoA(cuentaA)+`,"rubros_confirmados":[`+strconv.FormatInt(cuentaA+99, 10)+`]}`); st != http.StatusConflict {
			t.Fatalf("confirmando otra cuenta = %d %s; quiero 409", st, b)
		}
		if st, b := a.post("/api/caja/ticket/cobrar", `{`+pagoA(cuentaA)+`,"rubros_confirmados":[`+strconv.FormatInt(cuentaA, 10)+`]}`); st != http.StatusOK {
			t.Fatalf("confirmando la cuenta = %d %s; quiero 200", st, b)
		}
	})
	t.Run("confirmo_rubro viejo vale para las cuentas de los tramos", func(t *testing.T) {
		a, cuentaA, _ := aptitudBase(t, 1_000_000_000, &fiscalAptitud{})
		if st, b := a.post("/api/caja/ticket/cobrar", `{`+pagoA(cuentaA)+`,"confirmo_rubro":true}`); st != http.StatusOK {
			t.Fatalf("confirmo_rubro = %d %s; quiero 200", st, b)
		}
	})
	t.Run("la C: confirmo_rubro no alcanza, rubros_confirmados_c sí", func(t *testing.T) {
		a, _, _ := aptitudBase(t, 1_000_000_000, &fiscalAptitud{})
		if st, b := a.put("/api/caja/ticket/factura", `{"facturar":true}`); st != http.StatusOK {
			t.Fatalf("PUT factura = %d %s", st, b)
		}
		base := `"pagos":[{"medio":"EFECTIVO","monto_centavos":250000,"efectivo_recibido_centavos":250000}],"cuit_factura":"` + cuitFacA + `"`
		if st, b := a.post("/api/caja/ticket/cobrar", `{`+base+`}`); st != http.StatusConflict || a.codigoErr(b) != "rubro_no_habilitado_c" {
			t.Fatalf("sin confirmar = %d %s; quiero 409 rubro_no_habilitado_c", st, b)
		}
		if st, b := a.post("/api/caja/ticket/cobrar", `{`+base+`,"confirmo_rubro":true}`); st != http.StatusConflict || a.codigoErr(b) != "rubro_no_habilitado_c" {
			t.Fatalf("confirmo_rubro viejo = %d %s; quiero 409 rubro_no_habilitado_c (nunca vale para la C)", st, b)
		}
		if st, b := a.post("/api/caja/ticket/cobrar", `{`+base+`,"rubros_confirmados_c":["`+cuitFacA+`"]}`); st != http.StatusOK {
			t.Fatalf("rubros_confirmados_c = %d %s; quiero 200", st, b)
		}
	})
}
