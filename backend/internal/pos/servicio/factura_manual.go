package servicio

import (
	"context"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

// Tecla C y política de facturación en caja (T-PC3-04).

// EventoVentaFacturacionPedida lo publica el repartidor en su Aplicar (la política de facturación vive en fiscal).
const EventoVentaFacturacionPedida = "VentaFacturacionPedida"

// CuitFacturable es un CUIT con certificado y punto de venta, apto para facturar.
type CuitFacturable struct {
	CUIT        string
	RazonSocial string
}

// CuitsFacturables es el puerto hacia fiscal: los CUIT aptos para emitir (sin importar fiscal).
type CuitsFacturables interface {
	CuitsParaFacturar(ctx context.Context, q db.Ejecutor) ([]CuitFacturable, error)
	// RubrosHabilitados son los rubros que factura el CUIT; vacío = todos (RF-54, dec. 2).
	RubrosHabilitados(ctx context.Context, q db.Ejecutor, cuit string) ([]int64, error)
	// CondicionesIVA son las condiciones IVA del receptor persistidas; vacío = respaldo {1, 4, 5, 6} (dec. 8).
	CondicionesIVA(ctx context.Context, q db.Ejecutor) ([]int, error)
	// SugerenciaTope es el CUIT con más margen frente al tope anual y el nivel de cada CUIT apto (T-PC3-09, RF-11). Solo lee.
	SugerenciaTope(ctx context.Context, q db.Ejecutor) (SugerenciaTope, error)
}

// NivelTopeCuit es el nivel del tope anual de un CUIT apto: sin_tope|normal|amarilla|roja|superado; PorcentajePB nil sin tope.
type NivelTopeCuit struct {
	CUIT         string
	Nivel        string
	PorcentajePB *int64
}

// SugerenciaTope es la sugerencia de CUIT para facturar ("" = ninguna) con el nivel de cada CUIT.
type SugerenciaTope struct {
	CuitSugerido string
	Niveles      []NivelTopeCuit
}

// ResultadoFactura es el ticket con su marca y los CUIT que se pueden elegir.
type ResultadoFactura struct {
	Venta dominio.Venta
	Cuits []CuitFacturable
}

// ConFacturacion conecta el puerto de CUIT aptos y la clave de la política (config/features.json).
// Sin clave, los cobros no llevan "politica" y la facturación automática no se publica.
func (s *Servicio) ConFacturacion(c CuitsFacturables, clavePolitica string) *Servicio {
	s.cuitsFact = c
	s.clavePolitica = clavePolitica
	return s
}

// AlternarFactura enciende o apaga la marca de factura del ticket (tecla C, RF-10). Solo con la venta EnCurso:
// con un cobro abierto o un tramo cobrado, «Marcá la factura antes de cobrar.». RN-21 no lo audita.
func (s *Servicio) AlternarFactura(ctx context.Context, facturar bool) (ResultadoFactura, error) {
	disp, err := dispositivoDe(ctx)
	if err != nil {
		return ResultadoFactura{}, err
	}
	var salida ResultadoFactura
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		if _, err := s.turno.ExigirTurnoAbierto(ctx, tx); err != nil {
			return err
		}
		abierta, err := s.repo.LeerEsperandoPago(ctx, tx, disp.ID)
		if err != nil {
			return err
		}
		if abierta != nil {
			return dominio.ErrFacturaTrasCobro
		}
		v, err := s.repo.LeerEnCurso(ctx, tx, disp.ID)
		if err != nil {
			return err
		}
		if v == nil {
			return dominio.DatosInvalidos("No hay un ticket abierto.")
		}
		cuits, err := s.cuitsAptos(ctx, tx)
		if err != nil {
			return err
		}
		if facturar && len(cuits) == 0 {
			return dominio.ErrSinCuitFacturable
		}
		if err := v.MarcarFactura(facturar); err != nil {
			return err
		}
		if err := s.repo.ActualizarFacturaVenta(ctx, tx, v.ID, facturar); err != nil {
			return err
		}
		if err := s.hidratarCliente(ctx, tx, v); err != nil {
			return err
		}
		salida = ResultadoFactura{Venta: *v, Cuits: cuits}
		return nil
	})
	if err != nil {
		return ResultadoFactura{}, err
	}
	return salida, nil
}

func (s *Servicio) cuitsAptos(ctx context.Context, q db.Ejecutor) ([]CuitFacturable, error) {
	if s.cuitsFact == nil {
		return nil, nil
	}
	return s.cuitsFact.CuitsParaFacturar(ctx, q)
}

// cuitFacturaDelCobro resuelve el CUIT de la factura C para la parte efectivo/fiado (RN-16, dec. 3): obligatorio si
// hay varios CUIT aptos, automático si hay uno. Vacío si no hay C o no hay parte efectivo/fiado.
func (s *Servicio) cuitFacturaDelCobro(ctx context.Context, q db.Ejecutor, v *dominio.Venta, parte dinero.Centavos, elegido string) (string, error) {
	if !v.FacturarManual || parte <= 0 {
		return "", nil
	}
	if s.cuitsFact == nil {
		return "", dominio.ErrSinCuitFacturable // con C y parte efectivo/fiado, sin puerto no hay con qué facturar
	}
	cuits, err := s.cuitsAptos(ctx, q)
	if err != nil {
		return "", err
	}
	if len(cuits) == 0 {
		return "", dominio.ErrSinCuitFacturable
	}
	if elegido != "" {
		for _, c := range cuits {
			if c.CUIT == elegido {
				return elegido, nil
			}
		}
		return "", dominio.ErrCuitFacturaInvalido
	}
	if len(cuits) == 1 {
		return cuits[0].CUIT, nil
	}
	return "", dominio.ErrCuitFacturaRequerido
}
