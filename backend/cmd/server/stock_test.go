// RF-19, RN-05, RF-22, HU-14 @PC-6 (T-PC6-04, tanda 4): el stock opcional con el servidor completo (proceso real,
// adaptadores falsos, sin red): el interruptor global por la API sin reiniciar, la búsqueda y el consultor con el
// stock, el mapa con el capital parado y la reposición por rotación con el stock apagado.
//
// Contrato que asumen estas pruebas (02-plan.md): PUT /api/configuracion/flags con valores.stock_control_global
// (huella + PIN, editable «instante»); POST /api/productos/{id}/stock/ajuste; GET /api/productos/{id} con
// controla_stock, controla_stock_efectivo y stock_milesimas; GET /api/caja/busqueda (resultados[]) y
// GET /api/caja/consultor/{codigo} (producto{}) con controla_stock_efectivo y stock_milesimas;
// GET /api/informes/mapa-productos con capital_parado_centavos (null o centavos) y capital_estimado por producto.
package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"
)

type cajaStock struct{ cajaBoleta }

// arrancarStock levanta el servidor como arrancarBoleta, con el mapa listo para clasificar un producto recién
// dado de alta como Inmovilizado (inmovilizado_alta_dias = 0).
func arrancarStock(t *testing.T) cajaStock {
	t.Helper()
	env, dir := envMigrada(t)
	env["POS_LLM"] = "falso"
	if err := os.WriteFile(filepath.Join(env["POS_DIR_CONFIG"], "rentabilidad.json"), []byte(`{"inmovilizado_alta_dias": 0}`), 0o600); err != nil {
		t.Fatal(err)
	}
	fijarPINPrevio(t, env)
	e := arrancar(t, env)
	c := cajaBoleta{cajaOfertas: cajaOfertas{e: e, cajaOperador: cajaOperador{
		clienteAPI: clienteAPI{t: t, addr: e.addr, client: &http.Client{Timeout: 15 * time.Second}, cookie: sembrarSesion(t, dir)},
		origin:     map[string]string{"Origin": "http://" + e.addr},
		dir:        dir,
	}}}
	if s, b := c.post("/api/caja/turno/apertura", json.RawMessage(aperturaCuerpo)); s != http.StatusCreated {
		t.Fatalf("apertura de turno = %d %s", s, b)
	}
	return cajaStock{c}
}

// verificarDueno entra con el PIN del Dueño (queda verificado en «Caja PC»).
func (c cajaStock) verificarDueno() {
	c.t.Helper()
	_, b := c.pedir("GET", "/api/operador", nil, nil)
	var o struct {
		Operador struct {
			ID int64 `json:"usuario_id"`
		} `json:"operador"`
	}
	_ = json.Unmarshal(b, &o)
	if s, b := c.post("/api/operador", map[string]any{"usuario_id": o.Operador.ID, "pin": pinBueno}); s != http.StatusOK {
		c.t.Fatalf("verificar al Dueño = %d %s", s, b)
	}
}

// controlar marca el control de stock del producto (hace falta el Dueño verificado).
func (c cajaStock) controlar(id int64) {
	c.t.Helper()
	s, b := c.get(fmt.Sprintf("/api/productos/%d", id))
	var p map[string]any
	if s != http.StatusOK || json.Unmarshal(b, &p) != nil {
		c.t.Fatalf("GET producto = %d %s", s, b)
	}
	cuerpo := map[string]any{"controla_stock": true}
	for _, k := range []string{"referencia", "nombre", "marca", "categoria_id", "proveedor_id", "tipo", "codigo_generico", "plu",
		"costo_centavos", "precio_venta_centavos", "precio_kg_centavos", "margen_estimado_pb"} {
		cuerpo[k] = p[k]
	}
	if s, b := c.pedir("PUT", fmt.Sprintf("/api/productos/%d", id), cuerpo, c.origin); s != http.StatusOK {
		c.t.Fatalf("PUT controla_stock = %d %s", s, b)
	}
}

// global prende o apaga stock_control_global por la API (huella + PIN), sin reiniciar.
func (c cajaStock) global(v bool) {
	c.t.Helper()
	s, b := c.pedir("GET", "/api/configuracion", nil, nil)
	var m map[string]seccionProceso
	if s != http.StatusOK || json.Unmarshal(b, &m) != nil {
		c.t.Fatalf("GET /api/configuracion = %d %s", s, b)
	}
	sec := m["flags"]
	sec.Valores["stock_control_global"] = v
	s, b = c.pedir("PUT", "/api/configuracion/flags", map[string]any{"huella": sec.Huella, "pin": pinBueno, "valores": sec.Valores}, c.origin)
	if s != http.StatusOK {
		c.t.Fatalf("PUT stock_control_global=%v = %d %s", v, s, b)
	}
	var r struct {
		PendienteReinicio bool `json:"pendiente_reinicio"`
	}
	_ = json.Unmarshal(b, &r)
	if r.PendienteReinicio || c.seccionFlags().PendienteReinicio {
		c.t.Errorf("stock_control_global tiene que aplicarse al instante, sin reiniciar (RNF-10): %s", b)
	}
}

func (c cajaStock) seccionFlags() seccionProceso {
	c.t.Helper()
	_, b := c.pedir("GET", "/api/configuracion", nil, nil)
	var m map[string]seccionProceso
	_ = json.Unmarshal(b, &m)
	return m["flags"]
}

func (c cajaStock) producto1(id int64) map[string]any {
	c.t.Helper()
	s, b := c.get(fmt.Sprintf("/api/productos/%d", id))
	var p map[string]any
	if s != http.StatusOK || json.Unmarshal(b, &p) != nil {
		c.t.Fatalf("GET producto = %d %s", s, b)
	}
	return p
}

// stockDe devuelve el stock del producto o -1<<62 si la API lo informa null.
func (c cajaStock) stockDe(id int64) (milesimas int64, hay bool) {
	c.t.Helper()
	p := c.producto1(id)
	n, ok := p["stock_milesimas"].(float64)
	if !ok {
		if p["stock_milesimas"] != nil {
			c.t.Fatalf("stock_milesimas = %v", p["stock_milesimas"])
		}
		return 0, false
	}
	return int64(n), true
}

func (c cajaStock) ajustar(id int64, clave string, anterior, nuevo int64) {
	c.t.Helper()
	s, b := c.post(fmt.Sprintf("/api/productos/%d/stock/ajuste", id), map[string]any{"clave_solicitud": clave,
		"stock_anterior_milesimas": anterior, "stock_nuevo_milesimas": nuevo, "motivo": "Conteo"})
	if s != http.StatusCreated {
		c.t.Fatalf("ajuste = %d %s", s, b)
	}
}

// RF-19 RN-05 @PC-6: el interruptor global se cambia por la API y rige al instante; apagado, la caja vende con
// stock 0 sin tocar nada; prendido, descuenta; vuelto a apagar, conserva el saldo.
func TestServidor_StockGlobalAlInstante_RF19(t *testing.T) {
	c := arrancarStock(t)
	yerba := c.producto("Yerba Playadito 1 kg", "NORMAL", 450_000, 260_000, "7790387000013", 0)
	c.verificarDueno()
	c.controlar(yerba)

	if p := c.producto1(yerba); p["controla_stock"] != true || p["controla_stock_efectivo"] != false || p["stock_milesimas"] != nil {
		t.Fatalf("con el global apagado = %v; quiero marca true, efectivo false y stock null", p)
	}
	// Apagado: vende sin stock y no se mueve nada.
	c.escanear("7790387000013", 2)
	c.cobrarEfectivo(900_000)
	if _, hay := c.stockDe(yerba); hay {
		t.Error("el stock se ve con el global apagado")
	}

	c.global(true)
	if p := c.producto1(yerba); p["controla_stock_efectivo"] != true {
		t.Fatalf("tras prender el global = %v; quiero efectivo", p)
	}
	if n, hay := c.stockDe(yerba); !hay || n != 0 {
		t.Errorf("stock al prender = %d (%v); quiero 0: lo vendido antes no se descuenta", n, hay)
	}
	c.ajustar(yerba, "k-1", 0, 10_000)
	c.escanear("7790387000013", 3)
	c.cobrarEfectivo(1_350_000)
	if n, _ := c.stockDe(yerba); n != 7000 {
		t.Errorf("stock tras vender 3 de 10 = %d; quiero 7000", n)
	}
	// Vender de más no bloquea: queda negativo.
	c.escanear("7790387000013", 9)
	c.cobrarEfectivo(4_050_000)
	if n, _ := c.stockDe(yerba); n != -2000 {
		t.Errorf("stock tras vender 9 de 7 = %d; quiero -2000", n)
	}

	c.global(false)
	c.escanear("7790387000013", 1)
	c.cobrarEfectivo(450_000)
	c.global(true)
	if n, _ := c.stockDe(yerba); n != -2000 {
		t.Errorf("tras apagar, vender y prender = %d; quiero -2000 (apagado no mueve y conserva)", n)
	}
}

// RF-19 RF-22 @PC-6: Alt+S (búsqueda y consultor) trae el stock solo si es efectivo; el mapa trae el capital parado
// de los Inmovilizados con control (estimado por costo no real), 0 con saldo negativo y null sin control.
func TestServidor_BusquedaYMapaConStock_RF19_RF22(t *testing.T) {
	c := arrancarStock(t)
	yerba := c.producto("Yerba Playadito 1 kg", "NORMAL", 450_000, 260_000, "7790387000013", 0)
	arroz := c.producto("Arroz Gallo 1 kg", "NORMAL", 300_000, 150_000, "7790387000020", 0)
	fideos := c.producto("Fideos Matarazzo 500 g", "NORMAL", 200_000, 100_000, "7790387000037", 0)
	c.verificarDueno()
	c.controlar(yerba)
	c.controlar(arroz)
	c.global(true)
	c.ajustar(yerba, "k-1", 0, 5000)
	c.ajustar(arroz, "k-2", 0, -2000)

	// Búsqueda y consultor.
	_, b := c.get("/api/caja/busqueda?tipo=nombre&texto=yerba")
	var bus struct {
		Resultados []map[string]any `json:"resultados"`
	}
	if err := json.Unmarshal(b, &bus); err != nil || len(bus.Resultados) != 1 {
		t.Fatalf("búsqueda = %s (%v)", b, err)
	}
	if r := bus.Resultados[0]; r["controla_stock_efectivo"] != true || r["stock_milesimas"] != float64(5000) {
		t.Errorf("búsqueda de la yerba = %v; quiero efectivo y 5000", r)
	}
	_, b = c.get("/api/caja/busqueda?tipo=nombre&texto=fideos")
	if err := json.Unmarshal(b, &bus); err != nil || len(bus.Resultados) != 1 ||
		bus.Resultados[0]["controla_stock_efectivo"] != false || bus.Resultados[0]["stock_milesimas"] != nil {
		t.Errorf("búsqueda de fideos (sin control) = %s; quiero efectivo false y stock null", b)
	}
	_, b = c.get("/api/caja/consultor/7790387000013?origen=lector")
	var con struct {
		Producto map[string]any `json:"producto"`
	}
	if err := json.Unmarshal(b, &con); err != nil || con.Producto["controla_stock_efectivo"] != true || con.Producto["stock_milesimas"] != float64(5000) {
		t.Errorf("consultor = %s; quiero efectivo y 5000", b)
	}

	// Mapa: los tres no se vendieron y están dados de alta (alta_dias = 0) → Inmovilizados.
	_, b = c.get("/api/informes/mapa-productos?dias=30")
	var mapa struct {
		Productos []struct {
			ProductoID      int64  `json:"producto_id"`
			Categoria       string `json:"categoria"`
			CapitalParado   *int64 `json:"capital_parado_centavos"`
			CapitalEstimado bool   `json:"capital_estimado"`
		} `json:"productos"`
	}
	if err := json.Unmarshal(b, &mapa); err != nil {
		t.Fatalf("mapa = %s (%v)", b, err)
	}
	por := map[int64]int{}
	for i, p := range mapa.Productos {
		por[p.ProductoID] = i
	}
	for _, id := range []int64{yerba, arroz, fideos} {
		if i, ok := por[id]; !ok || mapa.Productos[i].Categoria != "INMOVILIZADO" {
			t.Fatalf("el producto %d no está Inmovilizado en el mapa: %s", id, b)
		}
	}
	y, a, f := mapa.Productos[por[yerba]], mapa.Productos[por[arroz]], mapa.Productos[por[fideos]]
	// 5 × $2.600; el alta con costo > 0 es costo real (criterio 15), así que el capital no es estimado (RN-17).
	if y.CapitalParado == nil || *y.CapitalParado != 1_300_000 || y.CapitalEstimado {
		t.Errorf("yerba: capital %v estimado %v; quiero 1300000 y no estimado", y.CapitalParado, y.CapitalEstimado)
	}
	if a.CapitalParado == nil || *a.CapitalParado != 0 {
		t.Errorf("arroz con saldo negativo: capital %v; quiero 0", a.CapitalParado)
	}
	if f.CapitalParado != nil {
		t.Errorf("fideos sin control: capital %v; quiero null", *f.CapitalParado)
	}
}

// HU-14 RF-18 RN-05 @PC-6 «Reposición por rotación»: con el stock desactivado las ventas no exigen stock pero
// alimentan la lista de reposición según los más vendidos.
func TestServidor_VerduleriaSinStockAlimentaReposicion_HU14(t *testing.T) {
	c := arrancarStock(t)
	tomate := c.producto("Tomate perita", "NORMAL", 250_000, 150_000, "7790387000044", 0)
	lechuga := c.producto("Lechuga", "NORMAL", 100_000, 50_000, "7790387000051", 0)

	// Global apagado (por defecto): nada mueve ni bloquea el stock.
	c.escanear("7790387000044", 5)
	c.cobrarEfectivo(1_250_000)
	c.escanear("7790387000051", 2)
	c.cobrarEfectivo(200_000)
	if _, hay := c.stockDe(tomate); hay {
		t.Error("el stock está visible con el control apagado")
	}

	s, b := c.get("/api/reposicion")
	var rep struct {
		Grupos []struct {
			Items []map[string]any `json:"items"`
		} `json:"grupos"`
		SinProveedor []map[string]any `json:"sin_proveedor"`
	}
	if s != http.StatusOK || json.Unmarshal(b, &rep) != nil {
		t.Fatalf("GET /api/reposicion = %d %s", s, b)
	}
	todos := rep.SinProveedor
	for _, g := range rep.Grupos {
		todos = append(todos, g.Items...)
	}
	cant := map[float64]float64{}
	for _, it := range todos {
		cant[it["producto_id"].(float64)] = it["cantidad_sugerida_milesimas"].(float64)
	}
	if cant[float64(tomate)] != 5000 || cant[float64(lechuga)] != 2000 {
		t.Errorf("reposición = %s; quiero tomate 5000 y lechuga 2000 (por lo vendido, sin stock)", b)
	}
}

// RF-51 RF-19 RN-05 (I51): la merma y el consumo interno descuentan el stock en la misma operación, solo con el
// control prendido, y dejan el movimiento con su motivo; lo que muestra la vista previa es lo que queda.
func TestServidor_LaBajaDescuentaElStock_RF51(t *testing.T) {
	c := arrancarStock(t)
	leche := c.producto("Leche 1 L", "NORMAL", 150_000, 100_000, "7790387000068", 0)
	c.verificarDueno()
	c.controlar(leche)
	baja := func(tipo string, cantidad int64) {
		t.Helper()
		if s, b := c.post("/api/mermas", map[string]any{"producto_id": leche, "tipo": tipo, "cantidad_milesimas": cantidad, "motivo": "Vencida"}); s != http.StatusCreated {
			t.Fatalf("baja = %d %s", s, b)
		}
	}
	baja("MERMA", 1000) // con el control apagado no mueve nada
	c.global(true)
	c.ajustar(leche, "k-1", 0, 10_000)

	_, b := c.get(fmt.Sprintf("/api/mermas/vista-previa?producto_id=%d&cantidad_milesimas=2000", leche))
	var previa struct {
		Queda *int64 `json:"queda_milesimas"`
	}
	if err := json.Unmarshal(b, &previa); err != nil || previa.Queda == nil || *previa.Queda != 8000 {
		t.Fatalf("vista previa = %s; quiero que queden 8000", b)
	}
	baja("MERMA", 2000)
	if n, _ := c.stockDe(leche); n != 8000 {
		t.Errorf("stock tras dar de baja 2 de 10 = %d; quiero 8000", n)
	}
	// Dar de baja más de lo que hay no se frena: queda negativo, como una venta.
	baja("CONSUMO_INTERNO", 9000)
	if n, _ := c.stockDe(leche); n != -1000 {
		t.Errorf("stock tras consumir 9 de 8 = %d; quiero -1000", n)
	}
	c.global(false)
	baja("MERMA", 1000)
	c.global(true)
	if n, _ := c.stockDe(leche); n != -1000 {
		t.Errorf("con el control apagado la baja movió el stock: %d; quiero -1000", n)
	}
}
