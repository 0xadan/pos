package servicio_test

import (
	"testing"

	"pos/backend/internal/pagos/dominio"
)

// T-NUE-68, RF-07: el estado de la conexión queda guardado con las consultas que ya se hacen; sin internet no
// cambia; una cuenta con el token rechazado o ilegible queda «para revisar» y al quitar Mercado Pago se olvida.
func TestConexionMP_EstadoYParaRevisar_RF07(t *testing.T) {
	e := nuevo(t)
	c := e.conectada("MP Local")
	ver := func() dominio.ConexionMP {
		t.Helper()
		x, ok, err := e.repo.ObtenerCuenta(t.Context(), e.base.Lector(), c.ID)
		if err != nil || !ok {
			t.Fatal(ok, err)
		}
		return x.Conexion
	}
	paraRevisar := func() int {
		t.Helper()
		l, err := e.svc.CuentasMPParaRevisar(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		return len(l)
	}
	if x := ver(); x.Estado != dominio.ConexionMPOK || x.ProbadaEn == nil || x.UltimaOK == nil || paraRevisar() != 0 {
		t.Fatalf("al conectar = %+v", x)
	}
	e.mp.err = dominio.ErrMPSinConexion
	if _, err := e.svc.VerificarMP(e.ctx, c.ID); err == nil || ver().Estado != dominio.ConexionMPOK {
		t.Fatalf("sin internet cambió el estado: %+v", ver())
	}
	e.mp.err = dominio.ErrMPTokenRechazado
	if _, err := e.svc.ListarTerminalesMP(e.ctx, c.ID); err == nil {
		t.Fatal("listó con el token rechazado")
	}
	if x := ver(); x.Estado != dominio.ConexionMPRechazada || x.UltimaOK == nil || paraRevisar() != 1 {
		t.Fatalf("rechazada = %+v", x)
	}
	e.mp.err = nil
	r, err := e.svc.VerificarMP(e.ctx, c.ID)
	if err != nil || r.Cuenta.Conexion.Estado != dominio.ConexionMPOK || paraRevisar() != 0 {
		t.Fatalf("verificar = %+v, %v", r.Cuenta.Conexion, err)
	}
	e.sql("UPDATE cuenta_cobro SET token_cifrado = 'roto' WHERE id = ?", c.ID)
	if paraRevisar() != 1 {
		t.Error("con el token ilegible hay que revisarla")
	}
	if _, err := e.svc.QuitarMP(e.ctx, c.ID, pin); err != nil {
		t.Fatal(err)
	}
	if x := ver(); x != (dominio.ConexionMP{}) || paraRevisar() != 0 {
		t.Errorf("después de quitar = %+v", x)
	}
}
