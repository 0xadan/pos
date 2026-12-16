package dominio_test

import (
	"reflect"
	"testing"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/dinero"
)

// RF-90 CP-71 @PC-6 HU-14 "Faltantes al recibir la compra".
// El pedido es 36 yerba + 12 azúcar; lo recibido llega en una o más compras.
// Contrato: CompararPedido(pedido, recibido) devuelve los renglones (ítems del
// pedido en su orden y después los no pedidos, en el orden en que llegaron) y
// el resumen. Cantidades en milésimas de unidad; recibido puede repetir producto
// (una fila por línea de compra) y la función las suma.
func TestCompararPedido_FaltantesHU14_CP71(t *testing.T) {
	const yerba, azucar, fideos, fiambre = 1, 2, 3, 4
	u := func(n int64) dinero.Milesimas { return dinero.Milesimas(n * 1000) }
	pedido := []dominio.CantidadProducto{
		{ProductoID: yerba, Descripcion: "Yerba 1 kg", Milesimas: u(36)},
		{ProductoID: azucar, Descripcion: "Azúcar 1 kg", Milesimas: u(12)},
	}
	casos := []struct {
		nombre   string
		pedido   []dominio.CantidadProducto
		recibido []dominio.CantidadProducto
		quiero   []dominio.RenglonComparacion
		resumen  dominio.ResumenComparacion
	}{
		{
			nombre:   "HU-14: 30 yerba contra 36 y 12 → faltan 6 y 12",
			pedido:   pedido,
			recibido: []dominio.CantidadProducto{{ProductoID: yerba, Descripcion: "Yerba 1 kg", Milesimas: u(30)}},
			quiero: []dominio.RenglonComparacion{
				{ProductoID: yerba, Descripcion: "Yerba 1 kg", Pedido: u(36), Recibido: u(30), Faltante: u(6), Situacion: dominio.SituacionDeMenos},
				{ProductoID: azucar, Descripcion: "Azúcar 1 kg", Pedido: u(12), Recibido: 0, Faltante: u(12), Situacion: dominio.SituacionFalta},
			},
			resumen: dominio.ResumenComparacion{Faltan: 1, DeMenos: 1},
		},
		{
			nombre:   "CP-71: dos compras (20 + 10) se suman",
			pedido:   pedido,
			recibido: []dominio.CantidadProducto{{ProductoID: yerba, Milesimas: u(20)}, {ProductoID: yerba, Milesimas: u(10)}},
			quiero: []dominio.RenglonComparacion{
				{ProductoID: yerba, Descripcion: "Yerba 1 kg", Pedido: u(36), Recibido: u(30), Faltante: u(6), Situacion: dominio.SituacionDeMenos},
				{ProductoID: azucar, Descripcion: "Azúcar 1 kg", Pedido: u(12), Faltante: u(12), Situacion: dominio.SituacionFalta},
			},
			resumen: dominio.ResumenComparacion{Faltan: 1, DeMenos: 1},
		},
		{
			nombre: "CP-71: lo recibido y no pedido aparece aparte, al final",
			pedido: pedido,
			recibido: []dominio.CantidadProducto{
				{ProductoID: fideos, Descripcion: "Fideos 500 g", Milesimas: u(5)},
				{ProductoID: yerba, Milesimas: u(36)},
				{ProductoID: azucar, Milesimas: u(12)},
				{ProductoID: fideos, Milesimas: u(1)},
			},
			quiero: []dominio.RenglonComparacion{
				{ProductoID: yerba, Descripcion: "Yerba 1 kg", Pedido: u(36), Recibido: u(36), Situacion: dominio.SituacionCompleto},
				{ProductoID: azucar, Descripcion: "Azúcar 1 kg", Pedido: u(12), Recibido: u(12), Situacion: dominio.SituacionCompleto},
				{ProductoID: fideos, Descripcion: "Fideos 500 g", Recibido: u(6), Sobrante: u(6), Situacion: dominio.SituacionNoPedido},
			},
			resumen: dominio.ResumenComparacion{Completos: 2, NoPedidos: 1},
		},
		{
			nombre:   "de más: 40 contra 36 sobran 4",
			pedido:   pedido[:1],
			recibido: []dominio.CantidadProducto{{ProductoID: yerba, Milesimas: u(40)}},
			quiero: []dominio.RenglonComparacion{
				{ProductoID: yerba, Descripcion: "Yerba 1 kg", Pedido: u(36), Recibido: u(40), Sobrante: u(4), Situacion: dominio.SituacionDeMas},
			},
			resumen: dominio.ResumenComparacion{DeMas: 1},
		},
		{
			nombre:   "pesable en milésimas: 2,500 kg pedidos, 2,250 recibidos",
			pedido:   []dominio.CantidadProducto{{ProductoID: fiambre, Descripcion: "Jamón cocido", Milesimas: 2500}},
			recibido: []dominio.CantidadProducto{{ProductoID: fiambre, Milesimas: 2250}},
			quiero: []dominio.RenglonComparacion{
				{ProductoID: fiambre, Descripcion: "Jamón cocido", Pedido: 2500, Recibido: 2250, Faltante: 250, Situacion: dominio.SituacionDeMenos},
			},
			resumen: dominio.ResumenComparacion{DeMenos: 1},
		},
		{
			nombre: "sin compras: todo falta",
			pedido: pedido,
			quiero: []dominio.RenglonComparacion{
				{ProductoID: yerba, Descripcion: "Yerba 1 kg", Pedido: u(36), Faltante: u(36), Situacion: dominio.SituacionFalta},
				{ProductoID: azucar, Descripcion: "Azúcar 1 kg", Pedido: u(12), Faltante: u(12), Situacion: dominio.SituacionFalta},
			},
			resumen: dominio.ResumenComparacion{Faltan: 2},
		},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			renglones, resumen := dominio.CompararPedido(c.pedido, c.recibido)
			if !reflect.DeepEqual(renglones, c.quiero) {
				t.Errorf("renglones:\n got %+v\nwant %+v", renglones, c.quiero)
			}
			if resumen != c.resumen {
				t.Errorf("resumen = %+v; quiero %+v", resumen, c.resumen)
			}
			// Invariante: faltante y sobrante nunca son negativos ni ambos a la vez.
			for _, r := range renglones {
				if r.Faltante < 0 || r.Sobrante < 0 || (r.Faltante > 0 && r.Sobrante > 0) {
					t.Errorf("renglón incoherente: %+v", r)
				}
			}
		})
	}
}
