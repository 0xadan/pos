// RNF-07 y CLAUDE.md (monolito modular), auditoría 2026-12-26 (B-101a, MOD-01):
// los imports entre módulos ya se controlan (modulos_test.go), pero la base es
// una sola y el SQL cruza igual. Esta prueba anota qué módulo nombra qué tabla
// ajena HOY y falla si aparece un cruce nuevo o si uno de la lista ya no está.
// Las lecturas se controlan por módulo y tabla; las escrituras (inserta,
// actualiza, borra), además por archivo y cantidad de sentencias.
//
// Lee los textos del código Go, uniendo los literales que se suman en una misma
// expresión. No ve: la tabla puesta por una constante, una variable o un %s; lo
// que se arma por partes (+=, strings.Builder); los triggers y las vistas de las
// migraciones (por ejemplo los de 0128, que hacen que un UPDATE de producto
// escriba oferta_item).
package internal_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// duenoDeTabla: el módulo que principalmente escribe cada tabla o vista.
var duenoDeTabla = map[string][]string{
	"backups": {"backup", "backup_subida", "drive_conexion"},
	"catalogo": {"anotacion_celular", "cache_ean", "categoria", "codigo_barra", "cola_etiqueta", "compra", "compra_anulacion", "compra_item",
		"compra_pedido_cambio", "compra_pedido_vigente", "conteo_stock", "conteo_stock_renglon", "control_gondola", "faltante_anotado", "grupo_precio", "historial_precio",
		"importacion_mapeo", "impuesto_compra", "lista_proveedor_carga", "lista_proveedor_item", "modelo_cartel",
		"modelo_etiqueta", "movimiento_stock", "pago_pendiente_proveedor", "pedido_proveedor",
		"pedido_proveedor_item", "pedido_encargo", "pedido_encargo_cierre",
		"pedido_encargo_foto", "pedido_encargo_respuesta", "pedido_recepcion", "pedido_recepcion_foto", "pedido_recepcion_item", "producto", "proveedor", "rubro", "sinonimo",
		"solicitud_celular"},
	"compras_ia": {"asistente_adjunto", "asistente_conversacion", "asistente_mensaje", "asistente_paso",
		"asistente_texto_pedido", "foto_quitar_fondo_uso", "lectura_boleta", "lectura_boleta_resultado",
		"lectura_boleta_revision", "lectura_lista", "lectura_lista_resultado", "llm_clave_rechazo"},
	"contabilidad": {"ajuste_cc_facturado", "anulacion_cobro_cc", "arqueo_detalle",
		"caja_turno", "caja_turno_mas_usado", "cargo_cc_facturacion", "cliente", "cobro_cc_excedente",
		"cobro_cc_factura", "cobro_cc_facturable", "conciliacion_lote", "control_lote", "control_lote_cierre",
		"correccion_deuda_inicial", "espera_transferencia_cc", "imputacion_cc", "imputacion_cc_anulada",
		"imputacion_cc_refacturada",
		"imputacion_cc_vigente", "imputacion_facturable", "intento_cobro_cc", "merma_consumo",
		"movimiento_caja", "movimiento_cc", "movimiento_cc_anulado", "nota_turno", "pago", "pago_celular"},
	"fiscal": {"arca_condicion_iva", "comprobante_fiscal", "cuit_monotributo", "cuit_rubro", "devolucion_nc",
		"entorno_arca", "facturado_externo", "nota_credito_cc", "nota_credito_venta", "tope_monotributo",
		"venta_refacturable"},
	"ofertas": {"cola_cartel", "diseno_publicacion", "modelo_cartel_fijo",
		"modelo_cartel_predeterminado", "oferta", "oferta_apagada", "oferta_aviso", "oferta_cartel", "oferta_costo_autorizado", "oferta_escalon", "oferta_item",
		"oferta_participante", "oferta_participante_vigente",
		"sorteo", "sorteo_anulacion", "sorteo_cupon", "sorteo_impresion", "sorteo_numero", "sorteo_premio", "sorteo_resultado",
		"sorteo_retiro"},
	"pagos": {"cobro_recibido", "cobro_recibido_consulta", "cobro_retencion", "cobro_ticket_espera",
		"comision_cobro", "comision_informada", "cuenta_cobro", "intento_cobro", "pago_sin_union", "transferencia_a_elegir"},
	"pos": {"devolucion", "devolucion_item", "devolucion_tramo", "item_venta", "item_venta_monto", "venta", "venta_contingencia", "venta_contingencia_anulada", "ventas_en_celular"},
	// secreto no tiene un módulo que la escriba más que los demás: cada uno guarda
	// sus propios propósitos (backups y compras_ia), así que es de todos (shared).
	"shared": {"ajuste_sistema", "dispositivo", "log_auditoria", "outbox", "primer_uso_dato", "secreto", "usuario"},
}

// lecturasPermitidas: "<módulo> lee <tabla ajena>", tal como está hoy. "cmd" es
// cmd/server. Sacar un renglón siempre está bien; agregar uno es una decisión.
var lecturasPermitidas = []string{
	"backups lee caja_turno",
	"backups lee log_auditoria",
	"backups lee secreto",
	"backups lee usuario",
	"catalogo lee cuenta_cobro",
	"catalogo lee cuit_rubro",
	"catalogo lee item_venta",
	"catalogo lee log_auditoria",
	"catalogo lee merma_consumo",
	"catalogo lee usuario",
	"catalogo lee venta",
	"cmd lee caja_turno",
	"cmd lee codigo_barra",
	"cmd lee comprobante_fiscal",
	"cmd lee cuenta_cobro",
	"cmd lee intento_cobro",
	"cmd lee intento_cobro_cc",
	"cmd lee outbox",
	"cmd lee pago",
	"cmd lee transferencia_a_elegir",
	"cmd lee usuario",
	"compras_ia lee secreto",
	"contabilidad lee ajuste_sistema",
	"contabilidad lee categoria",
	"contabilidad lee cobro_recibido",
	"contabilidad lee codigo_barra",
	"contabilidad lee comprobante_fiscal",
	"contabilidad lee cuenta_cobro",
	"contabilidad lee devolucion",
	"contabilidad lee devolucion_tramo",
	"contabilidad lee dispositivo",
	"contabilidad lee intento_cobro",
	"contabilidad lee item_venta",
	"contabilidad lee log_auditoria",
	"contabilidad lee outbox",
	"contabilidad lee producto",
	"contabilidad lee proveedor",
	"contabilidad lee transferencia_a_elegir",
	"contabilidad lee usuario",
	"contabilidad lee venta",
	"fiscal lee ajuste_cc_facturado",
	"fiscal lee anulacion_cobro_cc",
	"fiscal lee cliente",
	"fiscal lee cobro_cc_excedente",
	"fiscal lee cobro_cc_factura",
	"fiscal lee cobro_cc_facturable",
	"fiscal lee cobro_recibido",
	"fiscal lee cobro_recibido_consulta",
	"fiscal lee cuenta_cobro",
	"fiscal lee devolucion",
	"fiscal lee imputacion_cc",
	"fiscal lee intento_cobro",
	"fiscal lee intento_cobro_cc",
	"fiscal lee item_venta",
	"fiscal lee log_auditoria",
	"fiscal lee movimiento_cc",
	"fiscal lee outbox",
	"fiscal lee pago",
	"fiscal lee rubro",
	"fiscal lee transferencia_a_elegir",
	"fiscal lee venta",
	"hardware lee cobro_recibido",
	"hardware lee comprobante_fiscal",
	"hardware lee outbox",
	"hardware lee pago",
	"hardware lee venta",
	"ofertas lee grupo_precio",
	"ofertas lee item_venta",
	"ofertas lee modelo_cartel",
	"ofertas lee usuario",
	"pagos lee anulacion_cobro_cc",
	"pagos lee cargo_cc_facturacion",
	"pagos lee cliente",
	"pagos lee comprobante_fiscal",
	"pagos lee cuit_monotributo",
	"pagos lee cuit_rubro",
	"pagos lee devolucion",
	"pagos lee devolucion_tramo",
	"pagos lee espera_transferencia_cc",
	"pagos lee imputacion_cc_vigente",
	"pagos lee intento_cobro_cc",
	"pagos lee log_auditoria",
	"pagos lee movimiento_cc",
	"pagos lee outbox",
	"pagos lee pago",
	"pagos lee rubro",
	"pagos lee usuario",
	"pagos lee venta",
	"pagos lee ventas_en_celular", // qué cobros frena el Cierre Z (RN-28.7)
	"pos lee anulacion_cobro_cc",
	"pos lee caja_turno", // si el sistema se prendió con el turno abierto (RN-28.9)
	"pos lee categoria",
	"pos lee cliente",
	"pos lee cobro_recibido",
	"pos lee comprobante_fiscal",
	"pos lee cuenta_cobro",
	"pos lee dispositivo", // el nombre del celular con ventas sin pasar (RN-28.9)
	"pos lee intento_cobro",
	"pos lee log_auditoria",
	"pos lee oferta",
	"pos lee oferta_item",
	"pos lee outbox",
	"pos lee pago",
	"pos lee producto",
	"pos lee rubro",
	"pos lee usuario",
	"shared lee cliente",
	"shared lee comprobante_fiscal",
	"shared lee cuenta_cobro",
	"shared lee producto",
	"shared lee proveedor",
	"shared lee venta",
}

// escritura es un cruce de escritura permitido: dónde vive y cuántas sentencias.
// deuda es el hallazgo que pide sacarlo.
type escritura struct {
	cruce   string // "<módulo> inserta|actualiza|borra <tabla ajena>"
	archivo string
	veces   int
	deuda   string
	nota    string
}

var escriturasPermitidas = []escritura{
	// secreto: cada módulo escribe las filas de sus propósitos.
	{cruce: "backups inserta secreto", archivo: "internal/backups/adaptadores/sqlite/frase.go", veces: 1},
	{cruce: "backups inserta secreto", archivo: "internal/backups/adaptadores/sqlite/secretos.go", veces: 1},
	{cruce: "backups actualiza secreto", archivo: "internal/backups/adaptadores/sqlite/frase.go", veces: 1},
	{cruce: "backups actualiza secreto", archivo: "internal/backups/adaptadores/sqlite/secretos.go", veces: 1},
	{cruce: "backups borra secreto", archivo: "internal/backups/adaptadores/sqlite/secretos.go", veces: 1},
	{cruce: "compras_ia inserta secreto", archivo: "internal/compras_ia/adaptadores/sqlite/clave.go", veces: 1},
	{cruce: "compras_ia actualiza secreto", archivo: "internal/compras_ia/adaptadores/sqlite/clave.go", veces: 1},
	{cruce: "compras_ia borra secreto", archivo: "internal/compras_ia/adaptadores/sqlite/clave.go", veces: 1},
	{cruce: "contabilidad inserta ajuste_sistema", archivo: "internal/contabilidad/adaptadores/sqlite/limite_defecto.go", veces: 1},
	{cruce: "contabilidad actualiza ajuste_sistema", archivo: "internal/contabilidad/adaptadores/sqlite/limite_defecto.go", veces: 1},
	{cruce: "contabilidad borra ajuste_sistema", archivo: "internal/contabilidad/adaptadores/sqlite/limite_defecto.go", veces: 1},
	// Deuda conocida: escrituras en la tabla de otro que hay que pasar por su puerto.
	{cruce: "fiscal actualiza cobro_recibido", archivo: "internal/fiscal/servicio/facturacion_cobro.go", veces: 1, deuda: "MOD-02"},
	{cruce: "pagos actualiza pago", archivo: "internal/pagos/adaptadores/sqlite/cobros_recibidos.go", veces: 1, deuda: "MOD-02"},
	{cruce: "pagos actualiza pago", archivo: "internal/pagos/adaptadores/sqlite/intentos.go", veces: 1, deuda: "MOD-02"},
	{cruce: "pagos inserta cuit_monotributo", archivo: "internal/pagos/adaptadores/sqlite/repositorio.go", veces: 1},
	{cruce: "pagos actualiza cuit_monotributo", archivo: "internal/pagos/adaptadores/sqlite/repositorio.go", veces: 3},
	{cruce: "fiscal actualiza outbox", archivo: "internal/fiscal/adaptadores/sqlite/contingencia.go", veces: 1},
	// Propias del subcomando "pos-server homologacion" (base de prueba aparte): valen solo para estos archivos.
	{cruce: "fiscal inserta cobro_recibido", archivo: "internal/fiscal/adaptadores/sqlite/homologacion.go", veces: 1, nota: "homologación"},
	{cruce: "fiscal inserta cuenta_cobro", archivo: "internal/fiscal/adaptadores/sqlite/homologacion.go", veces: 1, nota: "homologación"},
	{cruce: "cmd inserta cuit_monotributo", archivo: "cmd/server/homologacion.go", veces: 1, nota: "homologación"},
	{cruce: "cmd actualiza comprobante_fiscal", archivo: "cmd/server/homologacion.go", veces: 1, nota: "homologación"},
	// cmd/server: restaurar un backup (antes de arrancar) y la siembra de las pruebas e2e (build tag e2e).
	{cruce: "cmd actualiza outbox", archivo: "cmd/server/restaurarbackup_fiscal.go", veces: 1, nota: "restaurar"},
	{cruce: "cmd actualiza cuenta_cobro", archivo: "cmd/server/restaurarbackup_fiscal.go", veces: 1, nota: "restaurar"},
	{cruce: "cmd inserta ajuste_sistema", archivo: "cmd/server/semilla_e2e.go", veces: 1, nota: "solo e2e"},
	{cruce: "cmd inserta cuit_monotributo", archivo: "cmd/server/semilla_e2e.go", veces: 1, nota: "solo e2e"},
}

var (
	reDDL = regexp.MustCompile(`(?i)\b(?:CREATE\s+(?:VIRTUAL\s+)?(?:TABLE|VIEW)\s+(?:IF\s+NOT\s+EXISTS\s+)?(\w+)` +
		`|DROP\s+(?:TABLE|VIEW)\s+(?:IF\s+EXISTS\s+)?(\w+)|ALTER\s+TABLE\s+(\w+)\s+RENAME\s+TO\s+(\w+))`)
	reComentarioSQL = regexp.MustCompile(`--[^\n]*`)
	// prefijo: esquema main y comillas, opcionales.
	prefijoSQL    = `(?:"?main"?\s*\.\s*)?"?(\w+)"?`
	reUsoSQL      = regexp.MustCompile(`(?i)\b(FROM|JOIN|INTO|UPDATE(?:\s+OR\s+\w+)?)\s+` + prefijoSQL)
	reBorradoSQL  = regexp.MustCompile(`(?i)\bDELETE\s+FROM\s+` + prefijoSQL)
	reJoinPorComa = regexp.MustCompile(`(?i)^(?:\s+(?:AS\s+)?\w+)?\s*,\s*` + prefijoSQL)
	reActualizaSi = regexp.MustCompile(`(?i)\bDO\s+UPDATE\b`)
)

// tablasDeLasMigraciones arma las tablas y vistas que quedan al final.
func tablasDeLasMigraciones(t *testing.T) map[string]bool {
	t.Helper()
	archivos, err := filepath.Glob(filepath.Join("..", "migrations", "*.sql"))
	if err != nil || len(archivos) == 0 {
		t.Fatalf("migraciones: %v (%d archivos)", err, len(archivos))
	}
	sort.Strings(archivos)
	tablas := map[string]bool{}
	for _, a := range archivos {
		b, err := os.ReadFile(a)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range reDDL.FindAllStringSubmatch(reComentarioSQL.ReplaceAllString(string(b), ""), -1) {
			switch {
			case m[1] != "":
				tablas[m[1]] = true
			case m[2] != "":
				delete(tablas, m[2])
			default:
				delete(tablas, m[3])
				tablas[m[4]] = true
			}
		}
	}
	return tablas
}

// textosDe devuelve cada expresión de texto del archivo, con los literales que se
// suman unidos ("… JOIN " + "venta"). Lo que no es un literal queda como "?".
func textosDe(f *ast.File) []string {
	var textos []string
	var recorrer func(ast.Node) bool
	recorrer = func(n ast.Node) bool {
		e, ok := n.(ast.Expr)
		if !ok {
			return true
		}
		if b, ok := e.(*ast.BinaryExpr); ok && b.Op == token.ADD {
			var partes strings.Builder
			var otros []ast.Expr
			hayTexto := false
			var sumar func(ast.Expr)
			sumar = func(x ast.Expr) {
				switch v := x.(type) {
				case *ast.BinaryExpr:
					if v.Op == token.ADD {
						sumar(v.X)
						sumar(v.Y)
						return
					}
				case *ast.ParenExpr:
					sumar(v.X)
					return
				case *ast.BasicLit:
					if s, err := strconv.Unquote(v.Value); v.Kind == token.STRING && err == nil {
						partes.WriteString(s)
						hayTexto = true
						return
					}
				}
				partes.WriteString(" ? ")
				otros = append(otros, x)
			}
			sumar(b)
			if hayTexto {
				textos = append(textos, partes.String())
			}
			for _, x := range otros {
				ast.Inspect(x, recorrer)
			}
			return false
		}
		if lit, ok := e.(*ast.BasicLit); ok && lit.Kind == token.STRING {
			if s, err := strconv.Unquote(lit.Value); err == nil {
				textos = append(textos, s)
			}
		}
		return true
	}
	ast.Inspect(f, recorrer)
	return textos
}

// anotarUsos llama a anotar por cada tabla que nombra una sentencia.
func anotarUsos(s string, anotar func(verbo, tabla string)) {
	s = reComentarioSQL.ReplaceAllString(s, "")
	for _, m := range reBorradoSQL.FindAllStringSubmatch(s, -1) {
		anotar("borra", m[1])
	}
	s = reBorradoSQL.ReplaceAllString(s, " ")
	for _, i := range reUsoSQL.FindAllStringSubmatchIndex(s, -1) {
		orden, tabla, resto := strings.ToUpper(s[i[2]:i[3]]), s[i[4]:i[5]], s[i[1]:]
		switch {
		case orden == "FROM" || orden == "JOIN":
			anotar("lee", tabla)
			for m := reJoinPorComa.FindStringSubmatch(resto); m != nil; m = reJoinPorComa.FindStringSubmatch(resto) {
				anotar("lee", m[1])
				resto = resto[len(m[0]):]
			}
		case orden == "INTO":
			anotar("inserta", tabla)
			if reActualizaSi.MatchString(resto) {
				anotar("actualiza", tabla)
			}
		default:
			anotar("actualiza", tabla)
		}
	}
}

// usosDeTablas recorre los textos de cada módulo y de cmd/server (sin pruebas ni
// paquetes de ayuda "…test") y devuelve "<módulo> <verbo> <tabla>" → archivo →
// cantidad de sentencias.
func usosDeTablas(t *testing.T, tablas map[string]bool) map[string]map[string]int {
	t.Helper()
	usos := map[string]map[string]int{}
	raices := map[string]string{"cmd": filepath.Join("..", "cmd", "server")}
	for _, mod := range modulosRNF07 {
		raices[mod] = mod
	}
	for mod, raiz := range raices {
		err := filepath.WalkDir(raiz, func(ruta string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				if strings.HasSuffix(d.Name(), "test") || d.Name() == "testdata" {
					return filepath.SkipDir
				}
				return nil
			}
			if filepath.Ext(ruta) != ".go" || strings.HasSuffix(ruta, "_test.go") {
				return nil
			}
			f, err := parser.ParseFile(token.NewFileSet(), ruta, nil, 0)
			if err != nil {
				return err
			}
			archivo := filepath.ToSlash(filepath.Join("internal", ruta))
			for _, s := range textosDe(f) {
				anotarUsos(s, func(verbo, tabla string) {
					if !tablas[tabla] {
						return
					}
					u := mod + " " + verbo + " " + tabla
					if usos[u] == nil {
						usos[u] = map[string]int{}
					}
					usos[u][archivo]++
				})
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	return usos
}

func TestExtractorDeSQL(t *testing.T) {
	f, err := parser.ParseFile(token.NewFileSet(), "x.go", `package x
var a = "SELECT 1 FROM venta v JOIN " + "pago p ON 1" + f("DELETE FROM main.cliente")
var b = `+"`"+`SELECT 1 FROM "rubro" r, main.producto AS p, usuario WHERE x IN (1, 2)`+"`"+`
var c = "INSERT INTO secreto (a) VALUES (1) ON CONFLICT (a) DO UPDATE SET a = 1"
var d = "UPDATE OR IGNORE " + "\"outbox\" SET a = 1"
`, 0)
	if err != nil {
		t.Fatal(err)
	}
	var vistos []string
	for _, s := range textosDe(f) {
		anotarUsos(s, func(verbo, tabla string) { vistos = append(vistos, verbo+" "+tabla) })
	}
	sort.Strings(vistos)
	quiero := []string{"actualiza outbox", "actualiza secreto", "borra cliente", "inserta secreto", "lee pago",
		"lee producto", "lee rubro", "lee usuario", "lee venta"}
	// "DO UPDATE SET" también da "actualiza SET"; no es una tabla y el recorrido lo descarta.
	vistos = slices.DeleteFunc(vistos, func(v string) bool { return v == "actualiza SET" })
	if !slices.Equal(vistos, quiero) {
		t.Errorf("usos = %q\nquiero %q", vistos, quiero)
	}
}

func TestCrucesDeTablasEntreModulos(t *testing.T) {
	tablas := tablasDeLasMigraciones(t)

	dueno := map[string]string{}
	for mod, lista := range duenoDeTabla {
		for _, tabla := range lista {
			if otro, ya := dueno[tabla]; ya {
				t.Errorf("la tabla %s tiene dos dueños (%s y %s)", tabla, otro, mod)
			}
			dueno[tabla] = mod
			if !tablas[tabla] {
				t.Errorf("duenoDeTabla nombra %s, que ya no está en las migraciones: sacala", tabla)
			}
		}
	}
	for tabla := range tablas {
		if dueno[tabla] == "" {
			t.Errorf("la tabla %s no tiene dueño: anotala en duenoDeTabla con el módulo que la escribe", tabla)
		}
	}

	usos := usosDeTablas(t, tablas)
	// Control: que la prueba mire SQL de verdad.
	for _, u := range []string{"pos inserta venta", "catalogo lee producto", "fiscal inserta comprobante_fiscal", "cmd actualiza outbox"} {
		if usos[u] == nil {
			t.Fatalf("no se encontró %q: la prueba no está leyendo el SQL", u)
		}
	}

	var hoy []string
	for u := range usos {
		p := strings.Fields(u)
		if dueno[p[2]] != "" && dueno[p[2]] != p[0] {
			hoy = append(hoy, u)
		}
	}
	sort.Strings(hoy)
	permitidas := map[string]escritura{} // "<cruce> en <archivo>"
	for _, e := range escriturasPermitidas {
		permitidas[e.cruce+" en "+e.archivo] = e
	}
	vistas := map[string]bool{}
	for _, u := range hoy {
		p := strings.Fields(u)
		archivos := slices.Sorted(maps.Keys(usos[u]))
		if p[1] == "lee" {
			if !slices.Contains(lecturasPermitidas, u) {
				t.Errorf("cruce nuevo: %q (%s; la tabla es de %s). Pedile el dato a %s por un puerto del dominio; "+
					"si de verdad tiene que ser SQL directo, sumá el renglón a lecturasPermitidas y decilo en la revisión.",
					u, strings.Join(archivos, ", "), dueno[p[2]], dueno[p[2]])
			}
			continue
		}
		for _, a := range archivos {
			clave := u + " en " + a
			vistas[clave] = true
			e, esta := permitidas[clave]
			switch {
			case !esta:
				t.Errorf("escritura cruzada nueva: %q (%d; la tabla es de %s). Pedile el cambio a %s por un puerto "+
					"del dominio o sumalo a escriturasPermitidas y decilo en la revisión.", clave, usos[u][a], dueno[p[2]], dueno[p[2]])
			case e.veces != usos[u][a]:
				marca := ""
				if e.deuda != "" {
					marca = " (deuda: " + e.deuda + ", no sumar más)"
				}
				t.Errorf("%q: hay %d sentencias y escriturasPermitidas dice %d%s", clave, usos[u][a], e.veces, marca)
			}
		}
	}
	for _, u := range lecturasPermitidas {
		if !slices.Contains(hoy, u) {
			t.Errorf("el cruce %q ya no existe: sacalo de lecturasPermitidas para que la lista no quede vieja", u)
		}
	}
	for _, e := range escriturasPermitidas {
		if clave := e.cruce + " en " + e.archivo; !vistas[clave] {
			marca := ""
			if e.deuda != "" {
				marca = " (deuda: " + e.deuda + " saldada)"
			}
			t.Errorf("la escritura %q ya no existe%s: sacala de escriturasPermitidas", clave, marca)
		}
	}
}
