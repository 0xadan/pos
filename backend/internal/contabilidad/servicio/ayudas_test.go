// Ayudas de las pruebas del servicio de contabilidad (T-PC1-09): SQLite en
// t.TempDir() con las migraciones embebidas, reloj falso parado en la
// apertura de referencia, VentasRecientes falso programable y auditoría con
// el catálogo del módulo. El dispositivo sale de la sesión
// (sesion.DispositivoDe, decisión 10): las pruebas llaman con conCaja(t).
// RF-20 RF-63 RN-21.
//
// Contrato que asumen estas pruebas:
//
// backend/internal/contabilidad/servicio
//
//	const AccionTurnoAbierto = "TURNO_ABIERTO"
//	func Acciones() []string                                 // para auditoria.NuevoServicio
//	var ErrSinDispositivo error                              // pedido sin sesion.DispositivoDe (500)
//	type VentasRecientes interface {                          // puerto (decisión 7)
//		Listar(ctx context.Context, q db.Ejecutor, desde, hasta time.Time) ([]dominio.VentaProducto, error)
//	}
//	type Repositorio interface { … }                         // lo define dev-backend
//	func Nuevo(b *db.Base, repo Repositorio, ventas VentasRecientes, r reloj.Reloj,
//		aud *auditoria.Servicio, cfg flags.MasUsados) (*Servicio, error) // cantidad o dias <= 0: error
//	func (s *Servicio) AbrirTurno(ctx context.Context, fondo dinero.Centavos) (dominio.Turno, error)
//	func (s *Servicio) TurnoAbierto(ctx context.Context) (*dominio.Turno, error) // nil si no hay
//	func (s *Servicio) MasUsados(ctx context.Context) (dominio.MasUsadosTurno, error) // ErrSinTurno
//	func (s *Servicio) ExigirTurnoAbierto(ctx context.Context, q db.Ejecutor) (int64, error) // ErrSinTurno
//
// backend/internal/contabilidad/dominio (además de lo de dominio/ayudas_test.go)
//
//	type ProductoMasUsado struct {
//		Posicion       int
//		ProductoID     int64
//		Nombre         string
//		Tipo           TipoProducto
//		CodigoGenerico *string
//		PLU            *int64
//		Activo         bool   // el de hoy: el snapshot guarda solo el producto
//	}
//	type MasUsadosTurno struct { TurnoID int64; Productos []ProductoMasUsado }
//
// backend/internal/contabilidad/adaptadores/sqlite
//
//	func NuevoRepositorio(b *db.Base) *Repositorio
//	type SinVentas struct{}  // VentasRecientes sin ventas hasta T-PC1-10
//
// backend/internal/contabilidad/adaptadores/falso (seguro entre goroutines)
//
//	func NuevoVentas(filas ...dominio.VentaProducto) *Ventas
//	func (v *Ventas) Fijar(filas ...dominio.VentaProducto) // reemplaza las filas
//	func (v *Ventas) FallarCon(err error)                  // las próximas Listar devuelven err
//	type Llamada struct{ Desde, Hasta time.Time }
//	func (v *Ventas) Llamadas() []Llamada
//	func (v *Ventas) Listar(ctx, q, desde, hasta)          // filtra Fecha en [desde, hasta)
//
// Auditoría de la apertura: accion TURNO_ABIERTO, entidad "caja_turno",
// entidad_id = id del turno, usuario Dueño, dispositivo de la sesión, sin
// autorizante, detalle {"fondo_fijo_centavos": n, "mas_usados": k}.
package servicio_test

import (
	"bytes"
	"context"
	"encoding/json"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"pos/backend/internal/contabilidad/adaptadores/falso"
	"pos/backend/internal/contabilidad/adaptadores/sqlite"
	"pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/contabilidad/servicio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/flags"
	"pos/backend/internal/shared/reloj"
	"pos/backend/internal/shared/sesion"
	"pos/backend/internal/shared/usuarios"
	"pos/backend/migrations"
)

// apertura de referencia: 2026-12-01 21:30 en Buenos Aires = 2026-12-02T00:30:00.000Z
// (cruza el día en UTC).
var apertura = time.Date(2026, 12, 2, 0, 30, 0, 0, time.UTC)

const aperturaTexto = "2026-12-02T00:30:00.000Z"

// porDefecto es config/features.json → mas_usados (10.5).
var porDefecto = flags.MasUsados{Cantidad: 16, Dias: 7}

// cajaPC es «Caja PC» (0001_inicial.sql: la primera fila de dispositivo).
var cajaPC = sesion.Dispositivo{ID: 1, Nombre: "Caja PC", Tipo: "CAJA"}

func conCaja(t *testing.T) context.Context {
	return sesion.ConDispositivo(t.Context(), cajaPC)
}

type modoDueno int

const (
	duenoConPIN modoDueno = iota // después de dueno-pin (lo normal con la API emparejada)
	duenoSinPIN                  // primer arranque (T-PC1-04)
	sinDueno
)

type opciones struct {
	dueno    modoDueno
	acciones []string
	cfg      flags.MasUsados
}

type entorno struct {
	t      *testing.T
	base   *db.Base
	reloj  *reloj.Falso
	ventas *falso.Ventas
	svc    *servicio.Servicio
	dueno  int64
	caja   int64
}

func nuevoEntorno(t *testing.T) *entorno {
	t.Helper()
	return armar(t, opciones{dueno: duenoConPIN, acciones: servicio.Acciones(), cfg: porDefecto})
}

func armar(t *testing.T, op opciones) *entorno {
	t.Helper()
	b, err := db.Abrir(t.Context(), filepath.Join(t.TempDir(), "pos.db"), migrations.Archivos)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })
	r := reloj.NuevoFalso(apertura)
	aud := auditoria.NuevoServicio(r, b, op.acciones...)
	e := &entorno{t: t, base: b, reloj: r, ventas: falso.NuevoVentas()}
	e.svc, err = servicio.Nuevo(b, sqlite.NuevoRepositorio(b), e.ventas, r, aud, op.cfg)
	if err != nil {
		t.Fatalf("servicio.Nuevo(%+v): %v", op.cfg, err)
	}
	if err := b.Lector().QueryRowContext(t.Context(),
		"SELECT id FROM dispositivo WHERE nombre = 'Caja PC'").Scan(&e.caja); err != nil {
		t.Fatal(err)
	}
	if e.caja != cajaPC.ID {
		t.Fatalf("«Caja PC» tiene id %d; conCaja supone %d", e.caja, cajaPC.ID)
	}
	if op.dueno != sinDueno {
		u, _, err := usuarios.NuevoServicio(b, r, nil, aud).AsegurarDueno(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		e.dueno = u.ID
	}
	if op.dueno == duenoConPIN {
		// El servicio solo mira que haya un hash; el formato lo prueba usuarios.
		e.exec("UPDATE usuario SET pin_hash = '$argon2id$prueba' WHERE id = ?", e.dueno)
	}
	return e
}

func (e *entorno) exec(q string, args ...any) int64 {
	e.t.Helper()
	r, err := e.base.Escritor().ExecContext(e.t.Context(), q, args...)
	if err != nil {
		e.t.Fatalf("%s: %v", q, err)
	}
	id, _ := r.LastInsertId()
	return id
}

func (e *entorno) contar(q string, args ...any) int {
	e.t.Helper()
	var n int
	if err := e.base.Lector().QueryRowContext(e.t.Context(), q, args...).Scan(&n); err != nil {
		e.t.Fatalf("%s: %v", q, err)
	}
	return n
}

// nadaEscrito exige que no haya turno, snapshot ni auditoría de apertura.
func (e *entorno) nadaEscrito() {
	e.t.Helper()
	for _, q := range []string{
		"SELECT count(*) FROM caja_turno",
		"SELECT count(*) FROM caja_turno_mas_usado",
		"SELECT count(*) FROM log_auditoria WHERE accion = 'TURNO_ABIERTO'",
	} {
		if n := e.contar(q); n != 0 {
			e.t.Errorf("%s = %d; quiero 0", q, n)
		}
	}
}

// generico devuelve el id del genérico activo con ese código (0002 siembra 01–06).
func (e *entorno) generico(cod string) int64 {
	e.t.Helper()
	var id int64
	if err := e.base.Lector().QueryRowContext(e.t.Context(),
		"SELECT id FROM producto WHERE codigo_generico = ? AND activo = 1", cod).Scan(&id); err != nil {
		e.t.Fatalf("genérico %s: %v", cod, err)
	}
	return id
}

func (e *entorno) genericosIniciales() []int64 {
	var ids []int64
	for _, c := range []string{"01", "02", "03", "04", "05", "06"} {
		ids = append(ids, e.generico(c))
	}
	return ids
}

func (e *entorno) categoria() int64 {
	e.t.Helper()
	var id int64
	if err := e.base.Lector().QueryRowContext(e.t.Context(),
		"SELECT id FROM categoria WHERE deleted_at IS NULL ORDER BY id LIMIT 1").Scan(&id); err != nil {
		e.t.Fatal(err)
	}
	return id
}

const insProducto = `INSERT INTO producto (nombre, categoria_id, tipo, codigo_generico, plu, costo_centavos,
	costo_real, precio_venta_centavos, precio_kg_centavos, margen_estimado_pb, precio_actualizado_en,
	activo, created_at, updated_at) VALUES (?, ?, ?, ?, ?, 0, 0, ?, ?, ?, ?, 1, ?, ?)`

// suelto crea un NORMAL a $1.000 (sin código de barras salvo que se le agregue).
func (e *entorno) suelto(nombre string) int64 {
	e.t.Helper()
	f := db.Fecha(apertura.Add(-30 * 24 * time.Hour))
	return e.exec(insProducto, nombre, e.categoria(), "NORMAL", nil, nil, 100_000, nil, nil, f, f, f)
}

// pesable crea un PESABLE con PLU a $12.000/kg.
func (e *entorno) pesable(nombre string, plu int64) int64 {
	e.t.Helper()
	f := db.Fecha(apertura.Add(-30 * 24 * time.Hour))
	return e.exec(insProducto, nombre, e.categoria(), "PESABLE", nil, plu, nil, 1_200_000, nil, f, f, f)
}

// genericoNuevo crea un PRECIO_LIBRE con código genérico (07–09 libres, RF-59).
func (e *entorno) genericoNuevo(nombre, cod string) int64 {
	e.t.Helper()
	f := db.Fecha(apertura.Add(-30 * 24 * time.Hour))
	return e.exec(insProducto, nombre, e.categoria(), "PRECIO_LIBRE", cod, nil, nil, nil, 3000, f, f, f)
}

func (e *entorno) agregarCodigo(producto int64, codigo string) {
	e.t.Helper()
	f := db.Fecha(apertura.Add(-30 * 24 * time.Hour))
	e.exec("INSERT INTO codigo_barra (codigo, producto_id, unidades_por_pack, created_at, updated_at) VALUES (?, ?, 1, ?, ?)",
		codigo, producto, f, f)
}

// desactivar da de baja lógica un producto.
func (e *entorno) desactivar(producto int64) {
	e.t.Helper()
	f := db.Fecha(e.reloj.Ahora())
	e.exec("UPDATE producto SET activo = 0, deleted_at = ?, updated_at = ? WHERE id = ?", f, f, producto)
}

// cerrar pasa el turno a CERRADO por SQL (el cierre real es de T-PC1-18).
func (e *entorno) cerrar(turno int64) {
	e.t.Helper()
	e.exec("UPDATE caja_turno SET estado = 'CERRADO', cierre = ?, esperado_efectivo_centavos = 0, contado_efectivo_centavos = 0, diferencia_centavos = 0 WHERE id = ?", db.Fecha(e.reloj.Ahora()), turno)
}

func (e *entorno) abrir(fondo int64) dominio.Turno {
	e.t.Helper()
	tu, err := e.svc.AbrirTurno(conCaja(e.t), dineroDe(fondo))
	if err != nil {
		e.t.Fatalf("AbrirTurno(%d): %v", fondo, err)
	}
	return tu
}

// snapshot lee caja_turno_mas_usado de un turno, en orden de posición.
func (e *entorno) snapshot(turno int64) []int64 {
	e.t.Helper()
	filas, err := e.base.Lector().QueryContext(e.t.Context(),
		"SELECT posicion, producto_id FROM caja_turno_mas_usado WHERE turno_id = ? ORDER BY posicion", turno)
	if err != nil {
		e.t.Fatal(err)
	}
	defer filas.Close()
	var ids []int64
	for filas.Next() {
		var pos int
		var id int64
		if err := filas.Scan(&pos, &id); err != nil {
			e.t.Fatal(err)
		}
		if pos != len(ids)+1 {
			e.t.Errorf("posición %d fuera de orden (quiero %d)", pos, len(ids)+1)
		}
		ids = append(ids, id)
	}
	return ids
}

func idsDe(l []dominio.ProductoMasUsado) []int64 {
	out := make([]int64, len(l))
	for i, p := range l {
		out[i] = p.ProductoID
	}
	return out
}

func quiereIDs(t *testing.T, que string, got, quiero []int64) {
	t.Helper()
	if !slices.Equal(got, quiero) {
		t.Errorf("%s = %v; quiero %v", que, got, quiero)
	}
}

// vendido es una línea de venta del producto, hace "hace" antes de la apertura.
func vendido(ventaID, producto int64, hace time.Duration) dominio.VentaProducto {
	return dominio.VentaProducto{VentaID: ventaID, ProductoID: producto, Fecha: apertura.Add(-hace)}
}

func mismoJSON(a, b string) bool {
	var x, y any
	if json.Unmarshal([]byte(a), &x) != nil || json.Unmarshal([]byte(b), &y) != nil {
		return false
	}
	xa, _ := json.Marshal(x)
	ya, _ := json.Marshal(y)
	return bytes.Equal(xa, ya)
}
