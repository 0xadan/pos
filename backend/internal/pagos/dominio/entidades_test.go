// RF-07 (cuentas de cobro asociadas a un CUIT, tipo MANUAL en PC-1),
// RNF-08 (dominio puro sin infraestructura). Plan T-PC1-23 (Tanda 1).
//
// Contrato que asumen estas pruebas (backend/internal/pagos/dominio):
//
//	errores.go:
//		CodigoDatosInvalidos = "datos_invalidos"
//		type Error struct { Codigo string; Mensaje string }
//		func DatosInvalidos(mensaje string) *Error
//	entidades.go:
//		const MaxNombre = 100
//		const (
//			MedioTransferencia = "TRANSFERENCIA"
//			MedioQR            = "QR"
//			MedioTarjeta       = "TARJETA"
//		)
//		type TipoCuenta string
//		const TipoCuentaManual TipoCuenta = "MANUAL"
//
//		type DatosCuitMonotributo struct {
//			CUIT        string
//			RazonSocial string
//		}
//		type CuitMonotributo struct {
//			DatosCuitMonotributo
//			Activo    bool
//			CreatedAt time.Time
//			UpdatedAt time.Time
//		}
//		func ValidarCuitMonotributo(d DatosCuitMonotributo) (DatosCuitMonotributo, error)
//
//		type DatosCuentaCobro struct {
//			CUIT                string
//			Tipo                TipoCuenta
//			Nombre              string
//			Alias               *string
//			CVU                 *string
//			TerminalID          *string
//			AdmiteTransferencia bool
//			AdmiteQR            bool
//			AdmiteTarjeta       bool
//		}
//		type CuentaCobro struct {
//			ID int64
//			DatosCuentaCobro
//			Activo    bool
//			CreatedAt time.Time
//			UpdatedAt time.Time
//		}
//		func ValidarCuentaCobro(d DatosCuentaCobro) (DatosCuentaCobro, error)
//		func (c CuentaCobro) AdmiteMedio(medio string) bool
package dominio_test

import (
	"errors"
	"strings"
	"testing"

	"pos/backend/internal/pagos/dominio"
)

func strPtr(s string) *string { return &s }

// RF-07, RNF-08 @PC-1: validación de CuitMonotributo (CUIT 11 dígitos, razón social)
// y CuentaCobro (MANUAL, al menos un medio admitido, AdmiteMedio y baja/activo).
func TestCuitCuentaCobro_Validacion(t *testing.T) {
	t.Run("CuitMonotributo válido normaliza CUIT y recorta razón social", func(t *testing.T) {
		casos := []struct {
			nombre   string
			in       dominio.DatosCuitMonotributo
			wantCUIT string
			wantRS   string
		}{
			{
				nombre:   "CUIT sin guiones",
				in:       dominio.DatosCuitMonotributo{CUIT: "20123456786", RazonSocial: "Almacén Don José"},
				wantCUIT: "20123456786",
				wantRS:   "Almacén Don José",
			},
			{
				nombre:   "CUIT con guiones y espacios alrededor",
				in:       dominio.DatosCuitMonotributo{CUIT: " 27-00000000-6 ", RazonSocial: "  María López  "},
				wantCUIT: "27000000006",
				wantRS:   "María López",
			},
			{
				nombre:   "razón social en el tope de 100 runas",
				in:       dominio.DatosCuitMonotributo{CUIT: "30-71234567-1", RazonSocial: strings.Repeat("á", 100)},
				wantCUIT: "30712345671",
				wantRS:   strings.Repeat("á", 100),
			},
		}
		for _, c := range casos {
			t.Run(c.nombre, func(t *testing.T) {
				got, err := dominio.ValidarCuitMonotributo(c.in)
				if err != nil {
					t.Fatalf("ValidarCuitMonotributo: %v", err)
				}
				if got.CUIT != c.wantCUIT || got.RazonSocial != c.wantRS {
					t.Errorf("got = %+v; quiero CUIT=%q RS=%q", got, c.wantCUIT, c.wantRS)
				}
			})
		}
	})

	t.Run("CuitMonotributo rechaza CUIT o razón social inválidos", func(t *testing.T) {
		casos := []struct {
			nombre string
			in     dominio.DatosCuitMonotributo
		}{
			{"CUIT vacío", dominio.DatosCuitMonotributo{CUIT: "", RazonSocial: "Almacén"}},
			{"CUIT de 10 dígitos", dominio.DatosCuitMonotributo{CUIT: "2012345678", RazonSocial: "Almacén"}},
			{"CUIT de 12 dígitos", dominio.DatosCuitMonotributo{CUIT: "201234567860", RazonSocial: "Almacén"}},
			{"CUIT con dígito verificador incorrecto", dominio.DatosCuitMonotributo{CUIT: "20-12345678-7", RazonSocial: "Almacén"}},
			{"CUIT con letras", dominio.DatosCuitMonotributo{CUIT: "20-1234567A-6", RazonSocial: "Almacén"}},
			{"razón social vacía", dominio.DatosCuitMonotributo{CUIT: "20123456786", RazonSocial: ""}},
			{"razón social solo espacios", dominio.DatosCuitMonotributo{CUIT: "20123456786", RazonSocial: "  \t\n "}},
			{"razón social supera 100 runas", dominio.DatosCuitMonotributo{CUIT: "20123456786", RazonSocial: strings.Repeat("á", 101)}},
		}
		for _, c := range casos {
			t.Run(c.nombre, func(t *testing.T) {
				_, err := dominio.ValidarCuitMonotributo(c.in)
				var de *dominio.Error
				if !errors.As(err, &de) || de.Codigo != dominio.CodigoDatosInvalidos {
					t.Fatalf("ValidarCuitMonotributo = %v; quiero Error(%s)", err, dominio.CodigoDatosInvalidos)
				}
			})
		}
	})

	t.Run("CuentaCobro MANUAL válida normaliza textos y admite uno o más medios", func(t *testing.T) {
		casos := []struct {
			nombre       string
			in           dominio.DatosCuentaCobro
			wantCUIT     string
			wantNombre   string
			wantAliasNil bool
			wantCVUNil   bool
			wantTermNil  bool
		}{
			{
				nombre: "cuenta B para Transferencia y QR con alias y CVU",
				in: dominio.DatosCuentaCobro{
					CUIT:                "20-12345678-6",
					Tipo:                dominio.TipoCuentaManual,
					Nombre:              "  Cuenta B (MP Manual)  ",
					Alias:               strPtr("  almacen.b.mp  "),
					CVU:                 strPtr(" 0000003100012345678901 "),
					TerminalID:          strPtr("   "),
					AdmiteTransferencia: true,
					AdmiteQR:            true,
				},
				wantCUIT:    "20123456786",
				wantNombre:  "Cuenta B (MP Manual)",
				wantTermNil: true,
			},
			{
				nombre: "terminal tarjeta MANUAL con alias/cvu en blanco",
				in: dominio.DatosCuentaCobro{
					CUIT:          "27000000006",
					Tipo:          dominio.TipoCuentaManual,
					Nombre:        "Posnet Mostrador",
					Alias:         strPtr(""),
					CVU:           nil,
					TerminalID:    strPtr(" TERM-01 "),
					AdmiteTarjeta: true,
				},
				wantCUIT:     "27000000006",
				wantNombre:   "Posnet Mostrador",
				wantAliasNil: true,
				wantCVUNil:   true,
			},
		}
		for _, c := range casos {
			t.Run(c.nombre, func(t *testing.T) {
				got, err := dominio.ValidarCuentaCobro(c.in)
				if err != nil {
					t.Fatalf("ValidarCuentaCobro: %v", err)
				}
				if got.CUIT != c.wantCUIT || got.Nombre != c.wantNombre || got.Tipo != dominio.TipoCuentaManual {
					t.Errorf("got = %+v; quiero CUIT=%q Nombre=%q Tipo=MANUAL", got, c.wantCUIT, c.wantNombre)
				}
				if (got.Alias == nil) != c.wantAliasNil {
					t.Errorf("Alias=%v; nil=%v", got.Alias, c.wantAliasNil)
				}
				if (got.CVU == nil) != c.wantCVUNil {
					t.Errorf("CVU=%v; nil=%v", got.CVU, c.wantCVUNil)
				}
				if (got.TerminalID == nil) != c.wantTermNil {
					t.Errorf("TerminalID=%v; nil=%v", got.TerminalID, c.wantTermNil)
				}
			})
		}
	})

	t.Run("CuentaCobro rechaza tipo distinto de MANUAL, sin medios, CUIT o nombre inválidos", func(t *testing.T) {
		base := func() dominio.DatosCuentaCobro {
			return dominio.DatosCuentaCobro{
				CUIT:                "20123456786",
				Tipo:                dominio.TipoCuentaManual,
				Nombre:              "Cuenta B",
				AdmiteTransferencia: true,
			}
		}

		invalidos := []struct {
			nombre string
			mutar  func(*dominio.DatosCuentaCobro)
		}{
			{"sin ningún medio admitido", func(d *dominio.DatosCuentaCobro) {
				d.AdmiteTransferencia = false
				d.AdmiteQR = false
				d.AdmiteTarjeta = false
			}},
			{"tipo vacío", func(d *dominio.DatosCuentaCobro) { d.Tipo = "" }},
			{"tipo MP sin mp_user_id", func(d *dominio.DatosCuentaCobro) { d.Tipo = "MP" }},
			{"tipo MP con mp_user_id en blanco", func(d *dominio.DatosCuentaCobro) { d.Tipo = "MP"; d.MPUserID = strPtr("  ") }},
			{"caja sin sucursal", func(d *dominio.DatosCuentaCobro) {
				d.Tipo, d.MPUserID, d.MPExternalPosID = "MP", strPtr("111"), strPtr("CAJA1")
			}},
			{"tipo POINT todavía no", func(d *dominio.DatosCuentaCobro) { d.Tipo = "POINT" }},
			{"tipo PAYWAY todavía no", func(d *dominio.DatosCuentaCobro) { d.Tipo = "PAYWAY" }},
			{"tipo desconocido", func(d *dominio.DatosCuentaCobro) { d.Tipo = "CRIPTO" }},
			{"CUIT inválido", func(d *dominio.DatosCuentaCobro) { d.CUIT = "20123456787" }},
			{"CUIT vacío", func(d *dominio.DatosCuentaCobro) { d.CUIT = "" }},
			{"nombre vacío", func(d *dominio.DatosCuentaCobro) { d.Nombre = "   " }},
			{"nombre supera 100 runas", func(d *dominio.DatosCuentaCobro) { d.Nombre = strings.Repeat("x", 101) }},
		}

		for _, c := range invalidos {
			t.Run(c.nombre, func(t *testing.T) {
				d := base()
				c.mutar(&d)
				_, err := dominio.ValidarCuentaCobro(d)
				var de *dominio.Error
				if !errors.As(err, &de) || de.Codigo != dominio.CodigoDatosInvalidos {
					t.Fatalf("ValidarCuentaCobro = %v; quiero Error(%s)", err, dominio.CodigoDatosInvalidos)
				}
			})
		}
	})

	t.Run("AdmiteMedio respeta medios admitidos y estado activo/baja", func(t *testing.T) {
		cuentaDigital := dominio.CuentaCobro{
			ID: 1,
			DatosCuentaCobro: dominio.DatosCuentaCobro{
				CUIT:                "20123456786",
				Tipo:                dominio.TipoCuentaManual,
				Nombre:              "Cuenta B",
				AdmiteTransferencia: true,
				AdmiteQR:            true,
				AdmiteTarjeta:       false,
			},
			Activo: true,
		}
		if !cuentaDigital.AdmiteMedio(dominio.MedioTransferencia) || !cuentaDigital.AdmiteMedio(dominio.MedioQR) {
			t.Errorf("cuentaDigital debería admitir TRANSFERENCIA y QR")
		}
		if cuentaDigital.AdmiteMedio(dominio.MedioTarjeta) {
			t.Errorf("cuentaDigital no debería admitir TARJETA")
		}
		if cuentaDigital.AdmiteMedio("EFECTIVO") || cuentaDigital.AdmiteMedio("FIADO") || cuentaDigital.AdmiteMedio("") {
			t.Errorf("cuentaDigital no debería admitir medios no digitales")
		}

		cuentaTarjeta := dominio.CuentaCobro{
			ID: 2,
			DatosCuentaCobro: dominio.DatosCuentaCobro{
				CUIT:          "20123456786",
				Tipo:          dominio.TipoCuentaManual,
				Nombre:        "Terminal Mostrador",
				AdmiteTarjeta: true,
			},
			Activo: true,
		}
		if !cuentaTarjeta.AdmiteMedio(dominio.MedioTarjeta) || cuentaTarjeta.AdmiteMedio(dominio.MedioQR) {
			t.Errorf("cuentaTarjeta debería admitir solo TARJETA")
		}

		// Dada de baja (Activo=false) no admite ningún medio, aunque tenga los flags en true.
		cuentaBaja := dominio.CuentaCobro{
			ID: 3,
			DatosCuentaCobro: dominio.DatosCuentaCobro{
				CUIT:                "20123456786",
				Tipo:                dominio.TipoCuentaManual,
				Nombre:              "Cuenta dada de baja",
				AdmiteTransferencia: true,
				AdmiteQR:            true,
				AdmiteTarjeta:       true,
			},
			Activo: false,
		}
		for _, m := range []string{dominio.MedioTransferencia, dominio.MedioQR, dominio.MedioTarjeta} {
			if cuentaBaja.AdmiteMedio(m) {
				t.Errorf("cuenta dada de baja no debería admitir %s", m)
			}
		}
	})
}

// RF-07 (T-PC2-02): tipos MANUAL y MP; sucursal y caja opcionales.
func TestCuentaCobro_MercadoPago(t *testing.T) {
	for _, c := range []struct {
		nombre               string
		tipo                 dominio.TipoCuenta
		sucursal, caja       *string
		quSucursal, quiereCj string
	}{
		{"MP sin sucursal ni caja", dominio.TipoCuentaMP, nil, nil, "<nil>", "<nil>"},
		{"MP con sucursal sin caja", dominio.TipoCuentaMP, strPtr(" S1 "), strPtr(" "), "S1", "<nil>"},
		{"MP con sucursal y caja", dominio.TipoCuentaMP, strPtr("S1"), strPtr(" CAJA1 "), "S1", "CAJA1"},
		{"Manual conserva mp_user_id (token quitado)", dominio.TipoCuentaManual, nil, nil, "<nil>", "<nil>"},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			got, err := dominio.ValidarCuentaCobro(dominio.DatosCuentaCobro{
				CUIT: "20123456786", Tipo: c.tipo, Nombre: "Cuenta B", AdmiteQR: true,
				MPUserID: strPtr(" 111 "), MPStoreID: c.sucursal, MPExternalPosID: c.caja,
			})
			if err != nil {
				t.Fatalf("ValidarCuentaCobro: %v", err)
			}
			if got.Tipo != c.tipo || valor(got.MPUserID) != "111" {
				t.Errorf("tipo=%q mp_user_id=%s; quiero %q, 111", got.Tipo, valor(got.MPUserID), c.tipo)
			}
			if valor(got.MPStoreID) != c.quSucursal || valor(got.MPExternalPosID) != c.quiereCj {
				t.Errorf("sucursal=%s caja=%s; quiero %s, %s", valor(got.MPStoreID), valor(got.MPExternalPosID), c.quSucursal, c.quiereCj)
			}
		})
	}
}
