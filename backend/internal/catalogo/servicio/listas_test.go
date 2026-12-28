// RF-17, RN-17, 7.2 (T-PC6-01): cargas de listas de corredores (cotizaciones históricas) y su
// comparación. SQLite en t.TempDir(). Una cotización nunca toca el costo real del producto.
package servicio_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/catalogo/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

func itemLista(producto int64, cod string, pack int64, precio int64) servicio.ItemListaNuevo {
	return servicio.ItemListaNuevo{ProductoID: producto, CodigoProveedor: cod, Descripcion: "Descripción " + cod,
		UnidadesPorPack: pack, PrecioCostoCentavos: dinero.Centavos(precio), ConfianzaPB: 9500}
}

func pedidoLista(clave, token string, prov int64, vigencia string, items ...servicio.ItemListaNuevo) servicio.PedidoLista {
	return servicio.PedidoLista{ClaveSolicitud: clave, ListaToken: token, ProveedorID: prov, VigenciaDesde: vigencia, Items: items}
}

func (e *entorno) cargar(p servicio.PedidoLista) dominio.CargaLista {
	e.t.Helper()
	c, nueva, err := e.svc.GuardarListaProveedor(conCaja(e.t), p)
	if err != nil || !nueva {
		e.t.Fatalf("GuardarListaProveedor = nueva %v, err %v", nueva, err)
	}
	return c
}

func (e *entorno) rechaza(p servicio.PedidoLista, mensaje string) {
	e.t.Helper()
	_, _, err := e.svc.GuardarListaProveedor(conCaja(e.t), p)
	var de *dominio.Error
	if !errors.As(err, &de) || de.Codigo != dominio.CodigoDatosInvalidos || (mensaje != "" && de.Mensaje != mensaje) {
		e.t.Errorf("GuardarListaProveedor = %v; quiero datos_invalidos %q", err, mensaje)
	}
	if n := e.contar("SELECT count(*) FROM lista_proveedor_carga"); n != 0 {
		e.t.Errorf("el rechazo dejó %d cargas", n)
	}
}

func TestCatalogoListas_HistorialYComparacion(t *testing.T) {
	e := nuevoEntorno(t, true)
	norte, sur := e.proveedor("Corredor Norte"), e.proveedor("Corredor Sur")
	yerba := e.yerbaConCosto() // costo real $3.000,00 = 300000
	jamon := e.crear(e.jamon())
	costoAntes := e.producto(yerba.ID).CostoCentavos
	historial, auditoria := e.contar("SELECT count(*) FROM historial_precio"), e.contar("SELECT count(*) FROM log_auditoria")

	t.Run("guarda la carga, normaliza por pack y no toca costos ni auditoría", func(t *testing.T) {
		c := e.cargar(pedidoLista("c-1", "tok-1", norte, "2026-11-30", itemLista(yerba.ID, "Y1", 12, 3_840_000), itemLista(jamon.ID, "J1", 1, 1_100_000)))
		if c.ID == 0 || c.ProveedorNombre != "Corredor Norte" || c.ItemsGuardados != 2 || len(c.Items) != 2 || c.VigenciaDesde != "2026-11-30" || c.ListaToken != "tok-1" {
			t.Fatalf("carga = %+v", c)
		}
		if c.Items[0].ProductoID != yerba.ID || c.Items[0].CostoUnitarioCentavos != 320_000 || c.Items[0].ProductoNombre != yerba.Nombre {
			t.Errorf("ítem 0 = %+v", c.Items[0])
		}
		if got := e.producto(yerba.ID).CostoCentavos; got != costoAntes {
			t.Errorf("costo de la yerba = %d; quiero %d: una cotización no es un costo real", got, costoAntes)
		}
		if n := e.contar("SELECT count(*) FROM historial_precio"); n != historial {
			t.Errorf("historial_precio %d → %d", historial, n)
		}
		if n := e.contar("SELECT count(*) FROM log_auditoria"); n != auditoria {
			t.Errorf("log_auditoria %d → %d", auditoria, n)
		}
		if n := e.contar("SELECT count(*) FROM lista_proveedor_item"); n != 2 {
			t.Errorf("ítems = %d; quiero 2", n)
		}
	})

	t.Run("idempotente: misma clave y mismos datos devuelve la carga original", func(t *testing.T) {
		p := pedidoLista("c-1", "tok-1", norte, "2026-11-30", itemLista(jamon.ID, "J1", 1, 1_100_000), itemLista(yerba.ID, "Y1", 12, 3_840_000)) // otro orden
		c, nueva, err := e.svc.GuardarListaProveedor(conCaja(t), p)
		if err != nil || nueva || c.ListaToken != "tok-1" || len(c.Items) != 2 {
			t.Fatalf("= %+v, nueva %v, %v", c, nueva, err)
		}
		if n := e.contar("SELECT count(*) FROM lista_proveedor_carga"); n != 1 {
			t.Errorf("cargas = %d; quiero 1", n)
		}
	})

	t.Run("misma clave con otros datos: clave_repetida", func(t *testing.T) {
		p := pedidoLista("c-1", "tok-1", norte, "2026-11-30", itemLista(yerba.ID, "Y1", 12, 3_900_000))
		_, _, err := e.svc.GuardarListaProveedor(conCaja(t), p)
		if !errors.Is(err, dominio.ErrClaveRepetida) {
			t.Errorf("error = %v; quiero clave_repetida", err)
		}
	})

	t.Run("misma lista con otra clave: lista_ya_cargada", func(t *testing.T) {
		p := pedidoLista("c-otra", "tok-1", norte, "2026-11-30", itemLista(yerba.ID, "Y1", 12, 3_840_000))
		_, _, err := e.svc.GuardarListaProveedor(conCaja(t), p)
		if !errors.Is(err, dominio.ErrListaYaCargada) {
			t.Errorf("error = %v; quiero lista_ya_cargada", err)
		}
		if n := e.contar("SELECT count(*) FROM lista_proveedor_carga"); n != 1 {
			t.Errorf("cargas = %d; quiero 1", n)
		}
	})

	t.Run("compara por costo unitario con un segundo proveedor", func(t *testing.T) {
		// Sur: 6 u a 2.100,00 = 350,00 c/u (más caro que Norte, 320,00).
		e.cargar(pedidoLista("c-2", "tok-2", sur, "2026-11-30", itemLista(yerba.ID, "S9", 6, 2_100_000)))
		cs, err := e.svc.CompararListas(t.Context(), servicio.FiltroComparacion{ProductoID: yerba.ID})
		if err != nil || len(cs) != 1 {
			t.Fatalf("= %v, %v", cs, err)
		}
		c := cs[0]
		if c.ProductoID != yerba.ID || c.CostoActualCentavos != 300000 || c.CantidadProveedores != 2 ||
			c.MejorProveedorID != norte || c.MejorCostoUnitarioCentavos != 320_000 || c.DiferenciaMaxCentavos != 30_000 ||
			c.DiferenciaMaxPB == nil || *c.DiferenciaMaxPB != 937 {
			t.Errorf("comparación = %+v", c)
		}
		if len(c.Cotizaciones) != 2 || c.Cotizaciones[0].ProveedorNombre != "Corredor Norte" || !c.Cotizaciones[0].EsMejor || c.Cotizaciones[0].VigenciaDesde != "2026-11-30" {
			t.Errorf("cotizaciones = %+v", c.Cotizaciones)
		}
	})

	t.Run("la última por vigencia_desde gana, aunque se cargue antes", func(t *testing.T) {
		// Norte baja a 1.200 c/u el 2026-11-30 (misma fecha, id mayor); una lista vieja cargada después no pisa.
		e.cargar(pedidoLista("c-3", "tok-3", norte, "2026-11-30", itemLista(yerba.ID, "Y1", 12, 3_000_000))) // 250,00 c/u
		e.cargar(pedidoLista("c-4", "tok-4", norte, "2026-11-01", itemLista(yerba.ID, "Y1", 12, 600_000)))   // 50,00 c/u, vieja
		cs, err := e.svc.CompararListas(t.Context(), servicio.FiltroComparacion{ProductoID: yerba.ID})
		if err != nil || len(cs) != 1 {
			t.Fatal(cs, err)
		}
		if cs[0].MejorProveedorID != norte || cs[0].MejorCostoUnitarioCentavos != 250_000 || cs[0].CantidadProveedores != 2 {
			t.Errorf("comparación = %+v", cs[0])
		}
		if n := e.contar("SELECT count(*) FROM lista_proveedor_item WHERE producto_id = ?", yerba.ID); n != 4 {
			t.Errorf("el historial tiene %d cotizaciones de la yerba; quiero 4 (no se pisa nada)", n)
		}
	})

	t.Run("filtros por producto y por texto, ordenados por nombre", func(t *testing.T) {
		todos, err := e.svc.CompararListas(t.Context(), servicio.FiltroComparacion{})
		if err != nil || len(todos) != 2 || todos[0].ProductoNombre > todos[1].ProductoNombre {
			t.Fatalf("todos = %+v, %v", todos, err)
		}
		uno, err := e.svc.CompararListas(t.Context(), servicio.FiltroComparacion{Texto: "jamón"})
		if err != nil || len(uno) != 1 || uno[0].ProductoID != jamon.ID || uno[0].CantidadProveedores != 1 || uno[0].DiferenciaMaxPB != nil {
			t.Errorf("q=jamón = %+v, %v", uno, err)
		}
		ninguno, err := e.svc.CompararListas(t.Context(), servicio.FiltroComparacion{Texto: "100%"})
		if err != nil || len(ninguno) != 0 {
			t.Errorf("q con comodín = %+v, %v", ninguno, err)
		}
	})

	t.Run("solo proveedores y productos activos", func(t *testing.T) {
		if err := e.svc.BajaProveedor(conCaja(t), sur); err != nil {
			t.Fatal(err)
		}
		cs, _ := e.svc.CompararListas(t.Context(), servicio.FiltroComparacion{ProductoID: yerba.ID})
		if len(cs) != 1 || cs[0].CantidadProveedores != 1 || cs[0].Cotizaciones[0].ProveedorID != norte {
			t.Errorf("con Sur de baja = %+v", cs)
		}
		if err := e.svc.BajaProducto(conCaja(t), jamon.ID); err != nil {
			t.Fatal(err)
		}
		cs, _ = e.svc.CompararListas(t.Context(), servicio.FiltroComparacion{})
		if len(cs) != 1 || cs[0].ProductoID != yerba.ID {
			t.Errorf("con el jamón de baja = %+v", cs)
		}
	})
}

func TestCatalogoListas_Validaciones(t *testing.T) {
	e := nuevoEntorno(t, true)
	prov := e.proveedor("Corredor Norte")
	yerba := e.yerbaConCosto()
	jamon := e.crear(e.jamon())
	bien := itemLista(yerba.ID, "Y1", 12, 3_840_000)
	hoy := "2026-11-30"

	e.rechaza(pedidoLista("", "t", prov, hoy, bien), "Falta la clave de la solicitud.")
	e.rechaza(pedidoLista("c", "", prov, hoy, bien), "Esa lista no existe. Subila de nuevo.")
	e.rechaza(pedidoLista("c", "t", prov, "", bien), "Elegí una fecha de vigencia válida.")
	e.rechaza(pedidoLista("c", "t", prov, "30/11/2026", bien), "Elegí una fecha de vigencia válida.")
	e.rechaza(pedidoLista("c", "t", prov, "2026-12-01", bien), "Elegí una fecha de vigencia válida.") // futura
	e.rechaza(pedidoLista("c", "t", prov, hoy), "Confirmá al menos un producto de la lista.")
	e.rechaza(pedidoLista("c", "t", prov, hoy, bien, itemLista(yerba.ID, "Y2", 6, 100_000)), "Ese producto está dos veces en la lista. Elegí una sola cotización.")
	e.rechaza(pedidoLista("c", "t", prov, hoy, itemLista(9999, "X", 1, 100)), "Ese producto no existe.")
	e.rechaza(pedidoLista("c", "t", prov, hoy, itemLista(e.generico("02"), "X", 1, 100)), "Los genéricos no se cargan en listas de proveedores.")
	e.rechaza(pedidoLista("c", "t", prov, hoy, itemLista(yerba.ID, "Y1", 0, 100)), "El pack tiene que ser de 1 a 9999 unidades.")
	e.rechaza(pedidoLista("c", "t", prov, hoy, itemLista(yerba.ID, "Y1", 10000, 100)), "El pack tiene que ser de 1 a 9999 unidades.")
	e.rechaza(pedidoLista("c", "t", prov, hoy, itemLista(jamon.ID, "J1", 2, 100000)), "Los pesables se cotizan por kilo, no por pack.")
	e.rechaza(pedidoLista("c", "t", prov, hoy, itemLista(yerba.ID, "Y1", 1, 0)), "El costo tiene que ser mayor que cero.")
	e.rechaza(pedidoLista("c", "t", prov, hoy, itemLista(yerba.ID, "Y1", 1, int64(dinero.MaxImporteCentavos)+1)), "El costo es demasiado grande.")
	// Costo por unidad menor a un centavo (3 centavos entre 12 unidades).
	e.rechaza(pedidoLista("c", "t", prov, hoy, itemLista(yerba.ID, "Y1", 12, 3)), "El costo por unidad queda en menos de un centavo. Revisá el pack.")
	conf := bien
	conf.ConfianzaPB = 10001
	e.rechaza(pedidoLista("c", "t", prov, hoy, conf), "La confianza no es válida.")
	e.rechaza(pedidoLista("c", "t", 0, hoy, bien), "Elegí el proveedor.")
	e.rechaza(pedidoLista("c", "t", 9999, hoy, bien), "Ese proveedor no existe.")
	var muchos []servicio.ItemListaNuevo
	for i := 0; i < dominio.MaxItemsCarga+1; i++ {
		muchos = append(muchos, bien)
	}
	e.rechaza(pedidoLista("c", "t", prov, hoy, muchos...), "Son demasiados productos para guardar juntos.")

	t.Run("proveedor de baja", func(t *testing.T) {
		if err := e.svc.BajaProveedor(conCaja(t), prov); err != nil {
			t.Fatal(err)
		}
		_, _, err := e.svc.GuardarListaProveedor(conCaja(t), pedidoLista("c", "t", prov, hoy, bien))
		if !errors.Is(err, dominio.ErrProveedorDeBaja) {
			t.Errorf("error = %v; quiero padre_inactivo", err)
		}
	})
	t.Run("producto de baja", func(t *testing.T) {
		otro := e.proveedor("Otro")
		if err := e.svc.BajaProducto(conCaja(t), yerba.ID); err != nil {
			t.Fatal(err)
		}
		e.rechaza(pedidoLista("c", "t", otro, hoy, bien), "Ese producto está dado de baja.")
	})
}

// RF-17, revisión F4 ronda 1 (punto 1): el hash de la solicitud cubre todos los campos. Con la misma
// clave, cambiar UNO solo es clave_repetida; el mismo cuerpo con los ítems en otro orden devuelve la original.
func TestCatalogoListas_HashCubreCadaCampo(t *testing.T) {
	e := nuevoEntorno(t, true)
	norte, sur := e.proveedor("Corredor Norte"), e.proveedor("Corredor Sur")
	yerba := e.yerbaConCosto()
	jamon := e.crear(e.jamon())
	base := func() servicio.PedidoLista {
		return pedidoLista("c-h", "tok-h", norte, "2026-11-30", itemLista(yerba.ID, "Y1", 12, 3_840_000), itemLista(jamon.ID, "J1", 1, 1_100_000))
	}
	original := e.cargar(base())
	casos := map[string]func(p *servicio.PedidoLista){
		"proveedor":     func(p *servicio.PedidoLista) { p.ProveedorID = sur },
		"token":         func(p *servicio.PedidoLista) { p.ListaToken = "tok-otro" },
		"vigencia":      func(p *servicio.PedidoLista) { p.VigenciaDesde = "2026-11-29" },
		"producto":      func(p *servicio.PedidoLista) { p.Items[0].ProductoID = jamon.ID },
		"código":        func(p *servicio.PedidoLista) { p.Items[0].CodigoProveedor = "Y2" },
		"descripción":   func(p *servicio.PedidoLista) { p.Items[0].Descripcion = "Otra" },
		"pack":          func(p *servicio.PedidoLista) { p.Items[0].UnidadesPorPack = 6 },
		"precio":        func(p *servicio.PedidoLista) { p.Items[0].PrecioCostoCentavos++ },
		"confianza":     func(p *servicio.PedidoLista) { p.Items[0].ConfianzaPB = 9400 },
		"ítem de menos": func(p *servicio.PedidoLista) { p.Items = p.Items[:1] },
	}
	for nombre, cambiar := range casos {
		t.Run(nombre, func(t *testing.T) {
			p := base()
			cambiar(&p)
			if _, _, err := e.svc.GuardarListaProveedor(conCaja(t), p); !errors.Is(err, dominio.ErrClaveRepetida) {
				t.Errorf("cambiar %s: err = %v; quiero ErrClaveRepetida", nombre, err)
			}
		})
	}
	t.Run("otro orden de ítems devuelve la carga original", func(t *testing.T) {
		p := base()
		p.Items[0], p.Items[1] = p.Items[1], p.Items[0]
		c, nueva, err := e.svc.GuardarListaProveedor(conCaja(t), p)
		if err != nil || nueva || c.ID != original.ID {
			t.Errorf("= id %d nueva %v err %v; quiero la original %d", c.ID, nueva, err, original.ID)
		}
	})
	if n := e.contar("SELECT count(*) FROM lista_proveedor_carga"); n != 1 {
		t.Errorf("cargas = %d; quiero 1", n)
	}
}

// RF-17, revisión F4 ronda 1 (punto 2): la comparación se corta en 500 productos y avisa con hayMas.
func TestCatalogoListas_ComparacionTopeHayMas(t *testing.T) {
	e := nuevoEntorno(t, true)
	norte := e.proveedor("Corredor Norte")
	cat := e.categoria("Almacén", "General")
	sembrar := func(n int) {
		t.Helper()
		err := e.base.EnTransaccion(t.Context(), func(tx db.Ejecutor) error {
			const ts = "2026-12-01T12:00:00.000Z"
			if _, err := tx.ExecContext(t.Context(), `INSERT INTO lista_proveedor_carga (lista_token, clave_solicitud, hash_solicitud,
				proveedor_id, usuario_id, dispositivo_id, vigencia_desde, items_guardados, created_at)
				VALUES ('t', 'c', ?, ?, ?, 1, '2026-11-30', 1, ?)`, strings.Repeat("a", 64), norte, e.dueno, ts); err != nil {
				return err
			}
			for i := 1; i <= n; i++ {
				r, err := tx.ExecContext(t.Context(), `INSERT INTO producto (nombre, categoria_id, tipo, precio_venta_centavos,
					precio_actualizado_en, created_at, updated_at) VALUES (?, ?, 'NORMAL', 100, ?, ?, ?)`,
					fmt.Sprintf("Producto %04d", i), cat, ts, ts, ts)
				if err != nil {
					return err
				}
				id, _ := r.LastInsertId()
				if _, err := tx.ExecContext(t.Context(), `INSERT INTO lista_proveedor_item (carga_id, proveedor_id, producto_id,
					descripcion, precio_costo_centavos, vigencia_desde, confianza_pb, created_at)
					VALUES (1, ?, ?, 'x', 1000, '2026-11-30', 9000, ?)`, norte, id, ts); err != nil {
					return err
				}
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	sembrar(500)
	res, mas, err := e.svc.CompararListasPagina(t.Context(), servicio.FiltroComparacion{})
	if err != nil || len(res) != 500 || mas {
		t.Fatalf("500 productos = %d, hayMas %v, err %v; quiero 500 y false", len(res), mas, err)
	}
	e.insertarProductoConCotizacion(norte, cat)
	res, mas, err = e.svc.CompararListasPagina(t.Context(), servicio.FiltroComparacion{})
	if err != nil || len(res) != 500 || !mas {
		t.Fatalf("501 productos = %d, hayMas %v, err %v; quiero 500 y true", len(res), mas, err)
	}
	if res[0].ProductoNombre != "Producto 0001" {
		t.Errorf("primero = %q; quiero el primero por nombre", res[0].ProductoNombre)
	}
	// Un lote de ids acota la consulta.
	lote, mas, err := e.svc.CompararListasPagina(t.Context(), servicio.FiltroComparacion{ProductoIDs: []int64{res[0].ProductoID, res[1].ProductoID}})
	if err != nil || len(lote) != 2 || mas {
		t.Errorf("lote = %d, hayMas %v, err %v; quiero 2 y false", len(lote), mas, err)
	}
}

func (e *entorno) insertarProductoConCotizacion(proveedor, cat int64) {
	e.t.Helper()
	const ts = "2026-12-01T12:00:00.000Z"
	err := e.base.EnTransaccion(e.t.Context(), func(tx db.Ejecutor) error {
		r, err := tx.ExecContext(e.t.Context(), `INSERT INTO producto (nombre, categoria_id, tipo, precio_venta_centavos,
			precio_actualizado_en, created_at, updated_at) VALUES ('Producto 9999', ?, 'NORMAL', 100, ?, ?, ?)`, cat, ts, ts, ts)
		if err != nil {
			return err
		}
		id, _ := r.LastInsertId()
		_, err = tx.ExecContext(e.t.Context(), `INSERT INTO lista_proveedor_item (carga_id, proveedor_id, producto_id,
			descripcion, precio_costo_centavos, vigencia_desde, confianza_pb, created_at)
			VALUES (1, ?, ?, 'x', 1000, '2026-11-30', 9000, ?)`, proveedor, id, ts)
		return err
	})
	if err != nil {
		e.t.Fatal(err)
	}
}

// RF-17, RN-17 (T-NUE-37): una lista sin IVA se compara con los impuestos del proveedor; sin aclarar, queda
// estimada.
func TestCompararCotizaciones_IVA(t *testing.T) {
	si, no := true, false
	imp := dominio.PreferenciaImpuestos{IVAPB: dominio.IVAGeneralPB}
	c, err := dominio.CompararCotizaciones([]dominio.CotizacionLista{
		{ID: 1, ProveedorID: 1, UnidadesPorPack: 1, PrecioCostoCentavos: 100_00, VigenciaDesde: "2026-12-01", Impuestos: imp, PreciosConIVA: &no},
		{ID: 2, ProveedorID: 2, UnidadesPorPack: 1, PrecioCostoCentavos: 110_00, VigenciaDesde: "2026-12-01", Impuestos: imp, PreciosConIVA: &si},
		{ID: 3, ProveedorID: 3, UnidadesPorPack: 1, PrecioCostoCentavos: 115_00, VigenciaDesde: "2026-12-01", Impuestos: imp},
	})
	if err != nil {
		t.Fatal(err)
	}
	// 110 con IVA < 115 sin aclarar < 121 (100 + 21 %).
	got := c.Cotizaciones
	if got[0].ProveedorID != 2 || got[0].Estimado || got[1].ProveedorID != 3 || !got[1].Estimado || got[2].CostoUnitarioCentavos != 121_00 {
		t.Errorf("comparación = %+v", got)
	}
}
