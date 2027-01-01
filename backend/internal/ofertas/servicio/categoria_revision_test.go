package servicio_test

import (
	"context"
	"database/sql"
	"fmt"
	"testing"
	"time"

	catdominio "pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/ofertas/adaptadores/catalogo"
	ofsqlite "pos/backend/internal/ofertas/adaptadores/sqlite"
	ofusuarios "pos/backend/internal/ofertas/adaptadores/usuarios"
	"pos/backend/internal/ofertas/dominio"
	"pos/backend/internal/ofertas/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/reloj"
)

// categoriaDe es la categoría «General» con la que arranca el entorno.
func (e *entorno) categoriaDe(producto int64) int64 {
	return int64(e.contar(`SELECT categoria_id FROM producto WHERE id = ?`, producto))
}

func (e *entorno) otraCategoria(nombre string) int64 {
	e.t.Helper()
	rubro := int64(e.contar(`SELECT rubro_id FROM categoria WHERE id = ?`, e.categoriaDe(e.hamburguesa)))
	c, err := e.cat.CrearCategoria(e.ctx, catdominio.DatosCategoria{RubroID: rubro, Nombre: nombre, MargenObjetivoPB: 3000})
	if err != nil {
		e.t.Fatal(err)
	}
	return c.ID
}

func (e *entorno) deCategoria(cat, pb int64) servicio.PedidoOferta {
	margen := dinero.PuntosBasicos(1000)
	return e.vigente(servicio.PedidoOferta{Titulo: "Categoría", Tipo: dominio.TipoCategoria, CategoriaID: cat,
		DescuentoPB: dinero.PuntosBasicos(pb), MargenMinimoPB: &margen})
}

// contador cuenta las consultas que hace el catálogo con la conexión que le pasan.
type contador struct {
	db.Ejecutor
	n *int
}

func (c contador) QueryContext(ctx context.Context, q string, args ...any) (*sql.Rows, error) {
	*c.n++
	return c.Ejecutor.QueryContext(ctx, q, args...)
}

func (c contador) QueryRowContext(ctx context.Context, q string, args ...any) *sql.Row {
	*c.n++
	return c.Ejecutor.QueryRowContext(ctx, q, args...)
}

type catalogoContado struct {
	servicio.Catalogo
	n *int
}

func (c catalogoContado) ProductosParaOferta(ctx context.Context, q db.Ejecutor, ids []int64) (map[int64]dominio.ItemOferta, error) {
	return c.Catalogo.ProductosParaOferta(ctx, contador{q, c.n}, ids)
}

func (c catalogoContado) ProductosDeCategoria(ctx context.Context, q db.Ejecutor, id int64) ([]dominio.ItemOferta, error) {
	return c.Catalogo.ProductosDeCategoria(ctx, contador{q, c.n}, id)
}

func (c catalogoContado) ProductosPorID(ctx context.Context, q db.Ejecutor, ids []int64) (map[int64]dominio.ItemOferta, error) {
	return c.Catalogo.ProductosPorID(ctx, contador{q, c.n}, ids)
}

// RNF-01, RN-31: los participantes que hoy son de otra categoría se leen de una vez, no uno por uno.
func TestCategoria_CajaLeeDeUnaVez_RN31(t *testing.T) {
	e := nuevoEntorno(t)
	cat := e.otraCategoria("Lácteos")
	var ids []int64
	for i := range 100 {
		ids = append(ids, e.producto(cat, fmt.Sprintf("Artículo %03d", i), 100_000, 60_000))
	}
	o := e.crear(e.deCategoria(cat, 1000))
	otra := e.otraCategoria("Otra")
	for _, id := range ids[50:] {
		if _, err := e.base.Escritor().ExecContext(t.Context(), `UPDATE producto SET categoria_id = ? WHERE id = ?`, otra, id); err != nil {
			t.Fatal(err)
		}
	}
	n := 0
	svc := servicio.Nuevo(e.base, ofsqlite.NuevoRepositorio(e.base), catalogoContado{catalogo.Nuevo(e.cat), &n}, e.reloj, e.aud,
		ofusuarios.Nuevo(e.usu), 1500)
	ofertas, err := svc.VigentesParaCaja(e.ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(ofertas) != 1 || ofertas[0].ID != o.ID || len(ofertas[0].Items) != 100 {
		t.Fatalf("ofertas %+v", ofertas)
	}
	fuera := 0
	for _, it := range ofertas[0].Items {
		if it.Fuera {
			fuera++
			if it.PrecioNormalCentavos != 100_000 {
				t.Fatalf("el que salió conserva su precio: %+v", it)
			}
		}
	}
	if fuera != 50 || n > 4 {
		t.Errorf("fuera %d (quiero 50), consultas al catálogo %d (quiero 4 como mucho)", fuera, n)
	}
}

// borradorEditado cambia la oferta justo después de la primera lectura, como otra pestaña que guarda en el medio.
type borradorEditado struct {
	servicio.Repositorio
	editar func()
}

func (r *borradorEditado) Leer(ctx context.Context, q db.Ejecutor, id int64) (servicio.Guardada, bool, error) {
	g, ok, err := r.Repositorio.Leer(ctx, q, id)
	if f := r.editar; f != nil {
		r.editar = nil
		f()
	}
	return g, ok, err
}

// RF-14, RN-31: al activar, los participantes salen de la oferta releída dentro de la transacción.
func TestCategoria_ActivarUsaLoGuardado_RN31(t *testing.T) {
	e := nuevoEntorno(t)
	vieja, nueva := e.otraCategoria("Vieja"), e.otraCategoria("Nueva")
	deVieja := e.producto(vieja, "Manteca", 100_000, 60_000)
	deNueva := e.producto(nueva, "Yogur", 100_000, 60_000)
	p := e.deCategoria(vieja, 1000)
	p.Estado = servicio.EstadoBorrador
	o := e.crear(p)
	repo := &borradorEditado{Repositorio: ofsqlite.NuevoRepositorio(e.base), editar: func() {
		q := e.deCategoria(nueva, 1000)
		q.Estado = servicio.EstadoBorrador
		if _, err := e.svc.Modificar(e.ctx, o.ID, q); err != nil {
			t.Fatal(err)
		}
	}}
	svc := servicio.Nuevo(e.base, repo, catalogo.Nuevo(e.cat), e.reloj, e.aud, ofusuarios.Nuevo(e.usu), 1500)
	if _, err := svc.Activar(e.ctx, o.ID, servicio.Forzado{}); err != nil {
		t.Fatal(err)
	}
	filas := func(id int64) int {
		return e.contar(`SELECT COUNT(*) FROM oferta_participante WHERE oferta_id = ? AND producto_id = ?`, o.ID, id)
	}
	if filas(deVieja) != 0 || filas(deNueva) != 1 {
		t.Errorf("filas de la categoría vieja %d (quiero 0), de la nueva %d (quiero 1)", filas(deVieja), filas(deNueva))
	}
}

// comisionDesde es una comisión cargada con fecha: rige recién a partir de desde.
type comisionDesde struct {
	reloj reloj.Reloj
	desde time.Time
	pb    dinero.PuntosBasicos
}

func (c *comisionDesde) ComisionMasAlta(context.Context, db.Ejecutor) (dominio.ComisionAlta, error) {
	if c.reloj.Ahora().Before(c.desde) {
		return dominio.ComisionAlta{}, nil
	}
	return dominio.ComisionAlta{PB: c.pb, Medio: "QR"}, nil
}

// RN-31, CP-135: una comisión con fecha futura saca al producto cuando empieza a regir, sin reiniciar; si después baja,
// no vuelve solo.
func TestCategoria_ComisionQueEmpiezaARegir_RN31(t *testing.T) {
	e := nuevoEntorno(t)
	cat := e.otraCategoria("Lácteos")
	justo := e.producto(cat, "Manteca", 100_000, 70_000) // con 10 % queda a $900 y deja $200; un 25 % de comisión son $225
	holgado := e.producto(cat, "Yogur", 100_000, 30_000)
	com := &comisionDesde{reloj: e.reloj, desde: inicio.Add(24 * time.Hour), pb: 2500}
	e.svc.ConComisiones(com)
	o := e.crear(e.deCategoria(cat, 1000))
	salidas := func(id int64) int {
		return e.contar(`SELECT COUNT(*) FROM oferta_participante WHERE oferta_id = ? AND producto_id = ? AND participa = 0`, o.ID, id)
	}
	revisar := func() {
		t.Helper()
		if err := e.svc.RevisarComisiones(e.ctx); err != nil {
			t.Fatal(err)
		}
	}
	revisar()
	if salidas(justo) != 0 {
		t.Fatal("todavía no rige")
	}
	e.reloj.Avanzar(25 * time.Hour)
	revisar()
	revisar()
	if salidas(justo) != 1 || salidas(holgado) != 0 {
		t.Fatalf("salidas: el justo %d (quiero 1), el holgado %d (quiero 0)", salidas(justo), salidas(holgado))
	}
	com.pb = 0
	revisar()
	ofertas, err := e.svc.VigentesParaCaja(e.ctx, nil)
	if err != nil || len(ofertas) != 1 {
		t.Fatalf("%v %+v", err, ofertas)
	}
	for _, it := range ofertas[0].Items {
		if it.Fuera != (it.ProductoID == justo) {
			t.Errorf("producto %d fuera = %v", it.ProductoID, it.Fuera)
		}
	}
}
