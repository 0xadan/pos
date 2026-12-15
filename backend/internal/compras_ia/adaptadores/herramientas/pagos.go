package herramientas

import (
	"context"

	"pos/backend/internal/compras_ia/dominio"
	pagdominio "pos/backend/internal/pagos/dominio"
)

// Cobros es la lectura de pagos/servicio de los cobros recibidos sin venta (RF-80).
type Cobros interface {
	ListarCobrosRecibidos(ctx context.Context, cuentaID int64, estado pagdominio.EstadoCobroRecibido, limite int) ([]pagdominio.CobroRecibido, []pagdominio.EstadoConsultaCuenta, error)
}

// topeLecturaCobros es cuántos cobros se leen antes de filtrar por fecha.
const topeLecturaCobros = 500

type dtoCobro struct {
	Cuenta        string `json:"cuenta"`
	MontoCentavos int64  `json:"monto_centavos"`
	Monto         string `json:"monto"`
	Fecha         string `json:"fecha"`
	Tipo          string `json:"tipo"`
	Estado        string `json:"estado"`
}

// cobrosRecibidos no manda el motivo, los ids externos, la operación, el
// pagador ni la comisión; de la cuenta de cobro solo el nombre (RN-24).
func cobrosRecibidos(d Dependencias) dominio.Herramienta {
	return nueva(dominio.HerrCobrosRecibidos,
		"Cobros de Mercado Pago recibidos sin venta en un período (hasta 92 días): cuenta, monto, fecha, tipo y estado.",
		[]dominio.Parametro{pDesde, pHasta, {Nombre: "limite", Descripcion: "cuántos cobros (1 a 50, por defecto 20)", Tipo: dominio.TipoEntero, Min: 1, Max: 50}},
		func(ctx context.Context, a dominio.Argumentos) (dominio.Resultado, error) {
			desde, hasta, err := rango(a)
			if err != nil {
				return dominio.Resultado{}, err
			}
			limite := int(entero(a, "limite", 20))
			cs, _, err := d.Cobros.ListarCobrosRecibidos(ctx, 0, "", topeLecturaCobros)
			if err != nil {
				return dominio.Resultado{}, err
			}
			out := []dtoCobro{}
			rec := false
			for _, c := range cs {
				f := dia(c.FechaPago)
				if f < desde || f > hasta {
					continue
				}
				if len(out) == limite {
					rec = true
					break
				}
				out = append(out, dtoCobro{Cuenta: c.CuentaNombre, MontoCentavos: int64(c.Monto), Monto: texto(c.Monto),
					Fecha: fechaHora(c.FechaPago), Tipo: string(c.Tipo), Estado: string(c.Estado)})
			}
			return dominio.Resultado{Datos: map[string]any{"cobros": out}, Filas: len(out), Recortado: rec}, nil
		})
}
