// RN-09 RN-11 CP-08 @PC-3 HU-08 (T-PC3-05, tanda 1): receptor del comprobante y tope de identificación.
// Importes en centavos: tope $10.000.000 = 1.000.000.000.
package dominio_test

import (
	"testing"

	"pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/shared/dinero"
)

func TestExigeIdentificacion_CP08(t *testing.T) {
	casos := []struct {
		nombre      string
		monto, tope dinero.Centavos
		quiero      bool
	}{
		{"igual al tope exige (RN-09)", 1_000_000_000, 1_000_000_000, true},
		{"un centavo menos no", 999_999_999, 1_000_000_000, false},
		{"superior exige", 1_000_000_001, 1_000_000_000, true},
		{"tope 0 = nunca", 5_000_000_000, 0, false},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			if got := dominio.ExigeIdentificacion(c.monto, c.tope); got != c.quiero {
				t.Fatalf("ExigeIdentificacion(%d, %d) = %v; quiero %v", c.monto, c.tope, got, c.quiero)
			}
		})
	}
}

func TestValidarReceptor_RN11(t *testing.T) {
	const cuitOK = "20123456786" // DV válido (fiscaltest)
	casos := []struct {
		nombre string
		r      dominio.Receptor
		cache  []int
		ok     bool
	}{
		{"DNI de 8 dígitos", dominio.Receptor{96, "30111222", 5}, nil, true},
		{"DNI de 7 dígitos", dominio.Receptor{96, "3011122", 5}, nil, true},
		{"DNI de 6 dígitos", dominio.Receptor{96, "301112", 5}, nil, false},
		{"DNI de 9 dígitos", dominio.Receptor{96, "301112223", 5}, nil, false},
		{"DNI con letras", dominio.Receptor{96, "3011122a", 5}, nil, false},
		{"CUIT con DV válido y cond. 1", dominio.Receptor{80, cuitOK, 1}, nil, true},
		{"CUIL con DV válido", dominio.Receptor{86, cuitOK, 5}, nil, true},
		{"CUIT con DV malo", dominio.Receptor{80, "20123456787", 1}, nil, false},
		{"CUIT de 10 dígitos", dominio.Receptor{80, "2012345678", 1}, nil, false},
		{"CUIT con guiones no es forma guardada", dominio.Receptor{80, "20-12345678-6", 1}, nil, false},
		{"tipo de documento desconocido", dominio.Receptor{99, "0", 5}, nil, false},
		{"cond. 1 con DNI rechazada", dominio.Receptor{96, "30111222", 1}, nil, false},
		{"cond. 4 con DNI rechazada", dominio.Receptor{96, "30111222", 4}, nil, false},
		{"cond. 6 con DNI rechazada", dominio.Receptor{96, "30111222", 6}, nil, false},
		{"cond. 6 con CUIT", dominio.Receptor{80, cuitOK, 6}, nil, true},
		{"cond. 4 con CUIL rechazada (exige 80)", dominio.Receptor{86, cuitOK, 4}, nil, false},
		{"cond. fuera del respaldo y sin caché", dominio.Receptor{96, "30111222", 13}, nil, false},
		{"Id de ARCA en la caché, fuera del respaldo, con DNI", dominio.Receptor{96, "30111222", 13}, []int{1, 5, 13}, true},
		{"cond. 5 fuera de la caché", dominio.Receptor{96, "30111222", 5}, []int{1, 13}, false},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			err := dominio.ValidarReceptor(c.r, c.cache)
			if (err == nil) != c.ok {
				t.Fatalf("ValidarReceptor(%+v, %v) = %v; quiero ok=%v", c.r, c.cache, err, c.ok)
			}
		})
	}
}
