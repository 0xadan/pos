package servicio_test

import (
	"errors"
	"testing"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/catalogo/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/operador"
)

// RF-92 RF-93 RN-21 (ADR 0086): el IVA del costo y el grupo del alta rápida son solo del Dueño.
func TestAltaRapida_IVAyGrupoSoloDueno(t *testing.T) {
	ta := nuevaTiendaAumento(t)
	ctx := operador.Con(t.Context(), operador.Operador{UsuarioID: 2, Rol: operador.RolCajero})
	grupo := int64(1)
	for _, d := range []servicio.DatosProductoRapido{{IVAPB: 2100}, {GrupoPrecioID: &grupo}} {
		d.Codigo, d.Nombre, d.PrecioVentaCentavos, d.CategoriaID = "7799999000011", "Alfajor", 100_000, ta.bebidas
		err := ta.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
			_, err := ta.svc.CrearProductoConCodigoTx(ctx, tx, d)
			return err
		})
		if !errors.Is(err, dominio.ErrExtrasSoloDueno) {
			t.Errorf("Cajero = %v", err)
		}
	}
}
