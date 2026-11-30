// Ayudas de las pruebas del dominio del catálogo (T-PC1-05 a). RF-37 RN-20.
package dominio_test

import (
	"errors"
	"testing"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/dinero"
)

func ptr[T any](v T) *T { return &v }

func centavos(v int64) *dinero.Centavos { c := dinero.Centavos(v); return &c }

func pb(v int64) *dinero.PuntosBasicos { p := dinero.PuntosBasicos(v); return &p }

func dineroPB(v int64) dinero.PuntosBasicos { return dinero.PuntosBasicos(v) }

// codigo devuelve el código de API de un *dominio.Error ("" si no es uno).
func codigo(err error) string {
	if e, ok := errors.AsType[*dominio.Error](err); ok {
		return e.Codigo
	}
	return ""
}

// quiereCodigo exige que err sea un *dominio.Error con ese código.
func quiereCodigo(t *testing.T, err error, cod string) {
	t.Helper()
	if err == nil {
		t.Fatalf("err = nil; quiero %s", cod)
	}
	if c := codigo(err); c != cod {
		t.Fatalf("err = %v (código %q); quiero código %q", err, c, cod)
	}
}
