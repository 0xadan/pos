package sqlite_test

import (
	"errors"
	"testing"
	"time"

	"pos/backend/internal/pagos/dominio"
)

// B-054: los triggers e índices de cuit_monotributo y cuenta_cobro siguen dando su error de dominio.
func TestReglasBase_CuitYCuenta(t *testing.T) {
	b, repo := abrirBasePagos(t)
	ctx, q := t.Context(), b.Escritor()
	ahora := time.Date(2026, 12, 7, 15, 0, 0, 0, time.UTC)
	cuit := dominio.DatosCuitMonotributo{CUIT: "20123456786", RazonSocial: "Uno"}
	if _, err := repo.InsertarCuit(ctx, q, cuit, ahora); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.InsertarCuit(ctx, q, cuit, ahora); !errors.Is(err, dominio.ErrCuitRepetido) {
		t.Errorf("cuit = %v; quiero ErrCuitRepetido", err)
	}
	cuenta := func(cuit, nombre string) dominio.DatosCuentaCobro {
		return dominio.DatosCuentaCobro{CUIT: cuit, Tipo: dominio.TipoCuentaManual, Nombre: nombre, AdmiteTransferencia: true}
	}
	if _, err := repo.InsertarCuenta(ctx, q, cuenta("20123456786", "Caja"), ahora); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.InsertarCuenta(ctx, q, cuenta("20123456786", "Caja"), ahora); !errors.Is(err, dominio.ErrNombreRepetido) {
		t.Errorf("alta con nombre repetido = %v; quiero ErrNombreRepetido", err)
	}
	otra, err := repo.InsertarCuenta(ctx, q, cuenta("20123456786", "Otra"), ahora)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repo.ActualizarCuenta(ctx, q, otra.ID, cuenta("20123456786", "Caja"), ahora); !errors.Is(err, dominio.ErrNombreRepetido) {
		t.Errorf("cambio a nombre repetido = %v; quiero ErrNombreRepetido", err)
	}
	if _, err := repo.InsertarCuenta(ctx, q, cuenta("27123456780", "Sin CUIT"), ahora); !errors.Is(err, dominio.ErrCuitInactivo) {
		t.Errorf("CUIT sin alta = %v; quiero ErrCuitInactivo", err)
	}
}
