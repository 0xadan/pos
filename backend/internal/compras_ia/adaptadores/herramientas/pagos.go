package herramientas

import (
	"context"
	"errors"
	"time"

	"pos/backend/internal/compras_ia/dominio"
	pagdominio "pos/backend/internal/pagos/dominio"
)

// Cobros es la lectura de pagos/servicio de los cobros recibidos sin venta (RF-80).
type Cobros interface {
	ListarCobrosEntre(ctx context.Context, desde, hasta time.Time, limite int) ([]pagdominio.CobroRecibido, error)
}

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
			// Los días del período son días de Buenos Aires: desde las 00:00 de «desde» hasta las 24:00 de «hasta».
			ini, e1 := time.ParseInLocation(time.DateOnly, desde, zona)
			fin, e2 := time.ParseInLocation(time.DateOnly, hasta, zona)
			if err := errors.Join(e1, e2); err != nil {
				return dominio.Resultado{}, err
			}
			// Uno de más para saber si quedó algo afuera.
			cs, err := d.Cobros.ListarCobrosEntre(ctx, ini, fin.AddDate(0, 0, 1), limite+1)
			if err != nil {
				return dominio.Resultado{}, err
			}
			cs, rec := recortar(cs, limite)
			out := []dtoCobro{}
			for _, c := range cs {
				out = append(out, dtoCobro{Cuenta: sinNumerosLargos(c.CuentaNombre), MontoCentavos: int64(c.Monto), Monto: texto(c.Monto),
					Fecha: fechaHora(c.FechaPago), Tipo: string(c.Tipo), Estado: string(c.Estado)})
			}
			return dominio.Resultado{Datos: map[string]any{"cobros": out}, Filas: len(out), Recortado: rec}, nil
		})
}
