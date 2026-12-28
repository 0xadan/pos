// T-PC1-24, RN-21, RNF-10, RF-27, CP-46: guardar la configuración vigente
// con PIN, auditoría, huella y escritura atómica.
//
// Contrato (backend/internal/shared/configuracion):
//
//	type Seccion struct {
//		Nombre, Archivo string
//		PorDefecto      []byte // contenido si el archivo no existe
//		Validar         func(anterior, nuevo []byte) ([]byte, error) // devuelve lo que se escribe
//		Aplicar         func(contenido []byte) error                 // nil = al reiniciar
//	}
//	func SeccionFlags(aplicar func(flags.Features) error) Seccion // "flags", features.json
//	func SeccionAtajos(aplicar func(atajos.Mapa)) Seccion                                  // "atajos", atajos.json
//	func Nuevo(b *db.Base, dir string, u *usuarios.Servicio, a *auditoria.Servicio, s ...Seccion) (*Servicio, error)
//	func (*Servicio) Leer(seccion string) (Estado, error)
//	type Estado struct { Contenido []byte; Huella string; PendienteReinicio bool }
//	func (*Servicio) Guardar(ctx, Pedido) (Resultado, error) // dispositivo: sesion del ctx
//	type Pedido struct { Seccion string; Contenido []byte; Huella string; PIN registro.Secreto }
//	type Resultado struct { Huella string; SinCambios, PendienteReinicio bool }
//	var ErrHuella, ErrDatosInvalidos, ErrSeccionDesconocida error
//
// Orden: validar → sin cambios (por valor, no por formato) → huella → PIN.
// Auditoría: una fila CONFIGURACION_CAMBIADA por campo cambiado, detalle
// {"seccion","campo","antes","despues"} (objetos anidados: "teclas.x",
// "mas_usados.dias"). No usar la clave "clave": registro la redacta.
package configuracion_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"testing"
	"time"

	"pos/backend/internal/shared/atajos"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/cifrado"
	"pos/backend/internal/shared/configuracion"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/flags"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/reloj"
	"pos/backend/internal/shared/sesion"
	"pos/backend/internal/shared/usuarios"
	"pos/backend/migrations"
)

const (
	pin     = "739154"
	pinMalo = "908172"
)

type entorno struct {
	t         *testing.T
	base      *db.Base
	usu       *usuarios.Servicio
	aud       *auditoria.Servicio
	dir       string
	dueno     int64
	svc       *configuracion.Servicio
	aplicados []flags.Features
	teclas    []atajos.Mapa // mapas aplicados
	ctx       context.Context
}

// original es config/features.json del repositorio.
func original(t *testing.T) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "config", "features.json"))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func nuevoEntorno(t *testing.T, acciones []string, extra ...configuracion.Seccion) *entorno {
	t.Helper()
	b, err := db.Abrir(t.Context(), filepath.Join(t.TempDir(), "pos.db"), migrations.Archivos)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })
	r := reloj.NuevoFalso(time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC))
	e := &entorno{t: t, base: b, dir: t.TempDir()}
	e.aud = auditoria.NuevoServicio(r, b, append(usuarios.Acciones(), acciones...)...)
	h := usuarios.NuevoHasheador(cifrado.ClaveAleatoria(), cifrado.ParametrosArgon2{MemoriaKiB: 64, Pasadas: 1, Hilos: 1})
	e.usu = usuarios.NuevoServicio(b, r, h, e.aud)
	d, _, err := e.usu.AsegurarDueno(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	e.dueno = d.ID
	if err := e.usu.FijarPINDueno(t.Context(), pin, 1); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(e.dir, "features.json"), original(t), 0o644); err != nil {
		t.Fatal(err)
	}
	secciones := append([]configuracion.Seccion{
		configuracion.SeccionFlags(func(f flags.Features) error { e.aplicados = append(e.aplicados, f); return nil }),
		configuracion.SeccionAtajos(func(m atajos.Mapa) { e.teclas = append(e.teclas, m) }),
	}, extra...)
	e.svc, err = configuracion.Nuevo(b, e.dir, e.usu, e.aud, secciones...)
	if err != nil {
		t.Fatalf("configuracion.Nuevo: %v", err)
	}
	e.ctx = sesion.ConDispositivo(t.Context(), sesion.Dispositivo{ID: 1, Nombre: "Caja PC", Tipo: "CAJA"})
	return e
}

func normal(t *testing.T) *entorno {
	return nuevoEntorno(t, []string{auditoria.AccionConfiguracionCambiada})
}

func (e *entorno) leer(sec string) configuracion.Estado {
	e.t.Helper()
	est, err := e.svc.Leer(sec)
	if err != nil {
		e.t.Fatalf("Leer(%s): %v", sec, err)
	}
	return est
}

// flagsCon devuelve los flags vigentes con los cambios aplicados.
func (e *entorno) flagsCon(cambiar func(*flags.Features)) []byte {
	e.t.Helper()
	f, err := flags.Decodificar(e.leer("flags").Contenido)
	if err != nil {
		e.t.Fatal(err)
	}
	cambiar(&f)
	b, err := json.Marshal(f) // sin validar: hay casos inválidos
	if err != nil {
		e.t.Fatal(err)
	}
	return b
}

func (e *entorno) guardar(sec string, contenido []byte, clave string) (configuracion.Resultado, error) {
	e.t.Helper()
	return e.svc.Guardar(e.ctx, configuracion.Pedido{
		Seccion: sec, Contenido: contenido, Huella: e.leer(sec).Huella, PIN: registro.Secreto(clave)})
}

func (e *entorno) disco(nombre string) []byte {
	e.t.Helper()
	b, err := os.ReadFile(filepath.Join(e.dir, nombre))
	if err != nil {
		e.t.Fatal(err)
	}
	return b
}

// auditados devuelve "seccion campo antes despues" de CONFIGURACION_CAMBIADA.
func (e *entorno) auditados() []string {
	e.t.Helper()
	rows, err := e.base.Lector().QueryContext(e.t.Context(), `SELECT detalle_json, autorizado_por, dispositivo_id
		FROM log_auditoria WHERE accion = 'CONFIGURACION_CAMBIADA' ORDER BY id`)
	if err != nil {
		e.t.Fatal(err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var det string
		var aut, disp int64
		if err := rows.Scan(&det, &aut, &disp); err != nil {
			e.t.Fatal(err)
		}
		if aut != e.dueno || disp != 1 {
			e.t.Errorf("autorizado_por=%d dispositivo=%d", aut, disp)
		}
		if strings.Contains(det, pin) {
			e.t.Errorf("RNF-04: el PIN en la auditoría: %s", det)
		}
		var d struct {
			Seccion, Campo string
			Antes, Despues any
		}
		if err := json.Unmarshal([]byte(det), &d); err != nil {
			e.t.Fatal(err)
		}
		out = append(out, fmt.Sprintf("%s %s %v %v", d.Seccion, d.Campo, d.Antes, d.Despues))
	}
	sort.Strings(out)
	return out
}

func (e *entorno) contar(accion string) int {
	e.t.Helper()
	var n int
	if err := e.base.Lector().QueryRowContext(e.t.Context(),
		"SELECT count(*) FROM log_auditoria WHERE accion = ?", accion).Scan(&n); err != nil {
		e.t.Fatal(err)
	}
	return n
}

func (e *entorno) sinCambios() {
	e.t.Helper()
	if !bytes.Equal(e.disco("features.json"), original(e.t)) {
		e.t.Error("features.json cambió")
	}
	if n := e.contar("CONFIGURACION_CAMBIADA"); n != 0 {
		e.t.Errorf("CONFIGURACION_CAMBIADA = %d", n)
	}
	if len(e.aplicados) != 0 {
		e.t.Error("se aplicó algo")
	}
	es, err := os.ReadDir(e.dir)
	if err != nil || len(es) != 1 {
		e.t.Errorf("quedaron archivos de más: %v %v", es, err)
	}
}

// RF-47 RN-21: impresion_modo con PIN se escribe, se audita y se aplica.
func TestGuardar_ImpresionAlInstante_RN21(t *testing.T) {
	e := normal(t)
	antes := e.leer("flags").Huella
	res, err := e.guardar("flags", e.flagsCon(func(f *flags.Features) { f.ImpresionModo = "siempre" }), pin)
	if err != nil {
		t.Fatalf("Guardar: %v", err)
	}
	if res.SinCambios || res.PendienteReinicio || res.Huella == antes || res.Huella != e.leer("flags").Huella {
		t.Errorf("resultado = %+v", res)
	}
	f, err := flags.Cargar(filepath.Join(e.dir, "features.json"))
	if err != nil || f.ImpresionModo != "siempre" {
		t.Errorf("persistido = %q, %v", f.ImpresionModo, err)
	}
	if got, want := e.auditados(), []string{"flags impresion_modo preguntar siempre"}; !slices.Equal(got, want) {
		t.Errorf("auditoría = %v; quiero %v", got, want)
	}
	if len(e.aplicados) != 1 || e.aplicados[0].ImpresionModo != "siempre" {
		t.Errorf("aplicados = %+v", e.aplicados)
	}
}

// Decisión del Dueño (propuesta 0149): el resto de los flags también rige al instante.
func TestGuardar_TodoAlInstante_RNF10(t *testing.T) {
	e := normal(t)
	if e.leer("flags").PendienteReinicio {
		t.Fatal("pendiente sin haber cambiado nada")
	}
	res, err := e.guardar("flags", e.flagsCon(func(f *flags.Features) { f.FiadoEnabled = false; f.MasUsados.Dias = 30 }), pin)
	if err != nil {
		t.Fatal(err)
	}
	if res.PendienteReinicio || e.leer("flags").PendienteReinicio {
		t.Error("no tiene que esperar el reinicio")
	}
	if len(e.aplicados) != 1 || e.aplicados[0].FiadoEnabled || e.aplicados[0].MasUsados.Dias != 30 {
		t.Errorf("aplicados = %+v; quiero el fiado apagado y 30 días", e.aplicados)
	}
	want := []string{"flags fiado_enabled true false", "flags mas_usados.dias 7 30"}
	if got := e.auditados(); !slices.Equal(got, want) {
		t.Errorf("auditoría = %v; quiero %v", got, want)
	}
}

// Default 14: sin cambios no pide PIN, no audita y no toca el archivo
// (aunque el formato del JSON difiera y la huella sea vieja).
func TestGuardar_SinCambios(t *testing.T) {
	e := normal(t)
	res, err := e.svc.Guardar(e.ctx, configuracion.Pedido{Seccion: "flags",
		Contenido: e.flagsCon(func(*flags.Features) {}), Huella: "vieja"})
	if err != nil || !res.SinCambios {
		t.Fatalf("res = %+v, %v; quiero SinCambios", res, err)
	}
	e.sinCambios()
}

// Otra pantalla guardó antes: ErrHuella, sin pedir PIN.
func TestGuardar_HuellaVieja(t *testing.T) {
	e := normal(t)
	_, err := e.svc.Guardar(e.ctx, configuracion.Pedido{Seccion: "flags",
		Contenido: e.flagsCon(func(f *flags.Features) { f.ImpresionModo = "nunca" }), Huella: "vieja", PIN: pinMalo})
	if !errors.Is(err, configuracion.ErrHuella) {
		t.Fatalf("err = %v; quiero ErrHuella", err)
	}
	if n := e.contar("PIN_RECHAZADO"); n != 0 {
		t.Errorf("PIN_RECHAZADO = %d", n)
	}
	e.sinCambios()
}

// RN-21: PIN incorrecto no cambia nada y queda PIN_RECHAZADO.
func TestGuardar_PINIncorrecto_RN21(t *testing.T) {
	e := normal(t)
	_, err := e.guardar("flags", e.flagsCon(func(f *flags.Features) { f.ImpresionModo = "siempre" }), pinMalo)
	if !errors.Is(err, usuarios.ErrPINIncorrecto) {
		t.Fatalf("err = %v; quiero ErrPINIncorrecto", err)
	}
	if n := e.contar("PIN_RECHAZADO"); n != 1 {
		t.Errorf("PIN_RECHAZADO = %d", n)
	}
	e.sinCambios()
}

// RNF-10: valores inválidos o flags de etapas futuras no se guardan.
func TestGuardar_Invalidos_RNF10(t *testing.T) {
	e := normal(t)
	casos := map[string]func(*flags.Features){
		"umbral 19":               func(f *flags.Features) { f.LectorUmbralMs = 19 },
		"umbral 101":              func(f *flags.Features) { f.LectorUmbralMs = 101 },
		"redondeo sobre el tope":  func(f *flags.Features) { f.RedondeoPrecioMultiploCentavos = 10_000_000_001 },
		"modo inválido":           func(f *flags.Features) { f.ImpresionModo = "x" },
		"redondeo negativo":       func(f *flags.Features) { f.RedondeoPrecioMultiploCentavos = -1 },
		"flag de PC-2":            func(f *flags.Features) { f.TransferenciaVentana.AntesMin++ },
		"flag de PC-3":            func(f *flags.Features) { f.ArcaTopeConsumidorFinalCentavos++ },
		"lista de etapas futuras": func(f *flags.Features) { f.Terminales = []string{"manual", "otra"} },
	}
	huella := e.leer("flags").Huella
	for nombre, c := range casos {
		_, err := e.svc.Guardar(e.ctx, configuracion.Pedido{Seccion: "flags", Contenido: e.flagsCon(c), Huella: huella, PIN: pin})
		if !errors.Is(err, configuracion.ErrDatosInvalidos) {
			t.Errorf("%s: err = %v; quiero ErrDatosInvalidos", nombre, err)
		}
	}
	e.sinCambios()
	for _, ms := range []int{20, 100} {
		if _, err := e.guardar("flags", e.flagsCon(func(f *flags.Features) { f.LectorUmbralMs = ms }), pin); err != nil {
			t.Errorf("umbral %d (límite): %v", ms, err)
		}
	}
	if _, err := e.svc.Guardar(e.ctx, configuracion.Pedido{Seccion: "../x", Contenido: []byte("{}"), PIN: pin}); !errors.Is(err, configuracion.ErrSeccionDesconocida) {
		t.Errorf("sección desconocida: %v", err)
	}
}

// RF-27 CP-46: sin atajos.json se parte de PorDefecto; una tecla prohibida
// no se guarda; un cambio válido queda para el reinicio y se audita.
func TestGuardar_Atajos_RF27_CP46(t *testing.T) {
	e := normal(t)
	accion := atajos.PorDefecto().Atajos()[0]
	contenido := func(tecla string) []byte {
		teclas := map[string]string{}
		for _, a := range atajos.PorDefecto().Atajos() {
			teclas[a.Accion] = a.Tecla
		}
		teclas[accion.Accion] = tecla
		b, _ := json.Marshal(map[string]any{"version": 1, "teclas": teclas})
		return b
	}
	if res, err := e.guardar("atajos", contenido(accion.Tecla), ""); err != nil || !res.SinCambios {
		t.Fatalf("por defecto sin archivo = %+v, %v; quiero SinCambios", res, err)
	}
	if _, err := e.guardar("atajos", contenido("F12"), pin); !errors.Is(err, configuracion.ErrDatosInvalidos) {
		t.Errorf("F12: err = %v", err)
	}
	if _, err := os.Stat(filepath.Join(e.dir, "atajos.json")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("se creó atajos.json: %v", err)
	}
	res, err := e.guardar("atajos", contenido("Alt+9"), pin)
	if err != nil || res.PendienteReinicio {
		t.Fatalf("Alt+9 = %+v, %v", res, err)
	}
	if len(e.teclas) != 1 || e.teclas[0].Tecla(accion.Accion) != "Alt+9" {
		t.Errorf("aplicadas = %+v; quiero Alt+9 al instante", e.teclas)
	}
	m, err := atajos.Cargar(filepath.Join(e.dir, "atajos.json"))
	if err != nil || m.Tecla(accion.Accion) != "Alt+9" {
		t.Errorf("persistido: %q, %v", m.Tecla(accion.Accion), err)
	}
	want := []string{fmt.Sprintf("atajos teclas.%s %s Alt+9", accion.Accion, accion.Tecla)}
	if got := e.auditados(); !slices.Equal(got, want) {
		t.Errorf("auditoría = %v; quiero %v", got, want)
	}
}

// Sección inyectada (comercio, impresora): se aplica lo que se escribió.
func TestGuardar_SeccionInyectada_RF39(t *testing.T) {
	var aplicado []byte
	e := nuevoEntorno(t, []string{auditoria.AccionConfiguracionCambiada}, configuracion.Seccion{
		Nombre: "comercio", Archivo: "comercio.json", PorDefecto: []byte(`{"direccion":""}`),
		Validar: func(_, nuevo []byte) ([]byte, error) { return nuevo, nil },
		Aplicar: func(b []byte) error { aplicado = b; return nil },
	})
	res, err := e.guardar("comercio", []byte(`{"direccion":"Luis Braille 763"}`), pin)
	if err != nil || res.PendienteReinicio {
		t.Fatalf("res = %+v, %v", res, err)
	}
	if !bytes.Equal(aplicado, e.disco("comercio.json")) {
		t.Errorf("aplicado %s ≠ disco %s", aplicado, e.disco("comercio.json"))
	}
	if e.leer("comercio").PendienteReinicio {
		t.Error("con Aplicar no queda pendiente")
	}
}

// RN-21: sin auditoría no hay cambio (el archivo queda como estaba).
func TestGuardar_FallaAuditoria_RN21(t *testing.T) {
	e := nuevoEntorno(t, nil) // el catálogo no admite CONFIGURACION_CAMBIADA
	_, err := e.guardar("flags", e.flagsCon(func(f *flags.Features) { f.ImpresionModo = "siempre" }), pin)
	if !errors.Is(err, auditoria.ErrAccionDesconocida) {
		t.Fatalf("err = %v", err)
	}
	e.sinCambios()
}

// Si no se puede escribir el archivo, no queda auditado un cambio que no fue.
func TestGuardar_FallaEscritura_RN21(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root ignora los permisos")
	}
	e := normal(t)
	contenido := e.flagsCon(func(f *flags.Features) { f.ImpresionModo = "siempre" })
	if err := os.Chmod(e.dir, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(e.dir, 0o755) })
	if _, err := e.guardar("flags", contenido, pin); err == nil {
		t.Fatal("err = nil")
	}
	e.sinCambios()
}

// RNF-10: si aplicar en caliente falla después del commit, el cambio quedó
// guardado y auditado: se responde éxito con reinicio pendiente.
func TestGuardar_FallaAplicar_RNF10(t *testing.T) {
	e := nuevoEntorno(t, []string{auditoria.AccionConfiguracionCambiada},
		configuracion.SeccionFlags(func(flags.Features) error { return errors.New("no se pudo") }))
	res, err := e.guardar("flags", e.flagsCon(func(f *flags.Features) { f.ImpresionModo = "nunca" }), pin)
	if err != nil || !res.PendienteReinicio || res.SinCambios {
		t.Fatalf("res = %+v, err = %v; quiero éxito con reinicio pendiente", res, err)
	}
	est := e.leer("flags")
	if !est.PendienteReinicio || est.Huella != res.Huella {
		t.Errorf("Leer = pendiente %v, huella %s; res %+v", est.PendienteReinicio, est.Huella, res)
	}
}

// RF-86, RN-21, 10.5 (T-PC4-07): cambiar fiado_plazo_dias (1 a 365) pide el PIN del Dueño, se audita con
// CONFIGURACION_CAMBIADA, se aplica al instante (cambia el Vigente) y fuera de rango no se guarda.
func TestConfiguracion_GuardarPlazoFiado(t *testing.T) {
	e := normal(t)
	for nombre, v := range map[string]int{"0": 0, "366": 366, "-1": -1} {
		_, err := e.svc.Guardar(e.ctx, configuracion.Pedido{
			Seccion: "flags", Contenido: e.flagsCon(func(f *flags.Features) { f.FiadoPlazoDias = v }), Huella: e.leer("flags").Huella, PIN: pin})
		if !errors.Is(err, configuracion.ErrDatosInvalidos) {
			t.Errorf("plazo %s: err = %v; quiero ErrDatosInvalidos", nombre, err)
		}
	}
	_, err := e.guardar("flags", e.flagsCon(func(f *flags.Features) { f.FiadoPlazoDias = 45 }), pinMalo)
	if !errors.Is(err, usuarios.ErrPINIncorrecto) {
		t.Fatalf("PIN malo: err = %v; quiero ErrPINIncorrecto", err)
	}
	if len(e.aplicados) != 0 {
		t.Fatal("se aplicó con PIN incorrecto")
	}

	res, err := e.guardar("flags", e.flagsCon(func(f *flags.Features) { f.FiadoPlazoDias = 45 }), pin)
	if err != nil {
		t.Fatalf("Guardar plazo 45: %v", err)
	}
	if res.SinCambios || res.PendienteReinicio {
		t.Errorf("resultado = %+v; quiero aplicado al instante", res)
	}
	f, err := flags.Cargar(filepath.Join(e.dir, "features.json"))
	if err != nil || f.FiadoPlazoDias != 45 {
		t.Errorf("persistido = %d, %v; quiero 45", f.FiadoPlazoDias, err)
	}
	if len(e.aplicados) != 1 || e.aplicados[0].FiadoPlazoDias != 45 {
		t.Errorf("aplicados = %+v; quiero Vigente con 45", e.aplicados)
	}
	if got, want := e.auditados(), []string{"flags fiado_plazo_dias 30 45"}; !slices.Equal(got, want) {
		t.Errorf("auditoría = %v; quiero %v", got, want)
	}
}
