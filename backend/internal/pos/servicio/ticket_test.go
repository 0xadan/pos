// RF-01, RF-05, RF-20, RF-28, RF-34, RF-46, RF-59, RF-60, RF-68, RN-05,
// RN-17, RN-20, RN-21, CP-01, CP-02, HU-01 @PC-1, Sección 5, 7.2, 10.5,
// RNF-03, RNF-12, RNF-14, RNF-15, ADR 0011: pruebas de integración del servicio
// pos con SQLite temporal, reloj falso y catálogo/contabilidad reales. Plan
// T-PC1-10.
//
// Contrato que asumen estas pruebas (backend/internal/pos/servicio + adaptadores):
//
//	backend/internal/pos/servicio:
//		const AccionItemBorrado = "ITEM_BORRADO"
//		func Acciones() []string
//		var ErrSinDispositivo error
//		type VerificadorTurno interface {
//			ExigirTurnoAbierto(ctx context.Context, q db.Ejecutor) (int64, error)
//		}
//		type AltaProductoRapido struct {
//			Codigo              string
//			Nombre              string
//			PrecioVentaCentavos dinero.Centavos
//			CategoriaID         int64
//			Marca               *string
//			CostoCentavos       dinero.Centavos
//		}
//		type ProductoRapidoCreado struct {
//			ID                  int64
//			RubroID             int64
//			Nombre              string
//			Marca               *string
//			CategoriaID         int64
//			PrecioVentaCentavos dinero.Centavos
//			CostoCentavos       dinero.Centavos
//			CostoReal           bool
//			Codigo              string
//		}
//		type Catalogo interface {
//			BuscarActivoPorCodigoBarra(ctx context.Context, q db.Ejecutor, codigo string) (dominio.ProductoTicket, bool, error)
//			BuscarActivoPorReferencia(ctx context.Context, q db.Ejecutor, ref string) (dominio.ProductoTicket, bool, error)
//			BuscarActivoPorGenerico(ctx context.Context, q db.Ejecutor, codigo string) (dominio.ProductoTicket, bool, error)
//			CrearProductoConCodigoTx(ctx context.Context, tx db.Ejecutor, d AltaProductoRapido) (ProductoRapidoCreado, error)
//		}
//		type Repositorio interface { ... }
//		type EscanearPedido struct {
//			Codigo          string
//			Origen          dominio.OrigenCodigo
//			Multiplicador   int64
//			ImporteCentavos *dinero.Centavos
//		}
//		type ProductoRapidoPedido struct {
//			Codigo              string
//			Nombre              string
//			PrecioVentaCentavos dinero.Centavos
//			CategoriaID         int64
//			Marca               *string
//			CostoCentavos       dinero.Centavos
//			Multiplicador       int64
//		}
//		type ResultadoProductoRapido struct {
//			Venta    dominio.Venta
//			Producto ProductoRapidoCreado
//		}
//		func Nuevo(b *db.Base, repo Repositorio, turno VerificadorTurno, cat Catalogo, r reloj.Reloj, aud *auditoria.Servicio, agruparEscaneos bool) *Servicio
//		func (s *Servicio) TicketEnCurso(ctx context.Context) (*dominio.Venta, error)
//		func (s *Servicio) EscanearCodigo(ctx context.Context, p EscanearPedido) (dominio.Venta, error)
//		func (s *Servicio) SuprimirItem(ctx context.Context, itemID int64) (dominio.Venta, error)
//		func (s *Servicio) CrearProductoRapidoYAgregar(ctx context.Context, p ProductoRapidoPedido) (ResultadoProductoRapido, error)
//
//	backend/internal/pos/adaptadores/sqlite:       func NuevoRepositorio(b *db.Base) *Repositorio
//	backend/internal/pos/adaptadores/catalogo:     func Nuevo(svc *catservicio.Servicio) *Adaptador
//	backend/internal/pos/adaptadores/contabilidad: func Nuevo(svc *contservicio.Servicio) *Adaptador
//	backend/internal/pos/adaptadores/falso:        func NuevoTurno(turnoID int64) *Turno; func NuevoCatalogo() *Catalogo
package servicio_test

import (
	"context"
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	catsqlite "pos/backend/internal/catalogo/adaptadores/sqlite"
	catdominio "pos/backend/internal/catalogo/dominio"
	catservicio "pos/backend/internal/catalogo/servicio"
	contsqlite "pos/backend/internal/contabilidad/adaptadores/sqlite"
	contservicio "pos/backend/internal/contabilidad/servicio"
	poscat "pos/backend/internal/pos/adaptadores/catalogo"
	poscont "pos/backend/internal/pos/adaptadores/contabilidad"
	posfalso "pos/backend/internal/pos/adaptadores/falso"
	possqlite "pos/backend/internal/pos/adaptadores/sqlite"
	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/flags"
	"pos/backend/internal/shared/reloj"
	"pos/backend/internal/shared/sesion"
	"pos/backend/internal/shared/usuarios"
	"pos/backend/migrations"
)

var (
	fechaRef = time.Date(2026, 12, 2, 0, 30, 0, 0, time.UTC)
	cajaPC   = sesion.Dispositivo{ID: 1, Nombre: "Caja PC", Tipo: "CAJA"}
)

func conCaja(t *testing.T) context.Context {
	return sesion.ConDispositivo(t.Context(), cajaPC)
}

func ptr[T any](v T) *T             { return &v }
func cent(v int64) *dinero.Centavos { c := dinero.Centavos(v); return &c }

type entorno struct {
	t      *testing.T
	rutaDB string
	base   *db.Base
	reloj  *reloj.Falso
	aud    *auditoria.Servicio
	cat    *catservicio.Servicio
	cont   *contservicio.Servicio
	pos    *servicio.Servicio
	dueno  int64
	caja   int64
}

func nuevoEntorno(t *testing.T, agrupar bool, acciones ...string) *entorno {
	t.Helper()
	ruta := filepath.Join(t.TempDir(), "pos.db")
	b, err := db.Abrir(t.Context(), ruta, migrations.Archivos)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })

	r := reloj.NuevoFalso(fechaRef)
	if len(acciones) == 0 {
		acciones = append(append(catservicio.Acciones(), contservicio.Acciones()...), servicio.Acciones()...)
	}
	aud := auditoria.NuevoServicio(r, b, acciones...)
	u, _, err := usuarios.NuevoServicio(b, r, nil, aud).AsegurarDueno(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := b.Escritor().ExecContext(t.Context(), "UPDATE usuario SET pin_hash = '$argon2id$prueba' WHERE id = ?", u.ID); err != nil {
		t.Fatal(err)
	}
	var caja int64
	if err := b.Lector().QueryRowContext(t.Context(), "SELECT id FROM dispositivo WHERE nombre = 'Caja PC'").Scan(&caja); err != nil {
		t.Fatal(err)
	}

	cat := catservicio.Nuevo(b, catsqlite.NuevoRepositorio(b), r, aud)
	cont, err := contservicio.Nuevo(b, contsqlite.NuevoRepositorio(b), contsqlite.NuevoVentas(), r, aud, flags.MasUsados{Cantidad: 16, Dias: 7})
	if err != nil {
		t.Fatal(err)
	}
	p := servicio.Nuevo(b, possqlite.NuevoRepositorio(b), poscont.Nuevo(cont), poscat.Nuevo(cat), r, aud, agrupar)
	return &entorno{t: t, rutaDB: ruta, base: b, reloj: r, aud: aud, cat: cat, cont: cont, pos: p, dueno: u.ID, caja: caja}
}

func (e *entorno) abrirTurno() int64 {
	e.t.Helper()
	tu, err := e.cont.AbrirTurno(conCaja(e.t), 2_000_000)
	if err != nil {
		e.t.Fatalf("AbrirTurno: %v", err)
	}
	return tu.ID
}

func (e *entorno) categoriaGeneral() int64 {
	e.t.Helper()
	var id int64
	if err := e.base.Lector().QueryRowContext(e.t.Context(),
		"SELECT id FROM categoria WHERE nombre = 'General' AND deleted_at IS NULL").Scan(&id); err != nil {
		e.t.Fatalf("categoría General: %v", err)
	}
	return id
}

func (e *entorno) sembrarNormal(nombre string, ref *string, precio, costo int64, codigos ...string) catdominio.Producto {
	e.t.Helper()
	p, err := e.cat.CrearProducto(conCaja(e.t), catdominio.DatosProducto{
		Referencia:          ref,
		Nombre:              nombre,
		CategoriaID:         e.categoriaGeneral(),
		Tipo:                catdominio.TipoNormal,
		CostoCentavos:       dinero.Centavos(costo),
		PrecioVentaCentavos: cent(precio),
	})
	if err != nil {
		e.t.Fatalf("CrearProducto(%s): %v", nombre, err)
	}
	for _, cod := range codigos {
		if _, err := e.cat.AgregarCodigo(conCaja(e.t), p.ID, cod, catdominio.DatosCodigoBarra{UnidadesPorPack: 1}); err != nil {
			e.t.Fatalf("AgregarCodigo(%s): %v", cod, err)
		}
	}
	return p
}

func (e *entorno) contar(q string, args ...any) int {
	e.t.Helper()
	var n int
	if err := e.base.Lector().QueryRowContext(e.t.Context(), q, args...).Scan(&n); err != nil {
		e.t.Fatalf("%s: %v", q, err)
	}
	return n
}

// RF-20, ADR 0011: sin turno abierto (ni con turno CERRADO), toda operación de
// ticket devuelve ErrSinTurno sin escribir nada en base.
func TestTicket_SinTurnoRechazaTodo_RF20(t *testing.T) {
	e := nuevoEntorno(t, true)
	e.sembrarNormal("Coca-Cola 2.25L", nil, 150_000, 95_000, "7790895000997")

	verificar := func(caso string) {
		t.Run(caso, func(t *testing.T) {
			if _, err := e.pos.TicketEnCurso(conCaja(t)); !errors.Is(err, dominio.ErrSinTurno) {
				t.Errorf("TicketEnCurso = %v; quiero ErrSinTurno", err)
			}
			if _, err := e.pos.EscanearCodigo(conCaja(t), servicio.EscanearPedido{
				Codigo: "7790895000997", Origen: dominio.OrigenTeclado, Multiplicador: 1,
			}); !errors.Is(err, dominio.ErrSinTurno) {
				t.Errorf("EscanearCodigo = %v; quiero ErrSinTurno", err)
			}
			if _, err := e.pos.SuprimirItem(conCaja(t), 1); !errors.Is(err, dominio.ErrSinTurno) {
				t.Errorf("SuprimirItem = %v; quiero ErrSinTurno", err)
			}
			if _, err := e.pos.CrearProductoRapidoYAgregar(conCaja(t), servicio.ProductoRapidoPedido{
				Codigo: "7799999000011", Nombre: "Alfajor", PrecioVentaCentavos: 80_000,
				CategoriaID: e.categoriaGeneral(), Multiplicador: 1,
			}); !errors.Is(err, dominio.ErrSinTurno) {
				t.Errorf("CrearProductoRapidoYAgregar = %v; quiero ErrSinTurno", err)
			}
		})
	}

	verificar("sin turno")

	turnoID := e.abrirTurno()
	if _, err := e.base.Escritor().ExecContext(t.Context(),
		"UPDATE caja_turno SET estado = 'CERRADO', cierre = ? WHERE id = ?", db.Fecha(fechaRef), turnoID); err != nil {
		t.Fatal(err)
	}
	verificar("con turno CERRADO")

	if n := e.contar("SELECT count(*) FROM venta"); n != 0 {
		t.Errorf("venta = %d; quiero 0", n)
	}
	if n := e.contar("SELECT count(*) FROM item_venta"); n != 0 {
		t.Errorf("item_venta = %d; quiero 0", n)
	}
	if n := e.contar("SELECT count(*) FROM log_auditoria WHERE accion = 'ITEM_BORRADO'"); n != 0 {
		t.Errorf("ITEM_BORRADO = %d; quiero 0", n)
	}
}

// CP-01, RF-01, RF-05, RF-28, RF-59, RF-60, RF-68, RN-05, RN-17, RN-20, RNF-15,
// @PC-1 HU-01: 3* EAN + 02 ($1.500) + EAN agrupa en x4 + Pan $1.500, contador 5,
// fechas UTC, costo congelado, sin descontar stock; y flag agrupar_escaneos = false.
func TestTicket_EscanearCP01_AgrupacionYGenerico(t *testing.T) {
	e := nuevoEntorno(t, true)
	e.abrirTurno()
	coca := e.sembrarNormal("Coca-Cola 2.25L", nil, 150_000, 95_000, "7790895000997")

	if _, err := e.pos.EscanearCodigo(conCaja(t), servicio.EscanearPedido{
		Codigo: "7790895000997", Origen: dominio.OrigenTeclado, Multiplicador: 3,
	}); err != nil {
		t.Fatalf("3* EAN: %v", err)
	}
	e.reloj.Avanzar(2 * time.Second)
	if _, err := e.pos.EscanearCodigo(conCaja(t), servicio.EscanearPedido{
		Codigo: "02", Origen: dominio.OrigenTeclado, Multiplicador: 1, ImporteCentavos: cent(150_000),
	}); err != nil {
		t.Fatalf("genérico 02: %v", err)
	}
	e.reloj.Avanzar(2 * time.Second)
	v, err := e.pos.EscanearCodigo(conCaja(t), servicio.EscanearPedido{
		Codigo: "7790895000997", Origen: dominio.OrigenLector, Multiplicador: 1,
	})
	if err != nil {
		t.Fatalf("segundo EAN: %v", err)
	}

	if v.Estado != dominio.VentaEnCurso || len(v.Items) != 2 {
		t.Fatalf("venta estado=%s items=%d; quiero EnCurso y 2 líneas", v.Estado, len(v.Items))
	}
	if v.Items[0].ProductoID == nil || *v.Items[0].ProductoID != coca.ID || v.Items[0].CantidadMilesimas != 4000 || v.Items[0].ImporteCentavos != 600_000 {
		t.Errorf("línea 0 = %+v; quiero Coca-Cola x4 ($6.000)", v.Items[0])
	}
	if v.Items[0].CostoUnitarioCentavos != 95_000 || v.Items[0].CostoEstimado {
		t.Errorf("costo Coca-Cola = %d est=%v; quiero 95000 false", v.Items[0].CostoUnitarioCentavos, v.Items[0].CostoEstimado)
	}
	if v.Items[1].Tipo != dominio.ItemGenerico || v.Items[1].Descripcion != "Pan" || v.Items[1].ImporteCentavos != 150_000 || !v.Items[1].CostoEstimado {
		t.Errorf("línea 1 = %+v; quiero Pan $1.500 costo estimado", v.Items[1])
	}
	if v.Unidades() != 5 || v.TotalBrutoCentavos != 750_000 || v.TotalFinalCentavos != 750_000 {
		t.Errorf("unidades=%d bruto=%d final=%d; quiero 5, 750000, 750000", v.Unidades(), v.TotalBrutoCentavos, v.TotalFinalCentavos)
	}
	if v.FechaHora.Location() != time.UTC || v.CreatedAt.Location() != time.UTC {
		t.Errorf("fechas sin UTC: %v / %v", v.FechaHora, v.CreatedAt)
	}

	// Flag agrupar_escaneos = false: dos escaneos del mismo producto quedan en 2 líneas.
	e2 := nuevoEntorno(t, false)
	e2.abrirTurno()
	e2.sembrarNormal("Coca-Cola 2.25L", nil, 150_000, 95_000, "7790895000997")
	for range 2 {
		v, err = e2.pos.EscanearCodigo(conCaja(t), servicio.EscanearPedido{
			Codigo: "7790895000997", Origen: dominio.OrigenLector, Multiplicador: 1,
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if len(v.Items) != 2 {
		t.Errorf("con agrupar_escaneos=false, items=%d; quiero 2", len(v.Items))
	}
}

// RN-20, RF-01, RF-28, RF-59: lector busca solo CODIGO_BARRA activo; teclado
// resuelve 01-09 (exige importe > 0), 100-399 (ErrNoDisponible), CODIGO_BARRA
// y luego PRODUCTO.referencia; producto dado de baja devuelve ErrCodigoInexistente.
func TestTicket_EscanearRN20_OrdenYProductosDeBaja(t *testing.T) {
	e := nuevoEntorno(t, true)
	e.abrirTurno()
	soloRef := e.sembrarNormal("Agua 2L", ptr("4500"), 100_000, 50_000)
	baja := e.sembrarNormal("Jugo viejo", ptr("4600"), 80_000, 40_000, "7790001000011")
	if err := e.cat.BajaProducto(conCaja(t), baja.ID); err != nil {
		t.Fatal(err)
	}

	// Lector con referencia (no está en codigo_barra) -> ErrCodigoInexistente.
	if _, err := e.pos.EscanearCodigo(conCaja(t), servicio.EscanearPedido{
		Codigo: "4500", Origen: dominio.OrigenLector, Multiplicador: 1,
	}); !errors.Is(err, dominio.ErrCodigoInexistente) {
		t.Errorf("lector con referencia = %v; quiero ErrCodigoInexistente", err)
	}

	// Teclado con referencia -> encuentra soloRef.
	v, err := e.pos.EscanearCodigo(conCaja(t), servicio.EscanearPedido{
		Codigo: "4500", Origen: dominio.OrigenTeclado, Multiplicador: 1,
	})
	if err != nil || len(v.Items) != 1 || *v.Items[0].ProductoID != soloRef.ID {
		t.Fatalf("teclado con referencia = %+v, %v", v, err)
	}

	// Genérico sin importe o <= 0 -> datos_invalidos.
	for _, imp := range []*dinero.Centavos{nil, cent(0), cent(-100)} {
		_, err := e.pos.EscanearCodigo(conCaja(t), servicio.EscanearPedido{
			Codigo: "02", Origen: dominio.OrigenTeclado, Multiplicador: 1, ImporteCentavos: imp,
		})
		var de *dominio.Error
		if !errors.As(err, &de) || de.Codigo != dominio.CodigoDatosInvalidos {
			t.Errorf("genérico con importe %v: err=%v; quiero datos_invalidos", imp, err)
		}
	}

	// PLU 101 por teclado -> ErrNoDisponible; lector "101" -> ErrCodigoInexistente.
	if _, err := e.pos.EscanearCodigo(conCaja(t), servicio.EscanearPedido{
		Codigo: "101", Origen: dominio.OrigenTeclado, Multiplicador: 1,
	}); !errors.Is(err, dominio.ErrNoDisponible) {
		t.Errorf("101 teclado = %v; quiero ErrNoDisponible", err)
	}
	if _, err := e.pos.EscanearCodigo(conCaja(t), servicio.EscanearPedido{
		Codigo: "101", Origen: dominio.OrigenLector, Multiplicador: 1,
	}); !errors.Is(err, dominio.ErrCodigoInexistente) {
		t.Errorf("101 lector = %v; quiero ErrCodigoInexistente", err)
	}

	// Producto dado de baja (por código o por referencia) -> ErrCodigoInexistente.
	for _, cod := range []string{"7790001000011", "4600"} {
		if _, err := e.pos.EscanearCodigo(conCaja(t), servicio.EscanearPedido{
			Codigo: cod, Origen: dominio.OrigenTeclado, Multiplicador: 1,
		}); !errors.Is(err, dominio.ErrCodigoInexistente) {
			t.Errorf("producto de baja %s = %v; quiero ErrCodigoInexistente", cod, err)
		}
	}
}

// RF-34, RF-68, RN-17, RNF-12: pack sin precio_pack_centavos expande U al precio
// unitario y conserva costo unitario; pack con precio_pack_centavos entra como
// 1 línea exacta al centavo (costo por pack = costo * U) y suma N * U al contador RF-68.
func TestTicket_EscanearPackRF34(t *testing.T) {
	e := nuevoEntorno(t, true)
	e.abrirTurno()
	p := e.sembrarNormal("Cerveza lata", nil, 100_000, 60_000)
	if _, err := e.cat.AgregarCodigo(conCaja(t), p.ID, "7790002000001", catdominio.DatosCodigoBarra{
		UnidadesPorPack: 6, PrecioPackCentavos: nil,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := e.cat.AgregarCodigo(conCaja(t), p.ID, "7790002000002", catdominio.DatosCodigoBarra{
		UnidadesPorPack: 6, PrecioPackCentavos: cent(500_000),
	}); err != nil {
		t.Fatal(err)
	}

	v, err := e.pos.EscanearCodigo(conCaja(t), servicio.EscanearPedido{
		Codigo: "7790002000001", Origen: dominio.OrigenLector, Multiplicador: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	if v.Unidades() != 6 || v.TotalFinalCentavos != 600_000 {
		t.Errorf("pack sin precio: unidades=%d total=%d; quiero 6 y 600000", v.Unidades(), v.TotalFinalCentavos)
	}
	if v.Items[0].CostoUnitarioCentavos != 60_000 || v.Items[0].CostoEstimado {
		t.Errorf("pack sin precio costo = %d est=%v; quiero 60000 false", v.Items[0].CostoUnitarioCentavos, v.Items[0].CostoEstimado)
	}

	v, err = e.pos.EscanearCodigo(conCaja(t), servicio.EscanearPedido{
		Codigo: "7790002000002", Origen: dominio.OrigenLector, Multiplicador: 2,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(v.Items) != 2 || v.Items[1].UnidadesPorPack != 6 || v.Items[1].ImporteCentavos != 1_000_000 {
		t.Errorf("pack con precio x2: items=%+v", v.Items)
	}
	if v.Items[1].CostoUnitarioCentavos != 360_000 || v.Items[1].CostoEstimado {
		t.Errorf("pack con precio costo = %d est=%v; quiero 360000 false", v.Items[1].CostoUnitarioCentavos, v.Items[1].CostoEstimado)
	}
	if v.Unidades() != 18 || v.TotalFinalCentavos != 1_600_000 {
		t.Errorf("totales con ambos packs: unidades=%d total=%d; quiero 18 y 1600000", v.Unidades(), v.TotalFinalCentavos)
	}

	// Relectura desde SQLite conserva los costos congelados por línea.
	leida, err := e.pos.TicketEnCurso(conCaja(t))
	if err != nil || leida == nil || len(leida.Items) != 2 {
		t.Fatalf("TicketEnCurso: %+v, %v", leida, err)
	}
	if leida.Items[0].CostoUnitarioCentavos != 60_000 || leida.Items[1].CostoUnitarioCentavos != 360_000 {
		t.Errorf("costos persistidos = (%d, %d); quiero (60000, 360000)",
			leida.Items[0].CostoUnitarioCentavos, leida.Items[1].CostoUnitarioCentavos)
	}
}

// CP-02, RN-20, @PC-1 HU-01: código inexistente devuelve ErrCodigoInexistente
// y conserva intactos el ticket, sus ítems y los totales.
func TestTicket_CodigoInexistenteConservaTicket_CP02(t *testing.T) {
	e := nuevoEntorno(t, true)
	e.abrirTurno()
	e.sembrarNormal("Coca-Cola 2.25L", nil, 150_000, 95_000, "7790895000997")
	antes, err := e.pos.EscanearCodigo(conCaja(t), servicio.EscanearPedido{
		Codigo: "7790895000997", Origen: dominio.OrigenLector, Multiplicador: 2,
	})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := e.pos.EscanearCodigo(conCaja(t), servicio.EscanearPedido{
		Codigo: "7799999000011", Origen: dominio.OrigenLector, Multiplicador: 1,
	}); !errors.Is(err, dominio.ErrCodigoInexistente) {
		t.Fatalf("err = %v; quiero ErrCodigoInexistente", err)
	}

	despues, err := e.pos.TicketEnCurso(conCaja(t))
	if err != nil || despues == nil {
		t.Fatalf("TicketEnCurso: %v, %v", despues, err)
	}
	if despues.ID != antes.ID || len(despues.Items) != 1 || despues.TotalFinalCentavos != 300_000 || despues.Unidades() != 2 {
		t.Errorf("ticket alterado tras código inexistente: %+v", despues)
	}
}

// CP-02, RF-01, RF-05, RN-17, RNF-14: alta mínima atómica de producto + código
// con categoría General (y marca/costo opcionales) y agregado al ticket con N*
// en una sola transacción (sin deadlock con MaxOpenConns=1); rollback completo
// si falla el alta o la inserción en el ticket.
func TestTicket_CrearProductoRapidoYAgregar_CP02(t *testing.T) {
	e := nuevoEntorno(t, true)
	e.abrirTurno()

	res, err := e.pos.CrearProductoRapidoYAgregar(conCaja(t), servicio.ProductoRapidoPedido{
		Codigo:              "7799999000011",
		Nombre:              "Alfajor Jorgito",
		PrecioVentaCentavos: 80_000,
		CategoriaID:         e.categoriaGeneral(),
		Marca:               ptr("Jorgito"),
		CostoCentavos:       50_000,
		Multiplicador:       3,
	})
	if err != nil {
		t.Fatalf("CrearProductoRapidoYAgregar: %v", err)
	}
	if res.Producto.ID <= 0 || res.Producto.Codigo != "7799999000011" || !res.Producto.CostoReal {
		t.Errorf("producto = %+v", res.Producto)
	}
	if len(res.Venta.Items) != 1 || res.Venta.Items[0].CantidadMilesimas != 3000 || res.Venta.TotalFinalCentavos != 240_000 {
		t.Errorf("venta = %+v", res.Venta)
	}

	// Costo opcional 0 -> costo_estimado = true.
	res2, err := e.pos.CrearProductoRapidoYAgregar(conCaja(t), servicio.ProductoRapidoPedido{
		Codigo:              "7799999000022",
		Nombre:              "Caramelos",
		PrecioVentaCentavos: 50_000,
		CategoriaID:         e.categoriaGeneral(),
		Multiplicador:       1,
	})
	if err != nil {
		t.Fatal(err)
	}
	if res2.Producto.CostoReal || !res2.Venta.Items[1].CostoEstimado {
		t.Errorf("sin costo debería quedar costo_estimado=true: prod=%+v item=%+v", res2.Producto, res2.Venta.Items[1])
	}

	// Rollback si falla en catálogo (categoría inexistente).
	if _, err := e.pos.CrearProductoRapidoYAgregar(conCaja(t), servicio.ProductoRapidoPedido{
		Codigo: "7799999000033", Nombre: "FallaCat", PrecioVentaCentavos: 10_000, CategoriaID: 9999, Multiplicador: 1,
	}); err == nil {
		t.Fatal("se aceptó categoría inexistente")
	}
	if n := e.contar("SELECT count(*) FROM codigo_barra WHERE codigo = '7799999000033'"); n != 0 {
		t.Errorf("quedó código tras falla en alta: %d", n)
	}

	// Rollback completo si falla al escribir el ítem en el ticket después del alta en catálogo.
	if _, err := e.base.Escritor().ExecContext(t.Context(), `CREATE TRIGGER test_fallar_item BEFORE INSERT ON item_venta
		WHEN NEW.descripcion = 'FallaTicket' BEGIN SELECT RAISE(ABORT, 'falla de prueba'); END`); err != nil {
		t.Fatal(err)
	}
	if _, err := e.pos.CrearProductoRapidoYAgregar(conCaja(t), servicio.ProductoRapidoPedido{
		Codigo: "7799999000044", Nombre: "FallaTicket", PrecioVentaCentavos: 10_000, CategoriaID: e.categoriaGeneral(), Multiplicador: 1,
	}); err == nil {
		t.Fatal("esperaba error por trigger de prueba")
	}
	if n := e.contar("SELECT count(*) FROM producto WHERE nombre = 'FallaTicket'"); n != 0 {
		t.Errorf("el producto quedó guardado tras abortar el ticket (%d filas)", n)
	}
	if n := e.contar("SELECT count(*) FROM codigo_barra WHERE codigo = '7799999000044'"); n != 0 {
		t.Errorf("el código quedó guardado tras abortar el ticket (%d filas)", n)
	}
}

// RF-46, RN-21, RF-05, Sección 5, 7.2: Supr decrementa x4 -> x3 y con x1
// deja cantidad_milesimas = 0 e importe_centavos = 0 (sin DELETE), audita
// ITEM_BORRADO en la misma transacción (sin PIN), última línea deja venta en
// $0, reescanear crea nueva línea y rollback si falla la auditoría.
func TestTicket_SuprimirItemAuditado_RN21(t *testing.T) {
	e := nuevoEntorno(t, true)
	e.abrirTurno()
	e.sembrarNormal("Coca-Cola 2.25L", nil, 150_000, 95_000, "7790895000997")
	v, err := e.pos.EscanearCodigo(conCaja(t), servicio.EscanearPedido{
		Codigo: "7790895000997", Origen: dominio.OrigenLector, Multiplicador: 2,
	})
	if err != nil {
		t.Fatal(err)
	}
	itemID := v.Items[0].ID

	// x2 -> x1
	v, err = e.pos.SuprimirItem(conCaja(t), itemID)
	if err != nil {
		t.Fatal(err)
	}
	if len(v.Items) != 1 || v.Items[0].CantidadMilesimas != 1000 || v.TotalFinalCentavos != 150_000 {
		t.Errorf("x2 -> x1: %+v", v)
	}

	// x1 -> 0 (desaparece del ticket activo, sigue en BD con 0)
	v, err = e.pos.SuprimirItem(conCaja(t), itemID)
	if err != nil {
		t.Fatal(err)
	}
	if len(v.Items) != 0 || v.TotalFinalCentavos != 0 || v.Unidades() != 0 || v.Estado != dominio.VentaEnCurso {
		t.Errorf("venta vacía tras Supr: %+v", v)
	}
	var cant, imp int64
	if err := e.base.Lector().QueryRowContext(t.Context(),
		"SELECT cantidad_milesimas, importe_centavos FROM item_venta WHERE id = ?", itemID).Scan(&cant, &imp); err != nil {
		t.Fatal(err)
	}
	if cant != 0 || imp != 0 {
		t.Errorf("en base cantidad=%d importe=%d; quiero 0 y 0 (sin DELETE físico)", cant, imp)
	}
	if n := e.contar(`SELECT count(*) FROM log_auditoria WHERE accion = 'ITEM_BORRADO' AND usuario_id = ? AND dispositivo_id = ? AND autorizado_por IS NULL`,
		e.dueno, e.caja); n != 2 {
		t.Errorf("ITEM_BORRADO = %d filas; quiero 2", n)
	}

	// Reescanear después de suprimir crea una línea nueva (id != itemID).
	v, err = e.pos.EscanearCodigo(conCaja(t), servicio.EscanearPedido{
		Codigo: "7790895000997", Origen: dominio.OrigenLector, Multiplicador: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(v.Items) != 1 || v.Items[0].ID == itemID {
		t.Errorf("reescanear debía crear nueva línea distinta de %d: %+v", itemID, v.Items)
	}

	// Rollback si falla la auditoría (sin ITEM_BORRADO en catálogo).
	sinBorrado := slices.DeleteFunc(append(catservicio.Acciones(), contservicio.Acciones()...), func(a string) bool {
		return a == servicio.AccionItemBorrado
	})
	eSin := nuevoEntorno(t, true, sinBorrado...)
	eSin.abrirTurno()
	eSin.sembrarNormal("Coca-Cola 2.25L", nil, 150_000, 95_000, "7790895000997")
	vSin, err := eSin.pos.EscanearCodigo(conCaja(t), servicio.EscanearPedido{
		Codigo: "7790895000997", Origen: dominio.OrigenLector, Multiplicador: 2,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := eSin.pos.SuprimirItem(conCaja(t), vSin.Items[0].ID); !errors.Is(err, auditoria.ErrAccionDesconocida) {
		t.Fatalf("SuprimirItem sin acción auditada = %v; quiero ErrAccionDesconocida", err)
	}
	leida, err := eSin.pos.TicketEnCurso(conCaja(t))
	if err != nil || leida == nil || len(leida.Items) != 1 || leida.Items[0].CantidadMilesimas != 2000 {
		t.Errorf("debe hacer rollback completo si falla la auditoría: %+v, %v", leida, err)
	}
}

// 7.2, RN-17: cambiar precio, nombre o costo en catálogo tras escanear no
// altera los datos congelados en item_venta.
func TestTicket_InmutabilidadTrasCambioEnCatalogo(t *testing.T) {
	e := nuevoEntorno(t, true)
	e.abrirTurno()
	p := e.sembrarNormal("Coca-Cola 2.25L", nil, 150_000, 95_000, "7790895000997")

	if _, err := e.pos.EscanearCodigo(conCaja(t), servicio.EscanearPedido{
		Codigo: "7790895000997", Origen: dominio.OrigenLector, Multiplicador: 1,
	}); err != nil {
		t.Fatal(err)
	}

	if _, err := e.cat.ModificarProducto(conCaja(t), p.ID, catdominio.DatosProducto{
		Nombre:              "Coca-Cola Nueva",
		CategoriaID:         p.CategoriaID,
		Tipo:                catdominio.TipoNormal,
		CostoCentavos:       130_000,
		PrecioVentaCentavos: cent(220_000),
	}); err != nil {
		t.Fatal(err)
	}

	v, err := e.pos.TicketEnCurso(conCaja(t))
	if err != nil || v == nil || len(v.Items) != 1 {
		t.Fatalf("TicketEnCurso: %+v, %v", v, err)
	}
	it := v.Items[0]
	if it.Descripcion != "Coca-Cola 2.25L" || it.PrecioUnitarioCentavos != 150_000 || it.ImporteCentavos != 150_000 || it.CostoUnitarioCentavos != 95_000 || it.CostoEstimado {
		t.Errorf("el item_venta cambió tras editar catálogo: %+v", it)
	}
}

// RF-05, 7.2, RNF-03: una nueva instancia de Servicio sobre la misma base
// recupera el ticket EnCurso del dispositivo (excluyendo líneas en 0); un
// segundo dispositivo opera su propio ticket sin colisión.
func TestTicket_PersistenciaYRecuperacionPorDispositivo_RF05(t *testing.T) {
	e := nuevoEntorno(t, true)
	e.abrirTurno()
	e.sembrarNormal("Coca-Cola 2.25L", nil, 150_000, 95_000, "7790895000997")
	e.sembrarNormal("Galletitas", nil, 100_000, 60_000, "7790005000001")

	res, err := e.base.Escritor().ExecContext(t.Context(), `INSERT INTO dispositivo (nombre, tipo, activo, created_at, updated_at)
		VALUES ('PWA Celu', 'PWA', 1, ?, ?)`, db.Fecha(fechaRef), db.Fecha(fechaRef))
	if err != nil {
		t.Fatal(err)
	}
	pwaID, _ := res.LastInsertId()
	ctxPWA := sesion.ConDispositivo(t.Context(), sesion.Dispositivo{ID: pwaID, Nombre: "PWA Celu", Tipo: "PWA"})

	vCaja, err := e.pos.EscanearCodigo(conCaja(t), servicio.EscanearPedido{
		Codigo: "7790895000997", Origen: dominio.OrigenLector, Multiplicador: 3,
	})
	if err != nil {
		t.Fatal(err)
	}
	vCaja, err = e.pos.EscanearCodigo(conCaja(t), servicio.EscanearPedido{
		Codigo: "7790005000001", Origen: dominio.OrigenLector, Multiplicador: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	// Suprimo Galletitas (x1 -> 0) antes del reinicio.
	if _, err := e.pos.SuprimirItem(conCaja(t), vCaja.Items[1].ID); err != nil {
		t.Fatal(err)
	}
	// Segundo dispositivo opera otro ticket sin colisionar.
	if _, err := e.pos.EscanearCodigo(ctxPWA, servicio.EscanearPedido{
		Codigo: "7790005000001", Origen: dominio.OrigenLector, Multiplicador: 2,
	}); err != nil {
		t.Fatal(err)
	}

	// Reabrir base y construir una nueva instancia del servicio (simula reinicio).
	if err := e.base.Cerrar(); err != nil {
		t.Fatal(err)
	}
	b2, err := db.Abrir(t.Context(), e.rutaDB, migrations.Archivos)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b2.Cerrar() })
	aud2 := auditoria.NuevoServicio(e.reloj, b2, append(append(catservicio.Acciones(), contservicio.Acciones()...), servicio.Acciones()...)...)
	cat2 := catservicio.Nuevo(b2, catsqlite.NuevoRepositorio(b2), e.reloj, aud2)
	cont2, err := contservicio.Nuevo(b2, contsqlite.NuevoRepositorio(b2), contsqlite.NuevoVentas(), e.reloj, aud2, flags.MasUsados{Cantidad: 16, Dias: 7})
	if err != nil {
		t.Fatal(err)
	}
	pos2 := servicio.Nuevo(b2, possqlite.NuevoRepositorio(b2), poscont.Nuevo(cont2), poscat.Nuevo(cat2), e.reloj, aud2, true)
	e.base = b2

	recCaja, err := pos2.TicketEnCurso(conCaja(t))
	if err != nil || recCaja == nil {
		t.Fatalf("TicketEnCurso Caja tras reinicio: %+v, %v", recCaja, err)
	}
	if recCaja.ID != vCaja.ID || len(recCaja.Items) != 1 || recCaja.Unidades() != 3 || recCaja.TotalFinalCentavos != 450_000 || recCaja.UltimoItemID == nil || *recCaja.UltimoItemID != vCaja.Items[0].ID {
		t.Errorf("ticket Caja recuperado = %+v", recCaja)
	}

	recPWA, err := pos2.TicketEnCurso(ctxPWA)
	if err != nil || recPWA == nil || recPWA.ID == recCaja.ID || recPWA.Unidades() != 2 || recPWA.TotalFinalCentavos != 200_000 {
		t.Errorf("ticket PWA recuperado = %+v, %v", recPWA, err)
	}

	// Prueba uso de falso.Turno y falso.Catalogo como dobles programables.
	fTurno := posfalso.NuevoTurno(1)
	fCat := posfalso.NuevoCatalogo()
	fError := errors.New("falla programada")
	fTurno.FallarCon(fError)
	posF := servicio.Nuevo(b2, possqlite.NuevoRepositorio(b2), fTurno, fCat, e.reloj, aud2, true)
	if _, err := posF.TicketEnCurso(conCaja(t)); !errors.Is(err, fError) {
		t.Errorf("falso.Turno FallarCon = %v; quiero falla programada", err)
	}
}

// 7.2, 7.4: el repositorio SQLite rechaza ActualizarCantidadItem si la venta
// no está EnCurso (aunque el item_id exista y coincida venta_id).
func TestRepositorio_ActualizarCantidadItemSoloEnCurso(t *testing.T) {
	e := nuevoEntorno(t, true)
	e.abrirTurno()
	e.sembrarNormal("Coca-Cola 2.25L", nil, 150_000, 95_000, "7790895000997")

	v, err := e.pos.EscanearCodigo(conCaja(t), servicio.EscanearPedido{
		Codigo: "7790895000997", Origen: dominio.OrigenLector, Multiplicador: 2,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.base.Escritor().ExecContext(t.Context(),
		"UPDATE venta SET estado = 'Confirmada' WHERE id = ?", v.ID); err != nil {
		t.Fatal(err)
	}

	repo := possqlite.NuevoRepositorio(e.base)
	err = e.base.EnTransaccion(t.Context(), func(tx db.Ejecutor) error {
		it := v.Items[0]
		it.CantidadMilesimas = 1000
		it.ImporteCentavos = 150_000
		return repo.ActualizarCantidadItem(t.Context(), tx, it)
	})
	if !errors.Is(err, dominio.ErrNoExiste) {
		t.Fatalf("ActualizarCantidadItem en Confirmada = %v; quiero ErrNoExiste", err)
	}
	var cant int64
	if err := e.base.Lector().QueryRowContext(t.Context(),
		"SELECT cantidad_milesimas FROM item_venta WHERE id = ?", v.Items[0].ID).Scan(&cant); err != nil {
		t.Fatal(err)
	}
	if cant != 2000 {
		t.Errorf("cantidad_milesimas = %d; quiero 2000 sin alterar", cant)
	}
}

// RNF-12: el servicio de pos no usa float32/float64 ni literales flotantes.
func TestPosServicio_SinFloat_RNF12(t *testing.T) {
	entradas, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	revisados := 0
	prohibidos := map[string]bool{"float32": true, "float64": true, "complex64": true, "complex128": true}
	for _, e := range entradas {
		nombre := e.Name()
		if e.IsDir() || !strings.HasSuffix(nombre, ".go") || strings.HasSuffix(nombre, "_test.go") {
			continue
		}
		archivo, err := parser.ParseFile(fset, nombre, nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatalf("parsear %s: %v", nombre, err)
		}
		revisados++
		ast.Inspect(archivo, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.Ident:
				if prohibidos[x.Name] {
					t.Errorf("%s: usa %s", fset.Position(x.Pos()), x.Name)
				}
			case *ast.BasicLit:
				if x.Kind == token.FLOAT || x.Kind == token.IMAG {
					t.Errorf("%s: literal flotante %s", fset.Position(x.Pos()), x.Value)
				}
			case *ast.SelectorExpr:
				if strings.Contains(x.Sel.Name, "Float") {
					t.Errorf("%s: usa %s", fset.Position(x.Pos()), x.Sel.Name)
				}
			}
			return true
		})
	}
	if revisados == 0 {
		t.Fatal("no hay archivos de producción en pos/servicio")
	}
}
