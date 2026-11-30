// Servicio de auditoría (RN-21, RF-46 parte PC-1): solo agregado, dentro de la
// transacción de quien llama, acciones de un catálogo, detalle sin secretos
// (RNF-04) y fechas del reloj inyectado (RNF-15). T-PC1-03 (b), ADR 0005.
package auditoria_test

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"
	"time"

	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/reloj"
	"pos/backend/migrations"
)

var inicio = time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)

// Acciones de prueba: el catálogo real de RN-21 lo agrega cada tarea.
const (
	accionPrueba = "PRUEBA_ANULAR"
	accionOtra   = "PRUEBA_DESCUENTO"
)

type entorno struct {
	t       *testing.T
	base    *db.Base
	reloj   *reloj.Falso
	srv     *auditoria.Servicio
	usuario int64
	dueno   int64
	caja    int64
}

func nuevoEntorno(t *testing.T, acciones ...string) *entorno {
	t.Helper()
	b, err := db.Abrir(t.Context(), filepath.Join(t.TempDir(), "pos.db"), migrations.Archivos)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })
	if _, err := b.Escritor().ExecContext(t.Context(),
		"CREATE TABLE dato_prueba (id INTEGER PRIMARY KEY, nombre TEXT NOT NULL) STRICT"); err != nil {
		t.Fatal(err)
	}
	r := reloj.NuevoFalso(inicio)
	e := &entorno{t: t, base: b, reloj: r, srv: auditoria.NuevoServicio(r, b, acciones...)}
	e.usuario = e.nuevoUsuario("Ana", "CAJERO")
	e.dueno = e.nuevoUsuario("Dueño", "DUENO")
	if err := b.Lector().QueryRowContext(t.Context(), "SELECT id FROM dispositivo WHERE nombre = 'Caja PC'").Scan(&e.caja); err != nil {
		t.Fatal(err)
	}
	return e
}

func (e *entorno) nuevoUsuario(nombre, rol string) int64 {
	e.t.Helper()
	f := db.Fecha(inicio)
	r, err := e.base.Escritor().ExecContext(e.t.Context(),
		"INSERT INTO usuario (nombre, rol, created_at, updated_at) VALUES (?, ?, ?, ?)", nombre, rol, f, f)
	if err != nil {
		e.t.Fatal(err)
	}
	id, _ := r.LastInsertId()
	return id
}

func (e *entorno) contar(consulta string, args ...any) int {
	e.t.Helper()
	var n int
	if err := e.base.Lector().QueryRowContext(e.t.Context(), consulta, args...).Scan(&n); err != nil {
		e.t.Fatalf("%s: %v", consulta, err)
	}
	return n
}

type fila struct {
	usuario, dispositivo int64
	autorizado, entidad  *int64
	accion, nombreEnt    string
	detalle              string
	fechaHora, creado    string
}

func (e *entorno) fila(id int64) fila {
	e.t.Helper()
	var f fila
	err := e.base.Lector().QueryRowContext(e.t.Context(), `SELECT usuario_id, autorizado_por, dispositivo_id,
		accion, entidad, entidad_id, detalle_json, fecha_hora, created_at FROM log_auditoria WHERE id = ?`, id).
		Scan(&f.usuario, &f.autorizado, &f.dispositivo, &f.accion, &f.nombreEnt, &f.entidad, &f.detalle, &f.fechaHora, &f.creado)
	if err != nil {
		e.t.Fatalf("leer log_auditoria %d: %v", id, err)
	}
	return f
}

func ptr(n int64) *int64 { return &n }

// conPlazo da un contexto con tope: si Registrar no usara la tx de quien llama
// y pidiera la única conexión de escritura, fallaría en vez de colgarse.
func conPlazo(t *testing.T) context.Context {
	t.Helper()
	ctx, cancelar := context.WithTimeout(t.Context(), 5*time.Second)
	t.Cleanup(cancelar)
	return ctx
}

// RN-21 RF-46: Registrar escribe en la transacción de quien llama (sale o no con ella).
func TestRegistrar_EnLaTransaccionDeQuienLlama(t *testing.T) {
	t.Run("commit", func(t *testing.T) {
		e := nuevoEntorno(t, accionPrueba)
		e.reloj.Avanzar(1234 * time.Millisecond)
		var id int64
		err := e.base.EnTransaccion(t.Context(), func(tx db.Ejecutor) error {
			if _, err := tx.ExecContext(t.Context(), "INSERT INTO dato_prueba (nombre) VALUES ('Venta 15')"); err != nil {
				return err
			}
			var err error
			id, err = e.srv.Registrar(conPlazo(t), tx, auditoria.Entrada{
				UsuarioID: e.usuario, AutorizadoPor: ptr(e.dueno), DispositivoID: e.caja,
				Accion: accionPrueba, Entidad: "venta", EntidadID: ptr(15),
				Detalle: map[string]any{"motivo": "error de carga", "total_centavos": 250000},
			})
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
		f := e.fila(id)
		ahora := db.Fecha(e.reloj.Ahora())
		if f.usuario != e.usuario || f.autorizado == nil || *f.autorizado != e.dueno || f.dispositivo != e.caja ||
			f.accion != accionPrueba || f.nombreEnt != "venta" || f.entidad == nil || *f.entidad != 15 {
			t.Errorf("fila = %+v", f)
		}
		if f.fechaHora != ahora || f.creado != ahora {
			t.Errorf("fecha_hora %q, created_at %q; quiero %q (reloj inyectado)", f.fechaHora, f.creado, ahora)
		}
		var detalle map[string]any
		if err := json.Unmarshal([]byte(f.detalle), &detalle); err != nil {
			t.Fatal(err)
		}
		if detalle["motivo"] != "error de carga" || detalle["total_centavos"] != float64(250000) {
			t.Errorf("detalle = %s", f.detalle)
		}
	})

	t.Run("rollback no deja la entrada", func(t *testing.T) {
		e := nuevoEntorno(t, accionPrueba)
		falla := errors.New("se cancela")
		err := e.base.EnTransaccion(t.Context(), func(tx db.Ejecutor) error {
			if _, err := e.srv.Registrar(conPlazo(t), tx, auditoria.Entrada{
				UsuarioID: e.usuario, DispositivoID: e.caja, Accion: accionPrueba, Entidad: "venta",
			}); err != nil {
				return err
			}
			return falla
		})
		if !errors.Is(err, falla) {
			t.Fatalf("EnTransaccion = %v", err)
		}
		if n := e.contar("SELECT count(*) FROM log_auditoria"); n != 0 {
			t.Errorf("log_auditoria: %d filas tras rollback; quiero 0", n)
		}
	})
}

// RN-21 RF-46: RegistrarSolo abre su propia transacción.
func TestRegistrarSolo(t *testing.T) {
	e := nuevoEntorno(t, accionPrueba, accionOtra)
	id, err := e.srv.RegistrarSolo(t.Context(), auditoria.Entrada{
		UsuarioID: e.usuario, DispositivoID: e.caja, Accion: accionOtra, Entidad: "producto", EntidadID: ptr(3),
	})
	if err != nil {
		t.Fatal(err)
	}
	if f := e.fila(id); f.accion != accionOtra || f.nombreEnt != "producto" || f.fechaHora != db.Fecha(inicio) {
		t.Errorf("fila = %+v", f)
	}
	id2, err := e.srv.RegistrarSolo(t.Context(), auditoria.Entrada{
		UsuarioID: e.usuario, DispositivoID: e.caja, Accion: accionPrueba, Entidad: "venta",
	})
	if err != nil || id2 == id {
		t.Errorf("segunda entrada: id %d (primera %d), err %v", id2, id, err)
	}
}

// Plan "Auditoría": acción fuera del catálogo se rechaza (en producción el
// catálogo arranca vacío).
func TestRegistrar_AccionFueraDeCatalogo(t *testing.T) {
	casos := []struct {
		nombre   string
		catalogo []string
		accion   string
	}{
		{"catálogo vacío", nil, accionPrueba},
		{"acción no listada", []string{accionPrueba}, accionOtra},
		{"acción vacía", []string{accionPrueba}, ""},
		{"distinta mayúscula", []string{accionPrueba}, strings.ToLower(accionPrueba)},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			e := nuevoEntorno(t, c.catalogo...)
			en := auditoria.Entrada{UsuarioID: e.usuario, DispositivoID: e.caja, Accion: c.accion, Entidad: "venta"}
			if _, err := e.srv.RegistrarSolo(t.Context(), en); !errors.Is(err, auditoria.ErrAccionDesconocida) {
				t.Errorf("RegistrarSolo = %v; quiero ErrAccionDesconocida", err)
			}
			err := e.base.EnTransaccion(t.Context(), func(tx db.Ejecutor) error {
				_, err := e.srv.Registrar(t.Context(), tx, en)
				return err
			})
			if !errors.Is(err, auditoria.ErrAccionDesconocida) {
				t.Errorf("Registrar = %v; quiero ErrAccionDesconocida", err)
			}
			if n := e.contar("SELECT count(*) FROM log_auditoria"); n != 0 {
				t.Errorf("log_auditoria: %d filas; quiero 0", n)
			}
		})
	}
}

// RNF-04: el detalle se guarda con las claves sensibles redactadas (anidadas también).
func TestRegistrar_RedactaDetalle(t *testing.T) {
	e := nuevoEntorno(t, accionPrueba)
	detalle := map[string]any{
		"pin":      "4321",
		"producto": "Yerba 1 kg",
		"cuenta":   map[string]any{"alias": "almacen", "access_token": "SECRETO-AAA"},
		"pagos":    []any{map[string]any{"medio": "MP", "clave": "SECRETO-BBB"}},
		"precio":   map[string]any{"anterior_centavos": 230000, "nuevo_centavos": 250000},
	}
	id, err := e.srv.RegistrarSolo(t.Context(), auditoria.Entrada{
		UsuarioID: e.usuario, DispositivoID: e.caja, Accion: accionPrueba, Entidad: "producto", Detalle: detalle,
	})
	if err != nil {
		t.Fatal(err)
	}
	got := e.fila(id).detalle
	for _, s := range []string{"4321", "SECRETO-AAA", "SECRETO-BBB"} {
		if strings.Contains(got, s) {
			t.Errorf("detalle_json filtra %q: %s", s, got)
		}
	}
	for _, v := range []string{"Yerba 1 kg", "almacen", "MP", "230000", "250000", registro.Redactado} {
		if !strings.Contains(got, v) {
			t.Errorf("detalle_json sin %q: %s", v, got)
		}
	}
	if !json.Valid([]byte(got)) {
		t.Errorf("detalle_json no es JSON: %s", got)
	}
}

// 7.2: autorizado_por, entidad_id y detalle son opcionales.
func TestRegistrar_Nulos(t *testing.T) {
	e := nuevoEntorno(t, accionPrueba)
	id, err := e.srv.RegistrarSolo(t.Context(), auditoria.Entrada{
		UsuarioID: e.usuario, DispositivoID: e.caja, Accion: accionPrueba, Entidad: "caja",
	})
	if err != nil {
		t.Fatal(err)
	}
	f := e.fila(id)
	if f.autorizado != nil || f.entidad != nil {
		t.Errorf("autorizado_por %v, entidad_id %v; quiero NULL", f.autorizado, f.entidad)
	}
	if f.detalle != "{}" {
		t.Errorf("detalle_json = %q; quiero {}", f.detalle)
	}
}

// RN-21 / 7.2: las FK se respetan; un detalle que no es JSON se rechaza.
func TestRegistrar_Invalidos(t *testing.T) {
	e := nuevoEntorno(t, accionPrueba)
	casos := []struct {
		nombre string
		en     auditoria.Entrada
	}{
		{"usuario inexistente", auditoria.Entrada{UsuarioID: 9999, DispositivoID: e.caja, Accion: accionPrueba, Entidad: "venta"}},
		{"dispositivo inexistente", auditoria.Entrada{UsuarioID: e.usuario, DispositivoID: 9999, Accion: accionPrueba, Entidad: "venta"}},
		{"autorizante inexistente", auditoria.Entrada{UsuarioID: e.usuario, AutorizadoPor: ptr(9999), DispositivoID: e.caja, Accion: accionPrueba, Entidad: "venta"}},
		{"detalle no serializable", auditoria.Entrada{UsuarioID: e.usuario, DispositivoID: e.caja, Accion: accionPrueba, Entidad: "venta", Detalle: make(chan int)}},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			if _, err := e.srv.RegistrarSolo(t.Context(), c.en); err == nil {
				t.Error("RegistrarSolo no devolvió error")
			}
		})
	}
	if n := e.contar("SELECT count(*) FROM log_auditoria"); n != 0 {
		t.Errorf("log_auditoria: %d filas; quiero 0", n)
	}
}

// RN-21 RF-46: el servicio no tiene métodos para modificar ni borrar, y el
// código no usa UPDATE, DELETE ni INSERT OR REPLACE/IGNORE sobre la tabla.
func TestServicio_SoloAgregado(t *testing.T) {
	prohibidos := regexp.MustCompile(`(?i)^(Modificar|Actualizar|Editar|Cambiar|Borrar|Eliminar|Quitar|Anular|Reemplazar|Update|Delete|Remove|Replace|Set)`)
	tipo := reflect.TypeFor[*auditoria.Servicio]()
	for i := range tipo.NumMethod() {
		if m := tipo.Method(i).Name; prohibidos.MatchString(m) {
			t.Errorf("auditoria.Servicio tiene el método %s: es de solo agregado", m)
		}
	}

	sql := regexp.MustCompile(`(?is)UPDATE\s+log_auditoria|DELETE\s+FROM\s+log_auditoria|INSERT\s+OR\s+(REPLACE|IGNORE)|REPLACE\s+INTO`)
	archivos, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	revisados := 0
	for _, a := range archivos {
		if strings.HasSuffix(a, "_test.go") {
			continue
		}
		b, err := os.ReadFile(a)
		if err != nil {
			t.Fatal(err)
		}
		revisados++
		if m := sql.Find(b); m != nil {
			t.Errorf("%s usa %q sobre una tabla de solo agregado", a, m)
		}
	}
	if revisados == 0 {
		t.Error("no encontré el código del paquete")
	}
}
