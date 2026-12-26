// RF-60, HU-01, CP-01: botón + de la línea seleccionada (T-DIS-05, decisiones 3 y 10).
package servicio_test

import (
	"errors"
	"testing"

	catdominio "pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/dinero"
)

func (e *entorno) escanear(codigo string, mult int64) dominio.Venta {
	e.t.Helper()
	v, err := e.pos.EscanearCodigo(conCaja(e.t), servicio.EscanearPedido{
		Codigo: codigo, Origen: dominio.OrigenLector, Multiplicador: mult,
	})
	if err != nil {
		e.t.Fatalf("escanear %s: %v", codigo, err)
	}
	return v
}

// T-DIS-05 1.2 (decisión 10): «+» = re-escanear. Mismo precio suma en la línea.
func TestSumarItem_ComunSumaEnLaLinea(t *testing.T) {
	e := nuevoEntorno(t, true)
	e.abrirTurno()
	e.sembrarNormal("Coca-Cola 2.25L", nil, 150_000, 95_000, "7790895000997")
	v := e.escanear("7790895000997", 2)

	v, err := e.pos.SumarItem(conCaja(t), v.Items[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(v.Items) != 1 || v.Items[0].CantidadMilesimas != 3000 || v.Items[0].ImporteCentavos != 450_000 || v.TotalFinalCentavos != 450_000 {
		t.Errorf("venta = %+v", v)
	}
	if v.UltimoItemID == nil || *v.UltimoItemID != v.Items[0].ID {
		t.Errorf("UltimoItemID = %v", v.UltimoItemID)
	}
	var cant, imp int64
	if err := e.base.Lector().QueryRowContext(t.Context(),
		"SELECT cantidad_milesimas, importe_centavos FROM item_venta WHERE id = ?", v.Items[0].ID).Scan(&cant, &imp); err != nil {
		t.Fatal(err)
	}
	if cant != 3000 || imp != 450_000 {
		t.Errorf("en base cantidad=%d importe=%d", cant, imp)
	}
	if n := e.contar(`SELECT count(*) FROM log_auditoria WHERE accion = 'ITEM_BORRADO'`); n != 0 {
		t.Errorf("auditoría = %d; quiero 0", n)
	}
}

func TestSumarItem_PackSumaUnPack(t *testing.T) {
	e := nuevoEntorno(t, true)
	e.abrirTurno()
	p := e.sembrarNormal("Cerveza lata", nil, 100_000, 60_000)
	if _, err := e.cat.AgregarCodigo(conCaja(t), p.ID, "7790002000002", catdominio.DatosCodigoBarra{
		UnidadesPorPack: 6, PrecioPackCentavos: cent(500_000),
	}); err != nil {
		t.Fatal(err)
	}
	v := e.escanear("7790002000002", 1)
	v, err := e.pos.SumarItem(conCaja(t), v.Items[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(v.Items) != 1 || v.Items[0].CantidadMilesimas != 2000 || v.Items[0].UnidadesPorPack != 6 ||
		v.Items[0].ImporteCentavos != 1_000_000 || v.Unidades() != 12 {
		t.Errorf("venta = %+v", v)
	}
}

func TestSumarItem_PrecioCambiadoCreaLineaNueva(t *testing.T) {
	e := nuevoEntorno(t, true)
	e.abrirTurno()
	p := e.sembrarNormal("Coca-Cola 2.25L", nil, 150_000, 95_000, "7790895000997")
	v := e.escanear("7790895000997", 1)
	if _, err := e.base.Escritor().ExecContext(t.Context(),
		"UPDATE producto SET precio_venta_centavos = 170000 WHERE id = ?", p.ID); err != nil {
		t.Fatal(err)
	}
	v, err := e.pos.SumarItem(conCaja(t), v.Items[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(v.Items) != 2 || v.Items[0].PrecioUnitarioCentavos != 150_000 || v.Items[1].PrecioUnitarioCentavos != 170_000 ||
		v.Items[1].CantidadMilesimas != 1000 || v.TotalFinalCentavos != 320_000 {
		t.Errorf("venta = %+v", v)
	}
}

func TestSumarItem_Pesable_Rechazado(t *testing.T) {
	e := nuevoEntorno(t, true)
	e.abrirTurno()
	p := e.sembrarPesable("Jamón", 101, 1_200_000, 700_000, e.categoriaGeneral())
	g := dinero.Milesimas(250_000)
	v, err := e.pos.AgregarPesable(conCaja(t), servicio.AgregarPesablePedido{ProductoID: p.ID, GramosMilesimas: &g})
	if err != nil {
		t.Fatal(err)
	}
	_, err = e.pos.SumarItem(conCaja(t), v.Items[0].ID)
	var de *dominio.Error
	if !errors.As(err, &de) || de.Codigo != dominio.CodigoDatosInvalidos {
		t.Errorf("err = %v; quiero datos_invalidos", err)
	}
	if n := e.contar("SELECT count(*) FROM item_venta"); n != 1 {
		t.Errorf("item_venta = %d; quiero 1", n)
	}
}

func TestSumarItem_CobroAbierto_SinTurno_Inexistente(t *testing.T) {
	e := nuevoEntorno(t, true)
	t.Run("sin turno", func(t *testing.T) {
		if _, err := e.pos.SumarItem(conCaja(t), 1); !errors.Is(err, dominio.ErrSinTurno) {
			t.Errorf("sin turno = %v", err)
		}
	})
	e.abrirTurno()
	e.sembrarNormal("Coca-Cola 2.25L", nil, 150_000, 95_000, "7790895000997")
	v := e.escanear("7790895000997", 1)
	t.Run("inexistente", func(t *testing.T) {
		if _, err := e.pos.SumarItem(conCaja(t), 99999); !errors.Is(err, dominio.ErrNoExiste) {
			t.Errorf("inexistente = %v", err)
		}
	})
	t.Run("id cero", func(t *testing.T) {
		if _, err := e.pos.SumarItem(conCaja(t), 0); err == nil {
			t.Errorf("id 0 debía fallar")
		}
	})
	t.Run("cobro abierto", func(t *testing.T) {
		if _, err := e.base.Escritor().ExecContext(t.Context(), "UPDATE venta SET estado = 'EsperandoPago'"); err != nil {
			t.Fatal(err)
		}
		if _, err := e.pos.SumarItem(conCaja(t), v.Items[0].ID); !errors.Is(err, dominio.ErrCobroEnCurso) {
			t.Errorf("cobro abierto = %v; quiero ErrCobroEnCurso", err)
		}
		var cant int64
		_ = e.base.Lector().QueryRowContext(t.Context(), "SELECT cantidad_milesimas FROM item_venta").Scan(&cant)
		if cant != 1000 {
			t.Errorf("cantidad = %d; quiero 1000", cant)
		}
	})
}

// T-DIS-05 F4: el producto cambió después de agregar la línea; «+» no suma.
func TestSumarItem_ProductoYaNoSumable(t *testing.T) {
	casos := []struct{ nombre, sql string }{
		{"desactivado", "UPDATE producto SET activo = 0, deleted_at = '2026-12-01T00:00:00.000Z' WHERE id = ?"},
		{"tipo distinto de NORMAL", "UPDATE producto SET tipo = 'PESABLE', plu = 150, precio_kg_centavos = 1200000, precio_venta_centavos = NULL WHERE id = ?"},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			e := nuevoEntorno(t, true)
			e.abrirTurno()
			p := e.sembrarNormal("Coca-Cola 2.25L", nil, 150_000, 95_000, "7790895000997")
			v := e.escanear("7790895000997", 1)
			if _, err := e.base.Escritor().ExecContext(t.Context(), c.sql, p.ID); err != nil {
				t.Fatal(err)
			}
			_, err := e.pos.SumarItem(conCaja(t), v.Items[0].ID)
			var de *dominio.Error
			if !errors.As(err, &de) || de.Codigo != dominio.CodigoDatosInvalidos ||
				de.Mensaje != "Ese producto ya no se puede sumar: escanealo de nuevo." {
				t.Fatalf("err = %v; quiero datos_invalidos «ya no se puede sumar»", err)
			}
			var cant int64
			if err := e.base.Lector().QueryRowContext(t.Context(), "SELECT cantidad_milesimas FROM item_venta").Scan(&cant); err != nil {
				t.Fatal(err)
			}
			if cant != 1000 || e.contar("SELECT count(*) FROM item_venta") != 1 {
				t.Errorf("el ticket cambió: cantidad = %d", cant)
			}
		})
	}
}

// packsIguales siembra un producto con dos códigos de pack de 6: $5.000 y $5.500.
func (e *entorno) packsIguales() {
	e.t.Helper()
	p := e.sembrarNormal("Cerveza lata", nil, 100_000, 60_000)
	for codigo, precio := range map[string]int64{"7790002000002": 500_000, "7790002000019": 550_000} {
		if _, err := e.cat.AgregarCodigo(conCaja(e.t), p.ID, codigo, catdominio.DatosCodigoBarra{
			UnidadesPorPack: 6, PrecioPackCentavos: cent(precio),
		}); err != nil {
			e.t.Fatal(err)
		}
	}
}

// RF-34, D41: con dos códigos de pack de iguales unidades, «+» suma el que se escaneó.
func TestSumarItem_PackConDosCodigos_SumaElEscaneado_RF34(t *testing.T) {
	e := nuevoEntorno(t, true)
	e.abrirTurno()
	e.packsIguales()
	v := e.escanear("7790002000019", 1)
	v, err := e.pos.SumarItem(conCaja(t), v.Items[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(v.Items) != 1 || v.Items[0].CantidadMilesimas != 2000 || v.TotalFinalCentavos != 1_100_000 {
		t.Errorf("venta = %+v; quiero una línea de 2 packs de $5.500", v)
	}
}

// RF-34, D41: si ninguno tiene el precio de la línea, dice qué código escanear y no toca el ticket.
func TestSumarItem_PackConDosCodigos_DiceCualUsar_RF34(t *testing.T) {
	e := nuevoEntorno(t, true)
	e.abrirTurno()
	e.packsIguales()
	v := e.escanear("7790002000019", 1)
	if _, err := e.base.Escritor().ExecContext(t.Context(),
		"UPDATE codigo_barra SET precio_pack_centavos = 600000 WHERE codigo = '7790002000019'"); err != nil {
		t.Fatal(err)
	}
	_, err := e.pos.SumarItem(conCaja(t), v.Items[0].ID)
	var de *dominio.Error
	if !errors.As(err, &de) || de.Codigo != dominio.CodigoDatosInvalidos ||
		de.Mensaje != "Ese pack tiene más de un código. Escaneá el que corresponde: 7790002000002 ($5.000) o 7790002000019 ($6.000)." {
		t.Fatalf("err = %v; quiero el aviso con los dos códigos", err)
	}
	if n := e.contar("SELECT count(*) FROM item_venta WHERE cantidad_milesimas = 1000"); n != 1 || e.contar("SELECT count(*) FROM item_venta") != 1 {
		t.Error("el ticket cambió")
	}
}
