// T-AND2-01, RF-24: la copia de datos que el celular guarda para consultar sin conexión.
package main

import (
	"fmt"
	"net/http"
	"net/url"
	"testing"
	"time"

	"pos/backend/internal/shared/db"
)

const rutaCopia = "/api/celular/copia/catalogo"

func (c *telefono) copia(desde string) (map[string]any, string) {
	c.t.Helper()
	ruta := rutaCopia
	if desde != "" {
		ruta += "?desde=" + url.QueryEscape(desde)
	}
	return c.pide("GET", ruta, nil, http.StatusOK)
}

func porID(l []map[string]any) map[int64]map[string]any {
	out := map[int64]map[string]any{}
	for _, x := range l {
		out[int64(x["id"].(float64))] = x
	}
	return out
}

func borradosDe(t *testing.T, r map[string]any) map[int64]bool {
	t.Helper()
	l, ok := r["borrados"].([]any)
	if !ok {
		t.Fatalf("borrados = %v", r["borrados"])
	}
	out := map[int64]bool{}
	for _, x := range l {
		out[int64(x.(float64))] = true
	}
	return out
}

// envejecer deja todo lo cargado fuera de los 5 minutos que el cursor repite.
func envejecer(t *testing.T, dir string) {
	t.Helper()
	viejo := db.Fecha(time.Now().Add(-time.Hour))
	ejecutar(t, dir, "UPDATE producto SET updated_at = ?", viejo)
	ejecutar(t, dir, "UPDATE codigo_barra SET updated_at = ?", viejo)
}

func (p pcConCelulares) conCodigo(id int64, codigo string, unidades int64, pack any) {
	p.t.Helper()
	if s, b := p.post("/api/productos/"+itoa(id)+"/codigos",
		map[string]any{"codigo": codigo, "unidades_por_pack": unidades, "precio_pack_centavos": pack}); s != http.StatusCreated {
		p.t.Fatalf("código %s = %d %s", codigo, s, b)
	}
}

// control compara lo que el celular tendría guardado con lo que dice el servidor.
func quiereControl(t *testing.T, r map[string]any, productos, codigos, suma int64) {
	t.Helper()
	campos(t, "control", objeto(t, r, "control"), map[string]any{"productos": productos, "codigos": codigos, "suma_precios_centavos": suma})
}

func TestCopia_EnteraYPorDiferencias_RF24(t *testing.T) {
	p := nuevoCatalogoPC(t)
	yerba := p.producto("Yerba copia", "NORMAL", 485_000, 362_000)
	jamon := p.producto("Jamón copia", "PESABLE", 1_200_000, 900_000)
	p.conCodigo(yerba, "7790387000129", 1, nil)
	p.conCodigo(yerba, "7790387000136", 6, 2_700_000)
	envejecer(t, p.dir)

	r, _ := p.anaTel.copia("")
	if r["completa"] != true || len(borradosDe(t, r)) != 0 {
		t.Fatalf("primera copia: completa = %v, borrados = %v", r["completa"], r["borrados"])
	}
	todos := porID(lista(t, r, "productos"))
	campos(t, "yerba", todos[yerba], map[string]any{"nombre": "Yerba copia", "tipo": "NORMAL", "precio_centavos": 485_000})
	campos(t, "jamón", todos[jamon], map[string]any{"tipo": "PESABLE", "precio_centavos": 1_200_000, "plu": 101})
	cods := lista(t, todos[yerba], "codigos")
	if len(cods) != 2 {
		t.Fatalf("códigos = %v", cods)
	}
	campos(t, "pack", cods[1], map[string]any{"codigo": "7790387000136", "unidades_por_pack": 6, "precio_pack_centavos": 2_700_000})
	if len(lista(t, r, "rubros")) == 0 || len(lista(t, r, "categorias")) == 0 {
		t.Error("faltan rubros o categorías")
	}
	n := int64(len(todos))
	quiereControl(t, r, n, 2, 485_000+1_200_000)
	cursor := r["cursor"].(string)

	// Sin cambios no viaja ningún producto.
	r, _ = p.anaTel.copia(cursor)
	if r["completa"] != false || len(lista(t, r, "productos")) != 0 {
		t.Fatalf("sin cambios: %v", r)
	}

	// Un precio nuevo viaja solo.
	p.cambiarPrecioPC(yerba, "Yerba copia", 499_000, 362_000)
	r, _ = p.anaTel.copia(cursor)
	cambio := porID(lista(t, r, "productos"))
	if len(cambio) != 1 || cambio[yerba]["precio_centavos"] != float64(499_000) || len(lista(t, cambio[yerba], "codigos")) != 2 {
		t.Fatalf("cambio de precio: %v", cambio)
	}
	quiereControl(t, r, n, 2, 499_000+1_200_000)

	// Acepta: un producto dado de baja en la PC desaparece en la próxima.
	if s, b := p.post("/api/productos/"+itoa(jamon)+"/baja", nil); s != http.StatusOK && s != http.StatusNoContent {
		t.Fatalf("baja = %d %s", s, b)
	}
	r, _ = p.anaTel.copia(cursor)
	if !borradosDe(t, r)[jamon] || porID(lista(t, r, "productos"))[jamon] != nil {
		t.Fatalf("baja: %v", r)
	}
	quiereControl(t, r, n-1, 2, 499_000)
	if r, _ = p.anaTel.copia(""); porID(lista(t, r, "productos"))[jamon] != nil || len(borradosDe(t, r)) != 0 {
		t.Error("la copia entera trae un producto dado de baja")
	}

	// Los códigos de uno dado de baja no cuentan en el control.
	if s, b := p.post("/api/productos/"+itoa(yerba)+"/baja", nil); s != http.StatusOK && s != http.StatusNoContent {
		t.Fatalf("baja = %d %s", s, b)
	}
	r, _ = p.anaTel.copia(cursor)
	quiereControl(t, r, n-2, 0, 0)
}

// Una escritura que termina mientras se arma la copia puede tener una hora anterior: el cursor repite 5 minutos.
func TestCopia_CursorRepiteCincoMinutos(t *testing.T) {
	p := nuevoCatalogoPC(t)
	antes := time.Now()
	r, _ := p.anaTel.copia("")
	cursor, err := db.LeerFecha(r["cursor"].(string))
	if err != nil {
		t.Fatal(err)
	}
	if atras := antes.Sub(cursor); atras < 4*time.Minute || atras > 6*time.Minute {
		t.Errorf("el cursor va %v atrás; quiero 5 minutos", atras)
	}
}

// ADR 0007: un código se borra de verdad. Quitarlo o moverlo tiene que viajar con el producto que lo tenía.
func TestCopia_CodigoQuitadoYMovido_RF24(t *testing.T) {
	p := nuevoCatalogoPC(t)
	a, b := p.producto("Aceite A", "NORMAL", 100_000, 0), p.producto("Aceite B", "NORMAL", 200_000, 0)
	p.conCodigo(a, "7790387000129", 1, nil)
	p.conCodigo(a, "7790387000136", 1, nil)
	envejecer(t, p.dir)
	r, _ := p.anaTel.copia("")
	cursor := r["cursor"].(string)

	if s, x := p.pedir("DELETE", "/api/codigos/7790387000129", nil, p.origin); s != http.StatusNoContent && s != http.StatusOK {
		t.Fatalf("quitar = %d %s", s, x)
	}
	r, _ = p.anaTel.copia(cursor)
	l := porID(lista(t, r, "productos"))
	if len(l) != 1 || len(lista(t, l[a], "codigos")) != 1 {
		t.Fatalf("código quitado: %v", l)
	}
	envejecer(t, p.dir)
	if s, x := p.pedir("PUT", "/api/codigos/7790387000136",
		map[string]any{"producto_id": b, "unidades_por_pack": 1, "precio_pack_centavos": nil}, p.origin); s != http.StatusOK {
		t.Fatalf("mover = %d %s", s, x)
	}
	r, _ = p.anaTel.copia(cursor)
	l = porID(lista(t, r, "productos"))
	if len(l) != 2 || len(lista(t, l[a], "codigos")) != 0 || len(lista(t, l[b], "codigos")) != 1 {
		t.Fatalf("código movido: %v", l)
	}
}

// Después de un corte el reloj de la PC puede ir para atrás: un cursor que no sirve baja todo.
func TestCopia_CursorQueNoSirveBajaTodo(t *testing.T) {
	p := nuevoCatalogoPC(t)
	id := p.producto("Yerba copia", "NORMAL", 485_000, 0)
	envejecer(t, p.dir)
	for _, desde := range []string{"hola", db.Fecha(time.Now().Add(time.Hour))} {
		r, _ := p.anaTel.copia(desde)
		if r["completa"] != true || porID(lista(t, r, "productos"))[id] == nil {
			t.Errorf("desde %q: completa = %v", desde, r["completa"])
		}
	}
}

// CP-105 y RF-95: los costos viajan solo con el Dueño. Los proveedores, con quien hoy los ve.
func TestCopia_CostosSoloAlDueno_CP105(t *testing.T) {
	p, marta, _ := conEncargado(t)
	prov := p.nuevoProveedor("Maxiconsumo")
	ficha := p.fichaPC("Yerba copia", "NORMAL", 485_000, 362_000)
	ficha["proveedor_id"] = prov
	s, b := p.post("/api/productos", ficha)
	if s != http.StatusCreated {
		t.Fatalf("alta = %d %s", s, b)
	}
	id := int64(consultar(t, p.dir, "SELECT id FROM producto WHERE nombre = 'Yerba copia'"))
	sinCosto := p.producto("Sin costo copia", "NORMAL", 100_000, 0)

	comunes := []string{"id", "nombre", "marca", "tipo", "categoria_id", "codigo_generico", "plu", "precio_centavos", "codigos"}
	for _, x := range []struct {
		quien       string
		tel         *telefono
		mas         []string
		proveedores int
	}{
		{"Dueño", p.duenoTel, []string{"costo_centavos", "proveedor_id"}, 1},
		{"Encargado", marta, []string{"proveedor_id"}, 1},
		{"Cajero", p.anaTel, nil, 0},
	} {
		r, _ := x.tel.copia("")
		y := porID(lista(t, r, "productos"))[id]
		clavesDe(t, x.quien, y, append(append([]string{}, comunes...), x.mas...)...)
		if n := len(lista(t, r, "proveedores")); n != x.proveedores {
			t.Errorf("%s: proveedores = %d; quiero %d", x.quien, n, x.proveedores)
		}
		if x.quien == "Dueño" {
			campos(t, x.quien, y, map[string]any{"costo_centavos": 362_000, "proveedor_id": prov})
			// Sin cargar no es $0.
			if c, hay := porID(lista(t, r, "productos"))[sinCosto]["costo_centavos"]; hay {
				t.Errorf("sin costo cargado viaja costo_centavos = %v", c)
			}
			clavesDe(t, "proveedor", lista(t, r, "proveedores")[0], "id", "nombre")
		}
	}
}

func TestCopia_OfertasVigentes_RF24(t *testing.T) {
	p, marta, _ := conEncargado(t)
	yogures := p.ofertaDeYogures()
	programada := p.ofertaActivaDe(p.producto("Pan", "NORMAL", 102_000, 80_000), 100_000)
	vencida := p.ofertaActivaDe(p.producto("Queso crema", "NORMAL", 200_000, 120_000), 180_000)
	terminada := p.ofertaActivaDe(p.producto("Fideos", "NORMAL", 90_000, 50_000), 80_000)
	vigencia(t, p.dir, programada, 24*time.Hour, 48*time.Hour)
	vigencia(t, p.dir, vencida, -48*time.Hour, -time.Hour)
	if s, b := p.post("/api/ofertas/"+itoa(terminada)+"/finalizar", nil); s != http.StatusOK {
		t.Fatalf("finalizar = %d %s", s, b)
	}
	for quien, tel := range map[string]*telefono{"Cajero": p.anaTel, "Encargado": marta} {
		r, crudo := tel.pide("GET", "/api/celular/copia/ofertas", nil, http.StatusOK)
		l := porID(lista(t, r, "ofertas"))
		if len(l) != 2 || l[yogures] == nil || l[programada] == nil {
			t.Fatalf("%s: ofertas = %s", quien, crudo)
		}
		o := l[yogures]
		clavesDe(t, quien, o, "id", "titulo", "tipo", "precio_centavos", "cantidad_minima", "descuento_centavos", "descuento_pb",
			"vigencia_desde", "vigencia_hasta", "dias_semana", "mezcla", "items")
		campos(t, quien, o, map[string]any{"tipo": "CANTIDAD", "precio_centavos": 350_000, "cantidad_minima": 2, "mezcla": false})
		clavesDe(t, "ítem", lista(t, o, "items")[0], "producto_id", "cantidad_milesimas", "rol")
	}
}

// RF-95: una oferta de grupo viaja marcada, para que el celular sume entre sí sus productos como la caja.
func TestCopia_OfertaDeGrupo_RF95(t *testing.T) {
	p, _, _ := conEncargado(t)
	cola := p.producto("Gaseosa Cola 1,5 L", "NORMAL", 200_000, 100_000)
	s, b := p.post("/api/grupos-precio", map[string]any{"nombre": "Gaseosas 1,5 L", "producto_id": cola})
	if s != http.StatusCreated {
		t.Fatalf("grupo = %d %s", s, b)
	}
	grupo := idDe(t, b, "")
	s, b = p.post("/api/ofertas", ofertaBody("2 gaseosas a $3.500", "CANTIDAD", nil,
		map[string]any{"precio_centavos": 350_000, "cantidad_minima": 2, "grupo_precio_id": grupo}))
	if s != http.StatusCreated {
		t.Fatalf("oferta del grupo = %d %s", s, b)
	}
	r, crudo := p.anaTel.pide("GET", "/api/celular/copia/ofertas", nil, http.StatusOK)
	o := porID(lista(t, r, "ofertas"))[idDe(t, b, "oferta")]
	if o == nil || o["mezcla"] != true || len(lista(t, o, "items")) != 1 {
		t.Fatalf("ofertas = %s", crudo)
	}
}

func TestCopia_CuentasSinClaves_RF24(t *testing.T) {
	v := nuevoVenderPC(t, true)
	id := v.cuentaMP("qr", "TEST-qr-copia")
	v.cuentaManual("Terminal", "tarjeta")
	r, _ := v.anaTel.pide("GET", "/api/celular/copia/cuentas", nil, http.StatusOK)
	l := porID(lista(t, r, "cuentas"))
	if len(l) != 2 {
		t.Fatalf("cuentas = %v", l)
	}
	clavesDe(t, "cuenta", l[id], "id", "nombre", "rubro_id", "transferencia", "qr", "tarjeta")
	campos(t, "cuenta", l[id], map[string]any{"nombre": "MP qr", "qr": true, "transferencia": false, "tarjeta": false, "rubro_id": nil})
}

func TestCopia_ClientesSoloNombreYLimite_RF24(t *testing.T) {
	v := nuevoVenderPC(t, false)
	for _, c := range []map[string]any{
		{"nombre": "Con límite", "limite_centavos": 500_000, "saldo_inicial_centavos": 200_000, "telefono": "1155550000", "pin": pinBueno},
		{"nombre": "Pasado", "limite_centavos": 100_000, "saldo_inicial_centavos": 300_000, "pin": pinBueno},
		{"nombre": "Sin límite", "limite_centavos": 0, "pin": pinBueno},
		{"nombre": "De baja", "limite_centavos": 0, "pin": pinBueno},
	} {
		if s, b := v.post("/api/clientes", c); s != http.StatusCreated {
			t.Fatalf("cliente = %d %s", s, b)
		}
	}
	baja := consultar(t, v.dir, "SELECT id FROM cliente WHERE nombre = 'De baja'")
	if s, b := v.post(fmt.Sprintf("/api/clientes/%d/baja", baja), nil); s >= 300 {
		t.Fatalf("baja = %d %s", s, b)
	}
	r, _ := v.anaTel.pide("GET", "/api/celular/copia/clientes", nil, http.StatusOK)
	quiero := map[string]any{"Con límite": float64(300_000), "Pasado": float64(0), "Sin límite": nil}
	l := lista(t, r, "clientes")
	if len(l) != len(quiero) {
		t.Fatalf("clientes = %v", l)
	}
	for _, c := range l {
		clavesDe(t, "cliente", c, "id", "nombre", "queda_centavos")
		if c["queda_centavos"] != quiero[c["nombre"].(string)] {
			t.Errorf("%v: queda = %v", c["nombre"], c["queda_centavos"])
		}
	}
}

func TestCopia_FiadoApagadoSinClientes_RF24(t *testing.T) {
	env, dir := envCelulares(t)
	escribirFeaturesCobro(t, env["POS_DIR_CONFIG"], map[string]any{"fiado_enabled": false})
	p := conCelulares(t, arrancarCelulares(t, env, dir))
	if s, b := p.post("/api/clientes", map[string]any{"nombre": "Marta Giménez", "limite_centavos": 0}); s != http.StatusCreated {
		t.Fatalf("cliente = %d %s", s, b)
	}
	r, _ := p.anaTel.pide("GET", "/api/celular/copia/clientes", nil, http.StatusOK)
	if l := lista(t, r, "clientes"); len(l) != 0 {
		t.Errorf("con el fiado apagado viajan %v", l)
	}
}

func TestCopia_QuienPuede(t *testing.T) {
	p, marta, _ := conEncargado(t)
	for _, ruta := range []string{"/api/celular/copia/cuentas", "/api/celular/copia/clientes"} {
		s, b := marta.pedir("GET", ruta, nil)
		quiereError(t, "Encargado "+ruta, s, b, http.StatusForbidden, "sin_permiso", "")
	}
	sinNadie := p.telefono()
	sinNadie.vincular(p.codigo(), "Celu sin nadie")
	for _, ruta := range []string{rutaCopia, "/api/celular/copia/ofertas", "/api/celular/copia/cuentas", "/api/celular/copia/clientes"} {
		s, b := sinNadie.pedir("GET", ruta, nil)
		quiereError(t, "sin operador "+ruta, s, b, http.StatusForbidden, "sin_operador", "")
	}
}

// RF-95: lo que hace falta para vender sin conexión viaja con el estado de la caja. Sin PIN ni secretos.
func TestCajaCelular_OpcionesDeVenta_RF95(t *testing.T) {
	env, dir := envCelulares(t)
	escribirFeaturesCobro(t, env["POS_DIR_CONFIG"], map[string]any{"controlar_lotes": true, "agrupar_escaneos": false})
	p := conCelulares(t, arrancarCelulares(t, env, dir))
	r, _ := p.anaTel.pide("GET", "/api/celular/caja", nil, http.StatusOK)
	clavesDe(t, "caja", r, "turno_abierto", "fiado_habilitado", "controlar_lotes", "agrupar_escaneos", "balanza")
	campos(t, "caja", r, map[string]any{"controlar_lotes": true, "agrupar_escaneos": false})
	b, _ := r["balanza"].(map[string]any)
	campos(t, "balanza", b, map[string]any{"plu_digitos": 5, "valor": "importe", "valor_digitos": 5, "decimales": 0})
}
