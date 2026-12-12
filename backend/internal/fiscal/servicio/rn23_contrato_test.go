// RN-23 RN-09 RF-81 7.4 ADR 0047 @PC-3 (corrección H2 de PC-3): contrato entre pagos (ElegibleRN23, dueña de la
// máquina de estados del cobro recibido) y fiscal (EvaluarCobroRecibido, pasarCobro). El vector común es
// testdata/fiscal/rn23_elegibilidad.json; RN-09 es la regla real fiscaldominio.ExigeIdentificacion (sin copia local).
package servicio_test

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
	"time"

	fiscaldominio "pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/fiscal/fiscaltest"
	"pos/backend/internal/fiscal/servicio"
	pagosdominio "pos/backend/internal/pagos/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

type casoRN23 struct {
	Nombre       string  `json:"nombre"`
	Tipo         string  `json:"tipo"`
	Vinculado    bool    `json:"vinculado"`
	CuentaActiva bool    `json:"cuenta_activa"`
	Desde        int64   `json:"desde"`
	FechaPago    int64   `json:"fecha_pago"`
	Monto        int64   `json:"monto"`
	Tope         *int64  `json:"tope"`
	Elegible     bool    `json:"elegible"`
	Motivo       *string `json:"motivo"`
	Accion       *string `json:"accion"`
}

func leerVectorRN23(t *testing.T) (time.Time, []casoRN23) {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "testdata", "fiscal", "rn23_elegibilidad.json"))
	if err != nil {
		t.Fatal(err)
	}
	var v struct {
		Ahora time.Time  `json:"ahora"`
		Casos []casoRN23 `json:"casos"`
	}
	if err := json.Unmarshal(b, &v); err != nil {
		t.Fatal(err)
	}
	if v.Ahora.IsZero() || len(v.Casos) < 19 {
		t.Fatalf("vector incompleto: ahora=%v, %d casos; quiero ahora fijo y al menos 19", v.Ahora, len(v.Casos))
	}
	for _, c := range v.Casos {
		if c.Tope == nil {
			t.Fatalf("%s: el vector exige `tope` numérico (A2)", c.Nombre)
		}
	}
	return v.Ahora, v.Casos
}

func seg(ahora time.Time, s int64) time.Time { return ahora.Add(time.Duration(s) * time.Second) }

func pagosDelCaso(c casoRN23, ahora time.Time) (pagosdominio.CobroRecibido, pagosdominio.ConfigFacturacionCuenta) {
	cobro := pagosdominio.CobroRecibido{ID: 1, Tipo: pagosdominio.TipoCobroRecibido(c.Tipo), Monto: dinero.Centavos(c.Monto),
		FechaPago: seg(ahora, c.FechaPago), Estado: pagosdominio.CobroRecibidoRecibido}
	if c.Vinculado {
		id := int64(9)
		cobro.PagoID = &id
	}
	return cobro, pagosdominio.ConfigFacturacionCuenta{Activo: c.CuentaActiva, Desde: seg(ahora, c.Desde), RubroID: 1}
}

func fiscalDelCaso(c casoRN23, ahora time.Time) fiscaldominio.CobroAEvaluar {
	desde := seg(ahora, c.Desde)
	return fiscaldominio.CobroAEvaluar{Existe: true, Estado: string(pagosdominio.CobroRecibidoRecibido), Tipo: c.Tipo,
		MontoCentavos: dinero.Centavos(c.Monto), FechaPago: seg(ahora, c.FechaPago), Vinculado: c.Vinculado,
		CuentaActiva: c.CuentaActiva, FacturarDesde: &desde, RubroHabilitado: true, TopeCentavos: c.Tope}
}

// RN-23 RN-09 CP-50: las dos implementaciones dan lo mismo en cada caso del vector; motivo y acción solo en una causa.
func TestContratoRN23_VectorPagosYFiscal(t *testing.T) {
	ahora, casos := leerVectorRN23(t)
	for _, c := range casos {
		t.Run(c.Nombre, func(t *testing.T) {
			cobro, cfg := pagosDelCaso(c, ahora)
			ok, motivo := pagosdominio.ElegibleRN23(cobro, cfg, dinero.Centavos(*c.Tope), fiscaldominio.ExigeIdentificacion, ahora)
			if ok != c.Elegible {
				t.Errorf("pagos ElegibleRN23 = %v (motivo %q); quiero %v", ok, motivo, c.Elegible)
			}
			if c.Motivo != nil && string(motivo) != *c.Motivo {
				t.Errorf("pagos motivo = %q; quiero %q", motivo, *c.Motivo)
			}
			accion, cierre := fiscaldominio.EvaluarCobroRecibido(fiscalDelCaso(c, ahora), ahora)
			if (accion == fiscaldominio.CobroFacturar) != c.Elegible {
				t.Errorf("fiscal EvaluarCobroRecibido = %v (%q); facturar debería ser %v", accion, cierre, c.Elegible)
			}
			if c.Accion != nil {
				nombres := map[fiscaldominio.AccionCobro]string{fiscaldominio.CobroFacturar: "facturar", fiscaldominio.CobroARevisar: "a_revisar", fiscaldominio.CobroOmitir: "omitir"}
				if nombres[accion] != *c.Accion {
					t.Errorf("fiscal acción = %s; quiero %s", nombres[accion], *c.Accion)
				}
			}
			// A1: la compuerta real de pagos (publicarFacturacionNuevos) usa tope 0 y deja pasar `vencido`:
			// todo lo que fiscal factura, pagos lo publica.
			if accion == fiscaldominio.CobroFacturar {
				ok0, m0 := pagosdominio.ElegibleRN23(cobro, cfg, 0, fiscaldominio.ExigeIdentificacion, ahora)
				if !ok0 && m0 != pagosdominio.MotivoVencido {
					t.Errorf("fiscal factura pero pagos no lo publicaría (tope 0): motivo %q", m0)
				}
			}
		})
	}
}

// RN-23.4 RN-19: el plazo es el mismo en las dos mitades.
func TestContratoRN23_MismoPlazo(t *testing.T) {
	if fiscaldominio.LimiteDiasCobroRecibido != pagosdominio.LimiteDiasFacturacionCobro {
		t.Fatalf("plazos distintos: fiscal %d, pagos %d", fiscaldominio.LimiteDiasCobroRecibido, pagosdominio.LimiteDiasFacturacionCobro)
	}
	if fiscaldominio.LimiteDiasCobroRecibido != 5 {
		t.Fatalf("plazo = %d días; RN-23.4 dice 5", fiscaldominio.LimiteDiasCobroRecibido)
	}
}

// A6, pagos (RN-23): lo que el vector no cubre. desde nulo (fecha cero) = sin antes_de_activar; el estado no se mira.
func TestContratoRN23_PagosFueraDelVector(t *testing.T) {
	ahora := time.Date(2026, 12, 12, 15, 0, 0, 0, time.UTC)
	cobro := pagosdominio.CobroRecibido{Tipo: pagosdominio.TipoCobroTransferenciaCVU, Monto: 100_000, FechaPago: ahora.Add(-time.Hour)}
	sinDesde := pagosdominio.ConfigFacturacionCuenta{Activo: true}
	for _, e := range []pagosdominio.EstadoCobroRecibido{pagosdominio.CobroRecibidoRecibido, pagosdominio.CobroRecibidoARevisar,
		pagosdominio.CobroRecibidoAFacturar, pagosdominio.CobroRecibidoNoEsVenta, ""} {
		cobro.Estado = e
		if ok, m := pagosdominio.ElegibleRN23(cobro, sinDesde, 0, nil, ahora); !ok || m != pagosdominio.MotivoNinguno {
			t.Errorf("estado %q, desde nulo: (%v, %q); quiero elegible (pagos no mira el estado)", e, ok, m)
		}
	}
}

// A6, fiscal (RN-23, ADR 0047): desde nulo, Existe, Manual, RubroHabilitado, TieneComprobante, tope ilegible.
func TestContratoRN23_FiscalFueraDelVector(t *testing.T) {
	ahora := time.Date(2026, 12, 12, 15, 0, 0, 0, time.UTC)
	desde, tope := ahora.Add(-48*time.Hour), int64(2_000_000)
	base := fiscaldominio.CobroAEvaluar{Existe: true, Estado: string(pagosdominio.CobroRecibidoRecibido), Tipo: string(pagosdominio.TipoCobroTransferenciaCVU),
		MontoCentavos: 1_300_000, FechaPago: ahora.Add(-time.Hour), CuentaActiva: true, FacturarDesde: &desde, RubroHabilitado: true, TopeCentavos: &tope}
	viejo := ahora.Add(-6 * 24 * time.Hour)
	otroIngreso := string(pagosdominio.TipoCobroOtroIngreso)
	for _, c := range []struct {
		nombre string
		mut    func(*fiscaldominio.CobroAEvaluar)
		quiero fiscaldominio.AccionCobro
	}{
		{"control", func(*fiscaldominio.CobroAEvaluar) {}, fiscaldominio.CobroFacturar},
		{"no existe", func(c *fiscaldominio.CobroAEvaluar) { c.Existe = false }, fiscaldominio.CobroOmitir},
		{"desde nulo se omite", func(c *fiscaldominio.CobroAEvaluar) { c.FacturarDesde = nil }, fiscaldominio.CobroOmitir},
		{"con comprobante se omite", func(c *fiscaldominio.CobroAEvaluar) { c.TieneComprobante = true }, fiscaldominio.CobroOmitir},
		{"tope ilegible falla cerrado", func(c *fiscaldominio.CobroAEvaluar) { c.TopeCentavos = nil }, fiscaldominio.CobroARevisar},
		{"rubro no habilitado a revisar", func(c *fiscaldominio.CobroAEvaluar) { c.RubroHabilitado = false }, fiscaldominio.CobroARevisar},
		{"manual ignora pausa", func(c *fiscaldominio.CobroAEvaluar) { c.Manual, c.CuentaActiva = true, false }, fiscaldominio.CobroFacturar},
		{"manual ignora desde nulo", func(c *fiscaldominio.CobroAEvaluar) { c.Manual, c.FacturarDesde = true, nil }, fiscaldominio.CobroFacturar},
		{"manual ignora el plazo", func(c *fiscaldominio.CobroAEvaluar) { c.Manual, c.FechaPago = true, viejo }, fiscaldominio.CobroFacturar},
		{"manual ignora el tipo", func(c *fiscaldominio.CobroAEvaluar) { c.Manual, c.Tipo = true, otroIngreso }, fiscaldominio.CobroFacturar},
		{"manual respeta el vínculo", func(c *fiscaldominio.CobroAEvaluar) { c.Manual, c.Vinculado = true, true }, fiscaldominio.CobroOmitir},
		{"manual respeta el tope", func(c *fiscaldominio.CobroAEvaluar) { c.Manual, c.MontoCentavos = true, 2_000_000 }, fiscaldominio.CobroARevisar},
		{"manual respeta el rubro", func(c *fiscaldominio.CobroAEvaluar) { c.Manual, c.RubroHabilitado = true, false }, fiscaldominio.CobroARevisar},
		{"manual respeta el comprobante", func(c *fiscaldominio.CobroAEvaluar) { c.Manual, c.TieneComprobante = true, true }, fiscaldominio.CobroOmitir},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			x := base
			c.mut(&x)
			if a, cierre := fiscaldominio.EvaluarCobroRecibido(x, ahora); a != c.quiero {
				t.Errorf("acción = %v (%q); quiero %v", a, cierre, c.quiero)
			}
		})
	}
}

var reLista = regexp.MustCompile(`'([A-Za-z_]+)'`)

// listaDelCheck saca los valores de `<columna> IN (...)` del CREATE TABLE migrado de cobro_recibido (migración 0016).
func listaDelCheck(t *testing.T, ddl, columna string) []string {
	t.Helper()
	m := regexp.MustCompile(columna + `\s+TEXT\s+NOT NULL CHECK \(` + columna + ` IN \(([^)]*)\)`).FindStringSubmatch(ddl)
	if m == nil {
		t.Fatalf("no encuentro el CHECK de %s en el DDL de cobro_recibido", columna)
	}
	var out []string
	for _, v := range reLista.FindAllStringSubmatch(m[1], -1) {
		out = append(out, v[1])
	}
	sort.Strings(out)
	return out
}

// A4 7.4 RN-23: los estados y tipos de la base (CHECK de la migración 0016) coinciden con los de pagos/dominio
// (Valido y tabla de transiciones) y, recién entonces, se recorren contra EvaluarCobroRecibido.
func TestContratoRN23_ExhaustividadEstadosYTipos(t *testing.T) {
	e := fiscaltest.Nuevo(t)
	var ddl string
	if err := e.Base.Lector().QueryRowContext(e.Ctx, `SELECT sql FROM sqlite_master WHERE type = 'table' AND name = 'cobro_recibido'`).Scan(&ddl); err != nil {
		t.Fatal(err)
	}
	estados, tipos := listaDelCheck(t, ddl, "estado"), listaDelCheck(t, ddl, "tipo")
	if len(estados) != 4 || len(tipos) != 3 {
		t.Fatalf("CHECK con %d estados y %d tipos; quiero 4 y 3 (7.4, RF-80)", len(estados), len(tipos))
	}
	// Los conocidos por pagos son exactamente los de la base.
	conocidos := []pagosdominio.EstadoCobroRecibido{pagosdominio.CobroRecibidoRecibido, pagosdominio.CobroRecibidoARevisar,
		pagosdominio.CobroRecibidoAFacturar, pagosdominio.CobroRecibidoNoEsVenta}
	var deConst []string
	for _, c := range conocidos {
		deConst = append(deConst, string(c))
	}
	sort.Strings(deConst)
	if strings.Join(deConst, ",") != strings.Join(estados, ",") {
		t.Fatalf("estados de pagos %v distintos del CHECK %v", deConst, estados)
	}
	tiposConst := []string{string(pagosdominio.TipoCobroTransferenciaCVU), string(pagosdominio.TipoCobroEnvioMP), string(pagosdominio.TipoCobroOtroIngreso)}
	sort.Strings(tiposConst)
	if strings.Join(tiposConst, ",") != strings.Join(tipos, ",") {
		t.Fatalf("tipos de pagos %v distintos del CHECK %v", tiposConst, tipos)
	}
	// Valido y la tabla de transiciones: ningún evento lleva fuera de la lista, y los estados no listados no son válidos.
	eventos := []pagosdominio.EventoCobroRecibido{pagosdominio.EvCobroAFacturar, pagosdominio.EvCobroNoCumpleRN23, pagosdominio.EvCobroNoEsVenta, pagosdominio.EvCobroVolverARevisar}
	for _, s := range estados {
		if !pagosdominio.EstadoCobroRecibido(s).Valido() {
			t.Errorf("el estado %s del CHECK no es Valido() en pagos", s)
		}
		for _, ev := range eventos {
			if hacia, err := pagosdominio.EstadoCobroRecibido(s).Aplicar(ev); err == nil && !contiene(estados, string(hacia)) {
				t.Errorf("%s + %s lleva a %s, que no está en el CHECK", s, ev, hacia)
			}
		}
	}
	for _, s := range []string{"", "Facturado", "recibido", "Revisar"} {
		if pagosdominio.EstadoCobroRecibido(s).Valido() {
			t.Errorf("%q no debería ser un estado válido", s)
		}
	}
	// Recorrido contra fiscal (7.4): factura solo desde Recibido; a mano, desde Recibido o ARevisar.
	ahora := time.Date(2026, 12, 12, 15, 0, 0, 0, time.UTC)
	desde, tope := ahora.Add(-48*time.Hour), int64(2_000_000)
	for _, es := range estados {
		for _, manual := range []bool{false, true} {
			c := fiscaldominio.CobroAEvaluar{Existe: true, Estado: es, Tipo: string(pagosdominio.TipoCobroTransferenciaCVU), MontoCentavos: 1_300_000,
				FechaPago: ahora.Add(-time.Hour), CuentaActiva: true, FacturarDesde: &desde, RubroHabilitado: true, TopeCentavos: &tope, Manual: manual}
			quiero := es == string(pagosdominio.CobroRecibidoRecibido) || manual && es == string(pagosdominio.CobroRecibidoARevisar)
			if a, _ := fiscaldominio.EvaluarCobroRecibido(c, ahora); (a == fiscaldominio.CobroFacturar) != quiero {
				t.Errorf("estado %s manual=%v: acción %v; facturar debería ser %v", es, manual, a, quiero)
			}
		}
	}
	// Tipos: solos, CVU y envío MP; a mano, cualquiera (manual ignora el tipo).
	for _, tp := range tipos {
		for _, manual := range []bool{false, true} {
			c := fiscaldominio.CobroAEvaluar{Existe: true, Estado: string(pagosdominio.CobroRecibidoRecibido), Tipo: tp, MontoCentavos: 1_300_000,
				FechaPago: ahora.Add(-time.Hour), CuentaActiva: true, FacturarDesde: &desde, RubroHabilitado: true, TopeCentavos: &tope, Manual: manual}
			quiero := manual || tp != string(pagosdominio.TipoCobroOtroIngreso)
			if a, _ := fiscaldominio.EvaluarCobroRecibido(c, ahora); (a == fiscaldominio.CobroFacturar) != quiero {
				t.Errorf("tipo %s manual=%v: acción %v; facturar debería ser %v", tp, manual, a, quiero)
			}
		}
	}
}

func contiene(l []string, s string) bool {
	for _, x := range l {
		if x == s {
			return true
		}
	}
	return false
}

// D2 7.4 RN-23: pasarCobro a AFacturar funciona si y solo si pagos permite EvCobroAFacturar desde ese estado.
func TestContratoRN23_PasarCobroSigueLaTablaDePagos(t *testing.T) {
	f := nuevoFzc(t)
	for _, est := range []pagosdominio.EstadoCobroRecibido{pagosdominio.CobroRecibidoRecibido, pagosdominio.CobroRecibidoARevisar,
		pagosdominio.CobroRecibidoAFacturar, pagosdominio.CobroRecibidoNoEsVenta} {
		t.Run(string(est), func(t *testing.T) {
			id := f.cobro(string(pagosdominio.TipoCobroTransferenciaCVU), string(est), montoCobroFx, f.Reloj.Ahora().Add(-time.Hour))
			_, errPagos := est.Aplicar(pagosdominio.EvCobroAFacturar)
			errFiscal := f.Base.EnTransaccion(f.Ctx, func(tx db.Ejecutor) error {
				return servicio.PasarCobro(f.Ctx, tx, id, string(pagosdominio.CobroRecibidoAFacturar))
			})
			if (errPagos == nil) != (errFiscal == nil) {
				t.Fatalf("desde %s: pagos permite=%v (%v); pasarCobro permite=%v (%v)", est, errPagos == nil, errPagos, errFiscal == nil, errFiscal)
			}
			if errPagos != nil && !errors.Is(errPagos, pagosdominio.ErrTransicionCobroRecibido) {
				t.Errorf("error de pagos inesperado: %v", errPagos)
			}
			quiero := string(est)
			if errFiscal == nil {
				quiero = string(pagosdominio.CobroRecibidoAFacturar)
			}
			if got := f.estadoCobro(id); got != quiero {
				t.Errorf("estado en la base = %s; quiero %s", got, quiero)
			}
		})
	}
	// RN-23.3: un cobro vinculado a una venta nunca pasa a AFacturar, aunque su estado lo permita en la tabla de pagos
	// (ata la guarda `pago_id IS NULL` de pasarCobro).
	for _, est := range []pagosdominio.EstadoCobroRecibido{pagosdominio.CobroRecibidoRecibido, pagosdominio.CobroRecibidoARevisar} {
		t.Run("vinculado_"+string(est), func(t *testing.T) {
			v := f.NuevaVentaConPagos(fiscaltest.PagoFx{Medio: "TRANSFERENCIA", Monto: montoCobroFx, Cuit: cuitB})
			id := f.cobro(string(pagosdominio.TipoCobroTransferenciaCVU), string(est), montoCobroFx, f.Reloj.Ahora().Add(-time.Hour))
			f.SQL(`UPDATE cobro_recibido SET pago_id = ? WHERE id = ?`, v.Pagos[0], id)
			err := f.Base.EnTransaccion(f.Ctx, func(tx db.Ejecutor) error {
				return servicio.PasarCobro(f.Ctx, tx, id, string(pagosdominio.CobroRecibidoAFacturar))
			})
			if err == nil {
				t.Fatalf("pasarCobro movió a AFacturar un cobro vinculado desde %s", est)
			}
			if got := f.estadoCobro(id); got != string(est) {
				t.Errorf("estado en la base = %s; quiero %s", got, est)
			}
		})
	}
}

// D3 RN-23 RN-09 7.4 ADR 0047 (cita: TestMontoDesdeTopeARevisar_CP50, TestMasDe5DiasARevisar, TestManual y
// TestAutomaticoUnaFactura_CP48 prueban lo mismo con literales; acá con las constantes de pagos).
func TestContratoRN23_EstadosFinalesConConstantesDePagos(t *testing.T) {
	f := nuevoFzc(t)
	aRevisar := string(pagosdominio.CobroRecibidoARevisar)
	f.activar(f.Reloj.Ahora().Add(-30 * 24 * time.Hour))

	igualTope := f.cvu(topeCobroFx)
	f.exigirNoFactura(f.pedirCobro(igualTope, false, topeCobroFx), igualTope, aRevisar)
	viejo := f.cobro(string(pagosdominio.TipoCobroTransferenciaCVU), string(pagosdominio.CobroRecibidoRecibido), montoCobroFx,
		f.Reloj.Ahora().Add(-5*24*time.Hour-time.Second))
	f.exigirNoFactura(f.pedirCobro(viejo, false, topeCobroFx), viejo, aRevisar)

	// El mismo evento sobre un cobro ya ARevisar no lo cambia ni factura.
	f.exigirNoFactura(f.pedirCobro(igualTope, false, topeCobroFx), igualTope, aRevisar)
	f.exigirNoFactura(f.pedirCobro(viejo, false, topeCobroFx), viejo, aRevisar)

	// A mano desde ARevisar factura (el vencido no cuenta a mano) y deja AFacturar.
	f.pedirCobro(viejo, true, topeCobroFx)
	f.procesar()
	if n, s := f.nCbtes(viejo), f.estadoCobro(viejo); n != 1 || s != string(pagosdominio.CobroRecibidoAFacturar) {
		t.Errorf("a mano desde ARevisar: %d comprobantes, estado %s; quiero 1 y AFacturar", n, s)
	}
	// El mismo evento entregado dos veces deja un solo comprobante.
	ok := f.cvu(montoCobroFx)
	f.pedirCobro(ok, false, topeCobroFx)
	f.pedirCobro(ok, false, topeCobroFx)
	f.procesar()
	f.procesar()
	if n := f.nCbtes(ok); n != 1 {
		t.Errorf("mismo cobro, dos eventos: %d comprobantes; quiero 1", n)
	}
}
