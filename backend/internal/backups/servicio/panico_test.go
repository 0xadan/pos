package servicio_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"pos/backend/internal/backups/dominio"
	"pos/backend/internal/backups/servicio"
)

type authQueSeRompe struct {
	dominio.AutorizacionDrive
	entro chan struct{}
}

func (a authQueSeRompe) Sondear(context.Context, dominio.ClienteOAuth, string) (dominio.TokensDrive, error) {
	close(a.entro)
	panic("se rompió el sondeo")
}

// B-056: un pánico en el sondeo automático de Drive se registra y no tira el programa.
func TestSondeoAutomatico_UnPanicoNoTiraElPrograma(t *testing.T) {
	e := nuevoEntorno(t)
	d := e.deps(nil)
	entro := make(chan struct{})
	d.Auth, d.SondeoAutomatico = authQueSeRompe{AutorizacionDrive: e.drv, entro: entro}, true
	svc := servicio.Nuevo(d)
	cli := &dominio.ClienteOAuth{ClientID: clienteID, ClientSecret: clienteSecreto}
	if _, err := svc.Conectar(conCaja(t), pinBueno, cli); err != nil {
		t.Fatalf("Conectar = %v", err)
	}
	select {
	case <-entro:
	case <-time.After(10 * time.Second):
		t.Fatal("el sondeo no arrancó")
	}
	svc.Detener()
	if !strings.Contains(e.log.String(), "se rompió el sondeo") {
		t.Errorf("el pánico no quedó en el registro: %s", e.log.String())
	}
}
