// API de mermas y consumo interno (T-PC5-07): RF-51, CP-15.
package http_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"pos/backend/internal/contabilidad/adaptadores/sqlite"
	"pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/operador"
	"pos/backend/internal/shared/sesion"
)

type bajaJSON struct {
	ID                    int64  `json:"id"`
	Producto              string `json:"producto"`
	Tipo                  string `json:"tipo"`
	CantidadMilesimas     int64  `json:"cantidad_milesimas"`
	CostoUnitarioCentavos int64  `json:"costo_unitario_centavos"`
	CostoCentavos         int64  `json:"costo_centavos"`
	CostoReal             bool   `json:"costo_real"`
	Motivo                string `json:"motivo"`
	Usuario               string `json:"usuario"`
	FechaHora             string `json:"fecha_hora"`
}

type listaBajas struct {
	Desde, Hasta  string
	Mermas        []bajaJSON `json:"mermas"`
	CostoMerma    int64      `json:"costo_merma_centavos"`
	CostoConsumo  int64      `json:"costo_consumo_centavos"`
	CostoTotal    int64      `json:"costo_total_centavos"`
	CostoEstimado bool       `json:"costo_estimado"`
	PorProducto   []struct {
		ProductoID        int64  `json:"producto_id"`
		Tipo              string `json:"tipo"`
		CantidadMilesimas int64  `json:"cantidad_milesimas"`
		CostoCentavos     int64  `json:"costo_centavos"`
	} `json:"por_producto"`
}

// productoMerma inserta un producto con costo y devuelve su id.
func (a *api) productoMerma(nombre, tipo string, costo int64, real int) int64 {
	a.t.Helper()
	f := "2026-11-01T12:00:00.000Z"
	var cat int64
	if err := a.base.Lector().QueryRowContext(a.t.Context(), "SELECT id FROM categoria ORDER BY id LIMIT 1").Scan(&cat); err != nil {
		a.t.Fatal(err)
	}
	extra, vals := "precio_venta_centavos", "100000"
	if tipo == "PESABLE" {
		extra, vals = "plu, precio_kg_centavos", "150, 100000"
	}
	if tipo == "PRECIO_LIBRE" {
		extra, vals = "codigo_generico, margen_estimado_pb", "'09', 3000"
	}
	r, err := a.base.Escritor().ExecContext(a.t.Context(), fmt.Sprintf(`INSERT INTO producto (nombre, categoria_id, tipo, %s,
		costo_centavos, costo_real, precio_actualizado_en, activo, created_at, updated_at)
		VALUES (?, ?, ?, %s, ?, ?, ?, 1, ?, ?)`, extra, vals), nombre, cat, tipo, costo, real, f, f, f)
	if err != nil {
		a.t.Fatal(err)
	}
	id, _ := r.LastInsertId()
	return id
}

func bajaDe(t *testing.T, r respuesta) bajaJSON {
	t.Helper()
	var b bajaJSON
	if err := json.Unmarshal(r.cuerpo, &b); err != nil {
		t.Fatalf("cuerpo %s: %v", r.cuerpo, err)
	}
	return b
}

// RF-51 CP-15: merma y consumo interno guardan el costo del momento, el operador y la hora, y el resumen del
// período suma lo que resta de la ganancia, por tipo y por producto.
func TestMermas_FlujoYResumen_CP15(t *testing.T) {
	a := nuevaAPI(t, true)
	leche := a.productoMerma("Leche 1L", "NORMAL", 70000, 1)
	jamon := a.productoMerma("Jamón cocido", "PESABLE", 40001, 0)

	b := bajaDe(t, a.post("/api/mermas", fmt.Sprintf(`{"producto_id":%d,"tipo":"MERMA","cantidad_milesimas":2000,"motivo":" Vencida "}`, leche)).quiere(t, 201))
	if b.Producto != "Leche 1L" || b.Tipo != "MERMA" || b.CantidadMilesimas != 2000 || b.CostoUnitarioCentavos != 70000 ||
		b.CostoCentavos != 140000 || !b.CostoReal || b.Motivo != "Vencida" || b.Usuario != "Dueño" || b.FechaHora != "2026-12-02T00:30:00.000Z" {
		t.Errorf("baja = %+v", b)
	}
	// 0,5 kg × $400,01 = $200,005 → 20001 centavos (mitad lejos de cero).
	c := bajaDe(t, a.post("/api/mermas", fmt.Sprintf(`{"producto_id":%d,"tipo":"CONSUMO_INTERNO","cantidad_milesimas":500,"motivo":"Merienda"}`, jamon)).quiere(t, 201))
	if c.CostoCentavos != 20001 || c.CostoReal {
		t.Errorf("consumo = %+v", c)
	}
	// El costo cambia después: la baja guardada no se mueve.
	if _, err := a.base.Escritor().ExecContext(t.Context(), "UPDATE producto SET costo_centavos = 99999 WHERE id = ?", leche); err != nil {
		t.Fatal(err)
	}

	var l listaBajas
	_ = json.Unmarshal(a.get("/api/mermas").quiere(t, 200).cuerpo, &l)
	if l.Desde != "2026-12-01" || l.Hasta != "2026-12-01" || len(l.Mermas) != 2 || l.Mermas[0].ID != c.ID ||
		l.CostoMerma != 140000 || l.CostoConsumo != 20001 || l.CostoTotal != 160001 || !l.CostoEstimado ||
		l.Mermas[1].CostoUnitarioCentavos != 70000 {
		t.Errorf("lista = %+v", l)
	}
	if len(l.PorProducto) != 2 || l.PorProducto[0].ProductoID != leche || l.PorProducto[0].CostoCentavos != 140000 ||
		l.PorProducto[1].Tipo != "CONSUMO_INTERNO" || l.PorProducto[1].CantidadMilesimas != 500 {
		t.Errorf("por producto = %+v", l.PorProducto)
	}

	// Período sin bajas: listas vacías (no null) y ceros.
	r := a.get("/api/mermas?desde=2026-01-01&hasta=2026-01-31").quiere(t, 200)
	var v listaBajas
	_ = json.Unmarshal(r.cuerpo, &v)
	if len(v.Mermas) != 0 || v.CostoTotal != 0 || v.CostoEstimado || !contiene(r.cuerpo, `"mermas":[]`) || !contiene(r.cuerpo, `"por_producto":[]`) {
		t.Errorf("vacío = %s", r.cuerpo)
	}
}

func contiene(b []byte, s string) bool {
	return len(b) >= len(s) && string(b) != "" && indice(string(b), s) >= 0
}

func indice(a, b string) int {
	for i := 0; i+len(b) <= len(a); i++ {
		if a[i:i+len(b)] == b {
			return i
		}
	}
	return -1
}

// RF-51: errores con mensaje en rioplatense.
func TestMermas_Errores(t *testing.T) {
	a := nuevaAPI(t, true)
	leche := a.productoMerma("Leche 1L", "NORMAL", 70000, 1)
	libre := a.productoMerma("Varios", "PRECIO_LIBRE", 0, 0)
	baja := a.productoMerma("Viejo", "NORMAL", 100, 1)
	if _, err := a.base.Escritor().ExecContext(t.Context(), "UPDATE producto SET activo = 0, deleted_at = '2026-11-02T00:00:00.000Z' WHERE id = ?", baja); err != nil {
		t.Fatal(err)
	}
	pedir := func(prod int64, tipo string, cant int64, motivo string) respuesta {
		return a.post("/api/mermas", fmt.Sprintf(`{"producto_id":%d,"tipo":%q,"cantidad_milesimas":%d,"motivo":%q}`, prod, tipo, cant, motivo))
	}
	pedir(leche, "OTRO", 1000, "x").quiereError(t, 400, "datos_invalidos", "El tipo tiene que ser merma o consumo interno.")
	pedir(leche, "MERMA", 0, "x").quiereError(t, 400, "datos_invalidos", "La cantidad tiene que ser mayor a cero.")
	pedir(leche, "MERMA", -1000, "x").quiereError(t, 400, "datos_invalidos", "La cantidad tiene que ser mayor a cero.")
	pedir(leche, "MERMA", 1500, "x").quiereError(t, 400, "datos_invalidos", "Este producto se cuenta por unidad: poné una cantidad entera.")
	pedir(leche, "MERMA", 1000, "  ").quiereError(t, 400, "datos_invalidos", "Escribí el motivo.")
	pedir(leche, "MERMA", 1000, string(make([]byte, 0))+fmt.Sprintf("%0121d", 0)).quiereError(t, 400, "datos_invalidos", "El motivo puede tener hasta 120 caracteres.")
	pedir(0, "MERMA", 1000, "x").quiereError(t, 400, "datos_invalidos", "Elegí un producto.")
	pedir(9999, "MERMA", 1000, "x").quiereError(t, 404, "no_existe", "Ese producto no existe.")
	pedir(baja, "MERMA", 1000, "x").quiereError(t, 409, "producto_inactivo", "Ese producto está dado de baja.")
	pedir(libre, "MERMA", 1000, "x").quiereError(t, 409, "producto_no_aplica", "Ese producto no se puede dar de baja: es de precio libre.")
	a.post("/api/mermas", `no es json`).quiere(t, 400)
	a.get("/api/mermas?desde=2026-02-01&hasta=2026-01-01").quiereError(t, 400, "datos_invalidos", "El período tiene que ser fechas AAAA-MM-DD, con «desde» no posterior a «hasta».")
	a.get("/api/mermas?desde=ayer").quiere(t, 400)
	var l listaBajas
	_ = json.Unmarshal(a.get("/api/mermas").quiere(t, 200).cuerpo, &l)
	if len(l.Mermas) != 0 {
		t.Errorf("los rechazos no guardan nada: %+v", l.Mermas)
	}
}

// RF-51 (F-044): la misma clave de solicitud no anota la baja ni descuenta stock dos veces.
func TestMermas_ClaveDeSolicitud(t *testing.T) {
	a := nuevaAPI(t, true)
	descuentos := 0
	a.svc.ConDescuentoMerma(func(context.Context, db.Ejecutor, int64, int64, dominio.TipoMerma, dinero.Milesimas) error {
		descuentos++
		return nil
	})
	leche := a.productoMerma("Leche 1L", "NORMAL", 70000, 1)
	pedir := func(clave string, cant int64, motivo string) respuesta {
		return a.post("/api/mermas", fmt.Sprintf(`{"producto_id":%d,"tipo":"MERMA","cantidad_milesimas":%d,"motivo":%q,"clave_solicitud":%q}`, leche, cant, motivo, clave))
	}
	primera := bajaDe(t, pedir("b-1", 2000, "Vencida").quiere(t, 201))
	// También si después el producto se dio de baja: la mercadería ya se había anotado.
	if _, err := a.base.Escritor().ExecContext(t.Context(), "UPDATE producto SET activo = 0, deleted_at = '2026-12-02T00:00:00.000Z' WHERE id = ?", leche); err != nil {
		t.Fatal(err)
	}
	if otra := bajaDe(t, pedir("b-1", 2000, " Vencida ").quiere(t, 201)); otra != primera {
		t.Errorf("repetida = %+v; quiero %+v", otra, primera)
	}
	const mensaje = "La baja anterior ya se anotó, con otros datos. Si esta es otra, tocá de nuevo."
	pedir("b-1", 3000, "Vencida").quiereError(t, 409, "clave_repetida", mensaje)
	pedir("b-1", 2000, "Rota").quiereError(t, 409, "clave_repetida", mensaje)
	pedir("con espacio", 2000, "Rota").quiereError(t, 400, "datos_invalidos", "La clave de la solicitud no es válida.")
	var l listaBajas
	_ = json.Unmarshal(a.get("/api/mermas").quiere(t, 200).cuerpo, &l)
	if len(l.Mermas) != 1 || descuentos != 1 {
		t.Errorf("bajas = %d, descuentos de stock = %d; quiero 1 y 1", len(l.Mermas), descuentos)
	}
}

// RN-21 / CLAUDE.md: la tabla es de solo agregado.
func TestMermas_SoloAgregado(t *testing.T) {
	a := nuevaAPI(t, true)
	leche := a.productoMerma("Leche 1L", "NORMAL", 70000, 1)
	b := bajaDe(t, a.post("/api/mermas", fmt.Sprintf(`{"producto_id":%d,"tipo":"MERMA","cantidad_milesimas":1000,"motivo":"Rota"}`, leche)).quiere(t, 201))
	if _, err := a.base.Escritor().ExecContext(t.Context(), "UPDATE merma_consumo SET motivo = 'otro' WHERE id = ?", b.ID); err == nil {
		t.Error("UPDATE debería fallar")
	}
	if _, err := a.base.Escritor().ExecContext(t.Context(), "DELETE FROM merma_consumo WHERE id = ?", b.ID); err == nil {
		t.Error("DELETE debería fallar")
	}
}

// RF-51: cada baja y cada fila del resumen dicen si el producto es pesable (la pantalla elige kg o unidades).
func TestMermas_Pesable(t *testing.T) {
	a := nuevaAPI(t, true)
	leche := a.productoMerma("Leche 1L", "NORMAL", 70000, 1)
	jamon := a.productoMerma("Jamón cocido", "PESABLE", 40000, 1)

	var c1, c2 struct {
		Pesable bool  `json:"pesable"`
		Cant    int64 `json:"cantidad_milesimas"`
	}
	_ = json.Unmarshal(a.post("/api/mermas", fmt.Sprintf(`{"producto_id":%d,"tipo":"MERMA","cantidad_milesimas":3000,"motivo":"x"}`, leche)).quiere(t, 201).cuerpo, &c1)
	_ = json.Unmarshal(a.post("/api/mermas", fmt.Sprintf(`{"producto_id":%d,"tipo":"MERMA","cantidad_milesimas":350,"motivo":"x"}`, jamon)).quiere(t, 201).cuerpo, &c2)
	if c1.Pesable || c1.Cant != 3000 || !c2.Pesable || c2.Cant != 350 {
		t.Fatalf("201: %+v %+v", c1, c2)
	}
	var l struct {
		Mermas []struct {
			Producto string `json:"producto"`
			Pesable  bool   `json:"pesable"`
		} `json:"mermas"`
		PorProducto []struct {
			Producto string `json:"producto"`
			Pesable  bool   `json:"pesable"`
			Cant     int64  `json:"cantidad_milesimas"`
		} `json:"por_producto"`
	}
	_ = json.Unmarshal(a.get("/api/mermas").quiere(t, 200).cuerpo, &l)
	if len(l.Mermas) != 2 || len(l.PorProducto) != 2 {
		t.Fatalf("listas: %+v", l)
	}
	for _, m := range l.Mermas {
		if m.Pesable != (m.Producto == "Jamón cocido") {
			t.Fatalf("merma %+v", m)
		}
	}
	for _, p := range l.PorProducto {
		if p.Pesable != (p.Producto == "Jamón cocido") {
			t.Fatalf("por_producto %+v", p)
		}
	}
}

// RF-51: planilla de mermas; sin impresora, imprimir avisa.
func TestMermas_Planilla(t *testing.T) {
	a := nuevaAPI(t, true)
	leche := a.productoMerma("Leche 1L", "NORMAL", 70000, 1)
	a.post("/api/mermas", fmt.Sprintf(`{"producto_id":%d,"tipo":"MERMA","cantidad_milesimas":2000,"motivo":"Vencida"}`, leche)).quiere(t, 201)
	w := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(t.Context(), "GET", "/api/mermas.csv", nil)
	req.Host = hostPropio
	req.AddCookie(&http.Cookie{Name: sesion.NombreCookie, Value: tokenCaja})
	a.h.ServeHTTP(w, req)
	if !strings.Contains(w.Body.String(), "Leche 1L;2;u.;Merma;700,00;1400,00;No;Vencida;Dueño") {
		t.Errorf("csv = %d %q", w.Code, w.Body.String())
	}
	a.post("/api/mermas/imprimir", "").quiere(t, 409)
}

// RF-51 RN-24: la vista previa dice cuánto se pierde; el Cajero registra y ve las bajas sin costos.
func TestMermas_VistaPreviaYCajero(t *testing.T) {
	a := nuevaAPI(t, true)
	leche := a.productoMerma("Leche 1L", "NORMAL", 70000, 1)
	a.get(fmt.Sprintf("/api/mermas/vista-previa?producto_id=%d&cantidad_milesimas=2000", leche)).quiere(t, 200).
		quiereJSON(t, `{"stock_milesimas":null,"queda_milesimas":null,"perdida_centavos":140000}`)
	a.get(fmt.Sprintf("/api/mermas/vista-previa?producto_id=%d", leche)).quiere(t, 200).
		quiereJSON(t, `{"stock_milesimas":null,"queda_milesimas":null,"perdida_centavos":null}`)
	a.get("/api/mermas/vista-previa?producto_id=999999").quiere(t, 404)
	a.get(fmt.Sprintf("/api/mermas/vista-previa?producto_id=%d&cantidad_milesimas=x", leche)).quiere(t, 400)

	a.h = comoCajero(a.h, a.dueno)
	alta := a.post("/api/mermas", fmt.Sprintf(`{"producto_id":%d,"tipo":"MERMA","cantidad_milesimas":1000,"motivo":"Vencida"}`, leche)).quiere(t, 201)
	lista := a.get("/api/mermas").quiere(t, 200)
	previa := a.get(fmt.Sprintf("/api/mermas/vista-previa?producto_id=%d&cantidad_milesimas=1000", leche)).quiere(t, 200)
	for _, c := range []string{string(alta.cuerpo), string(lista.cuerpo)} {
		if strings.Contains(c, "costo") {
			t.Errorf("el cajero ve costos: %s", c)
		}
	}
	previa.quiereJSON(t, `{"stock_milesimas":null,"queda_milesimas":null,"perdida_centavos":null}`)
}

// comoCajero pone un operador Cajero en cada pedido, como hace el middleware de permisos.
func comoCajero(h http.Handler, usuario int64) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h.ServeHTTP(w, r.WithContext(operador.Con(r.Context(), operador.Operador{UsuarioID: usuario, Rol: operador.RolCajero})))
	})
}

// RF-19 RF-51 (I51): «No controlar» gana sobre la categoría también en la vista previa: no promete un descuento que
// no se hace.
func TestMermas_NoControlarNoInformaStock(t *testing.T) {
	a := nuevaAPI(t, true)
	leche := a.productoMerma("Leche 1L", "NORMAL", 70000, 1)
	controla := func() bool {
		t.Helper()
		p, err := sqlite.NuevoRepositorio(a.base).ProductoParaMerma(t.Context(), a.base.Lector(), leche)
		if err != nil {
			t.Fatal(err)
		}
		return p.ControlaStock
	}
	ejecutar := func(q string) {
		t.Helper()
		if _, err := a.base.Escritor().ExecContext(t.Context(), q, leche); err != nil {
			t.Fatal(err)
		}
	}
	ejecutar("UPDATE categoria SET controla_stock = 1 WHERE id = (SELECT categoria_id FROM producto WHERE id = ?)")
	if !controla() {
		t.Error("sigue a la categoría: tiene que controlar")
	}
	ejecutar("UPDATE producto SET stock_excluido = 1 WHERE id = ?")
	if controla() {
		t.Error("«No controlar» no tiene que informar stock")
	}
}
