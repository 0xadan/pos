package dominio

import "pos/backend/internal/shared/dinero"

// VariacionDeCosto es cuánto cambió el costo desde el último cambio de precio, en puntos básicos truncados
// hacia cero (negativo si bajó). nil si el producto no tiene compras o falta alguno de los dos costos (RF-45).
func VariacionDeCosto(entonces, ahora dinero.Centavos, conCompras bool) *dinero.PuntosBasicos {
	if !conCompras || entonces <= 0 || ahora <= 0 {
		return nil
	}
	pb, err := dinero.ProporcionPB(ahora-entonces, entonces)
	if err != nil {
		return nil
	}
	return &pb
}
