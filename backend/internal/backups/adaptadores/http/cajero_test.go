package http_test

import (
	"net/http"
	"strings"
	"testing"

	"pos/backend/internal/backups/adaptadores/falso"
	"pos/backend/internal/shared/operador"
)

// F-036: a un Cajero no se le devuelve el código a medio autorizar, y para cancelar la conexión necesita el PIN.
func TestDrive_CajeroNoVeElCodigoNiCancelaSinPIN(t *testing.T) {
	a := nuevaAPI(t)
	a.esperar(http.StatusAccepted, "POST", "/api/backups/drive/conectar",
		map[string]any{"pin": pinBueno, "client_id": clienteID, "client_secret": clienteSecreto})

	a.rol = operador.RolCajero
	b := a.esperar(http.StatusOK, "GET", "/api/backups/drive", nil)
	if strings.Contains(string(b), falso.CodigoUsuario) || strings.Contains(string(b), falso.URLVerificacion) {
		t.Errorf("el Cajero ve el código o la dirección: %s", b)
	}
	if e := a.estado(); e.Conexion == nil || e.Conexion.Vence == "" {
		t.Errorf("el Cajero tiene que saber que hay una conexión en curso: %+v", e)
	}
	a.codigoError("POST", "/api/backups/drive/conectar/cancelar", nil, http.StatusBadRequest, "pin_formato")
	a.codigoError("POST", "/api/backups/drive/conectar/cancelar", map[string]any{"pin": "0000"}, http.StatusForbidden, "pin_incorrecto")
	a.rol = operador.RolDueno
	if e := a.estado(); e.Conexion == nil || e.Conexion.Codigo != falso.CodigoUsuario || e.Conexion.URL != falso.URLVerificacion {
		t.Fatalf("el Dueño sigue viendo el código: %+v", e)
	}
	a.rol = operador.RolCajero
	a.esperar(http.StatusNoContent, "POST", "/api/backups/drive/conectar/cancelar", map[string]any{"pin": pinBueno})
	if e := a.estado(); e.Conexion != nil {
		t.Errorf("tras cancelar con PIN: %+v", e)
	}
}
