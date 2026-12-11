package servicio

import (
	"context"
	"errors"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/shared/db"
)

// STUB de T-PC3-04 (F3, pruebas primero): tecla C y política de facturación en caja. Cuerpos "no implementado".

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
}

// ResultadoFactura es el ticket con su marca y los CUIT que se pueden elegir.
type ResultadoFactura struct {
	Venta dominio.Venta
	Cuits []CuitFacturable
}

// ConFacturacion conecta el puerto de CUIT aptos y la clave de la política (config/features.json).
func (s *Servicio) ConFacturacion(c CuitsFacturables, clavePolitica string) *Servicio {
	return s
}

// AlternarFactura enciende o apaga la marca de factura del ticket (tecla C, RF-10).
func (s *Servicio) AlternarFactura(ctx context.Context, facturar bool) (ResultadoFactura, error) {
	return ResultadoFactura{}, errors.New("no implementado")
}
