// RF-40 RF-13 10.4 "Aumento masivo y exportación de PLU" (T-PC4-01, Tanda 2).
// El aumento de +10 % sobre 30 pesables y 50 normales publica un solo evento
// (outbox agrupado) y, procesado, el archivo trae los 30 precios nuevos
// redondeados al múltiplo más cercano (RF-40: $50). Contrato: ver balanza_test.go.
package servicio_test

import (
	"fmt"
	"strings"
	"testing"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/dinero"
)

func TestAumentoMasivo_UnSoloEvento(t *testing.T) {
	s := nuevaTiendaPLU(t)
	s.svc.FijarRedondeoPrecio(multiploPrueba)
	cat := s.categoria("Fiambrería", "Fiambrería")
	antes := map[int64]int64{} // PLU -> precio/kg anterior
	for i := range 30 {
		plu := int64(100 + i)
		precio := int64(100_000 + i*1_230) // múltiplos de 10 c: +10 % exacto
		antes[plu] = precio
		s.crear(dominio.DatosProducto{Nombre: fmt.Sprintf("Pesable %02d", i), CategoriaID: cat, Tipo: dominio.TipoPesable,
			PLU: ptr(plu), PrecioKgCentavos: centavos(precio), CostoCentavos: 50_000})
	}
	for i := range 50 {
		s.crear(dominio.DatosProducto{Nombre: fmt.Sprintf("Normal %02d", i), CategoriaID: cat, Tipo: dominio.TipoNormal,
			PrecioVentaCentavos: centavos(int64(80_000 + i*130)), CostoCentavos: 40_000})
	}
	s.activar()

	pedido := dominio.PedidoAumento{Filtro: dominio.FiltroAumento{CategoriaID: cat}, Tipo: dominio.AumentoPorcentaje, ValorPB: 1000}
	vista, err := s.svc.PrevisualizarAumento(conCaja(t), pedido)
	if err != nil {
		t.Fatal(err)
	}
	res, err := s.svc.AplicarAumento(conCaja(t), pedido, vista.Huella)
	if err != nil {
		t.Fatal(err)
	}
	if res.Cambiados != 80 {
		t.Fatalf("cambiados = %d; quiero 80", res.Cambiados)
	}
	if n := s.eventosPLU("PENDIENTE"); n != 1 {
		t.Fatalf("eventos PENDIENTE = %d; quiero 1 (no 30)", n)
	}
	if hubo, err := s.ob.ProcesarUno(conCaja(t)); err != nil || !hubo {
		t.Fatalf("ProcesarUno = %v, %v", hubo, err)
	}
	lineas := strings.Split(strings.TrimSuffix(string(s.destino.Contenido()), "\r\n"), "\r\n")
	if len(lineas) != 31 {
		t.Fatalf("el archivo tiene %d líneas; quiero encabezado + 30", len(lineas))
	}
	m := int64(multiploPrueba)
	for plu, viejo := range antes {
		bruto := viejo * 11 / 10
		esperado := (bruto + m/2) / m * m // al más cercano (RF-40)
		if esperado <= viejo {            // una suba no queda igual ni más baja
			esperado = (viejo/m + 1) * m
		}
		quiero := fmt.Sprintf("%d;Pesable %02d;%s;PESABLE", plu, plu-100, dinero.FormatearCSV(dinero.Centavos(esperado)))
		var hay bool
		for _, l := range lineas {
			hay = hay || l == quiero
		}
		if !hay {
			t.Errorf("falta la línea %q", quiero)
		}
	}
}
