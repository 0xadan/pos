// RNF-04 (token por dispositivo) y RN-21 (la auditoría lleva el dispositivo):
// el dispositivo de la sesión viaja en el contexto del pedido. Plan T-PC1-08
// (a), "Archivos" (sesion/contexto.go). T-PC1-08 (a).
package sesion_test

import (
	"context"
	"testing"

	"pos/backend/internal/shared/sesion"
)

func TestDispositivoDe_ConYSinValor(t *testing.T) {
	if d, ok := sesion.DispositivoDe(context.Background()); ok {
		t.Errorf("DispositivoDe(contexto vacío) = %+v, true; quiero false", d)
	}

	caja := sesion.Dispositivo{ID: 1, Nombre: "Caja PC", Tipo: "CAJA"}
	ctx := sesion.ConDispositivo(t.Context(), caja)
	got, ok := sesion.DispositivoDe(ctx)
	if !ok || got != caja {
		t.Errorf("DispositivoDe = %+v, %v; quiero %+v, true", got, ok, caja)
	}

	// Un contexto hijo lo hereda; uno nuevo encima lo reemplaza.
	hijo, cancelar := context.WithCancel(ctx)
	defer cancelar()
	if got, ok := sesion.DispositivoDe(hijo); !ok || got != caja {
		t.Errorf("contexto hijo: %+v, %v; quiero «Caja PC»", got, ok)
	}
	visor := sesion.Dispositivo{ID: 2, Nombre: "Visor", Tipo: "VISOR"}
	if got, _ := sesion.DispositivoDe(sesion.ConDispositivo(ctx, visor)); got != visor {
		t.Errorf("ConDispositivo encima = %+v; quiero %+v", got, visor)
	}

	// El valor no se puede inyectar con una clave string desde afuera.
	//lint:ignore SA1029 a propósito: clave de tipo string ajena al paquete
	falso := context.WithValue(t.Context(), "dispositivo", caja)
	if _, ok := sesion.DispositivoDe(falso); ok {
		t.Error("DispositivoDe acepta una clave de contexto ajena (string)")
	}
}
