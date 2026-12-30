package servicio

import (
	"context"
	"strings"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/solicitud"
)

// Costos vistos con la calculadora de pack del celular (T-AND2-02, RF-42). Es una cotización más: la compara RF-17 y
// nunca cambia el costo del producto (RN-17). El permiso «solo Dueño» lo aplica shared/permisos.

// CostoVisto es lo que se vio en un proveedor: un pack de tantas unidades a tanto, con los impuestos adentro. En un
// pesable, UnidadesPorPack es 1 y PrecioPack, el precio por kilo.
type CostoVisto struct {
	ClaveSolicitud  string
	ProveedorID     int64
	ProductoID      int64
	UnidadesPorPack int64
	PrecioPack      dinero.Centavos
}

// GuardarCostoVisto lo guarda con la fecha de hoy. Misma clave y mismos datos devuelve el primero (nueva = false);
// misma clave con otros datos es clave_repetida.
func (s *Servicio) GuardarCostoVisto(ctx context.Context, v CostoVisto) (c dominio.CargaLista, nueva bool, err error) {
	p, err := pedidoCostoVisto(v)
	if err != nil {
		return dominio.CargaLista{}, false, err
	}
	return s.guardarCarga(ctx, p, hashPedidoLista(p))
}

func pedidoCostoVisto(v CostoVisto) (PedidoLista, error) {
	if strings.TrimSpace(v.ClaveSolicitud) == "" || !solicitud.ClaveValida(v.ClaveSolicitud) {
		return PedidoLista{}, dominio.DatosInvalidos("La clave de la solicitud no es válida.")
	}
	final := true
	return PedidoLista{ClaveSolicitud: v.ClaveSolicitud, ListaToken: "visto:" + v.ClaveSolicitud, ProveedorID: v.ProveedorID,
		PreciosConIVA: &final, costoVisto: true,
		Items: []ItemListaNuevo{{ProductoID: v.ProductoID, UnidadesPorPack: v.UnidadesPorPack, PrecioCostoCentavos: v.PrecioPack, ConfianzaPB: 10_000}}}, nil
}

func recortarRunas(t string, tope int) string {
	if r := []rune(t); len(r) > tope {
		return string(r[:tope])
	}
	return t
}
