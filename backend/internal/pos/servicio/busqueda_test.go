// Búsqueda (A, M, B) y consultor de precios (V) en el servicio de caja:
// RF-01 (búsqueda por nombre/código), RF-20 (la búsqueda exige turno),
// RF-30 (V muestra el precio sin sumar al ticket y anda sin turno), RN-20
// (V resuelve 01–09, 100–399, CODIGO_BARRA y referencia; el lector solo
// CODIGO_BARRA), RF-34 (pack), RF-63 (pesable con $/kg), RN-21 (V no
// audita), RNF-03, RNF-12. Integración con SQLite temporal, reloj falso y
// catálogo/contabilidad reales. Plan T-PC1-13 ("API", "Plan de pruebas";
// huecos 13 a 18 del análisis). T-PC1-13.
//
// Contrato que asumen estas pruebas:
//
//	backend/internal/pos/dominio/busqueda.go (pos no importa catalogo):
//		type TipoBusqueda string
//		const (
//			BusquedaArticulo   TipoBusqueda = "articulo"
//			BusquedaNombre     TipoBusqueda = "nombre"
//			BusquedaReferencia TipoBusqueda = "referencia"
//		)
//		type FiltroBusqueda struct {
//			Tipo  TipoBusqueda
//			Texto string
//		}
//		type FilaBusqueda struct {
//			ProductoID          int64
//			Nombre              string
//			Marca               *string
//			Tipo                string // NORMAL | PRECIO_LIBRE | PESABLE
//			PrecioVentaCentavos *dinero.Centavos
//			PrecioKgCentavos    *dinero.Centavos
//			CodigoGenerico      *string
//			PLU                 *int64
//			Referencia          *string
//			Codigo              *string
//			CodigoExacto        bool
//			UnidadesPorPack     int64
//			PrecioPackCentavos  *dinero.Centavos
//			RubroNombre         string
//			CategoriaNombre     string
//		}
//		type ResultadoBusqueda struct {
//			Filas  []FilaBusqueda // nunca nil
//			HayMas bool
//		}
//
//	backend/internal/pos/servicio:
//		Catalogo suma:
//			BuscarProductos(ctx context.Context, q db.Ejecutor, f dominio.FiltroBusqueda) (dominio.ResultadoBusqueda, error)
//		// Exige turno ABIERTO (dominio.ErrSinTurno). Errores del catálogo
//		// traducidos a *dominio.Error (datos_invalidos). No escribe.
//		func (s *Servicio) BuscarProductos(ctx context.Context, f dominio.FiltroBusqueda) (dominio.ResultadoBusqueda, error)
//		// Sin turno. RN-20 con dominio.ClasificarCodigo(codigo, origen):
//		// teclado 01–09 → genérico (GenericoNoCargado), 100–399 → PLU
//		// (PLUNoCargado; un pesable sin precio se devuelve igual, con
//		// PrecioKgCentavos nil o 0: la pantalla dice «Sin precio por kilo»),
//		// resto → CODIGO_BARRA (con UnidadesPorPack/PrecioPackCentavos del
//		// código) y después referencia; lector → solo CODIGO_BARRA. Nada
//		// encontrado o dado de baja → dominio.ErrCodigoInexistente. Código mal
//		// formado u origen inválido → datos_invalidos. No escribe nada (ni
//		// venta, ni ítems, ni outbox, ni auditoría).
//		func (s *Servicio) ConsultarPrecio(ctx context.Context, codigo string, origen dominio.OrigenCodigo) (dominio.ProductoTicket, error)
//
//	backend/internal/pos/adaptadores/falso:
//		func (c *Catalogo) FijarBusqueda(r dominio.ResultadoBusqueda) // lo que devuelve BuscarProductos
//		// FallarCon(err) también aplica a BuscarProductos.
package servicio_test

import (
	"errors"
	"slices"
	"testing"

	catdominio "pos/backend/internal/catalogo/dominio"
	posfalso "pos/backend/internal/pos/adaptadores/falso"
	possqlite "pos/backend/internal/pos/adaptadores/sqlite"
	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/pos/servicio"
)

func quiereCodigoPos(t *testing.T, caso string, err error, cod string) {
	t.Helper()
	if err == nil {
		t.Errorf("%s: err = nil; quiero %s", caso, cod)
		return
	}
	if de, ok := errors.AsType[*dominio.Error](err); !ok || de.Codigo != cod {
		t.Errorf("%s: err = %v; quiero código %s", caso, err, cod)
	}
}

func nombresFilas(fs []dominio.FilaBusqueda) []string {
	out := make([]string, 0, len(fs))
	for _, f := range fs {
		out = append(out, f.Nombre)
	}
	return out
}

// RF-20 RF-01: la búsqueda exige turno abierto; con turno devuelve filas
// del catálogo real (sin bajas), con marca, $/kg y el pack exacto.
func TestBuscarProductos_SinTurnoYConTurno_RF01(t *testing.T) {
	e := nuevoEntorno(t, true)
	yerba := e.sembrarNormal("Yerba Mate 1 kg", ptr("9101"), 450_000, 300_000, "7793704000928")
	baja := e.sembrarNormal("Yerba Vieja", ptr("9104"), 100_000, 50_000)
	if err := e.cat.BajaProducto(conCaja(t), baja.ID); err != nil {
		t.Fatal(err)
	}

	f := dominio.FiltroBusqueda{Tipo: dominio.BusquedaNombre, Texto: "yerba"}
	// T-NUE-93: sin turno también busca (solo lectura).
	if r, err := e.pos.BuscarProductos(conCaja(t), f); err != nil || len(r.Filas) != 1 {
		t.Fatalf("sin turno = %+v, %v; quiero la Yerba", r.Filas, err)
	}

	e.abrirTurno()
	catFiam := e.categoriaPorNombre("Fiambrería", "Fiambrería")
	jamon := e.sembrarPesable("Jamón cocido", 101, 1_200_000, 750_000, catFiam)
	cerveza := e.sembrarNormal("Cerveza lata 473", nil, 100_000, 60_000)
	if _, err := e.cat.AgregarCodigo(conCaja(t), cerveza.ID, "7792799000028", catdominio.DatosCodigoBarra{
		UnidadesPorPack: 6, PrecioPackCentavos: cent(500_000),
	}); err != nil {
		t.Fatal(err)
	}

	r, err := e.pos.BuscarProductos(conCaja(t), f)
	if err != nil {
		t.Fatalf("BuscarProductos(yerba): %v", err)
	}
	if r.Filas == nil || len(r.Filas) != 1 || r.HayMas {
		t.Fatalf("yerba = %q hayMas=%v; quiero solo «Yerba Mate 1 kg»", nombresFilas(r.Filas), r.HayMas)
	}
	y := r.Filas[0]
	if y.ProductoID != yerba.ID || y.Tipo != "NORMAL" || y.PrecioVentaCentavos == nil || *y.PrecioVentaCentavos != 450_000 ||
		y.Referencia == nil || *y.Referencia != "9101" || y.Codigo == nil || *y.Codigo != "7793704000928" ||
		y.CodigoExacto || y.UnidadesPorPack != 1 || y.RubroNombre != "Almacén" {
		t.Errorf("fila yerba = %+v", y)
	}

	r, err = e.pos.BuscarProductos(conCaja(t), dominio.FiltroBusqueda{Tipo: dominio.BusquedaNombre, Texto: "JAMON"})
	if err != nil || len(r.Filas) != 1 {
		t.Fatalf("JAMON = %+v, %v", r, err)
	}
	if j := r.Filas[0]; j.ProductoID != jamon.ID || j.Tipo != "PESABLE" || j.PLU == nil || *j.PLU != 101 ||
		j.PrecioKgCentavos == nil || *j.PrecioKgCentavos != 1_200_000 || j.RubroNombre != "Fiambrería" {
		t.Errorf("fila jamón = %+v", j)
	}

	r, err = e.pos.BuscarProductos(conCaja(t), dominio.FiltroBusqueda{Tipo: dominio.BusquedaArticulo, Texto: "7792799000028"})
	if err != nil || len(r.Filas) != 1 {
		t.Fatalf("A pack = %+v, %v", r, err)
	}
	if p := r.Filas[0]; p.ProductoID != cerveza.ID || !p.CodigoExacto || p.UnidadesPorPack != 6 ||
		p.PrecioPackCentavos == nil || *p.PrecioPackCentavos != 500_000 || p.Codigo == nil || *p.Codigo != "7792799000028" {
		t.Errorf("fila pack = %+v", p)
	}

	r, err = e.pos.BuscarProductos(conCaja(t), dominio.FiltroBusqueda{Tipo: dominio.BusquedaReferencia, Texto: "910"})
	if err != nil || !slices.Equal(nombresFilas(r.Filas), []string{"Yerba Mate 1 kg"}) {
		t.Errorf("B 910 = %q, %v; quiero solo la yerba activa", nombresFilas(r.Filas), err)
	}

	for _, malo := range []dominio.FiltroBusqueda{
		{Tipo: dominio.BusquedaNombre, Texto: ""},
		{Tipo: "stock", Texto: "yerba"},
	} {
		_, err := e.pos.BuscarProductos(conCaja(t), malo)
		quiereCodigoPos(t, "filtro "+string(malo.Tipo)+" "+malo.Texto, err, dominio.CodigoDatosInvalidos)
	}

	if n := e.contar("SELECT count(*) FROM venta"); n != 0 {
		t.Errorf("la búsqueda creó %d ventas; quiero 0", n)
	}
}

// RF-30 RN-20 RF-34 RF-63 (huecos 13 a 16): V sin turno resuelve genérico,
// PLU (también sin precio), código de barras con pack, referencia solo por
// teclado; inexistente, baja y mal formado.
func TestConsultarPrecio_RN20_RF30(t *testing.T) {
	e := nuevoEntorno(t, true)
	// Sin abrir turno: V anda igual (hueco 13).
	coca := e.sembrarNormal("Coca-Cola 2.25L", nil, 150_000, 95_000, "7790895000997")
	agua := e.sembrarNormal("Agua 2L", ptr("4500"), 100_000, 50_000)
	cerveza := e.sembrarNormal("Cerveza lata 473", nil, 100_000, 60_000, "7792799000011")
	if _, err := e.cat.AgregarCodigo(conCaja(t), cerveza.ID, "7792799000028", catdominio.DatosCodigoBarra{
		UnidadesPorPack: 6, PrecioPackCentavos: cent(500_000),
	}); err != nil {
		t.Fatal(err)
	}
	baja := e.sembrarNormal("Jugo viejo", ptr("4600"), 80_000, 40_000, "7790001000011")
	if err := e.cat.BajaProducto(conCaja(t), baja.ID); err != nil {
		t.Fatal(err)
	}
	catFiam := e.categoriaPorNombre("Fiambrería", "Fiambrería")
	jamon := e.sembrarPesable("Jamón cocido", 101, 1_200_000, 750_000, catFiam)
	salame := e.sembrarPesable("Salame sin precio", 105, 0, 0, catFiam)

	consultar := func(t *testing.T, cod string, origen dominio.OrigenCodigo) dominio.ProductoTicket {
		t.Helper()
		p, err := e.pos.ConsultarPrecio(conCaja(t), cod, origen)
		if err != nil {
			t.Fatalf("ConsultarPrecio(%s, %s): %v", cod, origen, err)
		}
		return p
	}

	t.Run("código de barras por teclado y por lector", func(t *testing.T) {
		for _, o := range []dominio.OrigenCodigo{dominio.OrigenTeclado, dominio.OrigenLector} {
			p := consultar(t, "7790895000997", o)
			if p.ProductoID != coca.ID || p.Nombre != "Coca-Cola 2.25L" || p.Tipo != "NORMAL" ||
				p.PrecioVentaCentavos == nil || *p.PrecioVentaCentavos != 150_000 || p.UnidadesPorPack != 1 || p.PrecioPackCentavos != nil {
				t.Errorf("coca %s = %+v", o, p)
			}
		}
	})

	t.Run("pack x6 a $5.000 con precio unitario $1.000 (RF-34, hueco 16)", func(t *testing.T) {
		p := consultar(t, "7792799000028", dominio.OrigenLector)
		if p.ProductoID != cerveza.ID || p.UnidadesPorPack != 6 || p.PrecioPackCentavos == nil || *p.PrecioPackCentavos != 500_000 ||
			p.PrecioVentaCentavos == nil || *p.PrecioVentaCentavos != 100_000 {
			t.Errorf("pack = %+v", p)
		}
	})

	t.Run("referencia solo por teclado (RN-20)", func(t *testing.T) {
		if p := consultar(t, "4500", dominio.OrigenTeclado); p.ProductoID != agua.ID {
			t.Errorf("referencia teclado = %+v", p)
		}
		if _, err := e.pos.ConsultarPrecio(conCaja(t), "4500", dominio.OrigenLector); !errors.Is(err, dominio.ErrCodigoInexistente) {
			t.Errorf("referencia por lector = %v; quiero ErrCodigoInexistente", err)
		}
	})

	t.Run("genérico 02: precio libre (hueco 15)", func(t *testing.T) {
		p := consultar(t, "02", dominio.OrigenTeclado)
		if p.Nombre != "Pan" || p.Tipo != "PRECIO_LIBRE" || p.CodigoGenerico == nil || *p.CodigoGenerico != "02" ||
			p.RubroNombre != "Panadería" || p.PrecioVentaCentavos != nil {
			t.Errorf("02 = %+v", p)
		}
		_, err := e.pos.ConsultarPrecio(conCaja(t), "07", dominio.OrigenTeclado)
		quiereCodigoPos(t, "07", err, dominio.CodigoGenericoNoCargado)
	})

	t.Run("PLU de fiambre con $/kg y PLU sin precio (RF-63, hueco 15)", func(t *testing.T) {
		p := consultar(t, "101", dominio.OrigenTeclado)
		if p.ProductoID != jamon.ID || p.Tipo != "PESABLE" || p.PLU == nil || *p.PLU != 101 ||
			p.PrecioKgCentavos == nil || *p.PrecioKgCentavos != 1_200_000 || p.RubroNombre != "Fiambrería" {
			t.Errorf("101 = %+v", p)
		}
		s := consultar(t, "105", dominio.OrigenTeclado)
		if s.ProductoID != salame.ID || (s.PrecioKgCentavos != nil && *s.PrecioKgCentavos > 0) {
			t.Errorf("105 sin precio = %+v; quiero el producto con $/kg nil o 0", s)
		}
		_, err := e.pos.ConsultarPrecio(conCaja(t), "199", dominio.OrigenTeclado)
		quiereCodigoPos(t, "199", err, dominio.CodigoPLUNoCargado)
	})

	t.Run("por lector 02 y 101 se buscan como CODIGO_BARRA (RN-20)", func(t *testing.T) {
		for _, cod := range []string{"02", "101"} {
			if _, err := e.pos.ConsultarPrecio(conCaja(t), cod, dominio.OrigenLector); !errors.Is(err, dominio.ErrCodigoInexistente) {
				t.Errorf("%s por lector = %v; quiero ErrCodigoInexistente", cod, err)
			}
		}
	})

	t.Run("inexistente y dado de baja (hueco 15, sin alta rápida)", func(t *testing.T) {
		for _, c := range []struct {
			cod    string
			origen dominio.OrigenCodigo
		}{
			{"7799999000071", dominio.OrigenTeclado},
			{"7799999000071", dominio.OrigenLector},
			{"7790001000011", dominio.OrigenLector},
			{"4600", dominio.OrigenTeclado},
			{"00", dominio.OrigenTeclado},
		} {
			if _, err := e.pos.ConsultarPrecio(conCaja(t), c.cod, c.origen); !errors.Is(err, dominio.ErrCodigoInexistente) {
				t.Errorf("%s %s = %v; quiero ErrCodigoInexistente", c.cod, c.origen, err)
			}
		}
	})

	t.Run("mal formado u origen inválido", func(t *testing.T) {
		for _, c := range []struct {
			cod    string
			origen dominio.OrigenCodigo
		}{
			{"", dominio.OrigenTeclado},
			{"abc", dominio.OrigenTeclado},
			{"779A", dominio.OrigenLector},
			{"123456789012345678901", dominio.OrigenTeclado},
			{"7790895000997", "pistola"},
		} {
			_, err := e.pos.ConsultarPrecio(conCaja(t), c.cod, c.origen)
			quiereCodigoPos(t, c.cod+" "+string(c.origen), err, dominio.CodigoDatosInvalidos)
		}
	})
}

// RF-30 (hueco 17) RN-21 RNF-03: V no toca el ticket abierto ni escribe
// venta, ítems, outbox ni auditoría.
func TestConsultarPrecio_NoTocaTicket_RF30(t *testing.T) {
	e := nuevoEntorno(t, true)
	e.abrirTurno()
	e.sembrarNormal("Coca-Cola 2.25L", nil, 150_000, 95_000, "7790895000997")
	e.sembrarNormal("Yerba Mate 1 kg", nil, 450_000, 300_000, "7793704000928")
	antes, err := e.pos.EscanearCodigo(conCaja(t), servicio.EscanearPedido{
		Codigo: "7790895000997", Origen: dominio.OrigenLector, Multiplicador: 1,
	})
	if err != nil {
		t.Fatal(err)
	}

	contar := func() [4]int {
		return [4]int{
			e.contar("SELECT count(*) FROM venta"),
			e.contar("SELECT count(*) FROM item_venta"),
			e.contar("SELECT count(*) FROM outbox"),
			e.contar("SELECT count(*) FROM log_auditoria"),
		}
	}
	c0 := contar()
	for _, c := range []struct {
		cod    string
		origen dominio.OrigenCodigo
	}{
		{"7793704000928", dominio.OrigenLector},
		{"7790895000997", dominio.OrigenTeclado},
		{"02", dominio.OrigenTeclado},
		{"7799999000071", dominio.OrigenLector},
	} {
		_, _ = e.pos.ConsultarPrecio(conCaja(t), c.cod, c.origen)
	}
	if c1 := contar(); c1 != c0 {
		t.Errorf("venta/item/outbox/auditoría = %v; antes %v (V no escribe)", c1, c0)
	}
	despues, err := e.pos.TicketEnCurso(conCaja(t))
	if err != nil || despues == nil {
		t.Fatalf("TicketEnCurso: %+v, %v", despues, err)
	}
	if despues.ID != antes.ID || len(despues.Items) != 1 || despues.TotalFinalCentavos != 150_000 || despues.Unidades() != 1 {
		t.Errorf("ticket después de V = %+v; quiero el mismo con Coca-Cola $1.500", despues)
	}
}

// RF-30 (hueco 13) con dobles: V no consulta el turno (anda aunque el
// verificador falle); la búsqueda pasa por el puerto Catalogo.BuscarProductos.
func TestConsultarPrecio_SinTurnoConDobles_RF30(t *testing.T) {
	e := nuevoEntorno(t, true)
	fTurno := posfalso.NuevoTurno(1)
	fTurno.FallarCon(dominio.ErrSinTurno)
	fCat := posfalso.NuevoCatalogo()
	fCat.AgregarCodigoBarra("7790895000997", dominio.ProductoTicket{ProductoID: 7, Nombre: "Coca-Cola 2.25L", Tipo: "NORMAL",
		PrecioVentaCentavos: cent(150_000), UnidadesPorPack: 1})
	p := servicio.Nuevo(e.base, possqlite.NuevoRepositorio(e.base), fTurno, fCat, e.reloj, e.aud, true)

	got, err := p.ConsultarPrecio(conCaja(t), "7790895000997", dominio.OrigenLector)
	if err != nil || got.ProductoID != 7 || got.Nombre != "Coca-Cola 2.25L" {
		t.Errorf("ConsultarPrecio con turno fallando = %+v, %v; quiero Coca-Cola", got, err)
	}
	if _, err := p.BuscarProductos(conCaja(t), dominio.FiltroBusqueda{Tipo: dominio.BusquedaNombre, Texto: "coca"}); err != nil {
		t.Errorf("BuscarProductos sin turno = %v; quiero nil", err)
	}

	fTurno2 := posfalso.NuevoTurno(1)
	fCat2 := posfalso.NuevoCatalogo()
	marca := "Coca-Cola"
	fCat2.FijarBusqueda(dominio.ResultadoBusqueda{
		Filas:  []dominio.FilaBusqueda{{ProductoID: 7, Nombre: "Coca-Cola 2.25L", Marca: &marca, Tipo: "NORMAL", UnidadesPorPack: 1}},
		HayMas: true,
	})
	p2 := servicio.Nuevo(e.base, possqlite.NuevoRepositorio(e.base), fTurno2, fCat2, e.reloj, e.aud, true)
	r, err := p2.BuscarProductos(conCaja(t), dominio.FiltroBusqueda{Tipo: dominio.BusquedaNombre, Texto: "coca"})
	if err != nil || len(r.Filas) != 1 || r.Filas[0].ProductoID != 7 || !r.HayMas {
		t.Errorf("BuscarProductos con catálogo falso = %+v, %v", r, err)
	}
	falla := errors.New("falla programada")
	fCat2.FallarCon(falla)
	if _, err := p2.BuscarProductos(conCaja(t), dominio.FiltroBusqueda{Tipo: dominio.BusquedaNombre, Texto: "coca"}); !errors.Is(err, falla) {
		t.Errorf("BuscarProductos con catálogo fallando = %v; quiero la falla programada", err)
	}
}
