// RF-38 CP-11 RN-04 HU-17 @PC-3 (T-PC3-07, tanda 2): contrato HTTP de la devolución con Nota de Crédito.
//
//	POST /api/ventas/{id}/devoluciones
//	  tramos[]: {"medio","monto_centavos","comprobante_id"?: int>0, "sin_nota_credito"?: bool}
//	  201: lo de hoy + "notas_credito": [{"id","comprobante_id","monto_centavos","estado":"PendienteCAE"}] ([] si no hay) y,
//	       solo si hace falta, "aviso".
//	  400 datos_invalidos | elegir_comprobante | comprobante_no_corresponde | nota_credito_obligatoria
//	  409 comprobante_pendiente | comprobante_rechazado | nc_pendiente | nc_supera_saldo | corresponde_nota_credito | ...
//
// Pos real con fiscal real (SQLite temporal); las facturas se siembran por SQL (la emisión se prueba en pos/servicio).
// Importes en centavos ($10.000 = 1.000.000).
package http_test

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"path/filepath"
	"strings"
	"testing"

	catsqlite "pos/backend/internal/catalogo/adaptadores/sqlite"
	catservicio "pos/backend/internal/catalogo/servicio"
	contsqlite "pos/backend/internal/contabilidad/adaptadores/sqlite"
	contservicio "pos/backend/internal/contabilidad/servicio"
	fiscalsqlite "pos/backend/internal/fiscal/adaptadores/sqlite"
	fiscalusuarios "pos/backend/internal/fiscal/adaptadores/usuarios"
	fiscaldominio "pos/backend/internal/fiscal/dominio"
	fiscalservicio "pos/backend/internal/fiscal/servicio"
	pagosmanual "pos/backend/internal/pagos/adaptadores/manual"
	pagossqlite "pos/backend/internal/pagos/adaptadores/sqlite"
	pagosusuarios "pos/backend/internal/pagos/adaptadores/usuarios"
	pagosdominio "pos/backend/internal/pagos/dominio"
	pagosservicio "pos/backend/internal/pagos/servicio"
	poscat "pos/backend/internal/pos/adaptadores/catalogo"
	poscont "pos/backend/internal/pos/adaptadores/contabilidad"
	posfiscal "pos/backend/internal/pos/adaptadores/fiscal"
	poshttp "pos/backend/internal/pos/adaptadores/http"
	pospagos "pos/backend/internal/pos/adaptadores/pagos"
	possqlite "pos/backend/internal/pos/adaptadores/sqlite"
	posusuarios "pos/backend/internal/pos/adaptadores/usuarios"
	posservicio "pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/cifrado"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/flags"
	"pos/backend/internal/shared/outbox"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/reloj"
	"pos/backend/internal/shared/servidor"
	"pos/backend/internal/shared/sesion"
	"pos/backend/internal/shared/usuarios"
	"pos/backend/migrations"
)

type apiNC struct {
	*cobroManualAPI
	cuenta1, cuenta2 int64
}

// nuevaAPINC arma el servidor HTTP de pos con la NC cableada a fiscal (sin política de facturación: las ventas no
// publican facturación y los comprobantes se siembran).
func nuevaAPINC(t *testing.T) *apiNC {
	t.Helper()
	b, err := db.Abrir(t.Context(), filepath.Join(t.TempDir(), "pos.db"), migrations.Archivos)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })
	a := &cobroAPI{t: t, base: b}
	logger, err := registro.Nuevo(&a.logBuf, "json", slog.LevelDebug)
	if err != nil {
		t.Fatal(err)
	}
	r := reloj.NuevoFalso(fechaRef)
	acciones := append(append(append(append(catservicio.Acciones(), contservicio.Acciones()...), posservicio.Acciones()...),
		usuarios.Acciones()...), pagosservicio.Acciones()...)
	aud := auditoria.NuevoServicio(r, b, acciones...)
	hash := usuarios.NuevoHasheador(cifrado.ClaveAleatoria(), cifrado.ParametrosArgon2{MemoriaKiB: 64, Pasadas: 1, Hilos: 1})
	usu := usuarios.NuevoServicio(b, r, hash, aud)
	if _, _, err := usu.AsegurarDueno(t.Context()); err != nil {
		t.Fatal(err)
	}
	if err := usu.FijarPINDueno(t.Context(), registro.Secreto(pinHTTPPrueba), cajaPC.ID); err != nil {
		t.Fatal(err)
	}
	a.cat = catservicio.Nuevo(b, catsqlite.NuevoRepositorio(b), r, aud)
	a.cont, err = contservicio.Nuevo(b, contsqlite.NuevoRepositorio(b), contsqlite.NuevoVentas(), r, aud, flags.MasUsados{Cantidad: 16, Dias: 7})
	if err != nil {
		t.Fatal(err)
	}
	ctx := sesion.ConDispositivo(t.Context(), cajaPC)
	if _, err := a.cont.AbrirTurno(ctx, 2_000_000); err != nil {
		t.Fatal(err)
	}
	pagosSvc := pagosservicio.Nuevo(b, pagossqlite.NuevoRepositorio(b), pagosusuarios.Nuevo(usu), r, aud).ConTerminal(pagosmanual.NuevaTerminal())
	if _, err := pagosSvc.CrearCuit(ctx, pagosdominio.DatosCuitMonotributo{CUIT: "20123456786", RazonSocial: "Almacén Don José"},
		registro.Secreto(pinHTTPPrueba)); err != nil {
		t.Fatal(err)
	}
	if _, err := b.Escritor().ExecContext(t.Context(), `UPDATE cuit_monotributo SET punto_venta = 1 WHERE cuit = '20123456786'`); err != nil {
		t.Fatal(err)
	}
	ob := outbox.Nuevo(b, r, logger)
	cif, err := cifrado.NuevoCifrador(cifrado.ClaveAleatoria())
	if err != nil {
		t.Fatal(err)
	}
	pol, err := fiscaldominio.NuevaPolitica("digitales")
	if err != nil {
		t.Fatal(err)
	}
	fiscal := fiscalservicio.Nuevo(b, fiscalsqlite.NuevoRepositorio(b, cif), fiscalusuarios.Nuevo(usu), r, aud).
		ConFacturacionNC(fiscalservicio.NuevoManejadorFacturacion(b, pol, ob, r), ob).
		ConRevisorPagos(pagosSvc)
	contAdapt := poscont.Nuevo(a.cont)
	posSvc := posservicio.NuevoCompleto(b, possqlite.NuevoRepositorio(b), contAdapt, poscat.Nuevo(a.cat), contAdapt, contAdapt,
		posusuarios.Nuevo(usu), ob, r, aud, true, true, "preguntar", "no_imprimir").
		ConPagos(pospagos.Nuevo(pagosSvc)).
		ConNotasCredito(posfiscal.Nuevo(fiscal))
	mux := servidor.NuevoMux("v-prueba", poshttp.Rutas(posSvc, logger, poshttp.ConRefacturable(fiscal)))
	a.h = servidor.ProtegerOrigen(hostPropio, sesion.Exigir(verificador{}, mux, logger), logger)
	m := &cobroManualAPI{cobroAPI: a, pagos: pagosSvc}
	return &apiNC{cobroManualAPI: m, cuenta1: m.crearCuenta("MP uno", true, false, false), cuenta2: m.crearCuenta("MP dos", true, false, false)}
}

type ventaHTTP struct {
	ID    int64
	Items []int64
	Pagos []int64
}

// vender escanea los productos (nombre y precio) y cobra con el JSON de pagos; devuelve venta, ítems y pagos.
func (a *apiNC) vender(productos map[string]int64, orden []string, pagos string) ventaHTTP {
	a.t.Helper()
	for i, nombre := range orden {
		cod := fmt.Sprintf("779600000%02d%02d", len(nombre), i)
		cod += strings.Repeat("0", 13-len(cod))
		a.sembrarProducto(nombre, productos[nombre], cod)
		a.escanear(cod)
	}
	if s, b := a.post("/api/caja/ticket/cobrar", `{"pagos":[`+pagos+`]}`); s != http.StatusOK {
		a.t.Fatalf("cobrar = %d %s", s, b)
	}
	var v ventaHTTP
	if err := a.base.Lector().QueryRowContext(a.t.Context(), `SELECT max(id) FROM venta`).Scan(&v.ID); err != nil {
		a.t.Fatal(err)
	}
	v.Items = a.ids(`SELECT id FROM item_venta WHERE venta_id = ? ORDER BY id`, v.ID)
	v.Pagos = a.ids(`SELECT id FROM pago WHERE venta_id = ? ORDER BY id`, v.ID)
	return v
}

func (a *apiNC) ids(q string, args ...any) []int64 {
	a.t.Helper()
	filas, err := a.base.Lector().QueryContext(a.t.Context(), q, args...)
	if err != nil {
		a.t.Fatal(err)
	}
	defer filas.Close()
	var out []int64
	for filas.Next() {
		var id int64
		if err := filas.Scan(&id); err != nil {
			a.t.Fatal(err)
		}
		out = append(out, id)
	}
	return out
}

// factura siembra la Factura C del pago (pago 0 = la C de la venta) en el estado dado, con número y CAE si corresponde.
func (a *apiNC) factura(venta, pago int64, monto int64, estado string, numero int64) int64 {
	a.t.Helper()
	f := db.Fecha(fechaRef)
	var pagoArg any
	if pago != 0 {
		pagoArg = pago
	}
	r, err := a.base.Escritor().ExecContext(a.t.Context(), `INSERT INTO comprobante_fiscal (venta_id, pago_id, cuit, punto_venta, tipo_cbte, doc_tipo, doc_nro,
		condicion_iva_receptor, monto_centavos, estado, intentos, created_at, updated_at) VALUES (?, ?, '20123456786', 1, 11, 99, '0', 5, ?, 'PendienteCAE', 0, ?, ?)`,
		venta, pagoArg, monto, f, f)
	if err != nil {
		a.t.Fatal(err)
	}
	id, _ := r.LastInsertId()
	switch estado {
	case "FacturadaCAE":
		for _, q := range []string{
			fmt.Sprintf(`UPDATE comprobante_fiscal SET numero = %d, fecha_cbte = '2026-12-01' WHERE id = %d`, numero, id),
			fmt.Sprintf(`UPDATE comprobante_fiscal SET estado = 'FacturadaCAE', cae = '70123456789012', cae_vto = '2026-12-11' WHERE id = %d`, id),
		} {
			if _, err := a.base.Escritor().ExecContext(a.t.Context(), q); err != nil {
				a.t.Fatal(err)
			}
		}
	case "RechazadaARCA":
		if _, err := a.base.Escritor().ExecContext(a.t.Context(), `UPDATE comprobante_fiscal SET estado = 'RechazadaARCA' WHERE id = ?`, id); err != nil {
			a.t.Fatal(err)
		}
	}
	return id
}

func (a *apiNC) devolver(venta int64, total bool, items []int64, tramos string) (int, []byte) {
	a.t.Helper()
	var its []string
	for _, id := range items {
		its = append(its, fmt.Sprintf(`{"item_id":%d,"cantidad_milesimas":1000}`, id))
	}
	cuerpo := fmt.Sprintf(`{"clave_solicitud":"%s","motivo":"Producto vencido","total":%v,"items":[%s],"tramos":[%s],"pin":"%s"}`, rand.Text(), total, strings.Join(its, ","), tramos, pinHTTPPrueba)
	return a.post(fmt.Sprintf("/api/ventas/%d/devoluciones", venta), cuerpo)
}

type devolucionNCJSON struct {
	NotasCredito []struct {
		ID            int64  `json:"id"`
		ComprobanteID int64  `json:"comprobante_id"`
		MontoCentavos int64  `json:"monto_centavos"`
		Estado        string `json:"estado"`
	} `json:"notas_credito"`
	Aviso string `json:"aviso"`
}

func (a *apiNC) quiereError(s int, b []byte, status int, codigo, mensaje string) {
	a.t.Helper()
	if s != status || a.codigoErr(b) != codigo {
		a.t.Fatalf("respuesta = %d %s; quiero %d %s", s, b, status, codigo)
	}
	var env struct {
		Error struct {
			Mensaje string `json:"mensaje"`
		} `json:"error"`
	}
	_ = json.Unmarshal(b, &env) // el cuerpo es JSON: las comillas del mensaje viajan escapadas
	if mensaje != "" && !strings.Contains(string(b), mensaje) && !strings.Contains(env.Error.Mensaje, mensaje) {
		a.t.Errorf("mensaje: %s; quiero %q", b, mensaje)
	}
}

func tramoNC(medio string, monto int64, extra string) string {
	return fmt.Sprintf(`{"medio":"%s","monto_centavos":%d%s}`, medio, monto, extra)
}

// RF-38 CP-11: respuesta 201 con notas_credito, y el bloqueo nc_pendiente de la devolución siguiente.
func TestHTTPDevolucionNC_Respuesta(t *testing.T) {
	a := nuevaAPINC(t)
	v := a.vender(map[string]int64{"Queso": 300_000, "Jamón": 700_000}, []string{"Queso", "Jamón"},
		`{"medio":"TRANSFERENCIA","monto_centavos":1000000,"cuenta_cobro_id":`+strconvI(a.cuenta1)+`}`)
	f := a.factura(v.ID, v.Pagos[0], 1_000_000, "FacturadaCAE", 1)

	s, b := a.devolver(v.ID, false, v.Items[:1], tramoNC("TRANSFERENCIA", 300_000, fmt.Sprintf(`,"comprobante_id":%d,"sin_nota_credito":false`, f)))
	if s != http.StatusCreated {
		t.Fatalf("devolver = %d %s; quiero 201", s, b)
	}
	var r devolucionNCJSON
	if err := json.Unmarshal(b, &r); err != nil {
		t.Fatal(err)
	}
	if len(r.NotasCredito) != 1 || r.NotasCredito[0].ID == 0 || r.NotasCredito[0].ComprobanteID != f ||
		r.NotasCredito[0].MontoCentavos != 300_000 || r.NotasCredito[0].Estado != "PendienteCAE" || r.Aviso != "" {
		t.Fatalf("respuesta = %s; quiero una NC PendienteCAE de $3.000 contra la factura %d y sin aviso", b, f)
	}
	if reCampoDecimal.Match(b) {
		t.Errorf("la respuesta tiene decimales: %s", b)
	}
	s, b = a.devolver(v.ID, false, v.Items[1:], "")
	a.quiereError(s, b, http.StatusConflict, "nc_pendiente", "La nota de crédito anterior de esta venta todavía espera el CAE. Probá de nuevo en un rato.")
}

// RF-38: sin factura (efectivo sin C) no hay NC: notas_credito es [] y no hay aviso.
func TestHTTPDevolucionNC_SinFactura(t *testing.T) {
	a := nuevaAPINC(t)
	v := a.vender(map[string]int64{"Queso": 300_000, "Jamón": 700_000}, []string{"Queso", "Jamón"},
		`{"medio":"EFECTIVO","monto_centavos":1000000,"efectivo_recibido_centavos":1000000}`)
	s, b := a.devolver(v.ID, false, v.Items[:1], "")
	if s != http.StatusCreated || !strings.Contains(string(b), `"notas_credito":[]`) || strings.Contains(string(b), `"aviso":"`) {
		t.Fatalf("devolver = %d %s; quiero 201 con notas_credito [] y sin aviso", s, b)
	}
}

// RF-38 7.4 decisión 5: factura PendienteCAE o RechazadaARCA bloquea la devolución con 409.
func TestHTTPDevolucionNC_Bloqueos(t *testing.T) {
	a := nuevaAPINC(t)
	v1 := a.vender(map[string]int64{"Queso": 300_000, "Jamón": 700_000}, []string{"Queso", "Jamón"},
		`{"medio":"TRANSFERENCIA","monto_centavos":1000000,"cuenta_cobro_id":`+strconvI(a.cuenta1)+`}`)
	a.factura(v1.ID, v1.Pagos[0], 1_000_000, "PendienteCAE", 0)
	s, b := a.devolver(v1.ID, true, nil, "")
	a.quiereError(s, b, http.StatusConflict, "comprobante_pendiente", "Esta venta tiene una factura esperando el CAE de ARCA. Probá de nuevo cuando esté autorizada.")

	v2 := a.vender(map[string]int64{"Aceite": 500_000}, []string{"Aceite"},
		`{"medio":"TRANSFERENCIA","monto_centavos":500000,"cuenta_cobro_id":`+strconvI(a.cuenta1)+`}`)
	a.factura(v2.ID, v2.Pagos[0], 500_000, "RechazadaARCA", 0)
	s, b = a.devolver(v2.ID, true, nil, "")
	a.quiereError(s, b, http.StatusConflict, "comprobante_rechazado", "Esta venta tiene un comprobante rechazado por ARCA. Hay que resolverlo antes de devolver.")
}

// RF-38 E4/V2: elegir factura cuando hay más de un pago del medio, sin_nota_credito acotado y topes; todo con su código.
func TestHTTPDevolucionNC_ElegirYTopes(t *testing.T) {
	a := nuevaAPINC(t)
	otra := a.vender(map[string]int64{"Sal": 100_000}, []string{"Sal"}, `{"medio":"TRANSFERENCIA","monto_centavos":100000,"cuenta_cobro_id":`+strconvI(a.cuenta1)+`}`)
	fOtra := a.factura(otra.ID, otra.Pagos[0], 100_000, "FacturadaCAE", 1)

	v := a.vender(map[string]int64{"Aceite": 600_000, "Yerba": 400_000}, []string{"Aceite", "Yerba"},
		`{"medio":"TRANSFERENCIA","monto_centavos":600000,"cuenta_cobro_id":`+strconvI(a.cuenta1)+`},`+
			`{"medio":"TRANSFERENCIA","monto_centavos":400000,"cuenta_cobro_id":`+strconvI(a.cuenta2)+`}`)
	f1 := a.factura(v.ID, v.Pagos[0], 600_000, "FacturadaCAE", 2)
	f2 := a.factura(v.ID, v.Pagos[1], 400_000, "FacturadaCAE", 3)
	aceite := v.Items[:1]

	s, b := a.devolver(v.ID, false, aceite, tramoNC("TRANSFERENCIA", 600_000, ""))
	a.quiereError(s, b, http.StatusBadRequest, "elegir_comprobante",
		`Esta venta tiene más de un pago con transferencia. Elegí la factura del pago que devolvés, o marcá "Sin nota de crédito" si ese pago no se facturó.`)
	s, b = a.devolver(v.ID, false, aceite, tramoNC("TRANSFERENCIA", 600_000, fmt.Sprintf(`,"comprobante_id":%d,"sin_nota_credito":true`, f1)))
	a.quiereError(s, b, http.StatusBadRequest, "datos_invalidos", "")
	for _, malo := range []string{`,"comprobante_id":0`, `,"comprobante_id":-4`} {
		s, b = a.devolver(v.ID, false, aceite, tramoNC("TRANSFERENCIA", 600_000, malo))
		a.quiereError(s, b, http.StatusBadRequest, "datos_invalidos", "")
	}
	s, b = a.devolver(v.ID, false, aceite, tramoNC("TRANSFERENCIA", 600_000, fmt.Sprintf(`,"comprobante_id":%d`, fOtra)))
	a.quiereError(s, b, http.StatusBadRequest, "comprobante_no_corresponde", "Esa factura no corresponde a la devolución de transferencia.")
	s, b = a.devolver(v.ID, false, aceite, tramoNC("TRANSFERENCIA", 600_000, `,"sin_nota_credito":true`))
	a.quiereError(s, b, http.StatusBadRequest, "nota_credito_obligatoria", "Todos los pagos con transferencia tienen factura. Elegí cuál anula la devolución.")
	s, b = a.devolver(v.ID, false, aceite, tramoNC("TRANSFERENCIA", 600_000, fmt.Sprintf(`,"comprobante_id":%d`, f2)))
	a.quiereError(s, b, http.StatusConflict, "nc_supera_saldo", "Esa factura admite hasta $4.000 de nota de crédito. Elegí otra o devolvé menos.")
	if n := a.contar(`SELECT count(*) FROM devolucion`); n != 0 {
		t.Errorf("devoluciones = %d; los rechazos no escriben nada", n)
	}

	// Total: una NC por factura, por su saldo; se ignoran comprobante_id y sin_nota_credito.
	s, b = a.devolver(v.ID, true, nil, "")
	if s != http.StatusCreated {
		t.Fatalf("devolución total = %d %s", s, b)
	}
	var r devolucionNCJSON
	if err := json.Unmarshal(b, &r); err != nil {
		t.Fatal(err)
	}
	if len(r.NotasCredito) != 2 || r.NotasCredito[0].ComprobanteID != f1 || r.NotasCredito[0].MontoCentavos != 600_000 ||
		r.NotasCredito[1].ComprobanteID != f2 || r.NotasCredito[1].MontoCentavos != 400_000 {
		t.Errorf("notas_credito = %+v; quiero $6.000 contra %d y $4.000 contra %d", r.NotasCredito, f1, f2)
	}
}

func (a *apiNC) contar(q string, args ...any) int {
	a.t.Helper()
	var n int
	if err := a.base.Lector().QueryRowContext(a.t.Context(), q, args...).Scan(&n); err != nil {
		a.t.Fatal(err)
	}
	return n
}
