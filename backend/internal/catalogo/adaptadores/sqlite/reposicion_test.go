// RF-18, RF-90, RN-05, RNF-12, RNF-14, CP-70, HU-14 (T-PC6-02): SQL de la reposición y de los pedidos.
package sqlite_test

import (
	"database/sql"
	"errors"
	"testing"
	"time"

	"pos/backend/internal/catalogo/adaptadores/sqlite"
	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/catalogo/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

type semilla struct {
	t      *testing.T
	b      *db.Base
	cat    int64
	turno  int64
	ticket int64
}

func nuevaSemilla(t *testing.T) (*semilla, *sqlite.Repositorio) {
	t.Helper()
	b, repo := abrir(t)
	s := &semilla{t: t, b: b}
	if err := b.Escritor().QueryRowContext(t.Context(), "SELECT id FROM categoria ORDER BY id LIMIT 1").Scan(&s.cat); err != nil {
		t.Fatal(err)
	}
	s.turno = s.exec(`INSERT INTO caja_turno (usuario_id, dispositivo_id, estado, fondo_fijo_centavos, apertura, created_at)
		VALUES (?, 1, 'ABIERTO', 0, ?, ?)`, s.usuario(), db.Fecha(ahora), db.Fecha(ahora))
	return s, repo
}

func (s *semilla) exec(q string, args ...any) int64 {
	s.t.Helper()
	r, err := s.b.Escritor().ExecContext(s.t.Context(), q, args...)
	if err != nil {
		s.t.Fatalf("%s: %v", q, err)
	}
	id, _ := r.LastInsertId()
	return id
}

func (s *semilla) usuario() int64 {
	var id int64
	err := s.b.Escritor().QueryRowContext(s.t.Context(), "SELECT id FROM usuario ORDER BY id LIMIT 1").Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return s.exec(`INSERT INTO usuario (nombre, rol, intentos_fallidos, activo, created_at, updated_at)
			VALUES ('Dueño', 'DUENO', 0, 1, ?, ?)`, db.Fecha(ahora), db.Fecha(ahora))
	}
	if err != nil {
		s.t.Fatal(err)
	}
	return id
}

func (s *semilla) proveedor(nombre string, tel any, activo bool) int64 {
	a, baja := 1, any(nil)
	if !activo {
		a, baja = 0, db.Fecha(ahora)
	}
	return s.exec(`INSERT INTO proveedor (nombre, telefono, activo, created_at, updated_at, deleted_at) VALUES (?, ?, ?, ?, ?, ?)`,
		nombre, tel, a, db.Fecha(ahora), db.Fecha(ahora), baja)
}

func (s *semilla) producto(nombre, tipo string, prov any, activo bool, costo int64) int64 {
	cols := `nombre, categoria_id, proveedor_id, tipo, costo_centavos, costo_real, precio_actualizado_en, activo, created_at, updated_at, deleted_at`
	a, baja := 1, any(nil)
	if !activo {
		a, baja = 0, db.Fecha(ahora)
	}
	switch tipo {
	case "PESABLE":
		return s.exec(`INSERT INTO producto (`+cols+`, plu, precio_kg_centavos) VALUES (?, ?, ?, 'PESABLE', ?, 1, ?, ?, ?, ?, ?, 101, 1200000)`,
			nombre, s.cat, prov, costo, db.Fecha(ahora), a, db.Fecha(ahora), db.Fecha(ahora), baja)
	case "PRECIO_LIBRE":
		return s.exec(`INSERT INTO producto (`+cols+`, codigo_generico, margen_estimado_pb) VALUES (?, ?, ?, 'PRECIO_LIBRE', ?, 1, ?, ?, ?, ?, ?, '07', 3000)`,
			nombre, s.cat, prov, costo, db.Fecha(ahora), a, db.Fecha(ahora), db.Fecha(ahora), baja)
	}
	return s.exec(`INSERT INTO producto (`+cols+`, precio_venta_centavos) VALUES (?, ?, ?, 'NORMAL', ?, 1, ?, ?, ?, ?, ?, 450000)`,
		nombre, s.cat, prov, costo, db.Fecha(ahora), a, db.Fecha(ahora), db.Fecha(ahora), baja)
}

// venta inserta una venta con un estado y una fecha, y devuelve su id.
func (s *semilla) venta(estado string, cuando time.Time) int64 {
	s.ticket++
	return s.exec(`INSERT INTO venta (numero_ticket, turno_id, usuario_id, dispositivo_id, fecha_hora, total_bruto_centavos,
		ajustes_centavos, total_final_centavos, estado, facturar_manual, created_at) VALUES (?, ?, ?, 1, ?, 0, 0, 0, ?, 0, ?)`,
		s.ticket, s.turno, s.usuario(), db.Fecha(cuando), estado, db.Fecha(cuando))
}

func (s *semilla) linea(venta, producto int64, tipo string, cantidad, pack, devuelto int64) {
	s.t.Helper()
	var rubro int64
	if err := s.b.Escritor().QueryRowContext(s.t.Context(), "SELECT rubro_id FROM categoria WHERE id = ?", s.cat).Scan(&rubro); err != nil {
		s.t.Fatal(err)
	}
	s.exec(`INSERT INTO item_venta (venta_id, producto_id, rubro_id, tipo, descripcion, cantidad_milesimas, unidades_por_pack,
		precio_unitario_centavos, importe_centavos, costo_unitario_centavos, costo_estimado, devuelto_milesimas, created_at)
		VALUES (?, ?, ?, ?, 'x', ?, ?, 100, 100, 0, 0, 0, ?)`, venta, producto, rubro, tipo, cantidad, pack, db.Fecha(ahora))
	if devuelto > 0 {
		s.exec("UPDATE item_venta SET devuelto_milesimas = ? WHERE id = (SELECT max(id) FROM item_venta)", devuelto)
	}
}

func (s *semilla) compra(prov, producto, pack int64, clave string) {
	c := s.exec(`INSERT INTO compra (proveedor_id, usuario_id, fecha, total_centavos, origen, clave_solicitud, created_at)
		VALUES (?, ?, '2026-11-20', 0, 'MANUAL', ?, ?)`, prov, s.usuario(), clave, db.Fecha(ahora))
	s.exec(`INSERT INTO compra_item (compra_id, producto_id, descripcion, cantidad_milesimas, unidades_por_pack, costo_unitario_centavos, created_at)
		VALUES (?, ?, 'x', 1000, ?, 100, ?)`, c, producto, pack, db.Fecha(ahora))
}

func (s *semilla) codigo(codigo string, producto, pack int64) {
	var precio any
	if pack > 1 {
		precio = nil
	}
	s.exec(`INSERT INTO codigo_barra (codigo, producto_id, unidades_por_pack, precio_pack_centavos, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?)`, codigo, producto, pack, precio, db.Fecha(ahora), db.Fecha(ahora))
}

// RF-18, RN-05, HU-14: ventas netas × pack, exclusiones, ventana, filtro, orden y pack sugerido.
func TestReposicionSQLite_RotacionYPacks(t *testing.T) {
	s, repo := nuevaSemilla(t)
	sur := s.proveedor("Distribuidora Sur", "011 15-1234-5678", true)
	baja := s.proveedor("Vieja", nil, false)
	yerba := s.producto("Yerba 1kg", "NORMAL", sur, true, 350000)
	azucar := s.producto("Azúcar 1kg", "NORMAL", nil, true, 80000)
	jamon := s.producto("Jamón cocido", "PESABLE", sur, true, 900000)
	libre := s.producto("Varios", "PRECIO_LIBRE", nil, true, 0)
	inactivo := s.producto("Discontinuado", "NORMAL", sur, false, 100)
	devuelto := s.producto("Devuelto entero", "NORMAL", baja, true, 100)
	fuera := s.producto("Fuera de ventana", "NORMAL", sur, true, 100)
	empate1 := s.producto("Bizcochos", "NORMAL", sur, true, 100)
	empate2 := s.producto("Alfajores", "NORMAL", sur, true, 100)
	// Packs: yerba tiene un solo pack > 1 en códigos (12); azúcar, la última compra (6) gana a sus dos códigos.
	s.codigo("7790387000013", yerba, 12)
	s.codigo("7790387000020", azucar, 6)
	s.codigo("7790387000037", azucar, 10)
	s.compra(sur, azucar, 1, "c1")
	s.compra(sur, azucar, 6, "c2") // la última compra (6) gana a los dos códigos (6 y 10, ambiguos)
	// Yerba: una compra vieja con pack 6 y la última con pack 1, que no cuenta: queda el único código (12).
	s.compra(sur, yerba, 6, "c3")
	s.compra(sur, yerba, 1, "c4")
	s.codigo("7790387000044", empate1, 6)
	s.codigo("7790387000051", empate1, 12)

	desde := time.Date(2026, 11, 24, 3, 0, 0, 0, time.UTC)
	hasta := time.Date(2026, 12, 1, 3, 0, 0, 0, time.UTC)
	dentro := time.Date(2026, 11, 29, 15, 0, 0, 0, time.UTC)

	v1 := s.venta("Confirmada", dentro)
	s.linea(v1, yerba, "PRODUCTO", 2000, 12, 0) // 2 packs de 12 = 24 unidades
	s.linea(v1, jamon, "PESABLE", 3000, 1, 500) // 2,5 kg netos
	s.linea(v1, libre, "GENERICO", 1000, 1, 0)
	s.linea(v1, inactivo, "PRODUCTO", 9000, 1, 0)
	s.linea(v1, empate1, "PRODUCTO", 5000, 1, 0)
	v2 := s.venta("DevueltaParcial", dentro.Add(time.Hour))
	s.linea(v2, azucar, "PRODUCTO", 15000, 1, 3000) // 12 netas
	s.linea(v2, devuelto, "PRODUCTO", 4000, 1, 4000)
	s.linea(v2, empate2, "PRODUCTO", 5000, 1, 0)
	for _, estado := range []string{"Anulada", "EnCurso", "Pausada", "Cancelada", "EsperandoPago"} {
		s.linea(s.venta(estado, dentro), yerba, "PRODUCTO", 99000, 1, 0)
	}
	s.linea(s.venta("Confirmada", desde.Add(-time.Second)), fuera, "PRODUCTO", 99000, 1, 0)
	s.linea(s.venta("Confirmada", hasta), fuera, "PRODUCTO", 99000, 1, 0)
	s.linea(s.venta("Confirmada", desde), azucar, "PRODUCTO", 1000, 1, 0) // el borde inicial entra: 13 netas
	v3 := s.venta("Confirmada", dentro.Add(2*time.Hour))
	s.linea(v3, yerba, "PRODUCTO", 1000, 12, 0) // otro ticket: 36 unidades en total

	filas, err := repo.ListarReposicion(t.Context(), s.b.Lector(), servicio.FiltroReposicion{Desde: desde, Hasta: hasta})
	if err != nil {
		t.Fatal(err)
	}
	type esperado struct {
		id      int64
		vendido int64
		tickets int64
		pack    int64
		prov    *int64
	}
	pSur := sur
	quiero := []esperado{
		{yerba, 36000, 2, 12, &pSur}, // 24 + 12
		{azucar, 13000, 2, 6, nil},
		{empate2, 5000, 1, 1, &pSur}, // empate por vendido y tickets: Alfajores antes que Bizcochos
		{empate1, 5000, 1, 1, &pSur}, // códigos 6 y 12 sin compra: ambiguo = 1
		{jamon, 2500, 1, 1, &pSur},
	}
	if len(filas) != len(quiero) {
		t.Fatalf("filas = %d; quiero %d: %+v", len(filas), len(quiero), filas)
	}
	for i, q := range quiero {
		f := filas[i]
		if f.ProductoID != q.id || int64(f.Vendido) != q.vendido || f.Tickets != q.tickets || f.UnidadesPorPack != q.pack {
			t.Errorf("fila %d = %+v; quiero %+v", i, f.ItemReposicion, q)
		}
		if (f.ProveedorID == nil) != (q.prov == nil) || (q.prov != nil && *f.ProveedorID != *q.prov) {
			t.Errorf("fila %d proveedor = %v", i, f.ProveedorID)
		}
	}
	if filas[0].UltimoCosto != dinero.Centavos(350000) || !filas[0].CostoReal || filas[0].RubroNombre == "" || filas[0].CategoriaNombre == "" {
		t.Errorf("datos del producto = %+v", filas[0])
	}
	if filas[0].ProveedorTelefono == nil || *filas[0].ProveedorTelefono != "011 15-1234-5678" || !filas[0].ProveedorActivo {
		t.Errorf("proveedor = %+v", filas[0])
	}
	// Filtro por proveedor: solo los de ese proveedor.
	filas, err = repo.ListarReposicion(t.Context(), s.b.Lector(), servicio.FiltroReposicion{Desde: desde, Hasta: hasta, ProveedorID: sur})
	if err != nil || len(filas) != 4 {
		t.Fatalf("filtro por proveedor: %d filas, %v", len(filas), err)
	}
	// Una ventana vacía no trae nada.
	filas, err = repo.ListarReposicion(t.Context(), s.b.Lector(), servicio.FiltroReposicion{Desde: hasta.Add(time.Hour), Hasta: hasta.Add(2 * time.Hour)})
	if err != nil || len(filas) != 0 {
		t.Errorf("ventana vacía: %d filas, %v", len(filas), err)
	}
}

func items(ids ...int64) []servicio.ItemPedidoNuevo {
	var out []servicio.ItemPedidoNuevo
	for _, id := range ids {
		sug := dinero.Milesimas(24000)
		out = append(out, servicio.ItemPedidoNuevo{ProductoID: id, Descripcion: "Producto", Cantidad: 36000, UnidadesPorPack: 1, Sugerida: &sug})
	}
	return out
}

// RF-90, RNF-14, CP-70: ciclo del borrador, envío atómico, inmutabilidad y filtros del historial.
func TestPedidosSQLite_CicloBorradorYEnviado(t *testing.T) {
	s, repo := nuevaSemilla(t)
	ctx, q := t.Context(), s.b.Escritor()
	sur := s.proveedor("Distribuidora Sur", "011 15-1234-5678", true)
	otro := s.proveedor("Otro", nil, true)
	yerba := s.producto("Yerba 1kg", "NORMAL", sur, true, 350000)
	azucar := s.producto("Azúcar 1kg", "NORMAL", sur, true, 80000)
	dueno := s.usuario()

	id, err := repo.InsertarPedido(ctx, q, sur, dueno, false, items(yerba, azucar), ahora)
	if err != nil {
		t.Fatal(err)
	}
	p, err := repo.LeerPedido(ctx, q, id)
	if err != nil {
		t.Fatal(err)
	}
	if p.Estado != dominio.PedidoBorrador || len(p.Items) != 2 || p.ProveedorNombre != "Distribuidora Sur" || p.UsuarioNombre != "Dueño" ||
		p.TextoEnviado != nil || p.EnviadoEn != nil || p.Items[0].ProductoID != yerba || p.Items[0].Tipo != dominio.TipoNormal ||
		p.Items[0].Sugerida == nil || *p.Items[0].Sugerida != 24000 || p.Items[0].UltimoCosto == nil || *p.Items[0].UltimoCosto != 350000 {
		t.Fatalf("pedido = %+v", p)
	}
	if _, err := repo.LeerPedido(ctx, q, 9999); !errors.Is(err, dominio.ErrNoExiste) {
		t.Errorf("pedido inexistente: %v", err)
	}

	// Reemplazo completo.
	manual := servicio.ItemPedidoNuevo{ProductoID: azucar, Descripcion: "Azúcar", Cantidad: 12000, UnidadesPorPack: 6}
	if ok, err := repo.ReemplazarBorrador(ctx, q, id, true, []servicio.ItemPedidoNuevo{manual}, ahora.Add(time.Minute)); err != nil || !ok {
		t.Fatalf("reemplazar: %v %v", ok, err)
	}
	p, _ = repo.LeerPedido(ctx, q, id)
	if len(p.Items) != 1 || !p.IncluyeCostos || p.Items[0].Sugerida != nil || p.Items[0].UnidadesPorPack != 6 {
		t.Fatalf("tras reemplazar = %+v", p)
	}

	// Otro borrador y filtros del historial (id DESC, desde_id exclusivo).
	id2, _ := repo.InsertarPedido(ctx, q, otro, dueno, false, items(yerba), ahora)
	rs, err := repo.ListarPedidos(ctx, q, servicio.FiltroPedidos{Limite: 100})
	if err != nil || len(rs) != 2 || rs[0].ID != id2 || rs[1].ID != id || rs[1].CantidadItems != 1 {
		t.Fatalf("historial = %+v %v", rs, err)
	}
	if rs, _ = repo.ListarPedidos(ctx, q, servicio.FiltroPedidos{Limite: 100, ProveedorID: sur}); len(rs) != 1 || rs[0].ID != id {
		t.Errorf("filtro proveedor = %+v", rs)
	}
	if rs, _ = repo.ListarPedidos(ctx, q, servicio.FiltroPedidos{Limite: 100, DesdeID: id2}); len(rs) != 1 || rs[0].ID != id {
		t.Errorf("desde_id = %+v", rs)
	}
	if rs, _ = repo.ListarPedidos(ctx, q, servicio.FiltroPedidos{Limite: 1}); len(rs) != 1 {
		t.Errorf("límite = %+v", rs)
	}
	if rs, _ = repo.ListarPedidos(ctx, q, servicio.FiltroPedidos{Limite: 100, Estado: dominio.PedidoEnviado}); len(rs) != 0 {
		t.Errorf("filtro estado = %+v", rs)
	}

	// Descartar el segundo (borra renglones y cabecera).
	if ok, err := repo.DescartarBorrador(ctx, q, id2); err != nil || !ok {
		t.Fatalf("descartar: %v %v", ok, err)
	}
	if _, err := repo.LeerPedido(ctx, q, id2); !errors.Is(err, dominio.ErrNoExiste) {
		t.Errorf("el descartado sigue: %v", err)
	}
	if _, err := repo.DescartarBorrador(ctx, q, 9999); !errors.Is(err, dominio.ErrNoExiste) {
		t.Errorf("descartar inexistente: %v", err)
	}

	// Envío: atómico, con texto, fecha y usuario; el segundo intento no lo repite.
	envio := ahora.Add(2 * time.Minute)
	if ok, err := repo.MarcarEnviado(ctx, q, id, dueno, false, "Pedido 30/11/2026\n- Azúcar x 12", servicio.DatosEnvio{Medio: "COPIADO"}, envio); err != nil || !ok {
		t.Fatalf("enviar: %v %v", ok, err)
	}
	if ok, err := repo.MarcarEnviado(ctx, q, id, dueno, false, "otro texto", servicio.DatosEnvio{Medio: "COPIADO"}, envio.Add(time.Hour)); err != nil || ok {
		t.Errorf("reenviar: %v %v", ok, err)
	}
	p, _ = repo.LeerPedido(ctx, q, id)
	if p.Estado != dominio.PedidoEnviado || p.TextoEnviado == nil || *p.TextoEnviado != "Pedido 30/11/2026\n- Azúcar x 12" ||
		p.EnviadoEn == nil || !p.EnviadoEn.Equal(envio) || p.IncluyeCostos || p.UsuarioID != dueno {
		t.Fatalf("enviado = %+v", p)
	}
	// Inmutable desde ENVIADO: no se reemplaza ni se descarta, y la base lo respalda.
	if ok, err := repo.ReemplazarBorrador(ctx, q, id, false, items(yerba), ahora); err != nil || ok {
		t.Errorf("reemplazar un enviado: %v %v", ok, err)
	}
	if ok, err := repo.DescartarBorrador(ctx, q, id); err != nil || ok {
		t.Errorf("descartar un enviado: %v %v", ok, err)
	}
	if _, err := q.ExecContext(ctx, "DELETE FROM pedido_proveedor_item WHERE pedido_id = ?", id); err == nil {
		t.Error("la base dejó borrar un renglón enviado")
	}
	if rs, _ = repo.ListarPedidos(ctx, q, servicio.FiltroPedidos{Limite: 100, Estado: dominio.PedidoEnviado}); len(rs) != 1 || rs[0].EnviadoEn == nil {
		t.Errorf("enviados = %+v", rs)
	}
}

// RF-18: cada proveedor mira desde su propia fecha; los demás y los sin proveedor, desde la común.
func TestReposicionSQLite_DesdeDeCadaProveedor(t *testing.T) {
	s, repo := nuevaSemilla(t)
	sur, norte, otro := s.proveedor("Sur", nil, true), s.proveedor("Norte", nil, true), s.proveedor("Otro", nil, true)
	hasta := time.Date(2026, 12, 1, 3, 0, 0, 0, time.UTC)
	hace := func(dias int) time.Time { return hasta.AddDate(0, 0, -dias) }
	ids := map[string]int64{"sur": s.producto("Yerba", "NORMAL", sur, true, 100), "norte": s.producto("Fideos", "NORMAL", norte, true, 100),
		"otro": s.producto("Sal", "NORMAL", otro, true, 100), "sin": s.producto("Pan", "NORMAL", nil, true, 100)}
	for _, dias := range []int{1, 5, 20} { // 1 u. ayer, 1 hace cinco días y 1 hace veinte, de cada uno
		v := s.venta("Confirmada", hace(dias).Add(time.Hour))
		for _, id := range ids {
			s.linea(v, id, "PRODUCTO", 1000, 1, 0)
		}
	}
	filas, err := repo.ListarReposicion(t.Context(), s.b.Lector(), servicio.FiltroReposicion{Desde: hace(7), Hasta: hasta,
		DesdeDe: map[int64]time.Time{sur: hace(30), norte: hace(2)}, Anotados: []int64{ids["norte"]}})
	if err != nil {
		t.Fatal(err)
	}
	vendido := map[int64]int64{}
	for _, f := range filas {
		vendido[f.ProductoID] = int64(f.Vendido)
	}
	for quien, quiero := range map[string]int64{"sur": 3000, "norte": 1000, "otro": 2000, "sin": 2000} {
		if vendido[ids[quien]] != quiero {
			t.Errorf("%s = %d; quiero %d", quien, vendido[ids[quien]], quiero)
		}
	}
	if len(filas) != 4 {
		t.Errorf("filas = %d; quiero 4", len(filas))
	}
}
