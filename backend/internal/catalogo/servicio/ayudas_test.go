// Ayudas de las pruebas del servicio del catálogo: SQLite en t.TempDir(),
// reloj falso, auditoría con el catálogo del módulo. RN-21 RF-37. T-PC1-05 (a).
// Desde T-PC1-08 (a): el dispositivo de la auditoría sale de la sesión
// (sesion.DispositivoDe(ctx)); las pruebas llaman al servicio con conCaja(t).
package servicio_test

import (
	"context"
	"errors"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"pos/backend/internal/catalogo/adaptadores/sqlite"
	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/catalogo/servicio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/reloj"
	"pos/backend/internal/shared/sesion"
	"pos/backend/internal/shared/usuarios"
	"pos/backend/migrations"
)

var inicio = time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)

// cajaPC es «Caja PC» (0001_inicial.sql: la primera fila de dispositivo).
var cajaPC = sesion.Dispositivo{ID: 1, Nombre: "Caja PC", Tipo: "CAJA"}

// conCaja es el contexto de un pedido con sesión de «Caja PC» (T-PC1-08 a:
// el actor toma el dispositivo de la sesión, ya no «Caja PC» fijo).
func conCaja(t *testing.T) context.Context {
	return sesion.ConDispositivo(t.Context(), cajaPC)
}

type entorno struct {
	t     *testing.T
	base  *db.Base
	reloj *reloj.Falso
	svc   *servicio.Servicio
	dueno int64 // 0 si el entorno es sin Dueño
	caja  int64 // «Caja PC» (0001_inicial.sql)
}

// modoDueno dice cómo queda el usuario Dueño en el entorno.
type modoDueno int

const (
	sinDueno    modoDueno = iota // no existe el usuario
	duenoSinPIN                  // como el primer arranque real (T-PC1-04): pin_hash NULL
	duenoConPIN                  // después de dueno-pin
)

// nuevoEntorno abre una base migrada y arma el servicio. Con conDueno el
// Dueño tiene PIN (resolución 1: sin PIN no se cambian precios).
func nuevoEntorno(t *testing.T, conDueno bool) *entorno {
	t.Helper()
	if conDueno {
		return armar(t, duenoConPIN, servicio.Acciones())
	}
	return armar(t, sinDueno, servicio.Acciones())
}

// armar permite elegir el Dueño y el catálogo de acciones de la auditoría.
func armar(t *testing.T, modo modoDueno, acciones []string) *entorno {
	t.Helper()
	b, err := db.Abrir(t.Context(), filepath.Join(t.TempDir(), "pos.db"), migrations.Archivos)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })
	r := reloj.NuevoFalso(inicio)
	aud := auditoria.NuevoServicio(r, b, acciones...)
	e := &entorno{t: t, base: b, reloj: r}
	e.svc = servicio.Nuevo(b, sqlite.NuevoRepositorio(b), r, aud)
	if err := b.Lector().QueryRowContext(t.Context(),
		"SELECT id FROM dispositivo WHERE nombre = 'Caja PC'").Scan(&e.caja); err != nil {
		t.Fatal(err)
	}
	if e.caja != cajaPC.ID {
		t.Fatalf("«Caja PC» tiene id %d; conCaja supone %d", e.caja, cajaPC.ID)
	}
	if modo != sinDueno {
		u, _, err := usuarios.NuevoServicio(b, r, nil, aud).AsegurarDueno(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		e.dueno = u.ID
	}
	if modo == duenoConPIN {
		// El servicio solo mira que haya un hash; el formato lo prueba usuarios.
		if _, err := b.Escritor().ExecContext(t.Context(),
			"UPDATE usuario SET pin_hash = '$argon2id$prueba' WHERE id = ?", e.dueno); err != nil {
			t.Fatal(err)
		}
	}
	return e
}

func (e *entorno) contar(q string, args ...any) int {
	e.t.Helper()
	var n int
	if err := e.base.Lector().QueryRowContext(e.t.Context(), q, args...).Scan(&n); err != nil {
		e.t.Fatalf("%s: %v", q, err)
	}
	return n
}

// categoria devuelve el id de una categoría inicial activa por rubro y nombre.
func (e *entorno) categoria(rubro, nombre string) int64 {
	e.t.Helper()
	var id int64
	if err := e.base.Lector().QueryRowContext(e.t.Context(), `SELECT c.id FROM categoria c
		JOIN rubro r ON r.id = c.rubro_id WHERE r.nombre = ? AND c.nombre = ? AND c.deleted_at IS NULL`,
		rubro, nombre).Scan(&id); err != nil {
		e.t.Fatalf("categoría %s/%s: %v", rubro, nombre, err)
	}
	return id
}

// rubro devuelve el id de un rubro activo por nombre.
func (e *entorno) rubro(nombre string) int64 {
	e.t.Helper()
	var id int64
	if err := e.base.Lector().QueryRowContext(e.t.Context(),
		"SELECT id FROM rubro WHERE nombre = ? AND deleted_at IS NULL", nombre).Scan(&id); err != nil {
		e.t.Fatalf("rubro %s: %v", nombre, err)
	}
	return id
}

// generico devuelve el id del producto activo con ese código genérico.
func (e *entorno) generico(cod string) int64 {
	e.t.Helper()
	var id int64
	if err := e.base.Lector().QueryRowContext(e.t.Context(),
		"SELECT id FROM producto WHERE codigo_generico = ? AND activo = 1", cod).Scan(&id); err != nil {
		e.t.Fatalf("genérico %s: %v", cod, err)
	}
	return id
}

func ptr[T any](v T) *T { return &v }

func centavos(v int64) *dinero.Centavos { c := dinero.Centavos(v); return &c }

func pb(v int64) *dinero.PuntosBasicos { p := dinero.PuntosBasicos(v); return &p }

func codigo(err error) string {
	if e, ok := errors.AsType[*dominio.Error](err); ok {
		return e.Codigo
	}
	return ""
}

func quiereCodigo(t *testing.T, err error, cod string) {
	t.Helper()
	if err == nil {
		t.Fatalf("err = nil; quiero %s", cod)
	}
	if c := codigo(err); c != cod {
		t.Fatalf("err = %v (código %q); quiero código %q", err, c, cod)
	}
}

// datosDe arma el PUT completo a partir del producto guardado.
func datosDe(p dominio.Producto) dominio.DatosProducto {
	return dominio.DatosProducto{
		Referencia:          p.Referencia,
		Nombre:              p.Nombre,
		Marca:               p.Marca,
		CategoriaID:         p.CategoriaID,
		ProveedorID:         p.ProveedorID, // T-PC1-05 (b)
		Tipo:                p.Tipo,
		CodigoGenerico:      p.CodigoGenerico,
		PLU:                 p.PLU,
		CostoCentavos:       p.CostoCentavos,
		PrecioVentaCentavos: p.PrecioVentaCentavos,
		PrecioKgCentavos:    p.PrecioKgCentavos,
		MargenEstimadoPB:    p.MargenEstimadoPB,
	}
}

// yerba es un NORMAL de Almacén/General a $4.500.
func (e *entorno) yerba(ref string) dominio.DatosProducto {
	return dominio.DatosProducto{
		Referencia:          ptr(ref),
		Nombre:              "Yerba Playadito 1 kg",
		Marca:               ptr("Playadito"),
		CategoriaID:         e.categoria("Almacén", "General"),
		Tipo:                dominio.TipoNormal,
		PrecioVentaCentavos: centavos(450000),
	}
}

// jamon es HU-02: PLU 101 Jamón cocido a $12.000/kg, rubro Fiambrería.
func (e *entorno) jamon() dominio.DatosProducto {
	return dominio.DatosProducto{
		Nombre:           "Jamón cocido",
		CategoriaID:      e.categoria("Fiambrería", "Fiambrería"),
		Tipo:             dominio.TipoPesable,
		PLU:              ptr(int64(101)),
		PrecioKgCentavos: centavos(1_200_000),
	}
}

func (e *entorno) crear(d dominio.DatosProducto) dominio.Producto {
	e.t.Helper()
	p, err := e.svc.CrearProducto(conCaja(e.t), d)
	if err != nil {
		e.t.Fatalf("CrearProducto(%s): %v", d.Nombre, err)
	}
	return p
}

// crearSinEtiqueta da de alta el producto y descarta la etiqueta PRODUCTO_NUEVO del
// alta (RF-13, CP-74), para probar el resto de la cola desde cero. La fila
// DESCARTADA queda en la cola (es de solo agregado).
func (e *entorno) crearSinEtiqueta(d dominio.DatosProducto) dominio.Producto {
	e.t.Helper()
	p := e.crear(d)
	if _, err := e.base.Escritor().ExecContext(e.t.Context(),
		"UPDATE cola_etiqueta SET estado = 'DESCARTADA' WHERE producto_id = ? AND estado = 'PENDIENTE'", p.ID); err != nil {
		e.t.Fatal(err)
	}
	return p
}

// filaHistorial es una fila de historial_precio leída por SQL.
type filaHistorial struct {
	usuario         int64
	campo, origen   string
	anterior, nuevo *int64
	fecha, creada   string
}

func (e *entorno) historial(producto int64) []filaHistorial {
	e.t.Helper()
	filas, err := e.base.Lector().QueryContext(e.t.Context(), `SELECT usuario_id, campo, origen,
		valor_anterior_centavos, valor_nuevo_centavos, fecha_hora, created_at
		FROM historial_precio WHERE producto_id = ? ORDER BY id`, producto)
	if err != nil {
		e.t.Fatal(err)
	}
	defer filas.Close()
	var hs []filaHistorial
	for filas.Next() {
		var h filaHistorial
		if err := filas.Scan(&h.usuario, &h.campo, &h.origen, &h.anterior, &h.nuevo, &h.fecha, &h.creada); err != nil {
			e.t.Fatal(err)
		}
		hs = append(hs, h)
	}
	return hs
}

// filaAuditoria es una fila de log_auditoria leída por SQL.
type filaAuditoria struct {
	usuario, dispositivo int64
	autorizado           *int64
	accion, entidad      string
	entidadID            *int64
	fecha                string
}

func (e *entorno) auditoria(producto int64) []filaAuditoria {
	e.t.Helper()
	filas, err := e.base.Lector().QueryContext(e.t.Context(), `SELECT usuario_id, dispositivo_id, autorizado_por,
		accion, entidad, entidad_id, fecha_hora FROM log_auditoria
		WHERE accion IN ('PRECIO_CAMBIADO', 'COSTO_CAMBIADO') AND entidad_id = ? ORDER BY id`, producto)
	if err != nil {
		e.t.Fatal(err)
	}
	defer filas.Close()
	var as []filaAuditoria
	for filas.Next() {
		var a filaAuditoria
		if err := filas.Scan(&a.usuario, &a.dispositivo, &a.autorizado, &a.accion, &a.entidad, &a.entidadID, &a.fecha); err != nil {
			e.t.Fatal(err)
		}
		as = append(as, a)
	}
	return as
}

func val(p *int64) string {
	if p == nil {
		return "NULL"
	}
	return strconv.FormatInt(*p, 10)
}
