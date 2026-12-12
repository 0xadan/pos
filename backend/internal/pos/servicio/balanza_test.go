// RF-03 RF-60 RN-06 RN-17 RN-20 CP-64 @PC-4 HU-02 "Etiqueta de balanza en caja"
// (T-PC4-01, Tanda 2, 02-plan.md). SQLite en t.TempDir(), reloj falso,
// catálogo real. El lector manda el EAN-13 de la balanza y la caja agrega el
// pesable con el importe de la etiqueta (o el peso al precio vigente).
//
// Contrato que asumen estas pruebas (backend/internal/pos/servicio):
//
//	func (s *Servicio) FijarFormatoBalanza(f dominio.FormatoBalanza)
//
// Códigos con verificador calculado (plan, «Datos comunes»):
//
//	2000101012009 PLU 101 importe 1200   2000101012504 PLU 101 valor 1250
//	2000101000006 valor 0                2000105012005 PLU 105
//	2000099012005 PLU 99                 2000400012007 PLU 400
//	2000201012008 PLU 201                2000150012005 PLU 150
//	2100101012006 prefijo 21             2000101012008 verificador inválido
//
// Ajuste frente al plan: con un ticket de cobro abierto el servicio ya
// responde `cobro_en_curso` (ErrCobroEnCurso), no `cobro_abierto`.
package servicio_test

import (
	"errors"
	"testing"

	catdominio "pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/dinero"
)

const (
	etiquetaJamon1200   = "2000101012009"
	etiquetaJamon1250   = "2000101012504"
	etiquetaSinValor    = "2000101000006"
	etiquetaVerifMala   = "2000101012008"
	etiquetaSalame1200  = "2000105012005"
	etiquetaPLU99       = "2000099012005"
	etiquetaPLU400      = "2000400012007"
	etiquetaPLU201      = "2000201012008"
	etiquetaPLU150      = "2000150012005"
	etiquetaPrefijo21   = "2100101012006"
	mensajeEtiquetaMal  = "La etiqueta de la balanza no se leyó bien. Escaneala de nuevo."
	mensajeEtiquetaSinV = "La etiqueta de la balanza no trae el valor."
)

func formatoImporte() dominio.FormatoBalanza {
	return dominio.FormatoBalanza{Prefijos: []string{"20"}, PLUDigitos: 5, Valor: "importe", ValorDigitos: 5, Decimales: 0}
}

func formatoPeso() dominio.FormatoBalanza {
	return dominio.FormatoBalanza{Prefijos: []string{"20"}, PLUDigitos: 5, Valor: "peso", ValorDigitos: 5, Decimales: 3}
}

// lector arma el pedido de una lectura del lector (sin multiplicador).
func lector(codigo string) servicio.EscanearPedido {
	return servicio.EscanearPedido{Codigo: codigo, Origen: dominio.OrigenLector, Multiplicador: 1}
}

// entornoBalanza: turno abierto, formato de importe y «Jamón Cocido» PLU 101
// a $12.000/kg con costo $8.000/kg.
func entornoBalanza(t *testing.T) (*entorno, int64) {
	t.Helper()
	e := nuevoEntorno(t, true)
	e.abrirTurno()
	e.pos.FijarFormatoBalanza(formatoImporte())
	jamon := e.sembrarPesable("Jamón Cocido", 101, 1_200_000, 800_000, e.categoriaPorNombre("Fiambrería", "Fiambrería"))
	return e, jamon.ID
}

func quiereErrorPos(t *testing.T, caso string, err error, codigo, mensaje string) {
	t.Helper()
	quiereCodigoPos(t, caso, err, codigo)
	if err != nil && mensaje != "" {
		if got := mensajePos(err); got != mensaje {
			t.Errorf("%s: mensaje = %q; quiero %q", caso, got, mensaje)
		}
	}
}

// RF-03 RN-06 RN-17 @PC-4 HU-02 "Fiambre por importe": 2000101012009 → $1.200
// de Jamón ($12.000/kg) = 100 g, costo $8.000/kg (80.000 c por la línea).
func TestEscanear_EtiquetaImporte_Escenario_PC4HU02(t *testing.T) {
	e, jamonID := entornoBalanza(t)
	v, err := e.pos.EscanearCodigo(conCaja(t), lector(etiquetaJamon1200))
	if err != nil {
		t.Fatalf("etiqueta: %v", err)
	}
	if len(v.Items) != 1 || v.TotalFinalCentavos != 120_000 {
		t.Fatalf("ticket = %d ítems, total %d; quiero 1 y 120000", len(v.Items), v.TotalFinalCentavos)
	}
	it := v.Items[0]
	if it.Tipo != dominio.ItemPesable || it.ProductoID == nil || *it.ProductoID != jamonID ||
		it.Descripcion != "Jamón Cocido" || it.ImporteCentavos != 120_000 || it.CantidadMilesimas != 100 ||
		it.PrecioUnitarioCentavos != 1_200_000 || it.CostoUnitarioCentavos != 800_000 || it.CostoEstimado {
		t.Errorf("línea = %+v", it)
	}
	if costoLinea := int64(it.CostoUnitarioCentavos) * int64(it.CantidadMilesimas) / 1000; costoLinea != 80_000 {
		t.Errorf("costo de la línea = %d; quiero 80000", costoLinea)
	}
	var tipoBD string
	var cantBD, impBD int64
	if err := e.base.Lector().QueryRowContext(t.Context(),
		"SELECT tipo, cantidad_milesimas, importe_centavos FROM item_venta WHERE id = ?", it.ID).Scan(&tipoBD, &cantBD, &impBD); err != nil {
		t.Fatal(err)
	}
	if tipoBD != "PESABLE" || cantBD != 100 || impBD != 120_000 {
		t.Errorf("BD = %s %d %d; quiero PESABLE 100 120000", tipoBD, cantBD, impBD)
	}
}

// RN-06: el precio/kg sube a $15.000 después de imprimir la etiqueta; el
// importe de la etiqueta manda: sigue $1.200 y los gramos se recalculan (80).
func TestEscanear_EtiquetaImporte_PrecioCambiado_RN06(t *testing.T) {
	e, jamonID := entornoBalanza(t)
	nuevo := dinero.Centavos(1_500_000)
	if _, err := e.cat.CambiarPrecios(conCaja(t), jamonID, catdominio.PreciosACambiar{PrecioKgCentavos: &nuevo}, catdominio.OrigenManual); err != nil {
		t.Fatal(err)
	}
	v, err := e.pos.EscanearCodigo(conCaja(t), lector(etiquetaJamon1200))
	if err != nil {
		t.Fatal(err)
	}
	it := v.Items[0]
	if it.ImporteCentavos != 120_000 || it.CantidadMilesimas != 80 || it.PrecioUnitarioCentavos != 1_500_000 {
		t.Errorf("línea = importe %d cantidad %d precio %d; quiero 120000, 80, 1500000",
			it.ImporteCentavos, it.CantidadMilesimas, it.PrecioUnitarioCentavos)
	}
}

// RF-03 RN-06: etiqueta con peso (1250 g) → importe al precio vigente.
func TestEscanear_EtiquetaPeso_PrecioVigente(t *testing.T) {
	e, _ := entornoBalanza(t)
	e.pos.FijarFormatoBalanza(formatoPeso())
	v, err := e.pos.EscanearCodigo(conCaja(t), lector(etiquetaJamon1250))
	if err != nil {
		t.Fatal(err)
	}
	it := v.Items[0]
	// 1,25 kg · $12.000 = $15.000 = 1.500.000 c (el plan escribe «15.000 c»: son pesos).
	if it.ImporteCentavos != 1_500_000 || it.CantidadMilesimas != 1250 || it.PrecioUnitarioCentavos != 1_200_000 || v.TotalFinalCentavos != 1_500_000 {
		t.Errorf("línea = %+v total %d; quiero importe 1500000 cantidad 1250", it, v.TotalFinalCentavos)
	}
}

// RN-17: pesable sin costo cargado → costo estimado por margen, igual que
// AgregarPesablePorImporte (AgregarPesable por importe de la misma venta).
func TestEscanear_EtiquetaImporte_CostoEstimado_RN17(t *testing.T) {
	e := nuevoEntorno(t, true)
	e.abrirTurno()
	e.pos.FijarFormatoBalanza(formatoImporte())
	jamon := e.sembrarPesable("Jamón Cocido", 101, 1_200_000, 0, e.categoriaPorNombre("Fiambrería", "Fiambrería"))
	if _, err := e.pos.EscanearCodigo(conCaja(t), lector(etiquetaJamon1200)); err != nil {
		t.Fatal(err)
	}
	v, err := e.pos.AgregarPesable(conCaja(t), servicio.AgregarPesablePedido{ProductoID: jamon.ID, ImporteCentavos: cent(120_000)})
	if err != nil {
		t.Fatal(err)
	}
	etq, ref := v.Items[0], v.Items[1]
	if !etq.CostoEstimado || etq.CostoUnitarioCentavos != ref.CostoUnitarioCentavos || etq.CantidadMilesimas != ref.CantidadMilesimas {
		t.Errorf("etiqueta = costo %d estimado=%v cant %d; referencia = costo %d estimado=%v cant %d",
			etq.CostoUnitarioCentavos, etq.CostoEstimado, etq.CantidadMilesimas,
			ref.CostoUnitarioCentavos, ref.CostoEstimado, ref.CantidadMilesimas)
	}
}

// RN-20 decisión 11: un producto activo con CODIGO_BARRA igual al código gana;
// si está de baja, el código se toma como etiqueta.
func TestEscanear_CodigoExactoGana_RN20(t *testing.T) {
	e, _ := entornoBalanza(t)
	alfajor := e.sembrarNormal("Alfajor triple", nil, 150_000, 90_000, etiquetaJamon1200)
	v, err := e.pos.EscanearCodigo(conCaja(t), lector(etiquetaJamon1200))
	if err != nil {
		t.Fatal(err)
	}
	if len(v.Items) != 1 || v.Items[0].Tipo == dominio.ItemPesable || v.Items[0].ProductoID == nil ||
		*v.Items[0].ProductoID != alfajor.ID || v.Items[0].CantidadMilesimas != 1000 || v.Items[0].ImporteCentavos != 150_000 {
		t.Fatalf("producto exacto = %+v; quiero 1 u del alfajor a 150000", v.Items)
	}
	if err := e.cat.BajaProducto(conCaja(t), alfajor.ID); err != nil {
		t.Fatal(err)
	}
	v, err = e.pos.EscanearCodigo(conCaja(t), lector(etiquetaJamon1200))
	if err != nil {
		t.Fatal(err)
	}
	if len(v.Items) != 2 || v.Items[1].Tipo != dominio.ItemPesable || v.Items[1].ImporteCentavos != 120_000 {
		t.Errorf("con el producto de baja = %+v; quiero el pesable de $1.200", v.Items)
	}
}

// RN-20 decisión 6: verificador inválido → rechazo y ticket sin cambios.
func TestEscanear_VerificadorInvalido_Rechazo(t *testing.T) {
	e, _ := entornoBalanza(t)
	_, err := e.pos.EscanearCodigo(conCaja(t), lector(etiquetaVerifMala))
	quiereErrorPos(t, "verificador", err, "etiqueta_balanza_invalida", mensajeEtiquetaMal)
	if n := e.contar("SELECT count(*) FROM item_venta"); n != 0 {
		t.Errorf("item_venta = %d; quiero 0", n)
	}
}

// RN-06: etiqueta sin importe ni peso → error único «no trae el valor».
func TestEscanear_EtiquetaSinValor(t *testing.T) {
	for nombre, f := range map[string]dominio.FormatoBalanza{"importe": formatoImporte(), "peso": formatoPeso()} {
		t.Run(nombre, func(t *testing.T) {
			e, _ := entornoBalanza(t)
			e.pos.FijarFormatoBalanza(f)
			_, err := e.pos.EscanearCodigo(conCaja(t), lector(etiquetaSinValor))
			if !errors.Is(err, dominio.ErrEtiquetaBalanzaSinValor) {
				t.Fatalf("err = %v; quiero ErrEtiquetaBalanzaSinValor", err)
			}
			quiereErrorPos(t, nombre, err, "etiqueta_balanza_sin_valor", mensajeEtiquetaSinV)
			if n := e.contar("SELECT count(*) FROM item_venta"); n != 0 {
				t.Errorf("item_venta = %d; quiero 0", n)
			}
		})
	}
}

// RN-20 huecos 9 y 10: PLU fuera de 100–399 o sin pesable cargado →
// plu_no_cargado con el número de la etiqueta.
func TestEscanear_PLUNoCargado_Etiqueta(t *testing.T) {
	e, _ := entornoBalanza(t)
	for codigo, plu := range map[string]string{etiquetaPLU99: "99", etiquetaPLU400: "400", etiquetaPLU201: "201"} {
		_, err := e.pos.EscanearCodigo(conCaja(t), lector(codigo))
		quiereErrorPos(t, codigo, err, dominio.CodigoPLUNoCargado, "No hay un pesable cargado con el PLU "+plu+".")
		if !errors.Is(err, dominio.PLUNoCargado(plu)) {
			t.Errorf("%s: %v no es PLUNoCargado(%s)", codigo, err, plu)
		}
	}
	if n := e.contar("SELECT count(*) FROM item_venta"); n != 0 {
		t.Errorf("item_venta = %d; quiero 0", n)
	}
}

// RN-20 hueco 10: pesable de baja → plu_no_cargado; pesable sin precio/kg →
// ErrPesableSinPrecio. (El plan también nombra «PLU que no es PESABLE»: el
// catálogo no deja asignar PLU a otros tipos, no hay cómo armarlo.)
func TestEscanear_PLUDeProductoNoPesable_Rechazo(t *testing.T) {
	e, jamonID := entornoBalanza(t)
	e.sembrarPesable("Salame", 105, 0, 0, e.categoriaPorNombre("Fiambrería", "Fiambrería"))
	_, err := e.pos.EscanearCodigo(conCaja(t), lector(etiquetaSalame1200))
	if !errors.Is(err, dominio.ErrPesableSinPrecio) {
		t.Errorf("sin precio/kg: err = %v; quiero ErrPesableSinPrecio", err)
	}
	quiereErrorPos(t, "sin precio", err, dominio.CodigoPesableSinPrecio, "Ese pesable no tiene precio por kilo cargado.")

	if err := e.cat.BajaProducto(conCaja(t), jamonID); err != nil {
		t.Fatal(err)
	}
	_, err = e.pos.EscanearCodigo(conCaja(t), lector(etiquetaJamon1200))
	quiereErrorPos(t, "de baja", err, dominio.CodigoPLUNoCargado, "No hay un pesable cargado con el PLU 101.")
	if n := e.contar("SELECT count(*) FROM item_venta"); n != 0 {
		t.Errorf("item_venta = %d; quiero 0", n)
	}
}

// RF-60 hueco 13: dos etiquetas iguales = dos líneas, nunca se agrupan.
func TestEscanear_EtiquetaNoAgrupa_RF60(t *testing.T) {
	e, _ := entornoBalanza(t) // agruparEscaneos = true
	for range 2 {
		if _, err := e.pos.EscanearCodigo(conCaja(t), lector(etiquetaJamon1200)); err != nil {
			t.Fatal(err)
		}
	}
	v, err := e.pos.TicketEnCurso(conCaja(t))
	if err != nil || v == nil {
		t.Fatalf("TicketEnCurso = %v, %v", v, err)
	}
	if len(v.Items) != 2 || v.Items[0].ImporteCentavos != 120_000 || v.Items[1].ImporteCentavos != 120_000 || v.TotalFinalCentavos != 240_000 {
		t.Errorf("ticket = %+v total %d; quiero 2 líneas de 120000 y total 240000", v.Items, v.TotalFinalCentavos)
	}
}

// Hueco 13: multiplicador ≠ 1, o gramos/importe del cliente con una etiqueta,
// es datos_invalidos y el ticket queda igual.
func TestEscanear_EtiquetaConMultiplicador_Rechazo(t *testing.T) {
	e, _ := entornoBalanza(t)
	g := dinero.Milesimas(250)
	casos := map[string]servicio.EscanearPedido{
		"3*":      {Codigo: etiquetaJamon1200, Origen: dominio.OrigenLector, Multiplicador: 3},
		"gramos":  {Codigo: etiquetaJamon1200, Origen: dominio.OrigenLector, Multiplicador: 1, GramosMilesimas: &g},
		"importe": {Codigo: etiquetaJamon1200, Origen: dominio.OrigenLector, Multiplicador: 1, ImporteCentavos: cent(50_000)},
	}
	for nombre, p := range casos {
		_, err := e.pos.EscanearCodigo(conCaja(t), p)
		quiereCodigoPos(t, nombre, err, dominio.CodigoDatosInvalidos)
	}
	if n := e.contar("SELECT count(*) FROM item_venta"); n != 0 {
		t.Errorf("item_venta = %d; quiero 0", n)
	}
}

// RN-20 hueco 14: tecleados, los 13 dígitos no se interpretan como etiqueta.
func TestEscanear_EtiquetaPorTeclado_NoSeInterpreta(t *testing.T) {
	e, _ := entornoBalanza(t)
	_, err := e.pos.EscanearCodigo(conCaja(t), servicio.EscanearPedido{
		Codigo: etiquetaJamon1200, Origen: dominio.OrigenTeclado, Multiplicador: 1,
	})
	if !errors.Is(err, dominio.ErrCodigoInexistente) {
		t.Errorf("teclado = %v; quiero ErrCodigoInexistente", err)
	}
	if n := e.contar("SELECT count(*) FROM item_venta"); n != 0 {
		t.Errorf("item_venta = %d; quiero 0", n)
	}
}

// CLAUDE.md (reglas de cobro): con un cobro abierto no se agrega nada, ni
// siquiera una etiqueta (hoy el servicio responde cobro_en_curso).
func TestEscanear_EtiquetaConCobroAbierto_Rechazo(t *testing.T) {
	e, _ := entornoBalanza(t)
	if _, err := e.pos.EscanearCodigo(conCaja(t), lector(etiquetaJamon1200)); err != nil {
		t.Fatal(err)
	}
	if _, err := e.base.Escritor().ExecContext(t.Context(), "UPDATE venta SET estado = 'EsperandoPago'"); err != nil {
		t.Fatal(err)
	}
	_, err := e.pos.EscanearCodigo(conCaja(t), lector(etiquetaJamon1200))
	if !errors.Is(err, dominio.ErrCobroEnCurso) {
		t.Errorf("err = %v; quiero ErrCobroEnCurso", err)
	}
	if n := e.contar("SELECT count(*) FROM item_venta"); n != 1 {
		t.Errorf("item_venta = %d; quiero 1", n)
	}
}

// CP-64 RN-20.1: un EAN-13 normal, o con otro prefijo que el configurado, se
// busca en CODIGO_BARRA como siempre.
func TestEscanear_EAN13Normal_SigueIgual_CP64(t *testing.T) {
	e, _ := entornoBalanza(t)
	galle := e.sembrarNormal("Galletitas", nil, 80_000, 50_000, "7790001000019")
	pre21 := e.sembrarNormal("Mermelada", nil, 90_000, 60_000, etiquetaPrefijo21)
	for codigo, id := range map[string]int64{"7790001000019": galle.ID, etiquetaPrefijo21: pre21.ID} {
		v, err := e.pos.EscanearCodigo(conCaja(t), lector(codigo))
		if err != nil {
			t.Fatalf("%s: %v", codigo, err)
		}
		var ok bool
		for _, it := range v.Items {
			ok = ok || (it.ProductoID != nil && *it.ProductoID == id && it.Tipo != dominio.ItemPesable)
		}
		if !ok {
			t.Errorf("%s: no se agregó el producto %d: %+v", codigo, id, v.Items)
		}
	}
	// Sin producto, el prefijo 21 (no configurado) no es etiqueta.
	if _, err := e.pos.EscanearCodigo(conCaja(t), lector("2100101012013")); !errors.Is(err, dominio.ErrCodigoInexistente) {
		t.Errorf("prefijo 21 sin producto = %v; quiero ErrCodigoInexistente", err)
	}
}
