package servicio_test

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"pos/backend/internal/catalogo/adaptadores/sqlite"
	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/catalogo/servicio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/reloj"
	"pos/backend/migrations"
)

// Pruebas de la búsqueda tolerante (RF-87, CP-64, CP-65, T-PC5-11).

// ventasDe inserta n tickets confirmados con el producto, n días atrás (turno
// 1 se crea la primera vez).
func (e *entorno) ventasDe(prod int64, n int, diasAtras int) {
	e.t.Helper()
	ctx := e.t.Context()
	fecha := db.Fecha(e.reloj.Ahora().AddDate(0, 0, -diasAtras))
	if e.contar("SELECT count(*) FROM caja_turno") == 0 {
		if _, err := e.base.Escritor().ExecContext(ctx, fmt.Sprintf(`INSERT INTO caja_turno (id, usuario_id, dispositivo_id, estado, fondo_fijo_centavos, apertura, created_at)
			VALUES (1, %d, %d, 'ABIERTO', 0, '%s', '%s')`, e.dueno, e.caja, fecha, fecha)); err != nil {
			e.t.Fatal(err)
		}
	}
	for range n {
		num := e.contar("SELECT coalesce(max(id), 0) + 1 FROM venta")
		if _, err := e.base.Escritor().ExecContext(ctx, fmt.Sprintf(`INSERT INTO venta (id, numero_ticket, turno_id, usuario_id, dispositivo_id, fecha_hora, estado, created_at)
			VALUES (%d, %d, 1, %d, %d, '%s', 'Confirmada', '%s')`, num, num, e.dueno, e.caja, fecha, fecha)); err != nil {
			e.t.Fatal(err)
		}
		if _, err := e.base.Escritor().ExecContext(ctx, fmt.Sprintf(`INSERT INTO item_venta (venta_id, producto_id, tipo, descripcion, cantidad_milesimas,
			precio_unitario_centavos, importe_centavos, created_at) VALUES (%d, %d, 'PRODUCTO', 'x', 1000, 100, 100, '%s')`, num, prod, fecha)); err != nil {
			e.t.Fatal(err)
		}
	}
}

func (e *entorno) nombres(t *testing.T, tipo dominio.TipoBusqueda, texto string, turno int64) []string {
	t.Helper()
	r, err := e.svc.BuscarProductos(t.Context(), nil, servicio.FiltroBusqueda{Tipo: tipo, Texto: texto, TurnoID: turno})
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, f := range r.Filas {
		out = append(out, f.Nombre)
	}
	return out
}

func quiereNombres(t *testing.T, caso string, got []string, quiero ...string) {
	t.Helper()
	if !slices.Equal(got, quiero) {
		t.Errorf("%s: %q; quiero %q", caso, got, quiero)
	}
}

// CP-64: prefijo, más vendidos, tipeo después de lo exacto y sin errores en palabras cortas.
func TestBusquedaTolerante_CP64(t *testing.T) {
	e := nuevoEntorno(t, true)
	c225 := e.normal("Coca Cola 2,25 L", nil, nil, 100)
	c15 := e.normal("Coca Cola 1,5 L", nil, nil, 100)
	e.normal("Yerba Mate 1 kg", nil, nil, 100)
	e.normal("Yerbaa Loco 1 kg", nil, nil, 100)
	e.normal("Yerva Seca", nil, nil, 100)
	e.normal("Azúcar 1 kg", nil, nil, 100)
	e.ventasDe(c225.ID, 30, 2)
	e.ventasDe(c15.ID, 5, 2)

	quiereNombres(t, "coca 2 (prefijo)", e.nombres(t, dominio.BusquedaNombre, "coca 2", 1), "Coca Cola 2,25 L")
	quiereNombres(t, "coca: más vendida primero", e.nombres(t, dominio.BusquedaNombre, "coca", 1), "Coca Cola 2,25 L", "Coca Cola 1,5 L")
	// «yerva» trae las yerbas, después de lo que coincide sin error.
	quiereNombres(t, "yerva", e.nombres(t, dominio.BusquedaNombre, "yerva", 1), "Yerva Seca", "Yerba Mate 1 kg")
	// Lo exacto va antes que lo que entra por error aunque venda menos.
	yerbo := e.contar("SELECT id FROM producto WHERE nombre LIKE 'Yerbaa%'")
	e.ventasDe(int64(yerbo), 10, 2)
	quiereNombres(t, "yerba: exacto antes que tipeo", e.nombres(t, dominio.BusquedaNombre, "yerba", 2), "Yerba Mate 1 kg", "Yerbaa Loco 1 kg", "Yerva Seca")
	// «az» es prefijo de Azúcar; «ax» es de 2 letras y no admite errores.
	quiereNombres(t, "az", e.nombres(t, dominio.BusquedaNombre, "az", 2), "Azúcar 1 kg")
	quiereNombres(t, "ax", e.nombres(t, dominio.BusquedaNombre, "ax", 2))
}

// CP-64: «yerva playadito» encuentra «Yerba Playadito 1 kg» y lo exacto va antes (HU-01 @PC-5).
func TestBusquedaTolerante_YervaPlayadito_HU01(t *testing.T) {
	e := nuevoEntorno(t, true)
	e.normal("Yerba Playadito 1 kg", nil, nil, 100)
	e.normal("Yerba Rosamonte Playadito", nil, nil, 100)
	got := e.nombres(t, dominio.BusquedaNombre, "yerva playadito", 1)
	quiereNombres(t, "yerva playadito", got, "Yerba Playadito 1 kg", "Yerba Rosamonte Playadito")
	quiereNombres(t, "yerba playadito", e.nombres(t, dominio.BusquedaNombre, "yerba playadito", 1), "Yerba Playadito 1 kg", "Yerba Rosamonte Playadito")
}

// RF-87: con tolerante apagado vuelve RF-01 (sin errores ni sinónimos) pero sigue el orden por más vendidos.
func TestBusquedaTolerante_Apagada_RF87(t *testing.T) {
	e := nuevoEntorno(t, true)
	e.svc.FijarBusqueda(servicio.ConfigBusqueda{Tolerante: false, DiasMasVendidos: 30})
	a := e.normal("Coca Cola 1,5 L", nil, nil, 100)
	b := e.normal("Coca Cola 2,25 L", nil, nil, 100)
	e.normal("Lavandina", nil, nil, 100)
	if _, err := e.svc.CrearSinonimo(conCaja(t), dominio.DatosSinonimo{Termino: "cloro", Tipo: dominio.SinonimoPalabra, Equivalente: "lavandina", AmbosSentidos: true}); err != nil {
		t.Fatal(err)
	}
	e.ventasDe(b.ID, 3, 1)
	e.ventasDe(a.ID, 1, 1)
	quiereNombres(t, "orden", e.nombres(t, dominio.BusquedaNombre, "coca", 1), "Coca Cola 2,25 L", "Coca Cola 1,5 L")
	quiereNombres(t, "sin errores", e.nombres(t, dominio.BusquedaNombre, "coka", 1))
	quiereNombres(t, "sin sinónimos", e.nombres(t, dominio.BusquedaNombre, "cloro", 1))
}

// CP-65: sinónimo de palabra en los dos sentidos, de categoría, y desactivarlo.
func TestBusquedaSinonimos_CP65(t *testing.T) {
	e := nuevoEntorno(t, true)
	e.normal("Lavandina Ayudín 1 L", nil, nil, 100)
	e.normal("Cloro gel", nil, nil, 100)
	e.crear(e.jamon())
	ctx := conCaja(t)

	pal, err := e.svc.CrearSinonimo(ctx, dominio.DatosSinonimo{Termino: " Cloro ", Tipo: dominio.SinonimoPalabra, Equivalente: "Lavandína", AmbosSentidos: true})
	if err != nil {
		t.Fatal(err)
	}
	if pal.Termino != "cloro" || pal.Equivalente != "lavandina" || !pal.Activo {
		t.Errorf("normalización: %+v", pal)
	}
	quiereNombres(t, "cloro", e.nombres(t, dominio.BusquedaNombre, "cloro", 1), "Cloro gel", "Lavandina Ayudín 1 L")
	quiereNombres(t, "lavandina", e.nombres(t, dominio.BusquedaNombre, "lavandina", 1), "Lavandina Ayudín 1 L", "Cloro gel")

	cat, err := e.svc.CrearSinonimo(ctx, dominio.DatosSinonimo{Termino: "fiambre", Tipo: dominio.SinonimoCategoria, CategoriaID: e.categoria("Fiambrería", "Fiambrería")})
	if err != nil {
		t.Fatal(err)
	}
	if cat.CategoriaNombre != "Fiambrería" {
		t.Errorf("categoría: %+v", cat)
	}
	quiereNombres(t, "fiambre", e.nombres(t, dominio.BusquedaNombre, "fiambre", 1), "Fiambres", "Jamón cocido")

	// Desactivar: deja de aplicarse en la próxima búsqueda.
	if _, err := e.svc.FijarSinonimoActivo(ctx, pal.ID, false); err != nil {
		t.Fatal(err)
	}
	quiereNombres(t, "cloro apagado", e.nombres(t, dominio.BusquedaNombre, "cloro", 1), "Cloro gel")
	quiereNombres(t, "lavandina apagado", e.nombres(t, dominio.BusquedaNombre, "lavandina", 1), "Lavandina Ayudín 1 L")
	if _, err := e.svc.FijarSinonimoActivo(ctx, pal.ID, true); err != nil {
		t.Fatal(err)
	}
	quiereNombres(t, "cloro prendido", e.nombres(t, dominio.BusquedaNombre, "cloro", 1), "Cloro gel", "Lavandina Ayudín 1 L")
}

// RF-87: sinónimo de un solo sentido.
func TestBusquedaSinonimos_UnSentido_RF87(t *testing.T) {
	e := nuevoEntorno(t, true)
	e.normal("Lavandina", nil, nil, 100)
	e.normal("Cloro gel", nil, nil, 100)
	if _, err := e.svc.CrearSinonimo(conCaja(t), dominio.DatosSinonimo{Termino: "cloro", Tipo: dominio.SinonimoPalabra, Equivalente: "lavandina"}); err != nil {
		t.Fatal(err)
	}
	quiereNombres(t, "cloro", e.nombres(t, dominio.BusquedaNombre, "cloro", 1), "Cloro gel", "Lavandina")
	quiereNombres(t, "lavandina no vuelve", e.nombres(t, dominio.BusquedaNombre, "lavandina", 1), "Lavandina")
}

// RF-87: validaciones de los sinónimos.
func TestSinonimos_Validaciones_RF87(t *testing.T) {
	e := nuevoEntorno(t, true)
	ctx := conCaja(t)
	baja := e.categoria("Fiambrería", "Fiambrería")
	casos := map[string]dominio.DatosSinonimo{
		"dos palabras":      {Termino: "agua mineral", Tipo: dominio.SinonimoPalabra, Equivalente: "soda"},
		"vacío":             {Termino: " ", Tipo: dominio.SinonimoPalabra, Equivalente: "soda"},
		"misma palabra":     {Termino: "Soda", Tipo: dominio.SinonimoPalabra, Equivalente: "sóda"},
		"sin equivalente":   {Termino: "soda", Tipo: dominio.SinonimoPalabra},
		"sin categoría":     {Termino: "fiambre", Tipo: dominio.SinonimoCategoria},
		"tipo inválido":     {Termino: "a", Tipo: "OTRO", Equivalente: "b"},
		"categoría inexist": {Termino: "x", Tipo: dominio.SinonimoCategoria, CategoriaID: baja + 9999},
	}
	for nombre, d := range casos {
		if _, err := e.svc.CrearSinonimo(ctx, d); err == nil {
			t.Errorf("%s: tendría que fallar", nombre)
		}
	}
	if n := e.contar("SELECT count(*) FROM sinonimo"); n != 0 {
		t.Errorf("quedaron %d sinónimos", n)
	}
	d := dominio.DatosSinonimo{Termino: "cloro", Tipo: dominio.SinonimoPalabra, Equivalente: "lavandina"}
	if _, err := e.svc.CrearSinonimo(ctx, d); err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.CrearSinonimo(ctx, d); !errors.Is(err, dominio.ErrSinonimoRepetido) {
		t.Errorf("repetido: %v", err)
	}
	if _, err := e.svc.FijarSinonimoActivo(ctx, 999, false); !errors.Is(err, dominio.ErrNoExiste) {
		t.Errorf("inexistente: %v", err)
	}
}

// RF-87 (diseño aprobado por el Dueño, 2026-12-16): textos exactos que muestra la
// pantalla de sinónimos debajo de los campos.
func TestSinonimos_MensajesPantalla_RF87(t *testing.T) {
	e := nuevoEntorno(t, true)
	ctx := conCaja(t)
	cat, err := e.svc.CrearCategoria(ctx, dominio.DatosCategoria{RubroID: e.rubro("Fiambrería"), Nombre: "Embutidos"})
	if err != nil {
		t.Fatal(err)
	}
	fiambreria := cat.ID
	if err := e.svc.BajaCategoria(ctx, fiambreria); err != nil {
		t.Fatal(err)
	}
	casos := []struct {
		nombre, codigo, mensaje string
		d                       dominio.DatosSinonimo
	}{
		{"dos palabras en la palabra", "datos_invalidos", "Va una sola palabra.",
			dominio.DatosSinonimo{Termino: "agua mineral", Tipo: dominio.SinonimoPalabra, Equivalente: "soda"}},
		{"dos palabras en el equivalente", "datos_invalidos", "Va una sola palabra.",
			dominio.DatosSinonimo{Termino: "cloro", Tipo: dominio.SinonimoPalabra, Equivalente: "agua lavandina"}},
		{"falta la palabra", "datos_invalidos", "Falta la palabra.",
			dominio.DatosSinonimo{Termino: " ", Tipo: dominio.SinonimoPalabra, Equivalente: "soda"}},
		{"falta el equivalente", "datos_invalidos", "Falta la palabra equivalente.",
			dominio.DatosSinonimo{Termino: "soda", Tipo: dominio.SinonimoPalabra}},
		{"categoría dada de baja", "padre_inactivo", "Esa categoría está dada de baja.",
			dominio.DatosSinonimo{Termino: "fiambre", Tipo: dominio.SinonimoCategoria, CategoriaID: fiambreria}},
		{"categoría que no existe", "no_existe", "Esa categoría ya no existe.",
			dominio.DatosSinonimo{Termino: "fiambre", Tipo: dominio.SinonimoCategoria, CategoriaID: fiambreria + 9999}},
	}
	for _, c := range casos {
		_, err := e.svc.CrearSinonimo(ctx, c.d)
		var de *dominio.Error
		if !errors.As(err, &de) || de.Codigo != c.codigo || de.Mensaje != c.mensaje {
			t.Errorf("%s: quería %s «%s», dio %v", c.nombre, c.codigo, c.mensaje, err)
		}
	}
	if _, err := e.svc.FijarSinonimoActivo(ctx, 999, true); !errors.Is(err, dominio.ErrNoExiste) {
		t.Errorf("sinónimo inexistente: %v", err)
	}
}

// RF-87: los más vendidos se recalculan al abrir la caja (cambia el turno), solo
// cuentan los últimos días y un ticket cuenta una vez por producto.
func TestMasVendidos_RecalculaPorTurno_RF87(t *testing.T) {
	e := nuevoEntorno(t, true)
	e.svc.FijarBusqueda(servicio.ConfigBusqueda{Tolerante: true, DiasMasVendidos: 10})
	a := e.normal("Coca A", nil, nil, 100)
	b := e.normal("Coca B", nil, nil, 100)
	e.ventasDe(a.ID, 1, 1)
	e.ventasDe(b.ID, 5, 20) // fuera de la ventana de 10 días
	quiereNombres(t, "turno 1", e.nombres(t, dominio.BusquedaNombre, "coca", 1), "Coca A", "Coca B")
	e.ventasDe(b.ID, 3, 1)
	quiereNombres(t, "mismo turno: no recalcula", e.nombres(t, dominio.BusquedaNombre, "coca", 1), "Coca A", "Coca B")
	quiereNombres(t, "turno nuevo: recalcula", e.nombres(t, dominio.BusquedaNombre, "coca", 2), "Coca B", "Coca A")
}

// RF-87 (H18 de PC-5): con el mismo turno, lo calculado vence a la hora; sin turno (consultor) también.
func TestMasVendidos_VenceAlaHora_RF87(t *testing.T) {
	e := nuevoEntorno(t, true)
	e.svc.FijarBusqueda(servicio.ConfigBusqueda{Tolerante: true, DiasMasVendidos: 10})
	a := e.normal("Coca A", nil, nil, 100)
	b := e.normal("Coca B", nil, nil, 100)
	e.ventasDe(a.ID, 1, 1)
	quiereNombres(t, "primera vez", e.nombres(t, dominio.BusquedaNombre, "coca", 1), "Coca A", "Coca B")
	e.ventasDe(b.ID, 3, 1)
	e.reloj.Avanzar(servicio.VencimientoMasVendidos - time.Minute)
	quiereNombres(t, "antes de la hora", e.nombres(t, dominio.BusquedaNombre, "coca", 1), "Coca A", "Coca B")
	quiereNombres(t, "consultor antes de la hora", e.nombres(t, dominio.BusquedaNombre, "coca", 0), "Coca A", "Coca B")
	e.reloj.Avanzar(2 * time.Minute)
	quiereNombres(t, "pasada la hora, mismo turno", e.nombres(t, dominio.BusquedaNombre, "coca", 1), "Coca B", "Coca A")
}

// RF-87 (H18 de PC-5): pedidos a la vez no se pisan (se corre con -race).
func TestMasVendidos_Concurrente_RF87(t *testing.T) {
	e := nuevoEntorno(t, true)
	e.normal("Coca A", nil, nil, 100)
	e.normal("Coca B", nil, nil, 100)
	var wg sync.WaitGroup
	for i := range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := e.svc.BuscarProductos(t.Context(), nil, servicio.FiltroBusqueda{Tipo: dominio.BusquedaNombre, Texto: "coca", TurnoID: int64(i % 3)}); err != nil {
				t.Error(err)
			}
			e.reloj.Avanzar(time.Minute * 30)
		}()
	}
	wg.Wait()
}

// CP-64 / RNF-01: con 4.000 productos la búsqueda tolerante encuentra lo que
// se tipeó mal y lo pone primero. El tiempo (< 50 ms) no se afirma acá: depende
// de la carga de la máquina y ponía `make test` en rojo sin error (H14 de
// AUDITORIA-PC-5); se mide a mano con BenchmarkBusquedaTolerante_RNF01.
func TestBusquedaTolerante_4000Productos_RNF01(t *testing.T) {
	e := nuevoEntorno(t, true)
	e.normal("Yerba Playadito 1 kg", nil, nil, 100) // categoría General
	sembrarMasivo(t, e.base, 4000, 0)
	got := e.nombres(t, dominio.BusquedaArticulo, "yerva playadito 1 kg", 1)
	if len(got) == 0 || got[0] != "Yerba Playadito 1 kg" {
		t.Fatalf("yerva playadito 1 kg entre 4.000: %q; quiero «Yerba Playadito 1 kg» primero", got)
	}
	if n := e.contar("SELECT count(*) FROM producto WHERE activo = 1"); n < 4001 {
		t.Fatalf("productos activos = %d; quiero 4.001", n)
	}
}

// RNF-01 con la búsqueda tolerante prendida (la de fábrica): 4.000 productos y
// 5.000 códigos, objetivo < 50 ms por búsqueda (H11 y H14 de AUDITORIA-PC-5).
// Se corre a mano, sin otra carga, y se anota en RENDIMIENTO-PC-5.md:
//
//	cd backend && go test -run '^$' -bench BusquedaTolerante_RNF01 -benchtime 50x ./internal/catalogo/servicio/
func BenchmarkBusquedaTolerante_RNF01(b *testing.B) {
	base, err := db.Abrir(b.Context(), filepath.Join(b.TempDir(), "pos.db"), migrations.Archivos)
	if err != nil {
		b.Fatal(err)
	}
	b.Cleanup(func() { _ = base.Cerrar() })
	r := reloj.NuevoFalso(inicio)
	svc := servicio.Nuevo(base, sqlite.NuevoRepositorio(base), r, auditoria.NuevoServicio(r, base, servicio.Acciones()...))
	svc.FijarBusqueda(servicio.ConfigBusquedaPorDefecto())
	sembrarMasivo(b, base, 4000, 5000)
	casos := []servicio.FiltroBusqueda{
		{Tipo: dominio.BusquedaArticulo, Texto: "yerva mate"},
		{Tipo: dominio.BusquedaNombre, Texto: "galetitas arcor"},
		{Tipo: dominio.BusquedaArticulo, Texto: "7"},
	}
	for _, f := range casos {
		b.Run(string(f.Tipo)+"_"+strings.ReplaceAll(f.Texto, " ", "_"), func(b *testing.B) {
			for b.Loop() {
				if _, err := svc.BuscarProductos(context.Background(), nil, f); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
