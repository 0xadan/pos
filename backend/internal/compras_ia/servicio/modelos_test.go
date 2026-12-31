// RF-82, RN-21, RN-24, T-NUE-156: el Dueño elige el modelo de la IA; se prueba antes de guardar, queda auditado y vale sin reiniciar.
package servicio_test

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"pos/backend/internal/compras_ia/adaptadores/falso"
	"pos/backend/internal/compras_ia/adaptadores/sqlite"
	"pos/backend/internal/compras_ia/dominio"
	"pos/backend/internal/compras_ia/servicio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/usuarios"
)

func entornoModelos(t *testing.T, ruta string) (*entorno, *servicio.Modelos) {
	t.Helper()
	e := nuevoEntorno(t)
	cfg := servicio.ConfigPorDefecto()
	m := servicio.CargarModelos(ruta, cfg, nil)
	e.svc = servicio.Nuevo(servicio.Deps{
		Base: e.base, Reloj: e.reloj,
		Auditoria: auditoria.NuevoServicio(e.reloj, e.base, append(usuarios.Acciones(), auditoria.AccionConfiguracionCambiada)...),
		Almacen:   almacenDe(e), LLM: e.llm, ModelosIA: e.llm, Autorizador: e.aut,
		Config: cfg, Modelos: m, IAHabilitada: true, DuenoID: e.dueno,
	})
	return e, m
}

func contarAuditoria(t *testing.T, e *entorno) int {
	t.Helper()
	var n int
	if err := e.base.Lector().QueryRowContext(t.Context(),
		"SELECT count(*) FROM log_auditoria WHERE detalle_json LIKE '%ia_modelo%'").Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func p(s string) *string { return &s }

func almacenDe(e *entorno) servicio.AlmacenClave { return sqlite.NuevoAlmacenClave(e.cifrador) }

func TestModelos_SeGuardaSoloSiAnda(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), servicio.ArchivoModelos)
	e, m := entornoModelos(t, ruta)
	e.cargarClave()
	fabrica := m.Fabrica()

	for nombre, c := range map[string]struct {
		cambio servicio.CambioModelos
		quiero error
	}{
		"no sirve":         {servicio.CambioModelos{Texto: p(falso.ModeloRoto)}, dominio.ErrModeloNoSirve},
		"no existe":        {servicio.CambioModelos{Texto: p("gemini-inventado")}, dominio.ErrModeloNoExiste},
		"formato":          {servicio.CambioModelos{Texto: p("../otro?key=1")}, dominio.ErrModeloInvalido},
		"imagen de texto":  {servicio.CambioModelos{Imagen: p(falso.ModeloNuevo)}, dominio.ErrModeloNoSirve},
		"imagen inventada": {servicio.CambioModelos{Imagen: p("gemini-inventado-image")}, dominio.ErrModeloNoExiste},
		"uno bueno y uno malo": {servicio.CambioModelos{Texto: p(falso.ModeloNuevo), Imagen: p("gemini-inventado")},
			dominio.ErrModeloNoExiste},
	} {
		if _, err := e.svc.CambiarModelos(conCaja(t), pinBueno, c.cambio); !errors.Is(err, c.quiero) {
			t.Errorf("%s: error = %v; quiero %v", nombre, err, c.quiero)
		}
	}
	if m.Vigentes() != fabrica || contarAuditoria(t, e) != 0 {
		t.Fatalf("un modelo que falla cambió algo: %+v", m.Vigentes())
	}
	if _, err := os.Stat(ruta); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("se escribió el archivo sin guardar: %v", err)
	}
	if _, err := e.svc.CambiarModelos(conCaja(t), pinMalo, servicio.CambioModelos{Texto: p(falso.ModeloNuevo)}); !errors.Is(err, usuarios.ErrPINIncorrecto) {
		t.Fatalf("PIN malo: %v", err)
	}
	if slices.Contains(e.llm.Probados(), falso.ModeloNuevo) && m.Vigentes().Texto == falso.ModeloNuevo {
		t.Fatal("el PIN malo guardó el modelo")
	}

	v, err := e.svc.CambiarModelos(conCaja(t), pinBueno, servicio.CambioModelos{Texto: p(falso.ModeloNuevo), Imagen: p(falso.ModeloImagenNuevo)})
	if err != nil || v.Texto != falso.ModeloNuevo || v.Imagen != falso.ModeloImagenNuevo || m.Vigentes() != v {
		t.Fatalf("guardar: %+v %v", v, err)
	}
	if contarAuditoria(t, e) != 1 {
		t.Fatal("falta la auditoría")
	}
	if est, err := e.svc.Estado(t.Context()); err != nil || est.Modelo != falso.ModeloNuevo {
		t.Fatalf("Estado = %+v %v", est, err)
	}
	if otro := servicio.CargarModelos(ruta, servicio.ConfigPorDefecto(), nil); otro.Vigentes() != v {
		t.Fatalf("al reiniciar quedó %+v", otro.Vigentes())
	}

	// Volver al de fábrica no prueba nada: anda sin internet.
	e.llm.ErrorModelos = dominio.ErrLLMNoDisponible
	if _, err := e.svc.CambiarModelos(conCaja(t), pinBueno, servicio.CambioModelos{Texto: p(falso.ModeloRoto)}); !errors.Is(err, dominio.ErrLLMNoDisponible) {
		t.Fatalf("sin internet: %v", err)
	}
	if m.Vigentes() != v {
		t.Fatal("sin internet se guardó sin probar")
	}
	if v, err = e.svc.CambiarModelos(conCaja(t), pinBueno, servicio.CambioModelos{Texto: p(""), Imagen: p("")}); err != nil || v != fabrica {
		t.Fatalf("volver al de fábrica: %+v %v", v, err)
	}
	b, _ := os.ReadFile(ruta)
	var j map[string]any
	if json.Unmarshal(b, &j) != nil || len(j) != 0 {
		t.Fatalf("de fábrica no se guarda nada: %s", b)
	}
}

func TestModelos_SinClaveOApagada(t *testing.T) {
	e, _ := entornoModelos(t, "")
	if _, err := e.svc.ModelosDisponibles(conCaja(t)); !errors.Is(err, dominio.ErrSinClave) {
		t.Fatalf("lista sin clave: %v", err)
	}
	if _, err := e.svc.CambiarModelos(conCaja(t), pinBueno, servicio.CambioModelos{Texto: p(falso.ModeloNuevo)}); !errors.Is(err, dominio.ErrSinClave) {
		t.Fatalf("cambio sin clave: %v", err)
	}
}

func TestModelos_ArchivoRotoUsaLosDeFabrica(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), servicio.ArchivoModelos)
	for _, contenido := range []string{`{`, `{"modelo_texto":"con espacio"}`} {
		if err := os.WriteFile(ruta, []byte(contenido), 0o644); err != nil {
			t.Fatal(err)
		}
		m := servicio.CargarModelos(ruta, servicio.ConfigPorDefecto(), nil)
		if m.Vigentes() != m.Fabrica() {
			t.Errorf("%s: %+v", contenido, m.Vigentes())
		}
	}
}

func TestAsistente_UnCambioDeModeloNoMezclaUnaPregunta(t *testing.T) {
	m := servicio.NuevosModelos(servicio.ConfigPorDefecto())
	h := nuevaHerr("una", nil)
	e := nuevoAsistente(t, []dominio.Herramienta{h}, func(d *servicio.DepsAsistente) { d.Modelos = m })
	ent := e.entorno
	svc := servicio.Nuevo(servicio.Deps{
		Base: ent.base, Reloj: ent.reloj, Almacen: almacenDe(ent), LLM: ent.llm, ModelosIA: ent.llm,
		Auditoria:   auditoria.NuevoServicio(ent.reloj, ent.base, append(usuarios.Acciones(), auditoria.AccionConfiguracionCambiada)...),
		Autorizador: ent.aut, Config: servicio.ConfigPorDefecto(), Modelos: m, IAHabilitada: true, DuenoID: ent.dueno,
	})
	turno := 0
	e.conv.Responder = func(context.Context, dominio.PedidoTurno) (dominio.RespuestaTurno, error) {
		if turno++; turno == 1 {
			if _, err := svc.CambiarModelos(e.ctx, pinBueno, servicio.CambioModelos{Texto: p(falso.ModeloNuevo)}); err != nil {
				t.Error(err)
			}
			return dominio.RespuestaTurno{Llamadas: []dominio.LlamadaHerramienta{{ID: "1", Nombre: "una"}}, Crudo: []byte(`[]`)}, nil
		}
		return dominio.RespuestaTurno{Texto: "listo"}, nil
	}
	r, err := e.preguntar("hola")
	if err != nil {
		t.Fatal(err)
	}
	for _, x := range e.conv.Pedidos() {
		if x.Modelo != m.Fabrica().Texto {
			t.Errorf("turno con %q", x.Modelo)
		}
	}
	if r.Respuesta.Modelo != m.Fabrica().Texto {
		t.Errorf("guardado %q", r.Respuesta.Modelo)
	}
	r, err = e.preguntar("otra")
	if err != nil || r.Respuesta.Modelo != falso.ModeloNuevo {
		t.Fatalf("la siguiente usa %q %v", r.Respuesta.Modelo, err)
	}
}
