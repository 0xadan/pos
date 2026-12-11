package falso

import (
	"context"
	"strings"

	"pos/backend/internal/pagos/dominio"
	"pos/backend/internal/shared/registro"
)

const usuarioMPFijo = "100001"

// CuentasMP es un Mercado Pago falso, sin red y determinista según el prefijo
// del token: "TEST-rechazado", "TEST-sinconexion", "TEST-usuario-<n>-" u otro
// "TEST-" (válido). Sin "TEST-" se rechaza.
type CuentasMP struct{}

// NuevaCuentasMP crea el adaptador falso.
func NuevaCuentasMP() *CuentasMP { return &CuentasMP{} }

// VerificarToken devuelve el usuario que corresponde al token.
func (*CuentasMP) VerificarToken(_ context.Context, token registro.Secreto) (dominio.UsuarioMP, error) {
	t := string(token)
	switch {
	case strings.HasPrefix(t, "TEST-sinconexion"):
		return dominio.UsuarioMP{}, dominio.ErrMPSinConexion
	case !strings.HasPrefix(t, "TEST-"), strings.HasPrefix(t, "TEST-rechazado"):
		return dominio.UsuarioMP{}, dominio.ErrMPTokenRechazado
	}
	if resto, ok := strings.CutPrefix(t, "TEST-usuario-"); ok {
		if id, _, _ := strings.Cut(resto, "-"); id != "" {
			return dominio.UsuarioMP{ID: id}, nil
		}
	}
	return dominio.UsuarioMP{ID: usuarioMPFijo}, nil
}

// ListarSucursales devuelve dos sucursales fijas.
func (f *CuentasMP) ListarSucursales(ctx context.Context, token registro.Secreto, _ string) ([]dominio.SucursalMP, error) {
	if _, err := f.VerificarToken(ctx, token); err != nil {
		return nil, err
	}
	return []dominio.SucursalMP{{ID: "S1", Nombre: "Almacén"}, {ID: "S2", Nombre: "Depósito"}}, nil
}

// ListarCajas devuelve cajas fijas en las dos sucursales, una fuera de modo pdv.
func (f *CuentasMP) ListarCajas(ctx context.Context, token registro.Secreto) ([]dominio.CajaMP, error) {
	u, err := f.VerificarToken(ctx, token)
	if err != nil {
		return nil, err
	}
	return []dominio.CajaMP{
		{ExternalID: "CAJA1", Nombre: "Caja 1", SucursalID: "S1", UsuarioID: u.ID, Modo: "pdv"},
		{ExternalID: "CAJA2", Nombre: "Caja 2", SucursalID: "S2", UsuarioID: u.ID, Modo: "standalone"},
	}, nil
}

// ListarTerminales devuelve terminales fijas, una en modo PDV y otra en STANDALONE.
func (f *CuentasMP) ListarTerminales(ctx context.Context, token registro.Secreto) ([]dominio.TerminalMP, error) {
	if _, err := f.VerificarToken(ctx, token); err != nil {
		return nil, err
	}
	return []dominio.TerminalMP{
		{ID: "TERM-1", SucursalID: "S1", Modo: "PDV"},
		{ID: "TERM-2", SucursalID: "S2", Modo: "STANDALONE"},
	}, nil
}
