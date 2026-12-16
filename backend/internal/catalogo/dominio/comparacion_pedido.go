package dominio

import "pos/backend/internal/shared/dinero"

// Situación de un renglón al comparar el pedido con lo recibido (RF-90, CP-71).
type Situacion string

const (
	SituacionCompleto Situacion = "COMPLETO"
	SituacionFalta    Situacion = "FALTA"
	SituacionDeMenos  Situacion = "DE_MENOS"
	SituacionDeMas    Situacion = "DE_MAS"
	SituacionNoPedido Situacion = "NO_PEDIDO"
)

// CantidadProducto es una cantidad (en milésimas) de un producto.
type CantidadProducto struct {
	ProductoID  int64
	Descripcion string
	Milesimas   dinero.Milesimas
}

// RenglonComparacion compara lo pedido con lo recibido de un producto.
type RenglonComparacion struct {
	ProductoID  int64
	Descripcion string
	Pedido      dinero.Milesimas
	Recibido    dinero.Milesimas
	Faltante    dinero.Milesimas
	Sobrante    dinero.Milesimas
	Situacion   Situacion
}

// ResumenComparacion cuenta los renglones por situación.
type ResumenComparacion struct {
	Completos, Faltan, DeMenos, DeMas, NoPedidos int
}

// CompararPedido suma lo recibido por producto y lo compara con el pedido.
// Los ítems del pedido van en su orden; los no pedidos, al final, por primera
// aparición. No escribe nada.
func CompararPedido(pedido, recibido []CantidadProducto) ([]RenglonComparacion, ResumenComparacion) {
	suma := map[int64]dinero.Milesimas{}
	var orden []int64
	desc := map[int64]string{}
	for _, r := range recibido {
		if _, ok := suma[r.ProductoID]; !ok {
			orden = append(orden, r.ProductoID)
		}
		suma[r.ProductoID] += r.Milesimas
		if desc[r.ProductoID] == "" {
			desc[r.ProductoID] = r.Descripcion
		}
	}
	var res ResumenComparacion
	renglones := make([]RenglonComparacion, 0, len(pedido)+len(orden))
	enPedido := map[int64]bool{}
	for _, p := range pedido {
		enPedido[p.ProductoID] = true
		rec := suma[p.ProductoID]
		r := RenglonComparacion{ProductoID: p.ProductoID, Descripcion: p.Descripcion, Pedido: p.Milesimas, Recibido: rec}
		switch {
		case rec == p.Milesimas:
			r.Situacion = SituacionCompleto
			res.Completos++
		case rec == 0:
			r.Situacion = SituacionFalta
			r.Faltante = p.Milesimas
			res.Faltan++
		case rec < p.Milesimas:
			r.Situacion = SituacionDeMenos
			r.Faltante = p.Milesimas - rec
			res.DeMenos++
		default:
			r.Situacion = SituacionDeMas
			r.Sobrante = rec - p.Milesimas
			res.DeMas++
		}
		renglones = append(renglones, r)
	}
	for _, id := range orden {
		if enPedido[id] {
			continue
		}
		renglones = append(renglones, RenglonComparacion{
			ProductoID: id, Descripcion: desc[id], Recibido: suma[id], Sobrante: suma[id], Situacion: SituacionNoPedido,
		})
		res.NoPedidos++
	}
	return renglones, res
}
