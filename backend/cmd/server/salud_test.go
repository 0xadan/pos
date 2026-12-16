// RF-75 (T-PC4-04): config/salud.json. Un archivo inválido en POS_DIR_CONFIG corta el arranque
// (como cobros_recibidos.json); uno válido deja montada la ruta de avisos.
package main

import (
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	backupsservicio "pos/backend/internal/backups/servicio"
	fiscaldominio "pos/backend/internal/fiscal/dominio"
	fiscalservicio "pos/backend/internal/fiscal/servicio"
)

func TestArranque_SaludJSONInvalido(t *testing.T) {
	casos := map[string]string{
		"fuera de rango":    `{"disco_libre_min_pb": 9999}`,
		"campo desconocido": `{"disco_libre_min_pb": 1000, "otro": 1}`,
		"no es JSON":        `{`,
	}
	for nombre, contenido := range casos {
		t.Run(nombre, func(t *testing.T) {
			env, _ := envBase(t)
			if err := os.WriteFile(filepath.Join(env["POS_DIR_CONFIG"], "salud.json"), []byte(contenido), 0o600); err != nil {
				t.Fatal(err)
			}
			esperarError(t, env)
		})
	}
}

// El archivo ausente usa el defecto (1000): arranca y la ruta existe (sin sesión responde 401, no 404).
func TestArranque_SaludSinArchivoMontaLaRuta(t *testing.T) {
	env, _ := envBase(t)
	e := arrancar(t, env)
	defer apagar(t, e)
	resp, err := http.Get("http://" + e.addr + "/api/salud/avisos")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("GET /api/salud/avisos sin sesión = %d; quiero 401 (ruta montada)", resp.StatusCode)
	}
}

// RF-75: reglas de los adaptadores de salud (qué CUIT cuentan, qué comprobantes alertan, qué se copia del backup).
func TestSaludAdaptadores_Reglas(t *testing.T) {
	vence := time.Date(2027, 1, 10, 0, 0, 0, 0, time.UTC)
	cuits := []fiscaldominio.CuitFiscal{
		{CUIT: "20111111112", RazonSocial: "Activo con cert", Activo: true, CertVence: vence},
		{CUIT: "20222222223", RazonSocial: "Inactivo con cert", Activo: false, CertVence: vence},
		{CUIT: "20333333334", RazonSocial: "Activo sin cert", Activo: true},
	}
	got := certificadosActivos(cuits)
	if len(got) != 1 || got[0].CUIT != "20111111112" || !got[0].Vence.Equal(vence) {
		t.Errorf("certificadosActivos = %+v; quiero solo el CUIT 20111111112", got)
	}

	cs := []fiscalservicio.PendienteComprobante{{Alerta: true}, {Alerta: false}, {Alerta: true}}
	if n := fiscalservicio.ContarAlertasCAE(cs); n != 2 {
		t.Errorf("ContarAlertasCAE = %d; quiero 2", n)
	}

	b := backupsservicio.Backup{TurnoID: 7, Estado: "CREADO",
		Subida: &backupsservicio.Subida{Estado: "PENDIENTE", Intentos: 3}}
	e := estadoBackupDe(b, true)
	if e.TurnoID != 7 || e.Estado != "CREADO" || e.EstadoSubida != "PENDIENTE" || e.Intentos != 3 || !e.Reautorizar {
		t.Errorf("estadoBackupDe = %+v", e)
	}
	sinCola := estadoBackupDe(backupsservicio.Backup{TurnoID: 8, Estado: "CREADO"}, false)
	if sinCola.EstadoSubida != "" || sinCola.Intentos != 0 || sinCola.Reautorizar {
		t.Errorf("estadoBackupDe sin cola = %+v; quiero EstadoSubida vacío", sinCola)
	}
}
