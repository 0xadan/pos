// RF-25 RN-07 RN-21: «Hacer copia ahora» desde Configuración › Copias de seguridad.
package main

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"pos/backend/internal/backups"
)

const fraseCopias = "la frase de las copias"

// cargarFrase deja la frase cargada desde la pantalla.
func (c cajaOperador) cargarFrase() {
	c.t.Helper()
	if s, b := c.post("/api/backups/frase", map[string]any{"pin": pinBueno, "frase": fraseCopias, "confirmacion": fraseCopias}); s != 204 {
		c.t.Fatalf("cargar la frase = %d %s", s, b)
	}
}

func TestCopiaAhora(t *testing.T) {
	env, dir := envMigrada(t)
	fijarPINPrevio(t, env)
	dirBackups := crearDirBackups(t, dir)
	c := operadorEn(t, env, dir)

	if s, b := c.post("/api/backups", map[string]any{"pin": pinBueno}); s != http.StatusConflict || codigoDe(b) != "falta_frase" {
		t.Fatalf("sin frase = %d %s", s, b)
	}
	c.cargarFrase()
	// Cargar la frase con el PIN dejó al Dueño verificado (ADR 0133): el PIN malo se prueba después de salir.
	if s, b := c.post("/api/operador/salir", map[string]any{}); s != http.StatusOK {
		t.Fatalf("salir = %d %s", s, b)
	}
	if s, b := c.post("/api/backups", map[string]any{"pin": "0000"}); s != 403 {
		t.Fatalf("PIN malo = %d %s", s, b)
	}
	// Con un turno abierto se puede y no lo toca.
	if s, b := c.post("/api/caja/turno/apertura", json.RawMessage(aperturaCuerpo)); s != 201 {
		t.Fatalf("apertura = %d %s", s, b)
	}
	s, b := c.post("/api/backups", map[string]any{"pin": pinBueno})
	var r struct {
		ID         int64 `json:"id"`
		SubeADrive bool  `json:"sube_a_drive"`
	}
	if s != http.StatusAccepted || json.Unmarshal(b, &r) != nil || r.ID <= 0 || r.SubeADrive {
		t.Fatalf("copiar = %d %s", s, b)
	}
	_, l := c.pedir("GET", "/api/backups", nil, nil)
	if !contiene(l, `"turno_id":null`) || !contiene(l, `"origen":"MANUAL"`) || !contiene(l, `"estado":"CREADO"`) {
		t.Fatalf("listado = %s", l)
	}
	if _, turno := c.pedir("GET", "/api/caja/turno", nil, nil); !contiene(turno, `"ABIERTO"`) {
		t.Errorf("el turno cambió: %s", turno)
	}
	// El archivo abre con la frase y trae la base entera.
	rutas := archivosBackup(t, dirBackups)
	if len(rutas) != 1 {
		t.Fatalf("archivos = %v", rutas)
	}
	destino := filepath.Join(t.TempDir(), "abierto")
	if err := os.MkdirAll(destino, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := backups.Restaurar(t.Context(), rutas[0], destino, fraseCopias); err != nil {
		t.Fatalf("la copia no abre: %v", err)
	}
	base := abrirBase(t, dir)
	if n := filasAuditoria(t, base, "BACKUP_CREADO"); n != 1 {
		t.Errorf("BACKUP_CREADO = %d; quiero 1", n)
	}
}
