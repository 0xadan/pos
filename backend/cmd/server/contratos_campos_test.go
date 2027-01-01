// RNF-08 RF-39: contrato de los CAMPOS de los eventos del outbox (auditoría 2026-12-26, B-106, MOD-03). Las estructuras de las dos
// puntas son privadas de cada módulo, así que se leen del código fuente: con la del emisor se arma un valor con todos
// los campos cargados, se serializa y se lee con la del lector. Si alguien renombra un campo en una sola punta, falla.
package main

import (
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

type tipoDeEvento struct{ paquete, nombre string } // paquete: carpeta bajo internal/

var (
	emiteCajonPos       = tipoDeEvento{"pos/servicio", "payloadCajon"}
	emiteCajonCont      = tipoDeEvento{"contabilidad/servicio", "payloadCajon"}
	emiteTicket         = tipoDeEvento{"pos/servicio", "payloadTicket"}
	emiteCaja           = tipoDeEvento{"contabilidad/servicio", "payloadCaja"}
	emiteCobroCCImpreso = tipoDeEvento{"contabilidad/servicio", "impresionCobroCC"}
	emiteFactVenta      = tipoDeEvento{"pos/servicio", "payloadFacturacionPedida"}
	emiteFactCC         = tipoDeEvento{"contabilidad/servicio", "payloadFacturacionCC"}
	emiteFactCobro      = tipoDeEvento{"pagos/servicio", "eventoFacturacionCobro"}
	emiteConfirmada     = tipoDeEvento{"pos/servicio", "payloadVentaConfirmada"}
	emiteEmision        = tipoDeEvento{"fiscal/servicio", "payloadEmision"}
	emiteCuponVenta     = tipoDeEvento{"pos/servicio", "payloadCuponSorteo"}
	emiteCuponSorteo    = tipoDeEvento{"ofertas/servicio", "PayloadCuponSorteo"}

	leeImpresora  = tipoDeEvento{"hardware/servicio", "pedido"}
	leeFactVenta  = tipoDeEvento{"fiscal/servicio", "pedidoVentaFacturacion"}
	leeFactCC     = tipoDeEvento{"fiscal/servicio", "pedidoCobroCCFacturacion"}
	leeFactCobro  = tipoDeEvento{"fiscal/servicio", "pedidoCobroRecibidoFacturacion"}
	leePendientes = tipoDeEvento{"fiscal/servicio", "pedidoFactura"}
)

// emisoresDeEvento: con qué estructuras se publica cada evento.
var emisoresDeEvento = map[string][]tipoDeEvento{
	"CajonAperturaPedida":            {emiteCajonPos, emiteCajonCont},
	"TicketImpresionPedida":          {emiteTicket},
	"CajaImpresionPedida":            {emiteCaja, emiteCobroCCImpreso},
	"VentaConfirmada":                {emiteConfirmada},
	"VentaFacturacionPedida":         {emiteFactVenta},
	"CobroCCFacturacionPedida":       {emiteFactCC},
	"CobroRecibidoFacturacionPedida": {emiteFactCobro},
	"ComprobanteEmisionPedida":       {emiteEmision},
	"CuponSorteoImpresionPedida":     {emiteCuponVenta, emiteCuponSorteo},
}

// lecturas: qué campos usa cada lector de lo que manda cada emisor.
var lecturas = []struct {
	emisor, lector tipoDeEvento
	usa            string
}{
	{emiteCajonPos, leeImpresora, "venta_id devolucion_id numero_ticket dispositivo_id vence_en"},
	{emiteCajonCont, leeImpresora, "movimiento_id pago_id dispositivo_id vence_en"},
	{emiteTicket, leeImpresora, "venta_id numero_ticket dispositivo_id reimpresion desde_consulta vence_en facturacion_evento_id espera_cae_hasta comprobante_id a_pedido"},
	{emiteCaja, leeImpresora, "tipo movimiento_id movimiento_tipo turno_id hasta reimpresion dispositivo_id vence_en"},
	{emiteCobroCCImpreso, leeImpresora, "tipo pago_id dispositivo_id reimpresion facturacion_evento_id espera_cae_hasta vence_en"},
	{emiteFactVenta, leeFactVenta, "venta_id politica facturar_manual cuit_factura tope_centavos"},
	{emiteFactVenta, leePendientes, "venta_id facturar_manual cuit_factura tope_centavos"},
	{emiteFactCC, leeFactCC, "pago_id tope_centavos"},
	{emiteFactCC, leePendientes, "pago_id tope_centavos"},
	{emiteFactCobro, leeFactCobro, "cobro_recibido_id manual tope_centavos"},
	{emiteFactCobro, leePendientes, "cobro_recibido_id manual tope_centavos"},
	{emiteEmision, emiteEmision, "comprobante_id"},
	// hardware lo lee con una estructura sin nombre: acá se cruzan los dos emisores, que tienen que mandar lo mismo.
	{emiteCuponVenta, emiteCuponSorteo, "impresion_sorteo_id"},
	{emiteCuponSorteo, emiteCuponVenta, "impresion_sorteo_id"},
}

// camposEnSQL: qué campos saca con json_extract(payload_json, …) o ->> cada archivo, y de qué evento. La clave es la
// ruta bajo internal/, o "cmd/server/…".
var camposEnSQL = map[string]string{
	"cmd/server/restaurarbackup_fiscal.go":               "ComprobanteEmisionPedida.comprobante_id",
	"contabilidad/adaptadores/sqlite/anulacion_cobro.go": "CobroCCFacturacionPedida.pago_id CobroRecibidoFacturacionPedida.cobro_recibido_id",
	"contabilidad/adaptadores/sqlite/clientes.go":        "CobroCCFacturacionPedida.pago_id CobroCCFacturacionPedida.tope_centavos",
	"fiscal/adaptadores/sqlite/contingencia.go": "ComprobanteEmisionPedida.comprobante_id CobroCCFacturacionPedida.pago_id " +
		"CobroCCFacturacionPedida.tope_centavos CobroRecibidoFacturacionPedida.cobro_recibido_id CobroRecibidoFacturacionPedida.tope_centavos",
	"fiscal/servicio/nota_credito.go":              "VentaConfirmada.venta_id VentaFacturacionPedida.venta_id",
	"hardware/adaptadores/fiscal/fuente.go":        "ComprobanteEmisionPedida.comprobante_id",
	"pagos/adaptadores/sqlite/cobros_recibidos.go": "CobroRecibidoFacturacionPedida.cobro_recibido_id CobroRecibidoFacturacionPedida.manual",
	"pos/adaptadores/sqlite/devoluciones.go":       "ComprobanteEmisionPedida.comprobante_id VentaFacturacionPedida.venta_id",
	"pos/adaptadores/sqlite/ticket_impreso.go": "TicketImpresionPedida.venta_id VentaFacturacionPedida.venta_id " +
		"TicketImpresionPedida.comprobante_id",
}

const carpetaModulos = "../../internal"

func archivosGo(t *testing.T, dir string) map[string]*ast.File {
	t.Helper()
	out := map[string]*ast.File{}
	err := filepath.WalkDir(dir, func(ruta string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || filepath.Ext(ruta) != ".go" || strings.HasSuffix(ruta, "_test.go") {
			return nil
		}
		f, err := parser.ParseFile(token.NewFileSet(), ruta, nil, 0)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(carpetaModulos, ruta)
		out[filepath.ToSlash(rel)] = f
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

var tiposDeCampo = map[string]reflect.Type{
	"int64": reflect.TypeFor[int64](), "int": reflect.TypeFor[int](), "string": reflect.TypeFor[string](),
	"bool": reflect.TypeFor[bool](), "time.Time": reflect.TypeFor[time.Time](),
}

// estructura arma con reflect la struct declarada en el código, con sus etiquetas json.
func estructura(t *testing.T, tipo tipoDeEvento) reflect.Type {
	t.Helper()
	for _, f := range archivosGo(t, filepath.Join(carpetaModulos, tipo.paquete)) {
		for _, d := range f.Decls {
			g, ok := d.(*ast.GenDecl)
			if !ok {
				continue
			}
			for _, sp := range g.Specs {
				ts, ok := sp.(*ast.TypeSpec)
				if !ok || ts.Name.Name != tipo.nombre {
					continue
				}
				st, ok := ts.Type.(*ast.StructType)
				if !ok {
					t.Fatalf("%v no es una struct", tipo)
				}
				var campos []reflect.StructField
				for _, c := range st.Fields.List {
					expr, puntero := c.Type, false
					if p, ok := expr.(*ast.StarExpr); ok {
						expr, puntero = p.X, true
					}
					nombre := ""
					switch e := expr.(type) {
					case *ast.Ident:
						nombre = e.Name
					case *ast.SelectorExpr:
						nombre = e.X.(*ast.Ident).Name + "." + e.Sel.Name
					}
					rt := tiposDeCampo[nombre]
					if rt == nil || c.Tag == nil || len(c.Names) != 1 {
						t.Fatalf("%v: campo que la prueba no sabe leer (%q): sumalo acá", tipo, nombre)
					}
					if puntero {
						rt = reflect.PointerTo(rt)
					}
					tag, err := strconv.Unquote(c.Tag.Value)
					if err != nil {
						t.Fatal(err)
					}
					campos = append(campos, reflect.StructField{Name: "C" + strconv.Itoa(len(campos)), Type: rt, Tag: reflect.StructTag(tag)})
				}
				return reflect.StructOf(campos)
			}
		}
	}
	t.Fatalf("no está la estructura %v: si la renombraste, actualizá este contrato", tipo)
	return nil
}

func nombreJSON(c reflect.StructField) string {
	n, _, _ := strings.Cut(c.Tag.Get("json"), ",")
	return n
}

// cargar pone un valor distinto de cero en cada campo.
func cargar(v reflect.Value) {
	switch v.Kind() {
	case reflect.Pointer:
		v.Set(reflect.New(v.Type().Elem()))
		cargar(v.Elem())
	case reflect.Int, reflect.Int64:
		v.SetInt(7)
	case reflect.String:
		v.SetString("x")
	case reflect.Bool:
		v.SetBool(true)
	case reflect.Struct:
		v.Set(reflect.ValueOf(time.Date(2026, 12, 27, 12, 0, 0, 0, time.UTC)))
	}
}

func TestContrato_CamposDeLosEventos(t *testing.T) {
	leidos := map[tipoDeEvento]map[string]bool{}  // lo que algún lector usa de cada emisor
	pedidos := map[tipoDeEvento]map[string]bool{} // lo que cada lector recibe de algún emisor
	for _, l := range lecturas {
		em := reflect.New(estructura(t, l.emisor)).Elem()
		for i := range em.NumField() {
			cargar(em.Field(i))
		}
		cuerpo, err := json.Marshal(em.Interface())
		if err != nil {
			t.Fatal(err)
		}
		lec := reflect.New(estructura(t, l.lector))
		if err := json.Unmarshal(cuerpo, lec.Interface()); err != nil {
			t.Errorf("%v no puede leer lo que manda %v: %v", l.lector, l.emisor, err)
			continue
		}
		if leidos[l.emisor] == nil {
			leidos[l.emisor] = map[string]bool{}
		}
		if pedidos[l.lector] == nil {
			pedidos[l.lector] = map[string]bool{}
		}
		for _, campo := range strings.Fields(l.usa) {
			leidos[l.emisor][campo], pedidos[l.lector][campo] = true, true
			v, hay := lec.Elem(), false
			for i := range v.NumField() {
				if nombreJSON(v.Type().Field(i)) == campo {
					hay = true
					if v.Field(i).IsZero() {
						t.Errorf("%q: %v lo lee en cero; %v no lo manda con ese nombre", campo, l.lector, l.emisor)
					}
				}
			}
			if !hay {
				t.Errorf("%q: %v ya no tiene ese campo", campo, l.lector)
			}
		}
	}
	for emisor, campos := range leidos {
		et := estructura(t, emisor)
		for i := range et.NumField() {
			if n := nombreJSON(et.Field(i)); !campos[n] {
				t.Errorf("%v manda %q y ninguna lectura lo declara: sumalo a lecturas", emisor, n)
			}
		}
	}
	for lector, campos := range pedidos {
		lt := estructura(t, lector)
		for i := range lt.NumField() {
			if n := nombreJSON(lt.Field(i)); !campos[n] {
				t.Errorf("%v lee %q y ningún emisor lo manda", lector, n)
			}
		}
	}
}

// Cada Publicar de un evento del contrato usa una de sus estructuras declaradas (no un mapa ni una struct suelta), y el
// evento va escrito como su constante Evento…: con una variable o un texto, la prueba no sabría cuál es y falla.
// No mira PublicarSiNoHayPendiente (hoy solo lo usa la exportación de PLU, que no tiene contrato de campos).
func TestContrato_LosEmisoresPublicanEsasEstructuras(t *testing.T) {
	vistos := map[string]bool{}
	for ruta, f := range archivosGo(t, carpetaModulos) {
		paquete := filepath.ToSlash(filepath.Dir(ruta))
		ast.Inspect(f, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok || len(call.Args) != 4 {
				return true
			}
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok || sel.Sel.Name != "Publicar" {
				return true
			}
			var nombre string
			switch ev := call.Args[2].(type) {
			case *ast.Ident:
				nombre = ev.Name
			case *ast.SelectorExpr:
				nombre = ev.Sel.Name
			}
			evento, esConstante := strings.CutPrefix(nombre, "Evento")
			if !esConstante {
				// PublicarSiNoHayPendiente le pasa a Publicar el evento que recibió.
				if ruta != "shared/outbox/outbox.go" {
					t.Errorf("%s llama a Publicar con un evento que no es una constante Evento…: la prueba no lo puede controlar", ruta)
				}
				return true
			}
			emisores := emisoresDeEvento[evento]
			if emisores == nil {
				t.Errorf("%s publica %s, que no está en el contrato de campos", ruta, evento)
				return true
			}
			tipo := tipoDelArgumento(call.Args[3])
			e := tipoDeEvento{paquete, tipo}
			if !slices.Contains(emisores, e) {
				t.Errorf("%s publica %s con %q, que no es una de sus estructuras", ruta, evento, tipo)
			}
			vistos[evento+" "+e.paquete+" "+e.nombre] = true
			return true
		})
	}
	for evento, emisores := range emisoresDeEvento {
		for _, e := range emisores {
			if !vistos[evento+" "+e.paquete+" "+e.nombre] {
				t.Errorf("nadie publica %s con %v", evento, e)
			}
		}
	}
}

// tipoDelArgumento: el nombre del tipo de `T{…}` o de una variable armada con `x := T{…}`.
func tipoDelArgumento(e ast.Expr) string {
	if id, ok := e.(*ast.Ident); ok && id.Obj != nil {
		if a, ok := id.Obj.Decl.(*ast.AssignStmt); ok && len(a.Rhs) == 1 {
			e = a.Rhs[0]
		}
	}
	if c, ok := e.(*ast.CompositeLit); ok {
		if id, ok := c.Type.(*ast.Ident); ok {
			return id.Name
		}
	}
	return ""
}

var (
	reCampoDelEvento = regexp.MustCompile(`json_extract\(\s*(?:\w+\.)?payload_json,\s*'\$\.(\w+)'|\bpayload_json\s*->>?\s*'(?:\$\.)?(\w+)'`)
	// Los nombres de evento escritos a mano en un SQL: `evento = 'X'` y `evento IN ('X', 'Y')`.
	reEventoEnSQL   = regexp.MustCompile(`(?i)\bevento\s*(?:=|<>|!=|(?:NOT\s+)?IN\s*\()\s*('\w+'(?:\s*,\s*'\w+')*)`)
	reEntreComillas = regexp.MustCompile(`'(\w+)'`)
)

// Los json_extract (y ->>) sobre el outbox nombran campos que el emisor manda, y los eventos existen.
func TestContrato_ConsultasSobreElPayload(t *testing.T) {
	hay := map[string]map[string]bool{}
	archivos := archivosGo(t, carpetaModulos)
	propios, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, nombre := range propios {
		if strings.HasSuffix(nombre, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(token.NewFileSet(), nombre, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		archivos["cmd/server/"+nombre] = f
	}
	for ruta, f := range archivos {
		ast.Inspect(f, func(n ast.Node) bool {
			if lit, ok := n.(*ast.BasicLit); ok && lit.Kind == token.STRING {
				texto, err := strconv.Unquote(lit.Value)
				if err != nil {
					t.Fatal(err)
				}
				for _, m := range reCampoDelEvento.FindAllStringSubmatch(texto, -1) {
					if hay[ruta] == nil {
						hay[ruta] = map[string]bool{}
					}
					hay[ruta][m[1]+m[2]] = true
				}
				for _, m := range reEventoEnSQL.FindAllStringSubmatch(texto, -1) {
					for _, e := range reEntreComillas.FindAllStringSubmatch(m[1], -1) {
						// PLU no tiene contrato de campos: su lector no está en estas listas.
						if emisoresDeEvento[e[1]] == nil && e[1] != "PLUBalanzaExportacionPedida" {
							t.Errorf("%s consulta el evento %q, que nadie publica", ruta, e[1])
						}
					}
				}
			}
			return true
		})
	}
	for ruta := range hay {
		if camposEnSQL[ruta] == "" {
			t.Errorf("%s saca campos del payload con json_extract: anotalo en camposEnSQL", ruta)
		}
	}
	for ruta, lista := range camposEnSQL {
		if archivos[ruta] == nil {
			t.Fatalf("%s no existe: actualizá camposEnSQL", ruta)
		}
		declarados := map[string]bool{}
		for _, ec := range strings.Fields(lista) {
			evento, campo, _ := strings.Cut(ec, ".")
			declarados[campo] = true
			if !hay[ruta][campo] {
				t.Errorf("%s ya no consulta $.%s: sacalo de camposEnSQL", ruta, campo)
			}
			if len(emisoresDeEvento[evento]) == 0 {
				t.Errorf("%s: evento desconocido %q", ruta, evento)
			}
			for _, e := range emisoresDeEvento[evento] {
				et, manda := estructura(t, e), false
				for i := range et.NumField() {
					manda = manda || nombreJSON(et.Field(i)) == campo
				}
				if !manda {
					t.Errorf("%s consulta $.%s de %s y %v no lo manda", ruta, campo, evento, e)
				}
			}
		}
		for campo := range hay[ruta] {
			if !declarados[campo] {
				t.Errorf("%s consulta $.%s sin decir de qué evento: sumalo a camposEnSQL", ruta, campo)
			}
		}
	}
}
