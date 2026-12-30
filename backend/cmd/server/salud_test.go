// RF-75 (T-PC4-04): config/salud.json. Un archivo inválido en POS_DIR_CONFIG no corta el arranque (ADR 0075);
// uno válido deja montada la ruta de avisos.
package main

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	backupsservicio "pos/backend/internal/backups/servicio"
	fiscaldominio "pos/backend/internal/fiscal/dominio"
	fiscalservicio "pos/backend/internal/fiscal/servicio"
)

// ADR 0075: los archivos que solo alimentan informes y avisos no pueden dejar la caja cerrada. Con uno inválido
// arranca con los valores por defecto y lo deja en el registro.
func TestArranque_ConfigDeInformesInvalidaNoCierraLaCaja(t *testing.T) {
	for _, archivo := range []string{"salud.json", "rentabilidad.json", "combos.json"} {
		for nombre, contenido := range map[string]string{"campo desconocido": `{"otro": 1}`, "no es JSON": `{`} {
			t.Run(archivo+" "+nombre, func(t *testing.T) {
				env, _ := envMigrada(t)
				ruta := filepath.Join(env["POS_DIR_CONFIG"], archivo)
				if err := os.WriteFile(ruta, []byte(contenido), 0o600); err != nil {
					t.Fatal(err)
				}
				e := arrancar(t, env)
				apagar(t, e)
				if log := e.stderr.String(); !strings.Contains(log, archivo) || !strings.Contains(log, "valores por defecto") {
					t.Errorf("el registro no avisa de %s: %s", archivo, log)
				}
				if b, err := os.ReadFile(ruta); err != nil || string(b) != contenido {
					t.Errorf("el arranque tocó %s: %q (%v)", archivo, b, err)
				}
			})
		}
	}
}

// El archivo ausente usa el defecto (1000): arranca y la ruta existe (sin sesión responde 401, no 404).
func TestArranque_SaludSinArchivoMontaLaRuta(t *testing.T) {
	env, _ := envMigrada(t)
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

	// B-004 (auditoría 2026-12-26): una rechazada tiene su aviso propio («1 factura rechazada por ARCA.») y no
	// cuenta también como trabada; las demás alertas (detenida, serie trabada, vencida, más de 24 h) sí.
	cs := []fiscalservicio.PendienteComprobante{
		{Alerta: true, Motivo: "SERIE_TRABADA"}, {Alerta: false, Motivo: "EN_TRAMITE"}, {Alerta: true, Motivo: "MAS_DE_24H"},
		{Alerta: true, Motivo: "RECHAZADO"}, {Alerta: true, Motivo: "DETENIDA"}, {Alerta: true, Motivo: "VENCIDO"},
	}
	if n := fiscalservicio.ContarTrabadasCAE(cs); n != 4 {
		t.Errorf("ContarTrabadasCAE = %d; quiero 4 (sin la rechazada ni la que está en trámite)", n)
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
