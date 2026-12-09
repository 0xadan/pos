// RF-07, RN-16, RNF-08: reglas de la conexión con Mercado Pago (T-PC2-02, tanda 1).
package dominio_test

import (
	"errors"
	"testing"

	"pos/backend/internal/pagos/dominio"
)

func cuentaMP(user, sucursal, caja *string) dominio.DatosCuentaCobro {
	tipo := dominio.TipoCuentaManual
	if user != nil && sucursal != nil {
		tipo = dominio.TipoCuentaMP
	}
	return dominio.DatosCuentaCobro{
		CUIT: "20123456786", Tipo: tipo, Nombre: "Cuenta B", AdmiteTransferencia: true,
		MPUserID: user, MPStoreID: sucursal, MPExternalPosID: caja,
	}
}

func valor(p *string) string {
	if p == nil {
		return "<nil>"
	}
	return *p
}

// RN-16 RF-07
func TestAplicarUsuarioMP(t *testing.T) {
	casos := []struct {
		nombre                 string
		actual                 dominio.DatosCuentaCobro
		nuevo                  string
		conCobros              bool
		quiereError            error
		quiereSucursal, quCaja string
	}{
		{"Manual con cobros se conecta por primera vez", cuentaMP(nil, nil, nil), "111", true, nil, "<nil>", "<nil>"},
		{"mismo usuario con cobros conserva sucursal y caja", cuentaMP(strPtr("111"), strPtr("S1"), strPtr("C1")), "111", true, nil, "S1", "C1"},
		{"otro usuario sin cobros limpia sucursal y caja", cuentaMP(strPtr("111"), strPtr("S1"), strPtr("C1")), "222", false, nil, "<nil>", "<nil>"},
		{"otro usuario con cobros", cuentaMP(strPtr("111"), strPtr("S1"), strPtr("C1")), "222", true, dominio.ErrCuentaMPConCobros, "", ""},
		{"quitada (Manual con mp_user_id) y con cobros, otro usuario", cuentaMP(strPtr("111"), nil, nil), "222", true, dominio.ErrCuentaMPConCobros, "", ""},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			got, err := dominio.AplicarUsuarioMP(c.actual, c.nuevo, c.conCobros)
			if c.quiereError != nil {
				if !errors.Is(err, c.quiereError) {
					t.Fatalf("error = %v; quiero %v", err, c.quiereError)
				}
				return
			}
			if err != nil {
				t.Fatalf("AplicarUsuarioMP: %v", err)
			}
			if got.Tipo != dominio.TipoCuentaMP || valor(got.MPUserID) != c.nuevo {
				t.Errorf("tipo=%q mp_user_id=%s; quiero MP, %s", got.Tipo, valor(got.MPUserID), c.nuevo)
			}
			if valor(got.MPStoreID) != c.quiereSucursal || valor(got.MPExternalPosID) != c.quCaja {
				t.Errorf("sucursal=%s caja=%s; quiero %s, %s", valor(got.MPStoreID), valor(got.MPExternalPosID), c.quiereSucursal, c.quCaja)
			}
			if got.CUIT != c.actual.CUIT || got.Nombre != c.actual.Nombre || !got.AdmiteTransferencia {
				t.Errorf("cambiaron datos ajenos a Mercado Pago: %+v", got)
			}
		})
	}
}

// RN-16
func TestValidarCambioCuit(t *testing.T) {
	for _, c := range []struct {
		nombre, nuevo string
		conCobros     bool
		quiere        error
	}{
		{"mismo CUIT con cobros", "20123456786", true, nil},
		{"otro CUIT sin cobros", "27000000006", false, nil},
		{"otro CUIT con cobros", "27000000006", true, dominio.ErrCuentaConCobros},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			err := dominio.ValidarCambioCuit("20123456786", c.nuevo, c.conCobros)
			if !errors.Is(err, c.quiere) {
				t.Errorf("error = %v; quiero %v", err, c.quiere)
			}
		})
	}
}
