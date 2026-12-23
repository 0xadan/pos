package main

import (
	"testing"

	backupsservicio "pos/backend/internal/backups/servicio"
)

// RF-75 RF-25: una copia a mano no tapa la subida fallida de un Cierre Z; sí resuelve un backup que no se pudo crear.
func TestBackupQueMiraSalud(t *testing.T) {
	copia := func(id int64, origen, estado, subida string) backupsservicio.Backup {
		b := backupsservicio.Backup{ID: id, Origen: origen, Estado: estado}
		if subida != "" {
			b.Subida = &backupsservicio.Subida{Estado: "PENDIENTE"}
			switch subida {
			case "ERROR":
				b.Subida.Estado = "ERROR"
			case "SUBIDO":
				b.Subida.Estado = "SUBIDO"
			}
		}
		return b
	}
	zError := copia(1, "CIERRE_Z", "CREADO", "ERROR")
	for _, c := range []struct {
		nombre string
		lista  []backupsservicio.Backup // la más nueva primero
		quiero int64
	}{
		{"manual sin subir sobre Z en error", []backupsservicio.Backup{copia(2, "MANUAL", "CREADO", "PENDIENTE"), zError}, 1},
		{"manual local sobre Z en error", []backupsservicio.Backup{copia(2, "MANUAL", "CREADO", ""), zError}, 1},
		{"manual subida resuelve", []backupsservicio.Backup{copia(2, "MANUAL", "CREADO", "SUBIDO"), zError}, 2},
		{"una subida posterior resuelve", []backupsservicio.Backup{copia(3, "MANUAL", "CREADO", ""), copia(2, "CIERRE_Z", "CREADO", "SUBIDO"), zError}, 3},
		{"manual resuelve un Z sin crear", []backupsservicio.Backup{copia(2, "MANUAL", "CREADO", ""), copia(1, "CIERRE_Z", "FALLIDO", "")}, 2},
		{"sin manual, el último", []backupsservicio.Backup{copia(2, "CIERRE_Z", "CREADO", "PENDIENTE"), zError}, 2},
	} {
		if got := backupParaAviso(c.lista); got.ID != c.quiero {
			t.Errorf("%s: mira la copia %d; quiero %d", c.nombre, got.ID, c.quiero)
		}
	}
}
