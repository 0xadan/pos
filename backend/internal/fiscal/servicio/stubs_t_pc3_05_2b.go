package servicio

// Stubs mínimos de la tanda 2b de T-PC3-05 (QA): solo para que compilen las pruebas. dev-backend los reemplaza por
// condiciones.go y borra este archivo.

import (
	"context"

	"pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/reloj"
)

// FuenteCondiciones es lo que usa el refresco (lo cumple *ClienteWSFE).
type FuenteCondiciones interface {
	CondicionesIVAReceptor(ctx context.Context, cuit, clase string) ([]dominio.CondicionIVA, error)
}

// Condiciones es la caché persistida de condiciones IVA del receptor (dec. 8).
type Condiciones struct{}

// NuevasCondiciones arma la caché; el refresco corre en su propia gorutina, con timeout de 10 s.
func NuevasCondiciones(_ *db.Base, _ FuenteCondiciones, _ reloj.Reloj) *Condiciones {
	return &Condiciones{}
}

// Listar devuelve las condiciones persistidas o, si no hay, el respaldo {1, 4, 5, 6}. Nunca consulta a ARCA.
func (c *Condiciones) Listar(context.Context, db.Ejecutor) ([]dominio.CondicionIVA, error) {
	return nil, nil
}

// Disparar pide un refresco sin bloquear (a lo sumo uno por día).
func (c *Condiciones) Disparar(string) {}

// Esperar bloquea hasta que terminan los refrescos en vuelo (para las pruebas).
func (c *Condiciones) Esperar() {}

// ConCondiciones conecta la caché al servicio fiscal.
func (s *Servicio) ConCondiciones(*Condiciones) *Servicio { return s }
