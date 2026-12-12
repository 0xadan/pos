// RF-11 RF-70 RN-02 RN-21 CP-09 @PC-3 (T-PC3-09, tanda 2): alta y edición de topes con PIN del Dueño y auditoría, y
// el resumen del tope anual por CUIT con el reloj falso.
//
// Contrato fijado (fiscal/servicio):
//
//	(*Servicio).ListarTopes(ctx) ([]dominio.TopeMonotributo, error)
//	(*Servicio).AltaTope(ctx, t dominio.TopeMonotributo, pin registro.Secreto) (dominio.TopeMonotributo, error)
//	    // normaliza la categoría (" b " -> B); valida antes que el PIN (datos_invalidos); PIN: ErrPINRequerido/ErrPINIncorrecto;
//	    // duplicado -> dominio.ErrTopeDuplicado. Audita CONFIGURACION_CAMBIADA, entidad "tope_monotributo", autorizada por el
//	    // Dueño, en la misma transacción, detalle {"accion":"tope_alta","categoria","vigencia_desde","tope_anual_centavos"}.
//	(*Servicio).EditarTope(ctx, id int64, tope dinero.Centavos, vigenciaDesde string, pin registro.Secreto) (dominio.TopeMonotributo, error)
//	    // detalle {"accion":"tope_editado","categoria","vigencia_desde","tope_anual_centavos","antes":{"tope_anual_centavos","vigencia_desde"}};
//	    // id inexistente -> dominio.ErrTopeNoExiste. Nunca el PIN en el detalle.
//	(*Servicio).ResumenTopes(ctx) (servicio.ResumenTope, error)             // lee la base local, nunca ARCA
//	(*Servicio).SugerenciaTope(ctx, q db.Ejecutor) (servicio.SugerenciaTope, error)
//	servicio.ResumenTope{Aclaracion string; Desde, Hasta string; Cuits []CuitTope; CuitSugerido string; Recordatorio *dominio.RecordatorioTope}
//	servicio.CuitTope{CUIT, RazonSocial, Categoria string; TopeAnualCentavos *dinero.Centavos; Facturado, EnTramite dinero.Centavos;
//	    CategoriaInvalida bool; Estado dominio.EstadoTopeCuit}     // solo CUIT activos, por CUIT ascendente
//	servicio.SugerenciaTope{CuitSugerido string; Niveles []NivelTopeCuit}
//	servicio.NivelTopeCuit{CUIT string; Nivel dominio.NivelTope; PorcentajePB *dinero.PuntosBasicos}  // nil sin tope
package servicio_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/fiscal/fiscaltest"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/registro"
)

type detalleTope struct {
	Accion   string `json:"accion"`
	Cat      string `json:"categoria"`
	Vigencia string `json:"vigencia_desde"`
	Tope     int64  `json:"tope_anual_centavos"`
	Antes    *struct {
		Tope     int64  `json:"tope_anual_centavos"`
		Vigencia string `json:"vigencia_desde"`
	} `json:"antes"`
}

func cambiosConfig(e *fiscaltest.Entorno) int {
	return e.Contar(`SELECT count(*) FROM log_auditoria WHERE accion = 'CONFIGURACION_CAMBIADA'`)
}

func ultimoCambioTope(t *testing.T, e *fiscaltest.Entorno) (d detalleTope, crudo, entidad string, autorizado bool) {
	t.Helper()
	if err := e.Base.Lector().QueryRowContext(t.Context(), `SELECT detalle_json, entidad, autorizado_por IS NOT NULL
		FROM log_auditoria WHERE accion = 'CONFIGURACION_CAMBIADA' ORDER BY id DESC LIMIT 1`).Scan(&crudo, &entidad, &autorizado); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(crudo), &d); err != nil {
		t.Fatalf("detalle %s: %v", crudo, err)
	}
	return d, crudo, entidad, autorizado
}

func topesGuardados(t *testing.T, e *fiscaltest.Entorno) []dominio.TopeMonotributo {
	t.Helper()
	l, err := e.Svc.ListarTopes(e.Ctx)
	if err != nil {
		t.Fatal(err)
	}
	return l
}

// RN-21 RF-11: el alta y la edición piden PIN; sin PIN o con PIN malo no se escribe ni se audita; con PIN, una fila de
// auditoría con el antes y el después y sin el PIN.
func TestTope_AltaEdicion_PINAuditoria(t *testing.T) {
	e := fiscaltest.Nuevo(t)
	nuevo := dominio.TopeMonotributo{Categoria: "C", TopeAnualCentavos: 1_500_000_000, VigenciaDesde: "2026-01-01"}

	for _, c := range []struct {
		nombre string
		pin    string
		quiero error
	}{{"sin PIN", "", dominio.ErrPINRequerido}, {"PIN incorrecto", "0000", dominio.ErrPINIncorrecto}} {
		if _, err := e.Svc.AltaTope(e.Ctx, nuevo, registro.Secreto(c.pin)); !errors.Is(err, c.quiero) {
			t.Fatalf("alta %s: %v; quiero %v", c.nombre, err, c.quiero)
		}
		if len(topesGuardados(t, e)) != 0 || cambiosConfig(e) != 0 {
			t.Fatalf("alta %s: guardó o auditó", c.nombre)
		}
	}

	// Datos inválidos: no escribe ni audita aunque el PIN sea correcto.
	for nombre, malo := range map[string]dominio.TopeMonotributo{
		"categoría L":   {Categoria: "L", TopeAnualCentavos: 1, VigenciaDesde: "2026-01-01"},
		"tope cero":     {Categoria: "C", TopeAnualCentavos: 0, VigenciaDesde: "2026-01-01"},
		"vigencia mala": {Categoria: "C", TopeAnualCentavos: 1, VigenciaDesde: "01/01/2026"},
	} {
		_, err := e.Svc.AltaTope(e.Ctx, malo, fiscaltest.PIN)
		var de *dominio.Error
		if !errors.As(err, &de) || de.Codigo != dominio.CodigoDatosInvalidos {
			t.Errorf("%s: %v; quiero datos_invalidos", nombre, err)
		}
	}
	if len(topesGuardados(t, e)) != 0 || cambiosConfig(e) != 0 {
		t.Fatal("un dato inválido guardó o auditó")
	}

	// Alta con PIN: la categoría se normaliza y se audita una vez, sin el PIN.
	creado, err := e.Svc.AltaTope(e.Ctx, dominio.TopeMonotributo{Categoria: " c ", TopeAnualCentavos: 1_500_000_000, VigenciaDesde: "2026-01-01"}, fiscaltest.PIN)
	if err != nil {
		t.Fatal(err)
	}
	if creado.ID == 0 || creado.Categoria != "C" || creado.TopeAnualCentavos != 1_500_000_000 || creado.VigenciaDesde != "2026-01-01" {
		t.Fatalf("creado = %+v", creado)
	}
	d, crudo, entidad, autorizado := ultimoCambioTope(t, e)
	if cambiosConfig(e) != 1 || entidad != "tope_monotributo" || !autorizado {
		t.Fatalf("auditoría: %d cambios, entidad %q, autorizado %v; quiero 1, tope_monotributo, true", cambiosConfig(e), entidad, autorizado)
	}
	if d.Accion != "tope_alta" || d.Cat != "C" || d.Vigencia != "2026-01-01" || d.Tope != 1_500_000_000 || d.Antes != nil {
		t.Errorf("detalle del alta = %s", crudo)
	}
	if strings.Contains(crudo, string(fiscaltest.PIN)) {
		t.Errorf("el detalle trae el PIN: %s", crudo)
	}

	// Duplicado: error de dominio, sin segunda fila ni segunda auditoría.
	if _, err := e.Svc.AltaTope(e.Ctx, nuevo, fiscaltest.PIN); !errors.Is(err, dominio.ErrTopeDuplicado) {
		t.Fatalf("duplicado: %v; quiero ErrTopeDuplicado", err)
	}
	if len(topesGuardados(t, e)) != 1 || cambiosConfig(e) != 1 {
		t.Fatal("el duplicado guardó o auditó")
	}

	// Edición: PIN malo no cambia nada.
	if _, err := e.Svc.EditarTope(e.Ctx, creado.ID, 1_600_000_000, "2026-02-01", registro.Secreto("0000")); !errors.Is(err, dominio.ErrPINIncorrecto) {
		t.Fatalf("editar con PIN malo: %v", err)
	}
	if g := topesGuardados(t, e)[0]; g.TopeAnualCentavos != 1_500_000_000 || g.VigenciaDesde != "2026-01-01" || cambiosConfig(e) != 1 {
		t.Fatalf("la edición con PIN malo cambió %+v o auditó", g)
	}
	// Edición con PIN: monto y vigencia; el detalle trae el antes.
	ed, err := e.Svc.EditarTope(e.Ctx, creado.ID, 1_600_000_000, "2026-02-01", fiscaltest.PIN)
	if err != nil {
		t.Fatal(err)
	}
	if ed.ID != creado.ID || ed.Categoria != "C" || ed.TopeAnualCentavos != 1_600_000_000 || ed.VigenciaDesde != "2026-02-01" {
		t.Fatalf("editado = %+v", ed)
	}
	d, crudo, _, _ = ultimoCambioTope(t, e)
	if cambiosConfig(e) != 2 || d.Accion != "tope_editado" || d.Cat != "C" || d.Tope != 1_600_000_000 || d.Vigencia != "2026-02-01" ||
		d.Antes == nil || d.Antes.Tope != 1_500_000_000 || d.Antes.Vigencia != "2026-01-01" {
		t.Errorf("detalle de la edición = %s (%d cambios)", crudo, cambiosConfig(e))
	}
	// Inexistente e inválido.
	if _, err := e.Svc.EditarTope(e.Ctx, 9999, 1, "2026-02-01", fiscaltest.PIN); !errors.Is(err, dominio.ErrTopeNoExiste) {
		t.Errorf("id inexistente: %v; quiero ErrTopeNoExiste", err)
	}
	if _, err := e.Svc.EditarTope(e.Ctx, creado.ID, 0, "2026-02-01", fiscaltest.PIN); err == nil {
		t.Error("aceptó un tope en cero")
	}
	if cambiosConfig(e) != 2 {
		t.Errorf("los rechazos auditaron: %d cambios; quiero 2", cambiosConfig(e))
	}
}

// facturaEl crea una Factura C con CAE con la fecha de comprobante dada (AAAA-MM-DD).
func facturaEl(e *fiscaltest.Entorno, cuit string, monto dinero.Centavos, numero int64, fecha string) int64 {
	e.T.Helper()
	id := e.NuevoComprobante(cuit, fiscaltest.DatosComprobante{Monto: monto})
	e.SQL(`UPDATE comprobante_fiscal SET numero = ?, fecha_cbte = ? WHERE id = ?`, numero, fecha, id)
	e.SQL(`UPDATE comprobante_fiscal SET estado = 'FacturadaCAE', cae = ?, cae_vto = '2027-01-10' WHERE id = ?`, fmt.Sprintf("7012345678%04d", numero), id)
	return id
}

// RF-11 RF-70 RN-02 @PC-3 HU-21 «Proyección de tope»: A = 60%, 225 días ⇒ 5 meses; el tope vigente es el de la categoría
// con mayor vigencia ≤ hoy; sin tope o con categoría inválida no hay % ni alerta.
func TestResumenTopes_RF11_RF70(t *testing.T) {
	e := fiscaltest.Nuevo(t)           // reloj: 2026-12-11 (Buenos Aires)
	e.ConCertificado(fiscaltest.CuitA) // con certificado: solo los CUIT aptos para facturar se sugieren
	e.Sembrar(fiscaltest.CuitB, true)
	e.PuntoVenta(fiscaltest.CuitA, 2)
	e.SQL(`UPDATE cuit_monotributo SET categoria = ' c ' WHERE cuit = ?`, fiscaltest.CuitA) // se normaliza
	e.SQL(`UPDATE cuit_monotributo SET categoria = 'Z' WHERE cuit = ?`, fiscaltest.CuitB)
	// Tope de C: el de 2025 manda; el de 2027-01-01 todavía no rige. $10.000.000 = 1.000.000.000 centavos.
	for _, tp := range []dominio.TopeMonotributo{
		{Categoria: "C", TopeAnualCentavos: 900_000_000, VigenciaDesde: "2024-08-01"},
		{Categoria: "C", TopeAnualCentavos: 1_000_000_000, VigenciaDesde: "2025-08-01"},
		{Categoria: "C", TopeAnualCentavos: 5_000_000_000, VigenciaDesde: "2027-01-01"},
	} {
		if _, err := e.Svc.AltaTope(e.Ctx, tp, fiscaltest.PIN); err != nil {
			t.Fatal(err)
		}
	}
	facturaEl(e, fiscaltest.CuitA, 600_000_000, 1, "2026-05-01") // 60%; de 2026-05-01 a 2026-12-11 inclusive hay 225 días

	antes := e.Contar(`SELECT count(*) FROM comprobante_fiscal`)
	r, err := e.Svc.ResumenTopes(e.Ctx)
	if err != nil {
		t.Fatal(err)
	}
	if r.Desde != "2025-12-11" || r.Hasta != "2026-12-11" || r.Aclaracion == "" {
		t.Errorf("ventana %s..%s, aclaración %q; quiero 2025-12-11..2026-12-11 y aclaración", r.Desde, r.Hasta, r.Aclaracion)
	}
	if r.Recordatorio != nil {
		t.Errorf("recordatorio %+v el 11/12; quiero ninguno", r.Recordatorio)
	}
	if len(r.Cuits) != 2 || r.Cuits[0].CUIT != fiscaltest.CuitA || r.Cuits[1].CUIT != fiscaltest.CuitB {
		t.Fatalf("cuits = %+v; quiero A y B en orden", r.Cuits)
	}
	a := r.Cuits[0]
	if a.Categoria != "C" || a.TopeAnualCentavos == nil || *a.TopeAnualCentavos != 1_000_000_000 || a.Facturado != 600_000_000 || a.EnTramite != 0 {
		t.Fatalf("A = %+v; quiero categoría C, tope 1.000.000.000 (el vigente), facturado 600.000.000", a)
	}
	if a.Estado.Nivel != dominio.NivelNormal || a.Estado.PorcentajePB != 6000 || a.Estado.MargenCentavos != 400_000_000 ||
		a.Estado.Proyeccion != (dominio.Proyeccion{Tipo: dominio.ProyeccionMeses, Meses: 5}) {
		t.Errorf("estado de A = %+v; quiero normal, 6000 pb, margen 400.000.000, 5 meses", a.Estado)
	}
	b := r.Cuits[1]
	if !b.CategoriaInvalida || b.TopeAnualCentavos != nil || b.Estado.Nivel != dominio.NivelSinTope {
		t.Errorf("B = %+v; quiero categoría inválida, sin tope y nivel sin_tope", b)
	}
	if r.CuitSugerido != fiscaltest.CuitA {
		t.Errorf("sugerido = %q; quiero A (el único con tope vigente)", r.CuitSugerido)
	}
	if n := e.Contar(`SELECT count(*) FROM comprobante_fiscal`); n != antes {
		t.Errorf("el resumen escribió comprobantes: %d → %d", antes, n)
	}

	// En trámite suma al nivel (lado seguro): A = 60% facturado + 20% pendiente = 80% → amarilla, y la tarjeta separa ambos.
	e.NuevoComprobante(fiscaltest.CuitA, fiscaltest.DatosComprobante{Monto: 200_000_000})
	r, err = e.Svc.ResumenTopes(e.Ctx)
	if err != nil {
		t.Fatal(err)
	}
	if a := r.Cuits[0]; a.Facturado != 600_000_000 || a.EnTramite != 200_000_000 || a.Estado.Nivel != dominio.NivelAmarilla || a.Estado.PorcentajePB != 8000 {
		t.Errorf("A con pendiente = %+v; quiero facturado 600M, en trámite 200M, amarilla 8000 pb", a)
	}
}

// RF-70 @PC-3 HU-21 «Recordatorio»: el resumen trae el vencimiento según el reloj (fecha de Buenos Aires).
func TestResumenTopes_Recordatorio(t *testing.T) {
	e := fiscaltest.Nuevo(t)
	casos := []struct {
		ahora time.Time
		vence string // "" = sin recordatorio
	}{
		{time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC), ""},
		{time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC), "2027-02-05"},
		{time.Date(2027, 2, 6, 12, 0, 0, 0, time.UTC), ""},
		{time.Date(2027, 7, 1, 12, 0, 0, 0, time.UTC), "2027-08-05"},
	}
	for _, c := range casos {
		e.Reloj.Avanzar(c.ahora.Sub(e.Reloj.Ahora()))
		r, err := e.Svc.ResumenTopes(e.Ctx)
		if err != nil {
			t.Fatal(err)
		}
		switch {
		case c.vence == "" && r.Recordatorio != nil:
			t.Errorf("%s: recordatorio %+v; quiero ninguno", c.ahora.Format("2006-01-02"), r.Recordatorio)
		case c.vence != "" && (r.Recordatorio == nil || r.Recordatorio.Vence != c.vence):
			t.Errorf("%s: recordatorio %+v; quiero vence %s", c.ahora.Format("2006-01-02"), r.Recordatorio, c.vence)
		}
	}
}

// RF-11 RN-02 RN-16 CP-09: la sugerencia es la de más margen entre los CUIT con tope; el nivel de cada uno viaja aparte.
// A al 80% ($10.000.000 de tope, $8.000.000 facturados) y B al 30%: sugiere B.
func TestSugerenciaTope_CP09(t *testing.T) {
	e := fiscaltest.Nuevo(t)
	for _, c := range []string{fiscaltest.CuitA, fiscaltest.CuitB} {
		e.ConCertificado(c)
		e.PuntoVenta(c, 2)
		e.SQL(`UPDATE cuit_monotributo SET categoria = 'C' WHERE cuit = ?`, c)
	}
	if _, err := e.Svc.AltaTope(e.Ctx, dominio.TopeMonotributo{Categoria: "C", TopeAnualCentavos: 1_000_000_000, VigenciaDesde: "2026-01-01"}, fiscaltest.PIN); err != nil {
		t.Fatal(err)
	}
	facturaEl(e, fiscaltest.CuitA, 800_000_000, 1, "2026-06-01") // 80% → amarilla
	facturaEl(e, fiscaltest.CuitB, 300_000_000, 2, "2026-06-01") // 30% → normal
	var s struct {
		Cuit    string
		Niveles map[string]dominio.NivelTope
		PB      map[string]dinero.PuntosBasicos
	}
	if err := e.Base.EnLectura(t.Context(), func(q db.Ejecutor) error {
		sug, err := e.Svc.SugerenciaTope(t.Context(), q)
		s.Cuit, s.Niveles, s.PB = sug.CuitSugerido, map[string]dominio.NivelTope{}, map[string]dinero.PuntosBasicos{}
		for _, n := range sug.Niveles {
			s.Niveles[n.CUIT] = n.Nivel
			if n.PorcentajePB != nil {
				s.PB[n.CUIT] = *n.PorcentajePB
			}
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if s.Cuit != fiscaltest.CuitB {
		t.Errorf("sugerido = %q; quiero B (30%%, más margen que A al 80%%)", s.Cuit)
	}
	if s.Niveles[fiscaltest.CuitA] != dominio.NivelAmarilla || s.PB[fiscaltest.CuitA] != 8000 ||
		s.Niveles[fiscaltest.CuitB] != dominio.NivelNormal || s.PB[fiscaltest.CuitB] != 3000 {
		t.Errorf("niveles %v, pb %v; quiero A amarilla 8000 y B normal 3000", s.Niveles, s.PB)
	}
}
