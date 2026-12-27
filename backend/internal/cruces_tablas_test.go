// RNF-07 y CLAUDE.md (monolito modular), auditoría 2026-12-26 (B-101a, MOD-01):
// los imports entre módulos ya se controlan (modulos_test.go), pero la base es
// una sola y el SQL cruza igual. Esta prueba anota qué módulo nombra qué tabla
// ajena HOY y falla si aparece un cruce nuevo o si uno de la lista ya no está.
package internal_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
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
	"catalogo": {"cache_ean", "categoria", "codigo_barra", "cola_etiqueta", "compra", "compra_anulacion", "compra_item",
		"compra_pedido_cambio", "compra_pedido_vigente", "faltante_anotado", "grupo_precio", "historial_precio",
		"importacion_mapeo", "impuesto_compra", "lista_proveedor_carga", "lista_proveedor_item", "modelo_cartel",
		"modelo_etiqueta", "movimiento_stock", "pago_pendiente_proveedor", "pedido_proveedor",
		"pedido_proveedor_item", "producto", "proveedor", "rubro", "sinonimo"},
	"compras_ia": {"asistente_adjunto", "asistente_conversacion", "asistente_mensaje", "asistente_paso",
		"asistente_texto_pedido", "foto_quitar_fondo_uso", "lectura_boleta", "lectura_boleta_resultado",
		"lectura_boleta_revision", "lectura_lista", "lectura_lista_resultado", "llm_clave_rechazo"},
	"contabilidad": {"ajuste_cc_facturado", "ajuste_sistema", "anulacion_cobro_cc", "arqueo_detalle",
		"caja_turno", "caja_turno_mas_usado", "cargo_cc_facturacion", "cliente", "cobro_cc_excedente",
		"cobro_cc_factura", "cobro_cc_facturable", "conciliacion_lote", "control_lote", "control_lote_cierre",
		"correccion_deuda_inicial", "espera_transferencia_cc", "imputacion_cc", "imputacion_cc_anulada",
		"imputacion_cc_refacturada",
		"imputacion_cc_vigente", "imputacion_facturable", "intento_cobro_cc", "merma_consumo",
		"movimiento_caja", "movimiento_cc", "movimiento_cc_anulado", "nota_turno", "pago"},
	"fiscal": {"arca_condicion_iva", "comprobante_fiscal", "cuit_monotributo", "cuit_rubro", "devolucion_nc",
		"entorno_arca", "facturado_externo", "nota_credito_cc", "nota_credito_venta", "tope_monotributo",
		"venta_refacturable"},
	"ofertas": {"cola_cartel", "diseno_publicacion", "modelo_cartel_fijo",
		"modelo_cartel_predeterminado", "oferta", "oferta_aviso", "oferta_cartel", "oferta_item"},
	"pagos": {"cobro_recibido", "cobro_recibido_consulta", "cobro_retencion", "cobro_ticket_espera",
		"comision_cobro", "comision_informada", "cuenta_cobro", "intento_cobro", "transferencia_a_elegir"},
	"pos":    {"devolucion", "devolucion_item", "devolucion_tramo", "item_venta", "venta"},
	"shared": {"dispositivo", "log_auditoria", "outbox", "primer_uso_dato", "secreto", "usuario"},
}

// crucesPermitidos: "<módulo> lee|escribe <tabla ajena>", tal como está hoy.
// Sacar un renglón siempre está bien; agregar uno es una decisión.
var crucesPermitidos = []string{
	"backups escribe secreto",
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
	"compras_ia escribe secreto",
	"compras_ia lee secreto",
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
	"fiscal escribe cobro_recibido",
	"fiscal escribe cuenta_cobro",
	"fiscal escribe outbox",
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
	"pagos escribe cuit_monotributo",
	"pagos escribe pago",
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
	"pos lee anulacion_cobro_cc",
	"pos lee categoria",
	"pos lee cliente",
	"pos lee cobro_recibido",
	"pos lee comprobante_fiscal",
	"pos lee cuenta_cobro",
	"pos lee intento_cobro",
	"pos lee log_auditoria",
	"pos lee oferta",
	"pos lee oferta_item",
	"pos lee outbox",
	"pos lee pago",
	"pos lee producto",
	"pos lee rubro",
	"pos lee usuario",
	"shared escribe ajuste_sistema",
	"shared lee ajuste_sistema",
	"shared lee cliente",
	"shared lee comprobante_fiscal",
	"shared lee cuenta_cobro",
	"shared lee producto",
	"shared lee proveedor",
	"shared lee venta",
}

var (
	reDDL = regexp.MustCompile(`(?i)\b(?:CREATE\s+(?:VIRTUAL\s+)?(?:TABLE|VIEW)\s+(?:IF\s+NOT\s+EXISTS\s+)?(\w+)` +
		`|DROP\s+(?:TABLE|VIEW)\s+(?:IF\s+EXISTS\s+)?(\w+)|ALTER\s+TABLE\s+(\w+)\s+RENAME\s+TO\s+(\w+))`)
	reComentarioSQL = regexp.MustCompile(`--[^\n]*`)
	reUsoSQL        = regexp.MustCompile(`(?i)\b(FROM|JOIN|INTO|UPDATE(?:\s+OR\s+\w+)?)\s+(\w+)`)
	reBorradoSQL    = regexp.MustCompile(`(?i)\bDELETE\s+FROM\s+(\w+)`)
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

// usosDeTablas recorre los textos de cada módulo (sin pruebas ni paquetes de
// ayuda "…test") y devuelve "<módulo> lee|escribe <tabla>" → un archivo.
func usosDeTablas(t *testing.T, tablas map[string]bool) map[string]string {
	t.Helper()
	usos := map[string]string{}
	for _, mod := range modulosRNF07 {
		err := filepath.WalkDir(mod, func(ruta string, d fs.DirEntry, err error) error {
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
			ast.Inspect(f, func(n ast.Node) bool {
				lit, ok := n.(*ast.BasicLit)
				if !ok || lit.Kind != token.STRING {
					return true
				}
				s, err := strconv.Unquote(lit.Value)
				if err != nil {
					return true
				}
				s = reComentarioSQL.ReplaceAllString(s, "")
				anotar := func(verbo, tabla string) {
					if tablas[tabla] {
						usos[mod+" "+verbo+" "+tabla] = ruta
					}
				}
				for _, m := range reBorradoSQL.FindAllStringSubmatch(s, -1) {
					anotar("escribe", m[1])
				}
				s = reBorradoSQL.ReplaceAllString(s, " ")
				for _, m := range reUsoSQL.FindAllStringSubmatch(s, -1) {
					verbo := "escribe"
					if v := strings.ToUpper(m[1]); v == "FROM" || v == "JOIN" {
						verbo = "lee"
					}
					anotar(verbo, m[2])
				}
				return true
			})
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	return usos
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
	for _, u := range []string{"pos escribe venta", "catalogo lee producto", "fiscal escribe comprobante_fiscal"} {
		if usos[u] == "" {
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
	for _, u := range hoy {
		if !slices.Contains(crucesPermitidos, u) {
			p := strings.Fields(u)
			t.Errorf("cruce nuevo: %q (%s; la tabla es de %s). Pedile el dato o el cambio a %s por un puerto "+
				"del dominio; si de verdad tiene que ser SQL directo, sumá el renglón a crucesPermitidos y decilo en la revisión.",
				u, usos[u], dueno[p[2]], dueno[p[2]])
		}
	}
	for _, u := range crucesPermitidos {
		if !slices.Contains(hoy, u) {
			t.Errorf("el cruce %q ya no existe: sacalo de crucesPermitidos para que la lista no quede vieja", u)
		}
	}
}
