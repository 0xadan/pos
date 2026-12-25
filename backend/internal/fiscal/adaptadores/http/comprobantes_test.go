// RF-55 RN-13 11.1 @PC-3 (T-PC3-06): API de comprobantes de una venta y de su entrega.
//
// Contrato fijado (JSON; fechas AAAA-MM-DD; errores {"error":{"codigo","mensaje"}}; sesión y origen propio):
//
//	GET /api/fiscal/comprobantes?venta_id=N -> 200 [ {id, tipo_cbte, punto_venta, numero|null, fecha_cbte|null,
//	      monto_centavos, estado, cae|null, cae_vto|null, entrega|null, cuit, razon_social, url_qr|null} ]
//	      en orden de id; [] sin comprobantes; NUNCA doc_nro ni doc_tipo (dato del receptor); url_qr solo con CAE.
//	      400 datos_invalidos si falta venta_id o no es un entero positivo.
//	PUT /api/fiscal/comprobantes/{id}/entrega {"entrega":"DIGITAL"|"RECHAZADO"} -> 200 el comprobante (mismo JSON)
//	      sobrescribe lo anterior (IMPRESO -> DIGITAL); sin auditoría (no está en RN-21).
//	      400 entrega_invalida (IMPRESO por API, vacía, desconocida o JSON roto), 404 no_existe,
//	      409 sin_cae "Esa factura todavía no tiene CAE."
//	fiscal/servicio: ComprobantesDeVenta(ctx, ventaID) y RegistrarEntrega(ctx, id, dominio.Entrega) detrás de las rutas.
package http_test

import (
	"encoding/base64"
	"encoding/json"
	"strings"
	"testing"

	"pos/backend/internal/fiscal/fiscaltest"
)

type comprobanteJSON struct {
	ID            int64   `json:"id"`
	TipoCbte      int     `json:"tipo_cbte"`
	PuntoVenta    int     `json:"punto_venta"`
	Numero        *int64  `json:"numero"`
	FechaCbte     *string `json:"fecha_cbte"`
	MontoCentavos int64   `json:"monto_centavos"`
	Estado        string  `json:"estado"`
	CAE           *string `json:"cae"`
	CAEVto        *string `json:"cae_vto"`
	Entrega       *string `json:"entrega"`
	CUIT          string  `json:"cuit"`
	RazonSocial   string  `json:"razon_social"`
	URLQR         *string `json:"url_qr"`
}

func (a *api) comprobanteBase(dni int64) (comprobante, venta int64) {
	a.Sembrar(fiscaltest.CuitA, true)
	a.PuntoVenta(fiscaltest.CuitA, 2)
	d := fiscaltest.DatosComprobante{Monto: 495000}
	if dni != 0 {
		d.DocTipo, d.DocNro = 96, dni
	}
	id := a.NuevoComprobante(fiscaltest.CuitA, d)
	if err := a.Base.Lector().QueryRowContext(a.T.Context(), `SELECT venta_id FROM comprobante_fiscal WHERE id = ?`, id).Scan(&venta); err != nil {
		a.T.Fatal(err)
	}
	return id, venta
}

// facturar lleva un PendienteCAE a FacturadaCAE como lo hace la emisión: primero el número, después el CAE.
func (a *api) facturar(id, numero int64) {
	a.T.Helper()
	a.SQL(`UPDATE comprobante_fiscal SET numero = ?, fecha_cbte = '2026-12-05' WHERE id = ?`, numero, id)
	a.SQL(`UPDATE comprobante_fiscal SET estado = 'FacturadaCAE', cae = '70123456789012', cae_vto = '2026-12-15' WHERE id = ?`, id)
}

// otroPendiente agrega un segundo comprobante PendienteCAE (otro pago) a la misma venta.
func (a *api) otroPendiente(venta int64) int64 {
	a.T.Helper()
	a.SQL(`INSERT INTO pago (venta_id, turno_id, medio, monto_centavos, created_at)
		SELECT venta_id, turno_id, 'TRANSFERENCIA', 100000, created_at FROM pago WHERE venta_id = ? LIMIT 1`, venta)
	a.SQL(`INSERT INTO comprobante_fiscal (venta_id, pago_id, cuit, punto_venta, tipo_cbte, doc_tipo, doc_nro,
		condicion_iva_receptor, monto_centavos, estado, intentos, created_at, updated_at)
		SELECT venta_id, (SELECT max(id) FROM pago), cuit, punto_venta, 11, 99, '0', 5, 100000, 'PendienteCAE', 0, created_at, updated_at
		FROM comprobante_fiscal WHERE venta_id = ? ORDER BY id LIMIT 1`, venta)
	var id int64
	if err := a.Base.Lector().QueryRowContext(a.T.Context(), `SELECT max(id) FROM comprobante_fiscal`).Scan(&id); err != nil {
		a.T.Fatal(err)
	}
	return id
}

func decodificarLista(t *testing.T, r respuesta) []comprobanteJSON {
	t.Helper()
	var out []comprobanteJSON
	if err := json.Unmarshal(r.cuerpo, &out); err != nil {
		t.Fatalf("la respuesta no es un arreglo de comprobantes: %s (%v)", r.cuerpo, err)
	}
	return out
}

// RF-55 11.1: lista los comprobantes de la venta, sin el documento del receptor.
func TestAPIComprobantes_Listar(t *testing.T) {
	a := nuevaAPI(t)
	id1, venta := a.comprobanteBase(30123456)
	a.facturar(id1, 123)
	id2 := a.otroPendiente(venta)

	r := a.get("/api/fiscal/comprobantes?venta_id="+itoa(venta)).quiere(t, 200)
	for _, prohibido := range []string{"doc_nro", "doc_tipo", "30123456"} {
		if strings.Contains(string(r.cuerpo), prohibido) {
			t.Errorf("la respuesta no tiene que exponer %q (dato del receptor): %s", prohibido, r.cuerpo)
		}
	}
	lista := decodificarLista(t, r)
	if len(lista) != 2 || lista[0].ID != id1 || lista[1].ID != id2 {
		t.Fatalf("comprobantes = %+v; quiero [%d %d] en orden de id", lista, id1, id2)
	}
	f := lista[0]
	if f.TipoCbte != 11 || f.PuntoVenta != 2 || f.Numero == nil || *f.Numero != 123 || f.MontoCentavos != 495000 ||
		f.Estado != "FacturadaCAE" || f.CAE == nil || *f.CAE != "70123456789012" || f.CAEVto == nil || *f.CAEVto != "2026-12-15" ||
		f.FechaCbte == nil || *f.FechaCbte != "2026-12-05" || f.Entrega != nil || f.CUIT != fiscaltest.CuitA || f.RazonSocial != "Almacén de prueba" {
		t.Errorf("factura con CAE = %+v", f)
	}
	if f.URLQR == nil || !strings.HasPrefix(*f.URLQR, "https://www.arca.gob.ar/fe/qr/?p=") {
		t.Fatalf("url_qr = %v; quiero la URL de ARCA", f.URLQR)
	}
	b, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(*f.URLQR, "https://www.arca.gob.ar/fe/qr/?p="))
	if err != nil || !strings.Contains(string(b), `"nroCmp":123`) || !strings.Contains(string(b), `"importe":4950.00`) {
		t.Errorf("JSON del QR = %s (%v)", b, err)
	}
	p := lista[1]
	if p.Estado != "PendienteCAE" || p.CAE != nil || p.CAEVto != nil || p.URLQR != nil || p.Numero != nil || p.Entrega != nil || p.MontoCentavos != 100000 {
		t.Errorf("pendiente = %+v; sin CAE, sin número, sin url_qr", p)
	}
}

func itoa(n int64) string { b, _ := json.Marshal(n); return string(b) }

// RF-55: venta sin comprobantes -> []; venta_id mal formado -> 400; sin sesión -> 401.
func TestAPIComprobantes_ListarBordes(t *testing.T) {
	a := nuevaAPI(t)
	_, _ = a.comprobanteBase(0)
	r := a.get("/api/fiscal/comprobantes?venta_id=9999").quiere(t, 200)
	if strings.TrimSpace(string(r.cuerpo)) != "[]" {
		t.Errorf("sin comprobantes = %s; quiero []", r.cuerpo)
	}
	for _, q := range []string{"", "?venta_id=", "?venta_id=abc", "?venta_id=0", "?venta_id=-3"} {
		if c := a.get("/api/fiscal/comprobantes"+q).quiere(t, 400).codigoError(t); c != "datos_invalidos" {
			t.Errorf("%q: código = %q; quiero datos_invalidos", q, c)
		}
	}
	a.hacer("GET", "/api/fiscal/comprobantes?venta_id=1", "", true, nil).quiere(t, 401)
	a.hacer("PUT", "/api/fiscal/comprobantes/1/entrega", `{"entrega":"DIGITAL"}`, true, nil).quiere(t, 401)
}

func (a *api) entregaDe(id int64) *string {
	a.T.Helper()
	var e *string
	if err := a.Base.Lector().QueryRowContext(a.T.Context(), `SELECT entrega FROM comprobante_fiscal WHERE id = ?`, id).Scan(&e); err != nil {
		a.T.Fatal(err)
	}
	return e
}

// RF-55 RN-13 dec. 2: DIGITAL y RECHAZADO por API, sobrescribiendo, sin auditoría.
func TestAPIComprobantes_Entrega(t *testing.T) {
	a := nuevaAPI(t)
	id, _ := a.comprobanteBase(0)
	a.facturar(id, 123)
	auditorias := a.Contar(`SELECT count(*) FROM log_auditoria`)

	var c comprobanteJSON
	r := a.put("/api/fiscal/comprobantes/"+itoa(id)+"/entrega", `{"entrega":"DIGITAL"}`).quiere(t, 200)
	if err := json.Unmarshal(r.cuerpo, &c); err != nil || c.ID != id || c.Entrega == nil || *c.Entrega != "DIGITAL" {
		t.Fatalf("PUT DIGITAL = %s (%v)", r.cuerpo, err)
	}
	if e := a.entregaDe(id); e == nil || *e != "DIGITAL" {
		t.Errorf("entrega guardada = %v", e)
	}
	a.put("/api/fiscal/comprobantes/"+itoa(id)+"/entrega", `{"entrega":"RECHAZADO"}`).quiere(t, 200)
	if e := a.entregaDe(id); e == nil || *e != "RECHAZADO" {
		t.Errorf("RECHAZADO no sobrescribió: %v", e)
	}
	// IMPRESO (lo puso el worker) se sobrescribe por DIGITAL.
	a.SQL(`UPDATE comprobante_fiscal SET entrega = 'IMPRESO' WHERE id = ?`, id)
	a.put("/api/fiscal/comprobantes/"+itoa(id)+"/entrega", `{"entrega":"DIGITAL"}`).quiere(t, 200)
	if e := a.entregaDe(id); e == nil || *e != "DIGITAL" {
		t.Errorf("IMPRESO no se sobrescribió con DIGITAL: %v", e)
	}
	if n := a.Contar(`SELECT count(*) FROM log_auditoria`); n != auditorias {
		t.Errorf("auditorías %d -> %d; la entrega no se audita (no está en RN-21)", auditorias, n)
	}
}

// RF-55: errores de la entrega.
func TestAPIComprobantes_EntregaErrores(t *testing.T) {
	a := nuevaAPI(t)
	id, venta := a.comprobanteBase(0)
	a.facturar(id, 123)
	pendiente := a.otroPendiente(venta)
	ruta := func(id int64) string { return "/api/fiscal/comprobantes/" + itoa(id) + "/entrega" }

	casos := []struct {
		nombre, ruta, cuerpo string
		status               int
		codigo, mensaje      string
	}{
		{"IMPRESO por API", ruta(id), `{"entrega":"IMPRESO"}`, 400, "entrega_invalida", ""},
		{"vacía", ruta(id), `{"entrega":""}`, 400, "entrega_invalida", ""},
		{"desconocida", ruta(id), `{"entrega":"EMAIL"}`, 400, "entrega_invalida", ""},
		{"minúscula", ruta(id), `{"entrega":"digital"}`, 400, "entrega_invalida", ""},
		{"JSON roto", ruta(id), `{`, 400, "entrega_invalida", ""},
		{"sin CAE", ruta(pendiente), `{"entrega":"DIGITAL"}`, 409, "sin_cae", "Esa factura todavía no tiene CAE."},
		{"inexistente", ruta(9999), `{"entrega":"DIGITAL"}`, 404, "no_existe", ""},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			r := a.put(c.ruta, c.cuerpo).quiere(t, c.status)
			if got := r.codigoError(t); got != c.codigo {
				t.Errorf("código = %q; quiero %q", got, c.codigo)
			}
			if c.mensaje != "" && !strings.Contains(string(r.cuerpo), c.mensaje) {
				t.Errorf("mensaje: %s; quiero %q", r.cuerpo, c.mensaje)
			}
		})
	}
	if e := a.entregaDe(id); e != nil {
		t.Errorf("tras los rechazos la entrega sigue NULL, es %v", *e)
	}
	if e := a.entregaDe(pendiente); e != nil {
		t.Errorf("el PendienteCAE no tiene entrega: %v", *e)
	}
}

// RF-55, RN-04, RN-23.3 (I28): con_cobro=1 suma la factura del cobro recibido unido a un pago de la venta, marcada;
// sin él la lista es la de siempre, y anulada entera con Nota de Crédito deja de contar.
func TestAPIComprobantes_ConLaFacturaDelCobroRecibido(t *testing.T) {
	a := nuevaAPI(t)
	a.Sembrar(fiscaltest.CuitA, true)
	a.PuntoVenta(fiscaltest.CuitA, 2)
	v := a.NuevaVentaConPagos(fiscaltest.PagoFx{Medio: "TRANSFERENCIA", Monto: 1_300_000, Cuit: fiscaltest.CuitA})
	a.CobroRecibidoFacturado(v.Pagos[0], fiscaltest.CuitA)
	var id int64
	if err := a.Base.Lector().QueryRowContext(t.Context(), `SELECT id FROM comprobante_fiscal WHERE cobro_recibido_id IS NOT NULL`).Scan(&id); err != nil {
		t.Fatal(err)
	}
	a.facturar(id, 1913)
	ruta := "/api/fiscal/comprobantes?venta_id=" + itoa(v.ID)

	if l := decodificarLista(t, a.get(ruta).quiere(t, 200)); len(l) != 0 {
		t.Fatalf("sin con_cobro = %+v; quiero vacío", l)
	}
	r := a.get(ruta+"&con_cobro=1").quiere(t, 200)
	l := decodificarLista(t, r)
	if len(l) != 1 || l[0].ID != id || l[0].Numero == nil || *l[0].Numero != 1913 || !strings.Contains(string(r.cuerpo), `"del_cobro_recibido":true`) {
		t.Fatalf("con_cobro = %s", r.cuerpo)
	}
	a.SQL(`INSERT INTO comprobante_fiscal (cobro_recibido_id, cbte_asociado_id, cuit, punto_venta, tipo_cbte, doc_tipo, doc_nro,
		condicion_iva_receptor, monto_centavos, estado, intentos, created_at, updated_at)
		SELECT cobro_recibido_id, id, cuit, punto_venta, 13, doc_tipo, doc_nro, condicion_iva_receptor, monto_centavos,
		'PendienteCAE', 0, created_at, updated_at FROM comprobante_fiscal WHERE id = ?`, id)
	a.facturar(id+1, 40)
	a.SQL(`UPDATE comprobante_fiscal SET estado = 'AnuladaConNC' WHERE id = ?`, id)
	if l := decodificarLista(t, a.get(ruta+"&con_cobro=1").quiere(t, 200)); len(l) != 0 {
		t.Fatalf("anulada = %+v; quiero vacío", l)
	}
}
