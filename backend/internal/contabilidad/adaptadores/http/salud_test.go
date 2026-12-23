// RF-75 RF-58 CP-19 @PC-4 HU-19 "Aviso de backup fallido" y "Resumen diario por WhatsApp"
// (T-PC4-04, tanda integración HTTP). Contrato (plan 02-plan.md):
//
//	GET /api/salud/avisos                       → 200 {"avisos":[{codigo,nivel,texto,datos}]} ([] si no hay)
//	POST /api/caja/turno/cierre-z/previa        → igual que hoy + "avisos": []
//	POST /api/caja/turno/cierre-z               → igual que hoy + "avisos": [] (antes del backup de ese Z)
//	GET /api/caja/cierres/{id}/resumen-diario   → 200 {turno_id, cierre, ventas_por_medio[{medio,monto_centavos}],
//	    diferencia_centavos, topes[{cuit,razon_social,porcentaje_pb|null}], backup{estado,texto}, texto, url_whatsapp}
//	    400 id_invalido «Ese cierre no es válido.»; 404 no_existe «Ese cierre no existe.» (turno abierto o inexistente;
//	    es el error existente de ErrCierreNoExiste: el plan escribe «cierre_no_existe», el código real es no_existe);
//	    sin sesión 401.
//
// Usa los mismos falsos que el servicio (contabilidad/servicio/salud_test.go, falso.DiscoFalso).
package http_test

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"path/filepath"
	"strings"
	"testing"

	"pos/backend/internal/contabilidad/adaptadores/falso"
	contabilidadhttp "pos/backend/internal/contabilidad/adaptadores/http"
	"pos/backend/internal/contabilidad/adaptadores/sqlite"
	"pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/contabilidad/servicio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/flags"
	"pos/backend/internal/shared/outbox"
	"pos/backend/internal/shared/reloj"
	"pos/backend/internal/shared/servidor"
	"pos/backend/internal/shared/sesion"
	"pos/backend/internal/shared/usuarios"
	"pos/backend/migrations"
)

type bkFalso struct{ ultimo, deTurno *dominio.EstadoBackup }

func (f bkFalso) Ultimo(context.Context) (*dominio.EstadoBackup, error) { return f.ultimo, nil }
func (f bkFalso) DeTurno(context.Context, int64) (*dominio.EstadoBackup, error) {
	return f.deTurno, nil
}

type fiscalFalso struct{ pend int }

func (fiscalFalso) Certificados(context.Context) ([]dominio.CertificadoCUIT, error) { return nil, nil }
func (f fiscalFalso) PendientesCAE(context.Context) (int, error)                    { return f.pend, nil }
func (fiscalFalso) Topes(context.Context) ([]dominio.TopeCUIT, error) {
	pb := 8050
	return []dominio.TopeCUIT{{CUIT: "20111111112", RazonSocial: "Don Pepe", PorcentajePB: &pb}}, nil
}

// nuevaAPISalud arma lo mismo que nuevaAPICaja y conecta la salud con fuentes falsas.
func nuevaAPISalud(t *testing.T, bk bkFalso, pend int) *apiCaja {
	t.Helper()
	b, err := db.Abrir(t.Context(), filepath.Join(t.TempDir(), "pos.db"), migrations.Archivos)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })
	r := reloj.NuevoFalso(apertura)
	aud := auditoria.NuevoServicio(r, b, servicio.Acciones()...)
	ventas := falso.NuevoVentas()
	svc, err := servicio.Nuevo(b, sqlite.NuevoRepositorio(b), ventas, r, aud, flags.MasUsados{Cantidad: 16, Dias: 7})
	if err != nil {
		t.Fatal(err)
	}
	svc.ConOutbox(outbox.Nuevo(b, r, slog.New(slog.NewTextHandler(io.Discard, nil))))
	svc.ConSalud(&falso.DiscoFalso{Libre: 500, Total: 1000}, t.TempDir(), bk, fiscalFalso{pend: pend}, dominio.ConfigSalud{DiscoLibreMinPB: 1000})
	u, _, err := usuarios.NuevoServicio(b, r, nil, aud).AsegurarDueno(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := b.Escritor().ExecContext(t.Context(), "UPDATE usuario SET pin_hash = '$argon2id$prueba' WHERE id = ?", u.ID); err != nil {
		t.Fatal(err)
	}
	mux := servidor.NuevoMux("v-prueba", contabilidadhttp.Rutas(svc, nil))
	h := servidor.ProtegerOrigen(hostPropio, sesion.Exigir(verificador{}, mux, nil), nil)
	return &apiCaja{api: &api{t: t, h: h, base: b, ventas: ventas, dueno: u.ID}, reloj: r, num: 100}
}

func avisosDe(t *testing.T, m map[string]any) []map[string]any {
	t.Helper()
	l, ok := m["avisos"].([]any)
	if !ok {
		t.Fatalf("avisos no es una lista: %v", m["avisos"])
	}
	out := []map[string]any{}
	for _, x := range l {
		out = append(out, x.(map[string]any))
	}
	return out
}

func TestRutaAvisos(t *testing.T) {
	t.Run("sin problemas devuelve []", func(t *testing.T) {
		a := nuevaAPISalud(t, bkFalso{}, 0)
		a.get("/api/salud/avisos").quiere(t, http.StatusOK).quiereJSON(t, `{"avisos":[]}`)
	})
	t.Run("con backup no subido y pendientes", func(t *testing.T) {
		a := nuevaAPISalud(t, bkFalso{ultimo: &dominio.EstadoBackup{TurnoID: 4, Estado: "CREADO", EstadoSubida: "ERROR", Intentos: 3}}, 2)
		r := a.get("/api/salud/avisos").quiere(t, http.StatusOK)
		av := avisosDe(t, decodificarMapa(t, r.cuerpo))
		if len(av) != 2 || av[0]["codigo"] != "BACKUP_NO_SUBIDO" || av[0]["nivel"] != "advertencia" ||
			av[0]["texto"] != "El último backup no se subió a Drive." || av[1]["codigo"] != "PENDIENTE_CAE" {
			t.Fatalf("avisos = %s", r.cuerpo)
		}
		if d, _ := av[0]["datos"].(map[string]any); num(t, d, "turno_id") != 4 {
			t.Errorf("datos = %v; quiero turno_id 4", av[0]["datos"])
		}
	})
	t.Run("sin sesión 401", func(t *testing.T) {
		a := nuevaAPISalud(t, bkFalso{}, 0)
		if r := a.hacer(pedido{metodo: "GET", ruta: "/api/salud/avisos", sinCookie: true}); r.codigo != http.StatusUnauthorized {
			t.Errorf("sin cookie = %d %s; quiero 401", r.codigo, r.cuerpo)
		}
	})
}

// @PC-4 HU-19 "Aviso de backup fallido": «figura en el próximo Cierre Z».
func TestCierreZ_RespuestaConAvisos(t *testing.T) {
	a := nuevaAPISalud(t, bkFalso{ultimo: &dominio.EstadoBackup{TurnoID: 1, Estado: "CREADO", EstadoSubida: "ERROR", Intentos: 3}}, 0)
	a.abrir(2_000_000)
	r := a.post("/api/caja/turno/cierre-z/previa", `{"contado_efectivo_centavos":2000000}`).quiere(t, http.StatusOK)
	if av := avisosDe(t, decodificarMapa(t, r.cuerpo)); len(av) != 1 || av[0]["codigo"] != "BACKUP_NO_SUBIDO" {
		t.Errorf("previa avisos = %s", r.cuerpo)
	}
	r = a.post("/api/caja/turno/cierre-z", `{"contado_efectivo_centavos":2000000,"esperado_visto_centavos":2000000}`).quiere(t, http.StatusOK)
	if av := avisosDe(t, decodificarMapa(t, r.cuerpo)); len(av) != 1 || av[0]["codigo"] != "BACKUP_NO_SUBIDO" {
		t.Errorf("cierre-z avisos = %s", r.cuerpo)
	}
}

func TestRutaResumenDiario(t *testing.T) {
	a := nuevaAPISalud(t, bkFalso{deTurno: &dominio.EstadoBackup{TurnoID: 1, Estado: "CREADO", EstadoSubida: "SUBIDO"}}, 0)
	turno := a.abrir(2_000_000)
	a.post("/api/caja/turno/cierre-z", `{"contado_efectivo_centavos":1950000,"esperado_visto_centavos":2000000}`).quiere(t, http.StatusOK)

	t.Run("200", func(t *testing.T) {
		r := a.get(fmt.Sprintf("/api/caja/cierres/%d/resumen-diario", turno)).quiere(t, http.StatusOK)
		m := decodificarMapa(t, r.cuerpo)
		if num(t, m, "turno_id") != turno || num(t, m, "diferencia_centavos") != -50_000 || m["cierre"] != "2026-12-02T00:30:00.000Z" {
			t.Fatalf("resumen = %s", r.cuerpo)
		}
		if _, ok := m["ventas_por_medio"].([]any); !ok {
			t.Errorf("ventas_por_medio no es lista: %v", m["ventas_por_medio"])
		}
		topes, _ := m["topes"].([]any)
		if len(topes) != 1 || num(t, topes[0].(map[string]any), "porcentaje_pb") != 8050 {
			t.Errorf("topes = %v", m["topes"])
		}
		if b, _ := m["backup"].(map[string]any); b["estado"] != "SUBIDO" || b["texto"] == "" {
			t.Errorf("backup = %v", m["backup"])
		}
		if txt, _ := m["texto"].(string); !strings.Contains(txt, "80,5 %") {
			t.Errorf("texto = %q; quiero el 80,5 %%", txt)
		}
		if u, _ := m["url_whatsapp"].(string); !strings.HasPrefix(u, "https://wa.me/?text=") {
			t.Errorf("url_whatsapp = %q", u)
		}
	})
	t.Run("400 id inválido", func(t *testing.T) {
		a.get("/api/caja/cierres/abc/resumen-diario").quiereError(t, http.StatusBadRequest, "id_invalido", "Ese cierre no es válido.")
	})
	t.Run("404 inexistente y abierto", func(t *testing.T) {
		a.get("/api/caja/cierres/9999/resumen-diario").quiereError(t, http.StatusNotFound, "no_existe", "Ese cierre no existe.")
		abierto := a.abrir(2_000_000)
		a.get(fmt.Sprintf("/api/caja/cierres/%d/resumen-diario", abierto)).quiereError(t, http.StatusNotFound, "no_existe", "Ese cierre no existe.")
	})
	t.Run("sin sesión 401", func(t *testing.T) {
		if r := a.hacer(pedido{metodo: "GET", ruta: fmt.Sprintf("/api/caja/cierres/%d/resumen-diario", turno), sinCookie: true}); r.codigo != http.StatusUnauthorized {
			t.Errorf("sin cookie = %d %s; quiero 401", r.codigo, r.cuerpo)
		}
	})
}

func (fiscalFalso) Rechazadas(context.Context) ([]dominio.FacturaRechazada, error) { return nil, nil }
