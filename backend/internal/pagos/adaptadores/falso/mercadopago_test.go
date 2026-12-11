// RNF-07, RNF-08 (T-PC2-02, tanda 1): Mercado Pago falso, determinista según el
// prefijo del token, sin red.
//
//	"TEST-rechazado…"   → dominio.ErrMPTokenRechazado
//	"TEST-sinconexion…" → dominio.ErrMPSinConexion
//	"TEST-usuario-<n>-…" → válido, usuario <n>
//	otro "TEST-…"       → válido, usuario fijo
//	sin "TEST-"         → rechazado
package falso_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"pos/backend/internal/pagos/adaptadores/falso"
	"pos/backend/internal/pagos/dominio"
	"pos/backend/internal/shared/registro"
)

var _ dominio.CuentasMP = (*falso.CuentasMP)(nil)

// RNF-07 RNF-08
func TestCuentasMPFalsa_SegunPrefijo(t *testing.T) {
	for _, c := range []struct {
		nombre, token string
		quiere        error
	}{
		{"válido", "TEST-centinela-1", nil},
		{"rechazado", "TEST-rechazado-centinela", dominio.ErrMPTokenRechazado},
		{"sin conexión", "TEST-sinconexion-centinela", dominio.ErrMPSinConexion},
		{"sin prefijo", "centinela", dominio.ErrMPTokenRechazado},
		{"vacío", "", dominio.ErrMPTokenRechazado},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			f := falso.NuevaCuentasMP()
			tok := registro.Secreto(c.token)
			u, errV := f.VerificarToken(t.Context(), tok)
			_, errS := f.ListarSucursales(t.Context(), tok, u.ID)
			_, errC := f.ListarCajas(t.Context(), tok)
			_, errT := f.ListarTerminales(t.Context(), tok)
			for op, err := range map[string]error{"verificar": errV, "sucursales": errS, "cajas": errC, "terminales": errT} {
				if !errors.Is(err, c.quiere) {
					t.Errorf("%s: error = %v; quiero %v", op, err, c.quiere)
				}
				if err != nil && strings.Contains(err.Error(), "centinela") {
					t.Errorf("%s: el error muestra el token", op)
				}
			}
			if (u.ID != "") != (c.quiere == nil) {
				t.Errorf("usuario = %q con error %v", u.ID, errV)
			}
		})
	}
}

// RNF-08
func TestCuentasMPFalsa_Determinista(t *testing.T) {
	tok := registro.Secreto("TEST-centinela-1")
	a, b := falso.NuevaCuentasMP(), falso.NuevaCuentasMP()

	u, err := a.VerificarToken(t.Context(), tok)
	if err != nil {
		t.Fatal(err)
	}
	if u2, err := b.VerificarToken(t.Context(), tok); err != nil || u2 != u {
		t.Errorf("verificar no es determinista: %+v, %+v, %v", u, u2, err)
	}
	if otro, err := a.VerificarToken(t.Context(), "TEST-usuario-222-x"); err != nil || otro.ID != "222" || u.ID == "222" {
		t.Errorf("TEST-usuario-222 → %+v, %v (usuario fijo %q)", otro, err, u.ID)
	}

	sucursales, err := a.ListarSucursales(t.Context(), tok, u.ID)
	if err != nil || len(sucursales) < 2 {
		t.Fatalf("sucursales = %+v, %v; quiero al menos 2", sucursales, err)
	}
	if s2, _ := b.ListarSucursales(t.Context(), tok, u.ID); !slices.Equal(s2, sucursales) {
		t.Errorf("sucursales no deterministas: %+v / %+v", sucursales, s2)
	}
	ids := map[string]bool{}
	for _, s := range sucursales {
		if s.ID == "" || s.Nombre == "" || ids[s.ID] {
			t.Errorf("sucursal inválida o repetida: %+v", s)
		}
		ids[s.ID] = true
	}

	cajas, err := a.ListarCajas(t.Context(), tok)
	if err != nil {
		t.Fatal(err)
	}
	if c2, _ := b.ListarCajas(t.Context(), tok); !slices.Equal(c2, cajas) {
		t.Errorf("cajas no deterministas: %+v / %+v", cajas, c2)
	}
	porSucursal := map[string]bool{}
	var pdv, otroModo bool
	for _, c := range cajas {
		if c.ExternalID == "" || c.Nombre == "" || !ids[c.SucursalID] || c.UsuarioID != u.ID {
			t.Errorf("caja inválida: %+v", c)
		}
		porSucursal[c.SucursalID] = true
		pdv = pdv || c.Modo == "pdv"
		otroModo = otroModo || c.Modo != "pdv"
	}
	// Hace falta para probar el aviso de modo y el rechazo por otra sucursal.
	if len(porSucursal) < 2 || !pdv || !otroModo {
		t.Errorf("quiero cajas en 2 sucursales, una pdv y otra no: %+v", cajas)
	}

	terminales, err := a.ListarTerminales(t.Context(), tok)
	if err != nil || len(terminales) < 2 {
		t.Fatalf("terminales = %+v, %v; quiero al menos 2", terminales, err)
	}
	if t2, _ := b.ListarTerminales(t.Context(), tok); !slices.Equal(t2, terminales) {
		t.Errorf("terminales no deterministas: %+v / %+v", terminales, t2)
	}
	var termPDV, termOtro bool
	for _, term := range terminales {
		if term.ID == "" || term.SucursalID == "" || term.Modo == "" {
			t.Errorf("terminal inválida: %+v", term)
		}
		termPDV = termPDV || term.Modo == "PDV"
		termOtro = termOtro || term.Modo != "PDV"
	}
	if !termPDV || !termOtro {
		t.Errorf("quiero al menos una terminal PDV y otra no-PDV: %+v", terminales)
	}
}
