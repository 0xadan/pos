// 10.5 (mas_usados.cantidad y mas_usados.dias) y RNF-10 (configuración
// inválida: no se arma); RN-21 (catálogo de acciones de auditoría del módulo:
// TURNO_ABIERTO, sin PIN según C3). T-PC1-09.
package servicio_test

import (
	"fmt"
	"path/filepath"
	"slices"
	"testing"

	"pos/backend/internal/contabilidad/adaptadores/falso"
	"pos/backend/internal/contabilidad/adaptadores/sqlite"
	"pos/backend/internal/contabilidad/servicio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/flags"
	"pos/backend/internal/shared/reloj"
	"pos/backend/migrations"
)

// 10.5 RNF-10: cantidad o dias <= 0 no arman el servicio.
func TestNuevo_MasUsadosInvalido(t *testing.T) {
	b, err := db.Abrir(t.Context(), filepath.Join(t.TempDir(), "pos.db"), migrations.Archivos)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })
	r := reloj.NuevoFalso(apertura)
	aud := auditoria.NuevoServicio(r, b, servicio.Acciones()...)

	casos := []struct {
		cfg flags.MasUsados
		ok  bool
	}{
		{flags.MasUsados{Cantidad: 16, Dias: 7}, true},
		{flags.MasUsados{Cantidad: 1, Dias: 1}, true},
		{flags.MasUsados{Cantidad: 0, Dias: 7}, false},
		{flags.MasUsados{Cantidad: -1, Dias: 7}, false},
		{flags.MasUsados{Cantidad: 16, Dias: 0}, false},
		{flags.MasUsados{Cantidad: 16, Dias: -3}, false},
		{flags.MasUsados{}, false},
	}
	for _, c := range casos {
		t.Run(fmt.Sprintf("cantidad %d días %d", c.cfg.Cantidad, c.cfg.Dias), func(t *testing.T) {
			svc, err := servicio.Nuevo(b, sqlite.NuevoRepositorio(b), falso.NuevoVentas(), r, aud, c.cfg)
			if c.ok && (err != nil || svc == nil) {
				t.Errorf("Nuevo = %v, %v; quiero un servicio", svc, err)
			}
			if !c.ok && err == nil {
				t.Error("Nuevo armó el servicio con una configuración inválida")
			}
		})
	}
	// SinVentas cumple el puerto (cableado hasta T-PC1-10, decisión 7).
	if _, err := servicio.Nuevo(b, sqlite.NuevoRepositorio(b), sqlite.SinVentas{}, r, aud, porDefecto); err != nil {
		t.Errorf("Nuevo con SinVentas: %v", err)
	}
}

// RN-21 C3: la apertura se audita (sin PIN) con TURNO_ABIERTO.
func TestAcciones_IncluyeTurnoAbierto(t *testing.T) {
	if servicio.AccionTurnoAbierto != "TURNO_ABIERTO" {
		t.Errorf("AccionTurnoAbierto = %q; quiero TURNO_ABIERTO", servicio.AccionTurnoAbierto)
	}
	if !slices.Contains(servicio.Acciones(), "TURNO_ABIERTO") {
		t.Errorf("Acciones() = %v; falta TURNO_ABIERTO", servicio.Acciones())
	}
}
