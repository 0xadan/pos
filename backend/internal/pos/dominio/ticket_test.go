// RN-20 (orden de búsqueda), RF-01, RF-05, RF-27 (N*), RF-28/RF-59 (genéricos
// 01-09), RF-34 (packs con y sin precio de pack), RF-60 (agrupación no
// consecutiva), RF-68 y HU-18 (contador de unidades y último ítem destacado),
// RN-17 (costo congelado), RN-21 (Supr), Sección 5, 10.5 y RNF-12 (enteros sin
// float): pruebas puras de tabla del dominio pos. Plan T-PC1-10.
//
// Contrato que asumen estas pruebas (backend/internal/pos/dominio):
//
//	type Error struct { Codigo, Mensaje string }
//	var ErrNoExiste, ErrCodigoInexistente, ErrSinTurno, ErrNoDisponible, ErrTransicionInvalida, ErrTicketVacio *Error
//	const CodigoTicketVacio = "ticket_vacio" // T-PC1-14
//	func DatosInvalidos(mensaje string) *Error
//
//	type OrigenCodigo string   // OrigenLector = "lector", OrigenTeclado = "teclado"
//	func (o OrigenCodigo) Valido() bool
//	type DestinoBusqueda string
//	// BuscarCodigoBarra = "CODIGO_BARRA", BuscarGenerico = "GENERICO",
//	// BuscarPLUReservado = "PLU_RESERVADO", BuscarCodigoBarraOReferencia = "CODIGO_BARRA_O_REFERENCIA"
//	func ClasificarCodigo(codigo string, origen OrigenCodigo) (DestinoBusqueda, error)
//
//	const MaxMultiplicador int64 = 1000
//	func ValidarMultiplicador(n int64) error
//	func ValidarCantidadNormal(m dinero.Milesimas) error
//
//	type TipoItem string       // PRODUCTO, GENERICO, PESABLE, AJUSTE, SENA, ENVASE
//	type ProductoTicket struct { ... }
//	type ItemVenta struct { ... }
//	type Venta struct { ... }
//	func (v *Venta) AgregarProducto(p ProductoTicket, multiplicador int64, agrupar bool, ahora time.Time) (ItemVenta, bool, error)
//	func (v *Venta) AgregarGenerico(p ProductoTicket, importe dinero.Centavos, multiplicador int64, ahora time.Time) (ItemVenta, error)
//	func (v *Venta) SuprimirItem(itemID int64) (ItemVenta, error)
//	func (v *Venta) Unidades() int64
//	func (v *Venta) RecalcularTotales() error
//	// T-PC1-14 (RF-02, RF-68, RNF-08, RNF-12, RNF-14, RNF-15, 7.4):
//	func (v *Venta) TieneItemsActivos() bool
//	func (v *Venta) Pausar(ahora time.Time) error
//	func (v *Venta) Retomar(ahora time.Time) error
//	func (v *Venta) CancelarVacia(ahora time.Time) error
package dominio_test

import (
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"math"
	"os"
	"strings"
	"testing"
	"time"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/shared/dinero"
)

var tRef = time.Date(2026, 12, 2, 0, 30, 0, 0, time.UTC)

func ptrCentavos(v int64) *dinero.Centavos { c := dinero.Centavos(v); return &c }
func ptrID(v int64) *int64                 { return &v }

func cocaCola() dominio.ProductoTicket {
	return dominio.ProductoTicket{
		ProductoID:          10,
		RubroID:             1,
		Nombre:              "Coca-Cola 2.25L",
		Tipo:                "NORMAL",
		PrecioVentaCentavos: ptrCentavos(150_000), // $1.500
		CostoCentavos:       95_000,
		CostoReal:           true,
		UnidadesPorPack:     1,
	}
}

func panGenerico() dominio.ProductoTicket {
	return dominio.ProductoTicket{
		ProductoID:    2,
		RubroID:       3,
		Nombre:        "Pan",
		Tipo:          "PRECIO_LIBRE",
		CostoCentavos: 0,
		CostoReal:     false,
	}
}

func jamonPesable() dominio.ProductoTicket {
	return dominio.ProductoTicket{
		ProductoID:       30,
		RubroID:          2,
		Nombre:           "Jamón cocido",
		Tipo:             "PESABLE",
		PLU:              ptrID(101),
		PrecioKgCentavos: ptrCentavos(1_200_000), // $12.000/kg
		CostoCentavos:    750_000,
		CostoReal:        true,
	}
}

// RN-20, RF-01, RF-28, RF-59: lector solo busca CODIGO_BARRA; teclado clasifica
// 01-09 genérico, 100-399 PLU reservado, resto CODIGO_BARRA -> referencia;
// rechaza vacío, largo > 20, no dígitos u origen inválido.
func TestClasificarCodigo_RN20(t *testing.T) {
	casos := []struct {
		nombre string
		codigo string
		origen dominio.OrigenCodigo
		want   dominio.DestinoBusqueda
		errCod string
	}{
		{"lector EAN normal", "7790895000997", dominio.OrigenLector, dominio.BuscarCodigoBarra, ""},
		{"lector 02 no interpreta genérico", "02", dominio.OrigenLector, dominio.BuscarCodigoBarra, ""},
		{"lector 101 no interpreta PLU", "101", dominio.OrigenLector, dominio.BuscarCodigoBarra, ""},
		{"teclado genérico 01", "01", dominio.OrigenTeclado, dominio.BuscarGenerico, ""},
		{"teclado genérico 02", "02", dominio.OrigenTeclado, dominio.BuscarGenerico, ""},
		{"teclado genérico 09", "09", dominio.OrigenTeclado, dominio.BuscarGenerico, ""},
		{"teclado 1 no es genérico", "1", dominio.OrigenTeclado, dominio.BuscarCodigoBarraOReferencia, ""},
		{"teclado 00 no es genérico", "00", dominio.OrigenTeclado, dominio.BuscarCodigoBarraOReferencia, ""},
		{"teclado 10 no es genérico", "10", dominio.OrigenTeclado, dominio.BuscarCodigoBarraOReferencia, ""},
		{"teclado 001 no es genérico", "001", dominio.OrigenTeclado, dominio.BuscarCodigoBarraOReferencia, ""},
		{"teclado PLU 100", "100", dominio.OrigenTeclado, dominio.BuscarPLUReservado, ""},
		{"teclado PLU 101", "101", dominio.OrigenTeclado, dominio.BuscarPLUReservado, ""},
		{"teclado PLU 399", "399", dominio.OrigenTeclado, dominio.BuscarPLUReservado, ""},
		{"teclado 099 no es PLU", "099", dominio.OrigenTeclado, dominio.BuscarCodigoBarraOReferencia, ""},
		{"teclado 400 no es PLU", "400", dominio.OrigenTeclado, dominio.BuscarCodigoBarraOReferencia, ""},
		{"teclado 0100 no es PLU", "0100", dominio.OrigenTeclado, dominio.BuscarCodigoBarraOReferencia, ""},
		{"teclado EAN", "7790895000997", dominio.OrigenTeclado, dominio.BuscarCodigoBarraOReferencia, ""},
		{"teclado referencia 1234", "1234", dominio.OrigenTeclado, dominio.BuscarCodigoBarraOReferencia, ""},
		{"vacío", "", dominio.OrigenTeclado, "", dominio.CodigoDatosInvalidos},
		{"espacios", "   ", dominio.OrigenLector, "", dominio.CodigoDatosInvalidos},
		{"con letras", "12a4", dominio.OrigenTeclado, "", dominio.CodigoDatosInvalidos},
		{"más de 20 dígitos", "123456789012345678901", dominio.OrigenLector, "", dominio.CodigoDatosInvalidos},
		{"origen inválido", "7790895000997", dominio.OrigenCodigo("voz"), "", dominio.CodigoDatosInvalidos},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			got, err := dominio.ClasificarCodigo(c.codigo, c.origen)
			if c.errCod == "" {
				if err != nil {
					t.Fatalf("err = %v; quiero nil", err)
				}
				if got != c.want {
					t.Errorf("got = %s; quiero %s", got, c.want)
				}
				return
			}
			var de *dominio.Error
			if !errors.As(err, &de) || de.Codigo != c.errCod {
				t.Errorf("err = %v; quiero código %s", err, c.errCod)
			}
		})
	}
}

// RF-27, Sección 5, RNF-12: multiplicador entero positivo 1..1000; rechaza 0,
// negativos, > 1000 y cantidades fraccionarias para NORMAL.
func TestValidarMultiplicador_N(t *testing.T) {
	for _, ok := range []int64{1, 3, 10, 1000} {
		if err := dominio.ValidarMultiplicador(ok); err != nil {
			t.Errorf("ValidarMultiplicador(%d) = %v; quiero nil", ok, err)
		}
	}
	for _, malo := range []int64{0, -1, -5, 1001} {
		err := dominio.ValidarMultiplicador(malo)
		var de *dominio.Error
		if !errors.As(err, &de) || de.Codigo != dominio.CodigoDatosInvalidos {
			t.Errorf("ValidarMultiplicador(%d) = %v; quiero datos_invalidos", malo, err)
		}
	}

	// Cantidades en milésimas para NORMAL: solo múltiplos de 1000 entre 1000 y 1000000.
	for _, ok := range []dinero.Milesimas{1000, 3000, 1_000_000} {
		if err := dominio.ValidarCantidadNormal(ok); err != nil {
			t.Errorf("ValidarCantidadNormal(%d) = %v; quiero nil", ok, err)
		}
	}
	for _, malo := range []dinero.Milesimas{0, -1000, 500, 1500, 1_001_000} {
		err := dominio.ValidarCantidadNormal(malo)
		var de *dominio.Error
		if !errors.As(err, &de) || de.Codigo != dominio.CodigoDatosInvalidos {
			t.Errorf("ValidarCantidadNormal(%d) = %v; quiero datos_invalidos", malo, err)
		}
	}
}

// RF-34, RF-60, RF-68, RN-17, RNF-12: pack sin precio_pack_centavos expande N * U
// al precio y costo unitario; pack con precio_pack_centavos agrega 1 línea exacta
// al centavo (unidades_por_pack = U, costo = costo_unitario * U) y suma N * U al
// contador RF-68; no agrupa pack con unidad suelta pero sí dos escaneos del mismo pack.
func TestAgregarProducto_PacksRF34(t *testing.T) {
	t.Run("pack sin precio_pack_centavos suma U unidades al unitario y conserva costo unitario", func(t *testing.T) {
		v := &dominio.Venta{Estado: dominio.VentaEnCurso}
		suelta := dominio.ProductoTicket{
			ProductoID: 20, RubroID: 1, Nombre: "Gaseosa lata", Tipo: "NORMAL",
			PrecioVentaCentavos: ptrCentavos(100_000), CostoCentavos: 60_000, CostoReal: true, UnidadesPorPack: 1,
		}
		packSinPrecio := dominio.ProductoTicket{
			ProductoID: 20, RubroID: 1, Nombre: "Gaseosa lata", Tipo: "NORMAL",
			PrecioVentaCentavos: ptrCentavos(100_000), CostoCentavos: 60_000, CostoReal: true, UnidadesPorPack: 6, PrecioPackCentavos: nil,
		}
		if _, _, err := v.AgregarProducto(suelta, 1, true, tRef); err != nil {
			t.Fatal(err)
		}
		it, agrupado, err := v.AgregarProducto(packSinPrecio, 2, true, tRef)
		if err != nil {
			t.Fatal(err)
		}
		if !agrupado || len(v.Items) != 1 {
			t.Fatalf("agrupado=%v len=%d; quiero agrupado en 1 línea", agrupado, len(v.Items))
		}
		if it.CantidadMilesimas != 13_000 || it.UnidadesPorPack != 1 || it.ImporteCentavos != 1_300_000 || it.CostoUnitarioCentavos != 60_000 || it.CostoEstimado {
			t.Errorf("item = %+v; quiero 13 u (13000), unidades_por_pack=1, importe=1300000, costo=60000", it)
		}
		if v.Unidades() != 13 || v.TotalFinalCentavos != 1_300_000 {
			t.Errorf("unidades=%d total=%d; quiero 13 y 1300000", v.Unidades(), v.TotalFinalCentavos)
		}

		vSolo := &dominio.Venta{Estado: dominio.VentaEnCurso}
		itSolo, _, err := vSolo.AgregarProducto(packSinPrecio, 1, true, tRef)
		if err != nil {
			t.Fatal(err)
		}
		if itSolo.CostoUnitarioCentavos != 60_000 || itSolo.PrecioUnitarioCentavos != 100_000 || itSolo.CantidadMilesimas != 6000 {
			t.Errorf("pack sin precio solo = %+v; quiero costo=60000 precio=100000 cant=6000", itSolo)
		}
	})

	t.Run("pack con precio_pack_centavos exacto al centavo, costo por pack y contador N*U", func(t *testing.T) {
		v := &dominio.Venta{Estado: dominio.VentaEnCurso}
		suelta := dominio.ProductoTicket{
			ProductoID: 21, RubroID: 1, Nombre: "Cerveza lata", Tipo: "NORMAL",
			PrecioVentaCentavos: ptrCentavos(100_000), CostoCentavos: 60_000, CostoReal: true, UnidadesPorPack: 1,
		}
		// 6 u. por $5.000 (500.000 centavos): 500000/6 no es entero; no se divide ni pierde $2.
		// Costo unitario de la línea pack = 60.000 * 6 = 360.000 centavos (alineado con CantidadMilesimas=1000).
		pack6 := dominio.ProductoTicket{
			ProductoID: 21, RubroID: 1, Nombre: "Cerveza lata", Tipo: "NORMAL",
			PrecioVentaCentavos: ptrCentavos(100_000), CostoCentavos: 60_000, CostoReal: true, UnidadesPorPack: 6, PrecioPackCentavos: ptrCentavos(500_000),
		}
		if _, _, err := v.AgregarProducto(suelta, 1, true, tRef); err != nil {
			t.Fatal(err)
		}
		itPack, agrupado, err := v.AgregarProducto(pack6, 1, true, tRef)
		if err != nil {
			t.Fatal(err)
		}
		if agrupado || len(v.Items) != 2 {
			t.Fatalf("pack con precio propio no debe agrupar con unidad suelta: agrupado=%v len=%d", agrupado, len(v.Items))
		}
		if itPack.UnidadesPorPack != 6 || itPack.CantidadMilesimas != 1000 || itPack.PrecioUnitarioCentavos != 500_000 || itPack.ImporteCentavos != 500_000 || itPack.CostoUnitarioCentavos != 360_000 || itPack.CostoEstimado {
			t.Errorf("pack = %+v; quiero unidades_por_pack=6, cant=1000, precio=500000, importe=500000, costo=360000", itPack)
		}
		// Segundo escaneo del mismo pack (con 1 unidad más, total 2 packs = 12 u. del pack + 1 suelta = 13 u.):
		itPack2, agrupado2, err := v.AgregarProducto(pack6, 1, true, tRef)
		if err != nil {
			t.Fatal(err)
		}
		if !agrupado2 || len(v.Items) != 2 {
			t.Fatalf("dos escaneos del mismo pack deben agruparse: agrupado=%v len=%d", agrupado2, len(v.Items))
		}
		if itPack2.CantidadMilesimas != 2000 || itPack2.ImporteCentavos != 1_000_000 || itPack2.CostoUnitarioCentavos != 360_000 {
			t.Errorf("pack agrupado = %+v; quiero cant=2000, importe=1000000, costo=360000", itPack2)
		}
		// Total: 1 suelta ($1.000) + 2 packs ($10.000) = $11.000; unidades: 1 + 12 = 13.
		if v.TotalFinalCentavos != 1_100_000 || v.Unidades() != 13 {
			t.Errorf("total=%d unidades=%d; quiero 1100000 y 13", v.TotalFinalCentavos, v.Unidades())
		}
	})

	t.Run("2* sobre pack suma 12 unidades al contador RF-68 y tope válido de costo", func(t *testing.T) {
		v := &dominio.Venta{Estado: dominio.VentaEnCurso}
		pack6 := dominio.ProductoTicket{
			ProductoID: 21, RubroID: 1, Nombre: "Cerveza lata", Tipo: "NORMAL",
			PrecioVentaCentavos: ptrCentavos(100_000), CostoCentavos: 60_000, CostoReal: true, UnidadesPorPack: 6, PrecioPackCentavos: ptrCentavos(500_000),
		}
		it, _, err := v.AgregarProducto(pack6, 2, true, tRef)
		if err != nil {
			t.Fatal(err)
		}
		if it.CostoUnitarioCentavos != 360_000 || v.Unidades() != 12 || v.TotalFinalCentavos != 1_000_000 {
			t.Errorf("costo=%d unidades=%d total=%d; quiero 360000, 12 y 1000000", it.CostoUnitarioCentavos, v.Unidades(), v.TotalFinalCentavos)
		}

		// Tope válido: CostoCentavos = MaxImporteCentavos en pack x6 entra en int64 sin error.
		vTope := &dominio.Venta{Estado: dominio.VentaEnCurso}
		packTope := dominio.ProductoTicket{
			ProductoID: 22, RubroID: 1, Nombre: "Pack caro", Tipo: "NORMAL",
			PrecioVentaCentavos: ptrCentavos(int64(dinero.MaxImporteCentavos)), CostoCentavos: dinero.MaxImporteCentavos, CostoReal: true,
			UnidadesPorPack: 6, PrecioPackCentavos: ptrCentavos(int64(dinero.MaxImporteCentavos)),
		}
		itTope, _, err := vTope.AgregarProducto(packTope, 1, true, tRef)
		if err != nil {
			t.Fatalf("tope válido falló: %v", err)
		}
		if itTope.CostoUnitarioCentavos != 6*dinero.MaxImporteCentavos {
			t.Errorf("costo tope = %d; quiero %d", itTope.CostoUnitarioCentavos, 6*dinero.MaxImporteCentavos)
		}
	})
}

// RF-60, CP-01, @PC-1 HU-01, 10.5, RNF-12: agrupación no consecutiva de
// PRODUCTO con igual producto_id, precio unitario, unidades_por_pack, sin
// oferta ni ajuste; respeta flag agrupar_escaneos; excluye genéricos, pesables
// y filas en 0 por Supr.
func TestAgruparEscaneos_RF60_CP01(t *testing.T) {
	t.Run("CP-01 agrupación no consecutiva", func(t *testing.T) {
		v := &dominio.Venta{Estado: dominio.VentaEnCurso}
		if _, _, err := v.AgregarProducto(cocaCola(), 3, true, tRef); err != nil {
			t.Fatal(err)
		}
		if _, err := v.AgregarGenerico(panGenerico(), 150_000, 1, tRef); err != nil {
			t.Fatal(err)
		}
		it, agrupado, err := v.AgregarProducto(cocaCola(), 1, true, tRef)
		if err != nil {
			t.Fatal(err)
		}
		if !agrupado || len(v.Items) != 2 {
			t.Fatalf("agrupado=%v items=%d; quiero agrupado=true e items=2", agrupado, len(v.Items))
		}
		if it.CantidadMilesimas != 4000 || it.ImporteCentavos != 600_000 {
			t.Errorf("Coca-Cola = %+v; quiero x4 ($6.000)", it)
		}
		if v.Unidades() != 5 || v.TotalFinalCentavos != 750_000 {
			t.Errorf("unidades=%d total=%d; quiero 5 y 750000", v.Unidades(), v.TotalFinalCentavos)
		}
	})

	t.Run("con agrupar_escaneos = false no agrupa", func(t *testing.T) {
		v := &dominio.Venta{Estado: dominio.VentaEnCurso}
		if _, _, err := v.AgregarProducto(cocaCola(), 1, false, tRef); err != nil {
			t.Fatal(err)
		}
		_, agrupado, err := v.AgregarProducto(cocaCola(), 1, false, tRef)
		if err != nil {
			t.Fatal(err)
		}
		if agrupado || len(v.Items) != 2 {
			t.Errorf("agrupado=%v items=%d; con flag apagado quiero 2 líneas", agrupado, len(v.Items))
		}
	})

	t.Run("no agrupa precio distinto, oferta, ajuste, genérico ni línea en 0", func(t *testing.T) {
		cocaConPrecioNuevo := cocaCola()
		cocaConPrecioNuevo.PrecioVentaCentavos = ptrCentavos(170_000)

		v := &dominio.Venta{
			Estado: dominio.VentaEnCurso,
			Items: []dominio.ItemVenta{
				{ID: 1, ProductoID: ptrID(10), Tipo: dominio.ItemProducto, Descripcion: "Coca", CantidadMilesimas: 1000, UnidadesPorPack: 1, PrecioUnitarioCentavos: 150_000, ImporteCentavos: 150_000, OfertaID: ptrID(9)},
				{ID: 2, ProductoID: ptrID(10), Tipo: dominio.ItemProducto, Descripcion: "Coca", CantidadMilesimas: 1000, UnidadesPorPack: 1, PrecioUnitarioCentavos: 150_000, ImporteCentavos: 150_000, TieneAjuste: true},
				{ID: 3, ProductoID: ptrID(10), Tipo: dominio.ItemProducto, Descripcion: "Coca", CantidadMilesimas: 0, UnidadesPorPack: 1, PrecioUnitarioCentavos: 150_000, ImporteCentavos: 0},
				{ID: 4, ProductoID: ptrID(2), Tipo: dominio.ItemGenerico, Descripcion: "Pan", CantidadMilesimas: 1000, UnidadesPorPack: 1, PrecioUnitarioCentavos: 150_000, ImporteCentavos: 150_000},
				{ID: 5, ProductoID: ptrID(30), Tipo: dominio.ItemPesable, Descripcion: "Jamón", CantidadMilesimas: 250, UnidadesPorPack: 1, PrecioUnitarioCentavos: 1_200_000, ImporteCentavos: 300_000},
			},
		}
		if _, agrupado, err := v.AgregarProducto(cocaCola(), 1, true, tRef); err != nil || agrupado {
			t.Errorf("no debía agrupar con oferta/ajuste/suprimido: agrupado=%v err=%v", agrupado, err)
		}
		if _, agrupado, err := v.AgregarProducto(cocaConPrecioNuevo, 1, true, tRef); err != nil || agrupado {
			t.Errorf("no debía agrupar con precio distinto: agrupado=%v err=%v", agrupado, err)
		}
		if _, err := v.AgregarGenerico(panGenerico(), 150_000, 1, tRef); err != nil {
			t.Fatal(err)
		}
		// 5 previas + 2 productos nuevos + 1 genérico nuevo = 8 líneas.
		if len(v.Items) != 8 {
			t.Errorf("items = %d; quiero 8", len(v.Items))
		}
	})
}

// RF-68, @PC-1 HU-18: contador de unidades (Coca-Cola x3 + Jamón cocido 0,250 kg
// = 4 unidades) y UltimoItemID apunta al último agregado/incrementado y
// retrocede al anterior activo al suprimir a 0 (o nil si queda vacío).
func TestContadorUnidadesYDestacado_RF68_HU18(t *testing.T) {
	v := &dominio.Venta{Estado: dominio.VentaEnCurso}
	itCoca, _, err := v.AgregarProducto(cocaCola(), 3, true, tRef)
	if err != nil {
		t.Fatal(err)
	}
	v.Items = append(v.Items, dominio.ItemVenta{
		ID:                     itCoca.ID + 1,
		ProductoID:             ptrID(30),
		RubroID:                ptrID(2),
		Tipo:                   dominio.ItemPesable,
		Descripcion:            "Jamón cocido",
		CantidadMilesimas:      250,
		UnidadesPorPack:        1,
		PrecioUnitarioCentavos: 1_200_000,
		ImporteCentavos:        300_000,
	})
	idJamon := itCoca.ID + 1
	v.UltimoItemID = &idJamon
	if err := v.RecalcularTotales(); err != nil {
		t.Fatal(err)
	}

	if v.Unidades() != 4 {
		t.Errorf("Unidades() = %d; quiero 4 (3 Coca + 1 Jamón pesable, HU-18)", v.Unidades())
	}
	if v.UltimoItemID == nil || *v.UltimoItemID != idJamon {
		t.Errorf("UltimoItemID = %v; quiero %d", v.UltimoItemID, idJamon)
	}

	// Reescaneo de Coca-Cola mueve el destacado a Coca-Cola.
	if _, _, err := v.AgregarProducto(cocaCola(), 1, true, tRef); err != nil {
		t.Fatal(err)
	}
	if v.UltimoItemID == nil || *v.UltimoItemID != itCoca.ID {
		t.Errorf("UltimoItemID tras reescaneo = %v; quiero %d", v.UltimoItemID, itCoca.ID)
	}

	// Agrego Pan (genérico, suma 1 unidad); luego lo suprimo -> destacado vuelve a Coca-Cola.
	itPan, err := v.AgregarGenerico(panGenerico(), 150_000, 1, tRef)
	if err != nil {
		t.Fatal(err)
	}
	if v.Unidades() != 6 || v.UltimoItemID == nil || *v.UltimoItemID != itPan.ID {
		t.Fatalf("unidades=%d UltimoItemID=%v; quiero 6 y %d", v.Unidades(), v.UltimoItemID, itPan.ID)
	}
	if _, err := v.SuprimirItem(itPan.ID); err != nil {
		t.Fatal(err)
	}
	if v.UltimoItemID == nil || *v.UltimoItemID == itPan.ID {
		t.Errorf("UltimoItemID tras suprimir Pan = %v; no debe apuntar al ítem en 0", v.UltimoItemID)
	}

	// Suprimir todo deja UltimoItemID = nil y Unidades = 0.
	if _, err := v.SuprimirItem(idJamon); err != nil {
		t.Fatal(err)
	}
	for range 4 {
		if _, err := v.SuprimirItem(itCoca.ID); err != nil {
			t.Fatal(err)
		}
	}
	if v.Unidades() != 0 || v.UltimoItemID != nil || v.TotalFinalCentavos != 0 {
		t.Errorf("ticket vacío: unidades=%d ultimo=%v total=%d; quiero 0, nil, 0", v.Unidades(), v.UltimoItemID, v.TotalFinalCentavos)
	}
}

// RF-05, RN-21, Sección 5, 7.2: Supr en x4 baja a x3; en x1 (o genérico/pack)
// pone cantidad_milesimas = 0 e importe_centavos = 0 sin borrar físicamente;
// la última línea deja venta EnCurso en $0; falla si no existe o ya está en 0.
func TestSuprimirItem_Dominio(t *testing.T) {
	v := &dominio.Venta{Estado: dominio.VentaEnCurso}
	it, _, err := v.AgregarProducto(cocaCola(), 4, true, tRef)
	if err != nil {
		t.Fatal(err)
	}
	dec, err := v.SuprimirItem(it.ID)
	if err != nil {
		t.Fatal(err)
	}
	if dec.CantidadMilesimas != 3000 || dec.ImporteCentavos != 450_000 || v.TotalFinalCentavos != 450_000 {
		t.Errorf("tras decrementar x4->x3: item=%+v total=%d", dec, v.TotalFinalCentavos)
	}

	for range 3 {
		dec, err = v.SuprimirItem(it.ID)
		if err != nil {
			t.Fatal(err)
		}
	}
	if dec.CantidadMilesimas != 0 || dec.ImporteCentavos != 0 {
		t.Errorf("tras última unidad: item=%+v; quiero cantidad=0 e importe=0", dec)
	}
	if len(v.Items) != 1 {
		t.Errorf("len(Items) = %d; la línea no se borra físicamente del slice", len(v.Items))
	}
	if v.Estado != dominio.VentaEnCurso || v.TotalFinalCentavos != 0 {
		t.Errorf("estado=%s total=%d; quiero EnCurso y 0", v.Estado, v.TotalFinalCentavos)
	}
	if _, err := v.SuprimirItem(it.ID); !errors.Is(err, dominio.ErrNoExiste) {
		t.Errorf("suprimir ítem ya en 0: err=%v; quiero ErrNoExiste", err)
	}
	if _, err := v.SuprimirItem(999); !errors.Is(err, dominio.ErrNoExiste) {
		t.Errorf("suprimir ítem inexistente: err=%v; quiero ErrNoExiste", err)
	}
}

// RN-17: congela costo_unitario_centavos y costo_estimado (true si costo
// estimado / sin costo real; false si CostoReal = true).
func TestCostoCongelado_RN17(t *testing.T) {
	v := &dominio.Venta{Estado: dominio.VentaEnCurso}
	realProd := cocaCola() // CostoReal = true, CostoCentavos = 95_000
	estProd := dominio.ProductoTicket{
		ProductoID: 11, RubroID: 1, Nombre: "Galletitas", Tipo: "NORMAL",
		PrecioVentaCentavos: ptrCentavos(120_000), CostoCentavos: 0, CostoReal: false, UnidadesPorPack: 1,
	}
	itReal, _, err := v.AgregarProducto(realProd, 1, true, tRef)
	if err != nil {
		t.Fatal(err)
	}
	itEst, _, err := v.AgregarProducto(estProd, 1, true, tRef)
	if err != nil {
		t.Fatal(err)
	}
	itGen, err := v.AgregarGenerico(panGenerico(), 150_000, 1, tRef)
	if err != nil {
		t.Fatal(err)
	}

	if itReal.CostoUnitarioCentavos != 95_000 || itReal.CostoEstimado {
		t.Errorf("costo real = %+v; quiero costo=95000, costo_estimado=false", itReal)
	}
	if itEst.CostoUnitarioCentavos != 0 || !itEst.CostoEstimado {
		t.Errorf("costo estimado = %+v; quiero costo=0, costo_estimado=true", itEst)
	}
	if itGen.CostoUnitarioCentavos != 0 || !itGen.CostoEstimado {
		t.Errorf("genérico = %+v; quiero costo=0, costo_estimado=true", itGen)
	}

	packConPrecio := dominio.ProductoTicket{
		ProductoID: 12, RubroID: 1, Nombre: "Cerveza x6", Tipo: "NORMAL",
		PrecioVentaCentavos: ptrCentavos(100_000), CostoCentavos: 60_000, CostoReal: true,
		UnidadesPorPack: 6, PrecioPackCentavos: ptrCentavos(500_000),
	}
	itPack, _, err := v.AgregarProducto(packConPrecio, 1, true, tRef)
	if err != nil {
		t.Fatal(err)
	}
	if itPack.CostoUnitarioCentavos != 360_000 || itPack.CostoEstimado {
		t.Errorf("pack con precio = %+v; quiero costo=360000, costo_estimado=false", itPack)
	}
}

// RNF-12, RF-34, RN-17: precios/importes negativos, tope MaxImporteCentavos en
// genéricos (mensaje separado de <= 0), desborde int64 (dinero.ErrDesborde) y
// saturación segura en Unidades() sin wrap-around.
func TestTicket_ValidacionesImportesYDesborde_RNF12(t *testing.T) {
	t.Run("AgregarProducto rechaza negativos y desborda con ErrDesborde", func(t *testing.T) {
		casos := []struct {
			nombre        string
			venta         *dominio.Venta
			prod          dominio.ProductoTicket
			multiplicador int64
			agrupar       bool
			errCod        string
			errTarget     error
		}{
			{
				nombre:        "precio venta negativo",
				venta:         &dominio.Venta{Estado: dominio.VentaEnCurso},
				prod:          dominio.ProductoTicket{ProductoID: 1, RubroID: 1, Nombre: "X", Tipo: "NORMAL", PrecioVentaCentavos: ptrCentavos(-1), UnidadesPorPack: 1},
				multiplicador: 1,
				errCod:        dominio.CodigoDatosInvalidos,
			},
			{
				nombre:        "precio pack negativo",
				venta:         &dominio.Venta{Estado: dominio.VentaEnCurso},
				prod:          dominio.ProductoTicket{ProductoID: 1, RubroID: 1, Nombre: "X", Tipo: "NORMAL", PrecioVentaCentavos: ptrCentavos(100), UnidadesPorPack: 6, PrecioPackCentavos: ptrCentavos(-10)},
				multiplicador: 1,
				errCod:        dominio.CodigoDatosInvalidos,
			},
			{
				nombre:        "costo negativo en unidad",
				venta:         &dominio.Venta{Estado: dominio.VentaEnCurso},
				prod:          dominio.ProductoTicket{ProductoID: 1, RubroID: 1, Nombre: "X", Tipo: "NORMAL", PrecioVentaCentavos: ptrCentavos(100), CostoCentavos: -1, UnidadesPorPack: 1},
				multiplicador: 1,
				errCod:        dominio.CodigoDatosInvalidos,
			},
			{
				nombre:        "costo negativo en pack",
				venta:         &dominio.Venta{Estado: dominio.VentaEnCurso},
				prod:          dominio.ProductoTicket{ProductoID: 1, RubroID: 1, Nombre: "X", Tipo: "NORMAL", PrecioVentaCentavos: ptrCentavos(100), CostoCentavos: -5, UnidadesPorPack: 6, PrecioPackCentavos: ptrCentavos(500)},
				multiplicador: 1,
				errCod:        dominio.CodigoDatosInvalidos,
			},
			{
				nombre:        "desborde costo * unidades_por_pack",
				venta:         &dominio.Venta{Estado: dominio.VentaEnCurso},
				prod:          dominio.ProductoTicket{ProductoID: 1, RubroID: 1, Nombre: "Pack", Tipo: "NORMAL", PrecioVentaCentavos: ptrCentavos(100), CostoCentavos: math.MaxInt64/2 + 1, UnidadesPorPack: 2, PrecioPackCentavos: ptrCentavos(500)},
				multiplicador: 1,
				errTarget:     dinero.ErrDesborde,
			},
			{
				nombre:        "desborde cantidad pack sin precio",
				venta:         &dominio.Venta{Estado: dominio.VentaEnCurso},
				prod:          dominio.ProductoTicket{ProductoID: 1, RubroID: 1, Nombre: "Pack", Tipo: "NORMAL", PrecioVentaCentavos: ptrCentavos(100), UnidadesPorPack: math.MaxInt64},
				multiplicador: 2,
				errTarget:     dinero.ErrDesborde,
			},
			{
				nombre:        "desborde importe línea",
				venta:         &dominio.Venta{Estado: dominio.VentaEnCurso},
				prod:          dominio.ProductoTicket{ProductoID: 1, RubroID: 1, Nombre: "Caro", Tipo: "NORMAL", PrecioVentaCentavos: ptrCentavos(math.MaxInt64), UnidadesPorPack: 1},
				multiplicador: 2,
				errTarget:     dinero.ErrDesborde,
			},
			{
				nombre: "desborde al agrupar cantidad",
				venta: &dominio.Venta{
					Estado: dominio.VentaEnCurso,
					Items: []dominio.ItemVenta{
						{ID: 1, ProductoID: ptrID(10), Tipo: dominio.ItemProducto, CantidadMilesimas: math.MaxInt64 - 500, UnidadesPorPack: 1, PrecioUnitarioCentavos: 150_000, ImporteCentavos: 150_000},
					},
				},
				prod:          cocaCola(),
				multiplicador: 1,
				agrupar:       true,
				errTarget:     dinero.ErrDesborde,
			},
			{
				nombre: "desborde en RecalcularTotales",
				venta: &dominio.Venta{
					Estado: dominio.VentaEnCurso,
					Items: []dominio.ItemVenta{
						{ID: 1, ProductoID: ptrID(99), Tipo: dominio.ItemProducto, CantidadMilesimas: 1000, UnidadesPorPack: 1, PrecioUnitarioCentavos: 100, ImporteCentavos: math.MaxInt64 - 10},
					},
				},
				prod:          cocaCola(),
				multiplicador: 1,
				errTarget:     dinero.ErrDesborde,
			},
		}
		for _, c := range casos {
			t.Run(c.nombre, func(t *testing.T) {
				prevItems := len(c.venta.Items)
				_, _, err := c.venta.AgregarProducto(c.prod, c.multiplicador, c.agrupar, tRef)
				if c.errTarget != nil {
					if !errors.Is(err, c.errTarget) {
						t.Fatalf("err = %v; quiero %v", err, c.errTarget)
					}
					if len(c.venta.Items) != prevItems {
						t.Errorf("items mutados tras error: %d; quiero %d", len(c.venta.Items), prevItems)
					}
					return
				}
				var de *dominio.Error
				if !errors.As(err, &de) || de.Codigo != c.errCod {
					t.Errorf("err = %v; quiero código %s", err, c.errCod)
				}
			})
		}
	})

	t.Run("AgregarGenerico separa mensajes <= 0 y > MaxImporteCentavos y rechaza costo negativo", func(t *testing.T) {
		casos := []struct {
			nombre      string
			prod        dominio.ProductoTicket
			importe     dinero.Centavos
			mult        int64
			errCod      string
			contieneMsj string
			noContiene  string
			errTarget   error
		}{
			{nombre: "importe 0", prod: panGenerico(), importe: 0, mult: 1, errCod: dominio.CodigoDatosInvalidos, contieneMsj: "mayor a $0"},
			{nombre: "importe negativo", prod: panGenerico(), importe: -500, mult: 1, errCod: dominio.CodigoDatosInvalidos, contieneMsj: "mayor a $0"},
			{nombre: "importe mayor al tope", prod: panGenerico(), importe: dinero.MaxImporteCentavos + 1, mult: 1, errCod: dominio.CodigoDatosInvalidos, contieneMsj: "superar", noContiene: "mayor a $0"},
			{nombre: "importe en el tope válido", prod: panGenerico(), importe: dinero.MaxImporteCentavos, mult: 1},
			{
				nombre:  "costo negativo en genérico",
				prod:    dominio.ProductoTicket{ProductoID: 2, RubroID: 3, Nombre: "Pan", Tipo: "PRECIO_LIBRE", CostoCentavos: -1},
				importe: 1000, mult: 1, errCod: dominio.CodigoDatosInvalidos,
			},
		}
		for _, c := range casos {
			t.Run(c.nombre, func(t *testing.T) {
				v := &dominio.Venta{Estado: dominio.VentaEnCurso}
				it, err := v.AgregarGenerico(c.prod, c.importe, c.mult, tRef)
				if c.errCod == "" && c.errTarget == nil {
					if err != nil || it.ImporteCentavos != c.importe {
						t.Fatalf("it=%+v err=%v", it, err)
					}
					return
				}
				var de *dominio.Error
				if !errors.As(err, &de) || de.Codigo != c.errCod {
					t.Fatalf("err = %v; quiero código %s", err, c.errCod)
				}
				if c.contieneMsj != "" && !strings.Contains(de.Mensaje, c.contieneMsj) {
					t.Errorf("mensaje %q; quiero que contenga %q", de.Mensaje, c.contieneMsj)
				}
				if c.noContiene != "" && strings.Contains(de.Mensaje, c.noContiene) {
					t.Errorf("mensaje %q no debe confundirse con %q", de.Mensaje, c.noContiene)
				}
			})
		}

		// Desborde al sumar total con genérico dentro de MaxImporteCentavos.
		v := &dominio.Venta{
			Estado: dominio.VentaEnCurso,
			Items: []dominio.ItemVenta{
				{ID: 1, ProductoID: ptrID(10), Tipo: dominio.ItemProducto, CantidadMilesimas: 1000, UnidadesPorPack: 1, ImporteCentavos: math.MaxInt64 - 10},
			},
		}
		if _, err := v.AgregarGenerico(panGenerico(), 100, 1, tRef); !errors.Is(err, dinero.ErrDesborde) {
			t.Errorf("desborde al sumar genérico = %v; quiero dinero.ErrDesborde", err)
		}
	})

	t.Run("Unidades no desborda ante multiplicación o suma > MaxInt64", func(t *testing.T) {
		casos := []struct {
			nombre string
			items  []dominio.ItemVenta
			want   int64
		}{
			{
				nombre: "desborde en producto * pack",
				items: []dominio.ItemVenta{
					{ID: 1, Tipo: dominio.ItemProducto, CantidadMilesimas: math.MaxInt64, UnidadesPorPack: 2000},
				},
				want: math.MaxInt64,
			},
			{
				nombre: "desborde al acumular múltiples ítems",
				items: []dominio.ItemVenta{
					{ID: 1, Tipo: dominio.ItemProducto, CantidadMilesimas: 1_000_000, UnidadesPorPack: math.MaxInt64 / 1000},
					{ID: 2, Tipo: dominio.ItemProducto, CantidadMilesimas: 1_000_000, UnidadesPorPack: math.MaxInt64 / 1000},
					{ID: 3, Tipo: dominio.ItemGenerico, CantidadMilesimas: 1000},
				},
				want: math.MaxInt64,
			},
			{
				nombre: "suma con total ya en MaxInt64 y genérico/pesable",
				items: []dominio.ItemVenta{
					{ID: 1, Tipo: dominio.ItemProducto, CantidadMilesimas: math.MaxInt64 / 1000 * 1000, UnidadesPorPack: 1},
					{ID: 2, Tipo: dominio.ItemProducto, CantidadMilesimas: 1000, UnidadesPorPack: math.MaxInt64},
					{ID: 3, Tipo: dominio.ItemPesable, CantidadMilesimas: 250},
				},
				want: math.MaxInt64,
			},
		}
		for _, c := range casos {
			t.Run(c.nombre, func(t *testing.T) {
				v := &dominio.Venta{Estado: dominio.VentaEnCurso, Items: c.items}
				if got := v.Unidades(); got != c.want {
					t.Errorf("Unidades() = %d; quiero %d", got, c.want)
				}
			})
		}
	})
}

// RF-28, RF-29, RF-59, RF-60, RF-63, RF-68, RN-06, RN-17, RN-20, RN-21, RNF-12, HU-02, HU-18, CP-40
// HU-02 "Fiambre desde el panel lateral por gramos" y HU-18 "Contador de unidades".
func TestAgregarPesablePorGramos_RN06_HU02(t *testing.T) {
	t.Run("casos válidos, bordes y sin agrupación RF-60", func(t *testing.T) {
		casos := []struct {
			nombre string
			gramos dinero.Milesimas
			want   dinero.Centavos
		}{
			{"HU-02: $12.000/kg × 250 g = $3.000", 250, 300_000},
			{"borde mínimo 1 g", 1, 1_200},
			{"borde máximo 1.000.000 g (1000 kg)", 1_000_000, 1_200_000_000},
			{"> 1 kg: 1.500 g", 1_500, 1_800_000},
		}
		for _, c := range casos {
			t.Run(c.nombre, func(t *testing.T) {
				v := &dominio.Venta{Estado: dominio.VentaEnCurso}
				it, err := v.AgregarPesablePorGramos(jamonPesable(), c.gramos, tRef)
				if err != nil {
					t.Fatalf("AgregarPesablePorGramos(%d): %v", c.gramos, err)
				}
				if it.Tipo != dominio.ItemPesable || it.RubroID == nil || *it.RubroID != 2 ||
					it.CantidadMilesimas != c.gramos || it.UnidadesPorPack != 1 ||
					it.PrecioUnitarioCentavos != 1_200_000 || it.ImporteCentavos != c.want ||
					it.CostoUnitarioCentavos != 750_000 || it.CostoEstimado {
					t.Errorf("item = %+v; quiero PESABLE rubro=2 cant=%d imp=%d costo=750000 est=false", it, c.gramos, c.want)
				}
				if v.TotalFinalCentavos != c.want || v.UltimoItemID == nil || *v.UltimoItemID != it.ID {
					t.Errorf("venta = total=%d ultimo=%v; quiero %d y %d", v.TotalFinalCentavos, v.UltimoItemID, c.want, it.ID)
				}
			})
		}

		// No agrupa líneas PESABLE (RF-60) y contador HU-18: Coca x3 + Jamón 250 g = 4 unidades.
		v := &dominio.Venta{Estado: dominio.VentaEnCurso}
		if _, _, err := v.AgregarProducto(cocaCola(), 3, true, tRef); err != nil {
			t.Fatal(err)
		}
		if _, err := v.AgregarPesablePorGramos(jamonPesable(), 250, tRef); err != nil {
			t.Fatal(err)
		}
		if v.Unidades() != 4 || v.TotalFinalCentavos != 750_000 {
			t.Errorf("HU-18 Coca x3 + Jamón 250g: unidades=%d total=%d; quiero 4 y 750000", v.Unidades(), v.TotalFinalCentavos)
		}
		// Segundo Jamón de 250 g con distinto costo estimado: queda en otra línea y CostoEstimado=true.
		jamonSinCosto := jamonPesable()
		jamonSinCosto.CostoCentavos = 0
		jamonSinCosto.CostoReal = false
		it2, err := v.AgregarPesablePorGramos(jamonSinCosto, 250, tRef)
		if err != nil {
			t.Fatal(err)
		}
		if len(v.Items) != 3 || !it2.CostoEstimado || v.Unidades() != 5 {
			t.Errorf("no debía agrupar pesables: items=%d costo_est=%v unidades=%d", len(v.Items), it2.CostoEstimado, v.Unidades())
		}
	})

	t.Run("rechaza fuera de rango, sin precio, tipo incorrecto, estado o desborde", func(t *testing.T) {
		sinPrecioNil := jamonPesable()
		sinPrecioNil.PrecioKgCentavos = nil
		sinPrecioCero := jamonPesable()
		sinPrecioCero.PrecioKgCentavos = ptrCentavos(0)
		costoNeg := jamonPesable()
		costoNeg.CostoCentavos = -1

		casos := []struct {
			nombre    string
			venta     *dominio.Venta
			prod      dominio.ProductoTicket
			gramos    dinero.Milesimas
			errCod    string
			errTarget error
		}{
			{"0 g", &dominio.Venta{Estado: dominio.VentaEnCurso}, jamonPesable(), 0, dominio.CodigoDatosInvalidos, nil},
			{"negativo -1 g", &dominio.Venta{Estado: dominio.VentaEnCurso}, jamonPesable(), -1, dominio.CodigoDatosInvalidos, nil},
			{"sobre 1.000.000 g", &dominio.Venta{Estado: dominio.VentaEnCurso}, jamonPesable(), 1_000_001, dominio.CodigoDatosInvalidos, nil},
			{"sin precio (nil)", &dominio.Venta{Estado: dominio.VentaEnCurso}, sinPrecioNil, 250, "", dominio.ErrPesableSinPrecio},
			{"sin precio ($0)", &dominio.Venta{Estado: dominio.VentaEnCurso}, sinPrecioCero, 250, "", dominio.ErrPesableSinPrecio},
			{"tipo no pesable", &dominio.Venta{Estado: dominio.VentaEnCurso}, cocaCola(), 250, dominio.CodigoDatosInvalidos, nil},
			{"costo negativo", &dominio.Venta{Estado: dominio.VentaEnCurso}, costoNeg, 250, dominio.CodigoDatosInvalidos, nil},
			{"venta no EnCurso", &dominio.Venta{Estado: dominio.VentaPausada}, jamonPesable(), 250, "", dominio.ErrTransicionInvalida},
			{
				nombre: "desborde en RecalcularTotales",
				venta: &dominio.Venta{
					Estado: dominio.VentaEnCurso,
					Items:  []dominio.ItemVenta{{ID: 1, Tipo: dominio.ItemProducto, CantidadMilesimas: 1000, ImporteCentavos: math.MaxInt64 - 10}},
				},
				prod: jamonPesable(), gramos: 250, errTarget: dinero.ErrDesborde,
			},
		}
		for _, c := range casos {
			t.Run(c.nombre, func(t *testing.T) {
				prev := len(c.venta.Items)
				_, err := c.venta.AgregarPesablePorGramos(c.prod, c.gramos, tRef)
				if c.errTarget != nil {
					if !errors.Is(err, c.errTarget) {
						t.Fatalf("err = %v; quiero %v", err, c.errTarget)
					}
					if len(c.venta.Items) != prev {
						t.Errorf("items mutados tras error: %d; quiero %d", len(c.venta.Items), prev)
					}
					return
				}
				var de *dominio.Error
				if !errors.As(err, &de) || de.Codigo != c.errCod {
					t.Errorf("err = %v; quiero código %s", err, c.errCod)
				}
			})
		}
	})
}

// RF-29, RN-06, RNF-12, CP-40, HU-02 "Fiambre por importe" y "Fiambre por
// importe que no da gramos exactos": el subtotal queda en el importe pedido sin
// recalcular a $996, exige >= 1 g y <= MaxImporteCentavos, y no agrupa (RF-60).
func TestAgregarPesablePorImporte_RF29_RN06_CP40(t *testing.T) {
	t.Run("CP-40 ($1.000 -> 83 g exacto), HU-02 ($3.000 -> 250 g), borde 0,5 g -> 1 g y sin agrupación", func(t *testing.T) {
		casos := []struct {
			nombre     string
			importe    dinero.Centavos
			wantGramos dinero.Milesimas
		}{
			{"CP-40: $1.000 a $12.000/kg -> 83 g sin recalcular a $996", 100_000, 83},
			{"HU-02: $3.000 a $12.000/kg -> 250 g", 300_000, 250},
			{"borde 0,5 g -> 1 g ($6 a $12.000/kg)", 600, 1},
		}
		for _, c := range casos {
			t.Run(c.nombre, func(t *testing.T) {
				v := &dominio.Venta{Estado: dominio.VentaEnCurso}
				it, err := v.AgregarPesablePorImporte(jamonPesable(), c.importe, tRef)
				if err != nil {
					t.Fatalf("AgregarPesablePorImporte(%d): %v", c.importe, err)
				}
				if it.Tipo != dominio.ItemPesable || it.CantidadMilesimas != c.wantGramos ||
					it.ImporteCentavos != c.importe || it.PrecioUnitarioCentavos != 1_200_000 ||
					v.TotalFinalCentavos != c.importe {
					t.Errorf("item = %+v total=%d; quiero cant=%d imp=%d", it, v.TotalFinalCentavos, c.wantGramos, c.importe)
				}
			})
		}

		// Dos ventas seguidas de $1.000 de Jamón no se agrupan y suman exactamente $2.000.
		v := &dominio.Venta{Estado: dominio.VentaEnCurso}
		if _, err := v.AgregarPesablePorImporte(jamonPesable(), 100_000, tRef); err != nil {
			t.Fatal(err)
		}
		if _, err := v.AgregarPesablePorImporte(jamonPesable(), 100_000, tRef); err != nil {
			t.Fatal(err)
		}
		if len(v.Items) != 2 || v.TotalFinalCentavos != 200_000 || v.Unidades() != 2 {
			t.Errorf("dos pesables por importe: items=%d total=%d unidades=%d; quiero 2, 200000, 2",
				len(v.Items), v.TotalFinalCentavos, v.Unidades())
		}
	})

	t.Run("rechaza <= $0, > MaxImporteCentavos, importe que redondea a 0 g, sin precio y desborde", func(t *testing.T) {
		sinPrecio := jamonPesable()
		sinPrecio.PrecioKgCentavos = ptrCentavos(0)

		casos := []struct {
			nombre    string
			venta     *dominio.Venta
			prod      dominio.ProductoTicket
			importe   dinero.Centavos
			errCod    string
			errTarget error
		}{
			{"importe $0", &dominio.Venta{Estado: dominio.VentaEnCurso}, jamonPesable(), 0, dominio.CodigoDatosInvalidos, nil},
			{"importe negativo", &dominio.Venta{Estado: dominio.VentaEnCurso}, jamonPesable(), -500, dominio.CodigoDatosInvalidos, nil},
			{"supera MaxImporteCentavos", &dominio.Venta{Estado: dominio.VentaEnCurso}, jamonPesable(), dinero.MaxImporteCentavos + 1, dominio.CodigoDatosInvalidos, nil},
			{"redondea a 0 g ($1 en $12.000/kg)", &dominio.Venta{Estado: dominio.VentaEnCurso}, jamonPesable(), 100, dominio.CodigoDatosInvalidos, nil},
			{"redondea a 0 g ($5 en $12.000/kg)", &dominio.Venta{Estado: dominio.VentaEnCurso}, jamonPesable(), 500, dominio.CodigoDatosInvalidos, nil},
			{"sin precio", &dominio.Venta{Estado: dominio.VentaEnCurso}, sinPrecio, 100_000, "", dominio.ErrPesableSinPrecio},
			{"venta no EnCurso", &dominio.Venta{Estado: dominio.VentaConfirmada}, jamonPesable(), 100_000, "", dominio.ErrTransicionInvalida},
			{
				nombre: "desborde en RecalcularTotales",
				venta: &dominio.Venta{
					Estado: dominio.VentaEnCurso,
					Items:  []dominio.ItemVenta{{ID: 1, Tipo: dominio.ItemProducto, CantidadMilesimas: 1000, ImporteCentavos: math.MaxInt64 - 10}},
				},
				prod: jamonPesable(), importe: 100_000, errTarget: dinero.ErrDesborde,
			},
		}
		for _, c := range casos {
			t.Run(c.nombre, func(t *testing.T) {
				prev := len(c.venta.Items)
				_, err := c.venta.AgregarPesablePorImporte(c.prod, c.importe, tRef)
				if c.errTarget != nil {
					if !errors.Is(err, c.errTarget) {
						t.Fatalf("err = %v; quiero %v", err, c.errTarget)
					}
					if len(c.venta.Items) != prev {
						t.Errorf("items mutados tras error: %d; quiero %d", len(c.venta.Items), prev)
					}
					return
				}
				var de *dominio.Error
				if !errors.As(err, &de) || de.Codigo != c.errCod {
					t.Errorf("err = %v; quiero código %s", err, c.errCod)
				}
			})
		}
	})
}

// RN-21, RF-60, HU-18: Supr sobre PESABLE (aun > 1 kg o vendido por importe)
// y sobre GENERICO (aun con N* > 1) borra la línea completa (cantidad = 0,
// importe = 0) sin borrado físico y reajusta UltimoItemID y totales.
func TestSuprimirItem_PesableYGenerico_RN21(t *testing.T) {
	v := &dominio.Venta{Estado: dominio.VentaEnCurso}
	itCoca, _, err := v.AgregarProducto(cocaCola(), 2, true, tRef)
	if err != nil {
		t.Fatal(err)
	}
	itPesableGrande, err := v.AgregarPesablePorGramos(jamonPesable(), 1_500, tRef)
	if err != nil {
		t.Fatal(err)
	}
	itPesableImporte, err := v.AgregarPesablePorImporte(jamonPesable(), 100_000, tRef)
	if err != nil {
		t.Fatal(err)
	}
	itGenMult, err := v.AgregarGenerico(panGenerico(), 150_000, 2, tRef) // 2* Pan ($3.000)
	if err != nil {
		t.Fatal(err)
	}

	// Supr sobre GENERICO con multiplicador 2*: borra línea completa (no resta 1000).
	supGen, err := v.SuprimirItem(itGenMult.ID)
	if err != nil {
		t.Fatal(err)
	}
	if supGen.CantidadMilesimas != 0 || supGen.ImporteCentavos != 0 {
		t.Errorf("GENERICO 2* tras Supr = %+v; quiero cantidad=0, importe=0", supGen)
	}
	if v.UltimoItemID == nil || *v.UltimoItemID != itPesableImporte.ID {
		t.Errorf("UltimoItemID = %v; quiero %d", v.UltimoItemID, itPesableImporte.ID)
	}

	// Supr sobre PESABLE por importe (83 g / $1.000): borra línea completa.
	supImp, err := v.SuprimirItem(itPesableImporte.ID)
	if err != nil {
		t.Fatal(err)
	}
	if supImp.CantidadMilesimas != 0 || supImp.ImporteCentavos != 0 {
		t.Errorf("PESABLE importe tras Supr = %+v; quiero cantidad=0, importe=0", supImp)
	}
	if v.UltimoItemID == nil || *v.UltimoItemID != itPesableGrande.ID {
		t.Errorf("UltimoItemID = %v; quiero %d", v.UltimoItemID, itPesableGrande.ID)
	}

	// Supr sobre PESABLE 1.500 g (> 1 kg): borra línea completa, NO resta 1 kg.
	supGrande, err := v.SuprimirItem(itPesableGrande.ID)
	if err != nil {
		t.Fatal(err)
	}
	if supGrande.CantidadMilesimas != 0 || supGrande.ImporteCentavos != 0 {
		t.Errorf("PESABLE 1.500 g tras Supr = %+v; quiero cantidad=0, importe=0", supGrande)
	}
	if v.UltimoItemID == nil || *v.UltimoItemID != itCoca.ID {
		t.Errorf("UltimoItemID = %v; quiero %d", v.UltimoItemID, itCoca.ID)
	}
	if v.TotalFinalCentavos != 300_000 || v.Unidades() != 2 || len(v.Items) != 4 {
		t.Errorf("totales finales = total=%d unidades=%d len=%d; quiero 300000, 2, 4",
			v.TotalFinalCentavos, v.Unidades(), len(v.Items))
	}
	if _, err := v.SuprimirItem(itPesableGrande.ID); !errors.Is(err, dominio.ErrNoExiste) {
		t.Errorf("re-suprimir pesable en 0 = %v; quiero ErrNoExiste", err)
	}
}

// RNF-12: el dominio de pos no usa float32/float64 ni literales flotantes.
func TestPosDominio_SinFloat_RNF12(t *testing.T) {
	sinFloatEnPaquete(t, ".")
}

func sinFloatEnPaquete(t *testing.T, dir string) {
	t.Helper()
	entradas, err := os.ReadDir(dir)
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
		t.Fatal("no hay archivos de producción en el paquete")
	}
}

// ---------------------------------------------------------------------------
// T-PC1-14: Tickets en espera (RF-02, RF-68, RNF-08, RNF-12, RNF-14, RNF-15, 7.4).
// ---------------------------------------------------------------------------

// RF-02, RNF-12, 7.4: TieneItemsActivos distingue ticket vacío o solo con
// líneas suprimidas (cantidad = 0) de ticket con al menos una línea activa.
func TestVenta_TieneItemsActivos(t *testing.T) {
	casos := []struct {
		nombre string
		items  []dominio.ItemVenta
		want   bool
	}{
		{"slice nil", nil, false},
		{"slice vacío", []dominio.ItemVenta{}, false},
		{
			"solo ítems suprimidos en 0",
			[]dominio.ItemVenta{
				{ID: 1, Tipo: dominio.ItemProducto, CantidadMilesimas: 0},
				{ID: 2, Tipo: dominio.ItemPesable, CantidadMilesimas: 0},
			},
			false,
		},
		{
			"ítem PRODUCTO activo tras ítem en 0",
			[]dominio.ItemVenta{
				{ID: 1, Tipo: dominio.ItemProducto, CantidadMilesimas: 0},
				{ID: 2, Tipo: dominio.ItemProducto, CantidadMilesimas: 1000},
			},
			true,
		},
		{
			"ítem PESABLE activo",
			[]dominio.ItemVenta{{ID: 1, Tipo: dominio.ItemPesable, CantidadMilesimas: 250}},
			true,
		},
		{
			"ítem GENERICO activo",
			[]dominio.ItemVenta{{ID: 1, Tipo: dominio.ItemGenerico, CantidadMilesimas: 1000}},
			true,
		},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			v := &dominio.Venta{Estado: dominio.VentaEnCurso, Items: c.items}
			if got := v.TieneItemsActivos(); got != c.want {
				t.Errorf("TieneItemsActivos() = %v; quiero %v", got, c.want)
			}
		})
	}
}

// RF-02, RF-68, RNF-08, RNF-12, RNF-15, 7.4: Pausar pasa EnCurso con ítems a
// Pausada conservando ítems, totales, Unidades, UltimoItemID y ClienteID, y
// guarda FechaHora en UTC truncada a milisegundos; rechaza vacío o estados ≠ EnCurso.
func TestVenta_Pausar(t *testing.T) {
	locBA := time.FixedZone("ART", -3*3600)
	ahoraBA := time.Date(2026, 12, 2, 10, 15, 30, 123_456_789, locBA)
	esperadaUTC := ahoraBA.UTC().Truncate(time.Millisecond)

	t.Run("EnCurso con ítems pasa a Pausada conservando datos y FechaHora UTC ms", func(t *testing.T) {
		clienteID := ptrID(42)
		v := &dominio.Venta{
			ID:        7,
			Estado:    dominio.VentaEnCurso,
			ClienteID: clienteID,
			FechaHora: tRef,
			CreatedAt: tRef,
		}
		if _, _, err := v.AgregarProducto(cocaCola(), 2, true, tRef); err != nil {
			t.Fatal(err)
		}
		itPan, err := v.AgregarGenerico(panGenerico(), 150_000, 1, tRef)
		if err != nil {
			t.Fatal(err)
		}
		itJamon, err := v.AgregarPesablePorGramos(jamonPesable(), 250, tRef)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := v.SuprimirItem(itPan.ID); err != nil {
			t.Fatal(err)
		}

		if err := v.Pausar(ahoraBA); err != nil {
			t.Fatalf("Pausar: %v", err)
		}
		if v.Estado != dominio.VentaPausada {
			t.Errorf("Estado = %s; quiero Pausada", v.Estado)
		}
		if v.FechaHora.Location() != time.UTC || !v.FechaHora.Equal(esperadaUTC) {
			t.Errorf("FechaHora = %v (%s); quiero %v (UTC)", v.FechaHora, v.FechaHora.Location(), esperadaUTC)
		}
		if v.TotalBrutoCentavos != 600_000 || v.TotalFinalCentavos != 600_000 || v.Unidades() != 3 {
			t.Errorf("totales/unidades = bruto:%d final:%d u:%d; quiero 600000, 600000, 3",
				v.TotalBrutoCentavos, v.TotalFinalCentavos, v.Unidades())
		}
		if v.UltimoItemID == nil || *v.UltimoItemID != itJamon.ID {
			t.Errorf("UltimoItemID = %v; quiero %d", v.UltimoItemID, itJamon.ID)
		}
		if v.ClienteID == nil || *v.ClienteID != 42 {
			t.Errorf("ClienteID = %v; quiero 42", v.ClienteID)
		}
		if len(v.Items) != 3 {
			t.Errorf("len(Items) = %d; quiero 3", len(v.Items))
		}
	})

	t.Run("EnCurso vacío o solo suprimidos devuelve ErrTicketVacio sin mutar", func(t *testing.T) {
		casos := []struct {
			nombre string
			items  []dominio.ItemVenta
		}{
			{"slice nil", nil},
			{"slice vacío", []dominio.ItemVenta{}},
			{"solo ítems en 0", []dominio.ItemVenta{{ID: 1, Tipo: dominio.ItemProducto, CantidadMilesimas: 0}}},
		}
		for _, c := range casos {
			t.Run(c.nombre, func(t *testing.T) {
				v := &dominio.Venta{Estado: dominio.VentaEnCurso, FechaHora: tRef, Items: c.items}
				err := v.Pausar(ahoraBA)
				if !errors.Is(err, dominio.ErrTicketVacio) {
					t.Fatalf("err = %v; quiero ErrTicketVacio", err)
				}
				var de *dominio.Error
				if !errors.As(err, &de) || de.Codigo != dominio.CodigoTicketVacio || de.Mensaje != "No hay ítems en el ticket para enviar a espera." {
					t.Errorf("error = %+v; quiero código %q", de, dominio.CodigoTicketVacio)
				}
				if v.Estado != dominio.VentaEnCurso || !v.FechaHora.Equal(tRef) {
					t.Errorf("venta mutada tras error: estado=%s fecha=%v", v.Estado, v.FechaHora)
				}
			})
		}
	})

	t.Run("estados distintos a EnCurso devuelven ErrTransicionInvalida sin mutar", func(t *testing.T) {
		estados := []dominio.EstadoVenta{
			dominio.VentaPausada,
			dominio.VentaEsperandoPago,
			dominio.VentaConfirmada,
			dominio.VentaCancelada,
			dominio.VentaDevueltaParcial,
			dominio.VentaAnulada,
		}
		for _, est := range estados {
			t.Run(string(est), func(t *testing.T) {
				v := &dominio.Venta{
					Estado:    est,
					FechaHora: tRef,
					Items:     []dominio.ItemVenta{{ID: 1, Tipo: dominio.ItemProducto, CantidadMilesimas: 1000, ImporteCentavos: 150_000}},
				}
				err := v.Pausar(ahoraBA)
				if !errors.Is(err, dominio.ErrTransicionInvalida) {
					t.Fatalf("Pausar desde %s = %v; quiero ErrTransicionInvalida", est, err)
				}
				if v.Estado != est || !v.FechaHora.Equal(tRef) {
					t.Errorf("venta mutada tras transición inválida: estado=%s fecha=%v", v.Estado, v.FechaHora)
				}
			})
		}
	})
}

// RF-02, RF-68, RNF-08, RNF-15, 7.4: Retomar pasa Pausada a EnCurso
// conservando ítems/totales/destacado/ClienteID y actualiza FechaHora UTC ms;
// rechaza cualquier otro estado sin mutar.
func TestVenta_Retomar(t *testing.T) {
	locBA := time.FixedZone("ART", -3*3600)
	ahoraBA := time.Date(2026, 12, 2, 11, 5, 10, 987_654_321, locBA)
	esperadaUTC := ahoraBA.UTC().Truncate(time.Millisecond)

	t.Run("Pausada pasa a EnCurso conservando datos", func(t *testing.T) {
		ult := int64(2)
		v := &dominio.Venta{
			ID:                 9,
			Estado:             dominio.VentaPausada,
			ClienteID:          ptrID(15),
			FechaHora:          tRef,
			TotalBrutoCentavos: 450_000,
			TotalFinalCentavos: 450_000,
			UltimoItemID:       &ult,
			Items: []dominio.ItemVenta{
				{ID: 1, Tipo: dominio.ItemProducto, CantidadMilesimas: 1000, UnidadesPorPack: 1, PrecioUnitarioCentavos: 150_000, ImporteCentavos: 150_000},
				{ID: 2, Tipo: dominio.ItemPesable, CantidadMilesimas: 250, UnidadesPorPack: 1, PrecioUnitarioCentavos: 1_200_000, ImporteCentavos: 300_000},
			},
		}
		if err := v.Retomar(ahoraBA); err != nil {
			t.Fatalf("Retomar: %v", err)
		}
		if v.Estado != dominio.VentaEnCurso {
			t.Errorf("Estado = %s; quiero EnCurso", v.Estado)
		}
		if v.FechaHora.Location() != time.UTC || !v.FechaHora.Equal(esperadaUTC) {
			t.Errorf("FechaHora = %v (%s); quiero %v (UTC)", v.FechaHora, v.FechaHora.Location(), esperadaUTC)
		}
		if v.TotalFinalCentavos != 450_000 || v.Unidades() != 2 || len(v.Items) != 2 ||
			v.UltimoItemID == nil || *v.UltimoItemID != 2 || v.ClienteID == nil || *v.ClienteID != 15 {
			t.Errorf("datos alterados al retomar: %+v", v)
		}
	})

	t.Run("estados distintos a Pausada devuelven ErrTransicionInvalida sin mutar", func(t *testing.T) {
		estados := []dominio.EstadoVenta{
			dominio.VentaEnCurso,
			dominio.VentaEsperandoPago,
			dominio.VentaConfirmada,
			dominio.VentaCancelada,
			dominio.VentaDevueltaParcial,
			dominio.VentaAnulada,
		}
		for _, est := range estados {
			t.Run(string(est), func(t *testing.T) {
				v := &dominio.Venta{
					Estado:    est,
					FechaHora: tRef,
					Items:     []dominio.ItemVenta{{ID: 1, Tipo: dominio.ItemProducto, CantidadMilesimas: 1000, ImporteCentavos: 150_000}},
				}
				err := v.Retomar(ahoraBA)
				if !errors.Is(err, dominio.ErrTransicionInvalida) {
					t.Fatalf("Retomar desde %s = %v; quiero ErrTransicionInvalida", est, err)
				}
				if v.Estado != est || !v.FechaHora.Equal(tRef) {
					t.Errorf("venta mutada tras transición inválida: estado=%s fecha=%v", v.Estado, v.FechaHora)
				}
			})
		}
	})
}

// RF-02, RNF-08, RNF-14, RNF-15, 7.4: CancelarVacia pasa una venta EnCurso con
// 0 ítems activos a Cancelada con MotivoCancelacion = nil y FechaHora UTC ms;
// rechaza si tiene ítems activos o desde estados ≠ EnCurso sin mutar.
func TestVenta_CancelarVacia(t *testing.T) {
	locBA := time.FixedZone("ART", -3*3600)
	ahoraBA := time.Date(2026, 12, 2, 12, 0, 5, 555_123_000, locBA)
	esperadaUTC := ahoraBA.UTC().Truncate(time.Millisecond)

	t.Run("EnCurso sin ítems activos pasa a Cancelada con motivo nil", func(t *testing.T) {
		casos := []struct {
			nombre string
			items  []dominio.ItemVenta
		}{
			{"slice nil", nil},
			{"slice vacío", []dominio.ItemVenta{}},
			{"solo suprimidos en 0", []dominio.ItemVenta{{ID: 1, Tipo: dominio.ItemProducto, CantidadMilesimas: 0}}},
		}
		for _, c := range casos {
			t.Run(c.nombre, func(t *testing.T) {
				v := &dominio.Venta{Estado: dominio.VentaEnCurso, FechaHora: tRef, Items: c.items}
				if err := v.CancelarVacia(ahoraBA); err != nil {
					t.Fatalf("CancelarVacia: %v", err)
				}
				if v.Estado != dominio.VentaCancelada {
					t.Errorf("Estado = %s; quiero Cancelada", v.Estado)
				}
				if v.MotivoCancelacion != nil {
					t.Errorf("MotivoCancelacion = %v; quiero nil", *v.MotivoCancelacion)
				}
				if v.FechaHora.Location() != time.UTC || !v.FechaHora.Equal(esperadaUTC) {
					t.Errorf("FechaHora = %v (%s); quiero %v (UTC)", v.FechaHora, v.FechaHora.Location(), esperadaUTC)
				}
			})
		}
	})

	t.Run("rechaza EnCurso con ítems activos sin mutar", func(t *testing.T) {
		v := &dominio.Venta{
			Estado:    dominio.VentaEnCurso,
			FechaHora: tRef,
			Items:     []dominio.ItemVenta{{ID: 1, Tipo: dominio.ItemProducto, CantidadMilesimas: 1000, ImporteCentavos: 150_000}},
		}
		err := v.CancelarVacia(ahoraBA)
		var de *dominio.Error
		if err == nil || !errors.As(err, &de) {
			t.Fatalf("err = %v; quiero *dominio.Error", err)
		}
		if v.Estado != dominio.VentaEnCurso || !v.FechaHora.Equal(tRef) {
			t.Errorf("venta mutada tras rechazar CancelarVacia: estado=%s fecha=%v", v.Estado, v.FechaHora)
		}
	})

	t.Run("estados distintos a EnCurso devuelven ErrTransicionInvalida sin mutar", func(t *testing.T) {
		estados := []dominio.EstadoVenta{
			dominio.VentaPausada,
			dominio.VentaEsperandoPago,
			dominio.VentaConfirmada,
			dominio.VentaCancelada,
			dominio.VentaDevueltaParcial,
			dominio.VentaAnulada,
		}
		for _, est := range estados {
			t.Run(string(est), func(t *testing.T) {
				v := &dominio.Venta{Estado: est, FechaHora: tRef}
				err := v.CancelarVacia(ahoraBA)
				if !errors.Is(err, dominio.ErrTransicionInvalida) {
					t.Fatalf("CancelarVacia desde %s = %v; quiero ErrTransicionInvalida", est, err)
				}
				if v.Estado != est || !v.FechaHora.Equal(tRef) {
					t.Errorf("venta mutada: estado=%s fecha=%v", v.Estado, v.FechaHora)
				}
			})
		}
	})
}

// ---------------------------------------------------------------------------
// T-PC1-19: Cascada de Supr sobre líneas AJUSTE (RN-08, HU-17, @PC-1).
// ---------------------------------------------------------------------------

// RN-08, HU-17 @PC-1: al suprimir un ítem (llega a 0 o decrementa) con ajustes
// vinculados (item_ajustado_id = item.ID), anula esos AJUSTE en 0 sin borrar
// filas; si no quedan ítems no-ajuste, anula también los AJUSTE globales; si
// quedan ítems pero el total restante quedaría <= 0, rechaza sin mutar.
func TestTicket_SuprCascadaAjustes(t *testing.T) {
	t.Run("suprimir ítem que llega a 0 anula sus AJUSTE vinculados sin borrar filas", func(t *testing.T) {
		v := &dominio.Venta{ID: 1, NumeroTicket: 1, Estado: dominio.VentaEnCurso}
		coca, _, err := v.AgregarProducto(cocaCola(), 1, true, tRef) // $1.500
		if err != nil {
			t.Fatal(err)
		}
		pan, err := v.AgregarGenerico(panGenerico(), 50_000, 1, tRef) // $500
		if err != nil {
			t.Fatal(err)
		}
		ajCoca, err := v.AgregarAjuste(dominio.PedidoAjuste{
			Tipo: dominio.AjusteDescuento, Modo: dominio.ModoImporte, ItemID: ptrID(coca.ID), Valor: 30_000,
		}, tRef)
		if err != nil {
			t.Fatal(err)
		}
		ajGlobal, err := v.AgregarAjuste(dominio.PedidoAjuste{
			Tipo: dominio.AjusteRecargo, Modo: dominio.ModoImporte, Valor: 10_000,
		}, tRef)
		if err != nil {
			t.Fatal(err)
		}

		cantFilasAntes := len(v.Items)
		sup, err := v.SuprimirItem(coca.ID)
		if err != nil {
			t.Fatalf("SuprimirItem: %v", err)
		}
		if sup.CantidadMilesimas != 0 || sup.ImporteCentavos != 0 {
			t.Errorf("ítem suprimido=(%d,%d); quiero (0,0)", sup.CantidadMilesimas, sup.ImporteCentavos)
		}
		if len(v.Items) != cantFilasAntes {
			t.Errorf("len(Items)=%d; quiero %d (sin borrar filas)", len(v.Items), cantFilasAntes)
		}
		for _, it := range v.Items {
			if it.ID == ajCoca.ID {
				if it.CantidadMilesimas != 0 || it.ImporteCentavos != 0 {
					t.Errorf("ajuste vinculado quedó activo: %+v", it)
				}
			}
			if it.ID == ajGlobal.ID {
				if it.CantidadMilesimas == 0 || it.ImporteCentavos != 10_000 {
					t.Errorf("ajuste global no debería anularse si queda otro ítem: %+v", it)
				}
			}
			if it.ID == coca.ID && it.TieneAjuste {
				t.Errorf("ítem suprimido no debe mantener TieneAjuste=true")
			}
		}
		if v.TotalBrutoCentavos != 50_000 || v.AjustesCentavos != 10_000 || v.TotalFinalCentavos != 60_000 {
			t.Errorf("totales=(%d,%d,%d); quiero (50000,10000,60000)",
				v.TotalBrutoCentavos, v.AjustesCentavos, v.TotalFinalCentavos)
		}
		if v.UltimoItemID == nil || *v.UltimoItemID != pan.ID {
			t.Errorf("UltimoItemID=%v; quiero %d (pan)", v.UltimoItemID, pan.ID)
		}
	})

	t.Run("decrementar ítem > 1 unidad con AJUSTE vinculado anula el AJUSTE vinculado sin borrar filas", func(t *testing.T) {
		v := &dominio.Venta{ID: 2, NumeroTicket: 2, Estado: dominio.VentaEnCurso}
		coca, _, err := v.AgregarProducto(cocaCola(), 3, true, tRef) // 3 x $1.500 = $4.500
		if err != nil {
			t.Fatal(err)
		}
		ajCoca, err := v.AgregarAjuste(dominio.PedidoAjuste{
			Tipo: dominio.AjusteDescuento, Modo: dominio.ModoPorcentaje, ItemID: ptrID(coca.ID), Valor: 1_000, // -10% = -$450
		}, tRef)
		if err != nil {
			t.Fatal(err)
		}

		dec, err := v.SuprimirItem(coca.ID)
		if err != nil {
			t.Fatalf("SuprimirItem: %v", err)
		}
		if dec.CantidadMilesimas != 2000 || dec.ImporteCentavos != 300_000 {
			t.Errorf("coca decrementada=(%d,%d); quiero (2000,300000)", dec.CantidadMilesimas, dec.ImporteCentavos)
		}
		if len(v.Items) != 2 {
			t.Errorf("len(Items)=%d; quiero 2 (sin borrar filas)", len(v.Items))
		}
		if v.Items[0].TieneAjuste {
			t.Errorf("coca debe quedar con TieneAjuste=false tras anular ajuste vinculado")
		}
		if v.Items[1].ID != ajCoca.ID || v.Items[1].CantidadMilesimas != 0 || v.Items[1].ImporteCentavos != 0 {
			t.Errorf("ajuste vinculado=%+v; quiero Cantidad=0 e Importe=0", v.Items[1])
		}
		if v.TotalBrutoCentavos != 300_000 || v.AjustesCentavos != 0 || v.TotalFinalCentavos != 300_000 {
			t.Errorf("totales=(%d,%d,%d); quiero (300000,0,300000)",
				v.TotalBrutoCentavos, v.AjustesCentavos, v.TotalFinalCentavos)
		}
	})

	t.Run("al quedar sin ítems no-ajuste anula también los AJUSTE globales", func(t *testing.T) {
		v := &dominio.Venta{ID: 3, NumeroTicket: 3, Estado: dominio.VentaEnCurso}
		coca, _, err := v.AgregarProducto(cocaCola(), 1, true, tRef) // $1.500
		if err != nil {
			t.Fatal(err)
		}
		if _, err := v.AgregarAjuste(dominio.PedidoAjuste{
			Tipo: dominio.AjusteRecargo, Modo: dominio.ModoImporte, ItemID: ptrID(coca.ID), Valor: 20_000,
		}, tRef); err != nil {
			t.Fatal(err)
		}
		if _, err := v.AgregarAjuste(dominio.PedidoAjuste{
			Tipo: dominio.AjusteDescuento, Modo: dominio.ModoImporte, Valor: 30_000,
		}, tRef); err != nil {
			t.Fatal(err)
		}

		if _, err := v.SuprimirItem(coca.ID); err != nil {
			t.Fatalf("SuprimirItem: %v", err)
		}
		if len(v.Items) != 3 {
			t.Errorf("len(Items)=%d; quiero 3", len(v.Items))
		}
		for i, it := range v.Items {
			if it.CantidadMilesimas != 0 || it.ImporteCentavos != 0 {
				t.Errorf("item[%d]=%+v; todos deben quedar en 0", i, it)
			}
		}
		if v.TotalBrutoCentavos != 0 || v.AjustesCentavos != 0 || v.TotalFinalCentavos != 0 {
			t.Errorf("totales=(%d,%d,%d); quiero (0,0,0)",
				v.TotalBrutoCentavos, v.AjustesCentavos, v.TotalFinalCentavos)
		}
		if v.TieneItemsActivos() {
			t.Errorf("TieneItemsActivos()=true; quiero false")
		}
		if v.UltimoItemID != nil {
			t.Errorf("UltimoItemID=%v; quiero nil", *v.UltimoItemID)
		}
	})

	t.Run("rechaza si quedan ítems pero total restante sería <= 0 por descuento global previo", func(t *testing.T) {
		casos := []struct {
			nombre      string
			importePan  dinero.Centavos
			descuentoGl dinero.Centavos
		}{
			{"total restante negativo", 100_000, 150_000},    // Coca $1.500 + Pan $1.000 - $1.500 = $1.000; sin Coca -> -$500
			{"total restante exacto cero", 100_000, 100_000}, // Coca $1.500 + Pan $1.000 - $1.000 = $1.500; sin Coca -> $0
		}

		for _, c := range casos {
			t.Run(c.nombre, func(t *testing.T) {
				v := &dominio.Venta{ID: 4, NumeroTicket: 4, Estado: dominio.VentaEnCurso}
				coca, _, err := v.AgregarProducto(cocaCola(), 1, true, tRef)
				if err != nil {
					t.Fatal(err)
				}
				if _, err := v.AgregarGenerico(panGenerico(), c.importePan, 1, tRef); err != nil {
					t.Fatal(err)
				}
				if _, err := v.AgregarAjuste(dominio.PedidoAjuste{
					Tipo: dominio.AjusteDescuento, Modo: dominio.ModoImporte, ItemID: ptrID(coca.ID), Valor: 20_000,
				}, tRef); err != nil {
					t.Fatal(err)
				}
				if _, err := v.AgregarAjuste(dominio.PedidoAjuste{
					Tipo: dominio.AjusteDescuento, Modo: dominio.ModoImporte, Valor: int64(c.descuentoGl),
				}, tRef); err != nil {
					t.Fatal(err)
				}

				prevItems := append([]dominio.ItemVenta(nil), v.Items...)
				prevBruto := v.TotalBrutoCentavos
				prevAj := v.AjustesCentavos
				prevFinal := v.TotalFinalCentavos
				prevUlt := v.UltimoItemID

				_, err = v.SuprimirItem(coca.ID)
				if err == nil {
					t.Fatalf("esperaba rechazo por total restante <= 0")
				}
				var de *dominio.Error
				if !errors.As(err, &de) {
					t.Fatalf("esperaba *dominio.Error, obtuve %T: %v", err, err)
				}
				if v.TotalBrutoCentavos != prevBruto || v.AjustesCentavos != prevAj || v.TotalFinalCentavos != prevFinal {
					t.Errorf("totales mutados tras rechazo: (%d,%d,%d)",
						v.TotalBrutoCentavos, v.AjustesCentavos, v.TotalFinalCentavos)
				}
				if (v.UltimoItemID == nil) != (prevUlt == nil) || (v.UltimoItemID != nil && *v.UltimoItemID != *prevUlt) {
					t.Errorf("UltimoItemID mutado tras rechazo")
				}
				for i := range prevItems {
					if v.Items[i] != prevItems[i] {
						t.Errorf("item[%d] mutado tras rechazo: %+v vs %+v", i, v.Items[i], prevItems[i])
					}
				}
			})
		}
	})
}

// RF-60 hueco 13 (T-PC5-01, tanda 1): se agrupan los escaneos con mismo producto,
// precio, pack y MISMA oferta; el AJUSTE de oferta no impide agrupar, uno propio
// del cajero sí. Necesita ProductoTicket.OfertaID *int64 (ver ofertas_test.go).
// Las pruebas existentes de agrupación siguen valiendo tal cual: una línea con
// OfertaID no agrupa con un producto sin oferta.
func TestRF60_AgrupaMismaOferta(t *testing.T) {
	yogur := func(oferta *int64) dominio.ProductoTicket {
		return dominio.ProductoTicket{ProductoID: 50, RubroID: 1, Nombre: "Yogur", Tipo: "NORMAL",
			PrecioVentaCentavos: ptrCentavos(200_000), CostoCentavos: 120_000, CostoReal: true,
			UnidadesPorPack: 1, OfertaID: oferta}
	}
	lineaOferta := func(oferta *int64, tieneAjuste bool) dominio.ItemVenta {
		return dominio.ItemVenta{ID: 1, ProductoID: ptrID(50), Tipo: dominio.ItemProducto, Descripcion: "Yogur",
			CantidadMilesimas: 1000, UnidadesPorPack: 1, PrecioUnitarioCentavos: 200_000, ImporteCentavos: 200_000,
			OfertaID: oferta, TieneAjuste: tieneAjuste}
	}
	casos := []struct {
		nombre   string
		linea    dominio.ItemVenta
		producto dominio.ProductoTicket
		agrupa   bool
	}{
		{"misma oferta agrupa", lineaOferta(ptrID(7), false), yogur(ptrID(7)), true},
		{"oferta distinta no agrupa", lineaOferta(ptrID(7), false), yogur(ptrID(8)), false},
		{"línea con oferta y producto sin oferta no agrupa", lineaOferta(ptrID(7), false), yogur(nil), false},
		{"línea sin oferta y producto con oferta no agrupa", lineaOferta(nil, false), yogur(ptrID(7)), false},
		{"sin oferta ni ajuste agrupa (como siempre)", lineaOferta(nil, false), yogur(nil), true},
		{"ajuste propio del cajero impide agrupar", lineaOferta(ptrID(7), true), yogur(ptrID(7)), false},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			v := &dominio.Venta{Estado: dominio.VentaEnCurso, Items: []dominio.ItemVenta{c.linea}}
			if err := v.RecalcularTotales(); err != nil {
				t.Fatal(err)
			}
			it, agrupado, err := v.AgregarProducto(c.producto, 1, true, tRef)
			if err != nil || agrupado != c.agrupa {
				t.Fatalf("agrupado=%v err=%v; quiero agrupado=%v", agrupado, err, c.agrupa)
			}
			if c.agrupa && (len(v.Items) != 1 || it.CantidadMilesimas != 2000 || it.ImporteCentavos != 400_000) {
				t.Errorf("agrupada: items=%d cantidad=%d importe=%d", len(v.Items), it.CantidadMilesimas, it.ImporteCentavos)
			}
			if !c.agrupa && len(v.Items) != 2 {
				t.Errorf("items = %d; quiero 2 líneas", len(v.Items))
			}
		})
	}

	t.Run("un AJUSTE de oferta sobre la línea no impide agrupar ni marca TieneAjuste", func(t *testing.T) {
		v := &dominio.Venta{Estado: dominio.VentaEnCurso, Items: []dominio.ItemVenta{
			lineaOferta(ptrID(7), false),
			{ID: 2, Tipo: dominio.ItemAjuste, ItemAjustadoID: ptrID(1), OfertaID: ptrID(7), CantidadMilesimas: 1000,
				UnidadesPorPack: 1, PrecioUnitarioCentavos: -10_000, ImporteCentavos: -10_000},
		}}
		if err := v.RecalcularTotales(); err != nil {
			t.Fatal(err)
		}
		if _, agrupado, err := v.AgregarProducto(yogur(ptrID(7)), 1, true, tRef); err != nil || !agrupado {
			t.Fatalf("agrupado=%v err=%v; quiero agrupado", agrupado, err)
		}
	})
}
