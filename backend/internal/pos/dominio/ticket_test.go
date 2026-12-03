// RN-20 (orden de búsqueda), RF-01, RF-05, RF-27 (N*), RF-28/RF-59 (genéricos
// 01-09), RF-34 (packs con y sin precio de pack), RF-60 (agrupación no
// consecutiva), RF-68 y HU-18 (contador de unidades y último ítem destacado),
// RN-17 (costo congelado), RN-21 (Supr), Sección 5, 10.5 y RNF-12 (enteros sin
// float): pruebas puras de tabla del dominio pos. Plan T-PC1-10.
//
// Contrato que asumen estas pruebas (backend/internal/pos/dominio):
//
//	type Error struct { Codigo, Mensaje string }
//	var ErrNoExiste, ErrCodigoInexistente, ErrSinTurno, ErrNoDisponible, ErrTransicionInvalida *Error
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
