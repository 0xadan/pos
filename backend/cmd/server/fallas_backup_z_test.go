// T-PC6-11 §8 b (pruebas de fallas, RN-07, RF-75, CP-19): corte entre el commit del Cierre Z y RegistrarBackup.
// BackupCierreZ corre después del commit del Z, en el mismo pedido y fuera del outbox: si el proceso muere ahí, el Z
// queda cerrado sin fila en `backup` y hoy el arranque no lo detecta (no hay aviso BACKUP_NO_CREADO).
//
// La prueba se diseña por comportamiento observable (run, API y SQL), sin referenciar el arreglo, para compilar y
// fallar por aserción: el estado del corte se siembra por SQL tal como lo deja el commit del Z (se saca la fila de
// `backup` y el .posbkp, como si el proceso hubiera muerto antes de ambos).
package main

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type filaBackup struct {
	TurnoID int64
	Estado  string
	Error   sql.NullString
}

func leerBackups(t *testing.T, rutaDB string) []filaBackup {
	t.Helper()
	d := abrirPlano(t, rutaDB)
	rows, err := d.QueryContext(t.Context(), `SELECT turno_id, estado, error FROM backup ORDER BY turno_id`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var res []filaBackup
	for rows.Next() {
		var f filaBackup
		if err := rows.Scan(&f.TurnoID, &f.Estado, &f.Error); err != nil {
			t.Fatal(err)
		}
		res = append(res, f)
	}
	return res
}

func avisoBackupNoCreado(t *testing.T, l llamador) bool {
	t.Helper()
	return strings.Contains(string(l.debe(t, http.StatusOK, "GET", "/api/salud/avisos", nil)), "BACKUP_NO_CREADO")
}

// RN-07 RF-75 CP-19 @PC-4: un Z cortado antes de registrar su backup queda FALLIDO (fallo_crear) al volver a abrir,
// con el aviso BACKUP_NO_CREADO; no se repite al volver a arrancar; el Z siguiente deja su backup CREADO y saca el
// aviso; un Z que ya tiene fila no cambia.
func TestFallas_CorteEntreZYBackup(t *testing.T) {
	const frase = "CENTINELA corte del Z"
	env, dir := envMigrada(t)
	fijarPINPrevio(t, env)
	dirBackups := crearDirBackups(t, dir)
	rutaDB := filepath.Join(dir, "pos.db")
	cookie := sembrarSesion(t, dir)

	jornada := func(l llamador, i int) {
		t.Helper()
		l.debe(t, http.StatusCreated, "POST", "/api/caja/turno/apertura", json.RawMessage(aperturaCuerpo))
		sembrarNormalPorAPI(t, l.cliente(t), "Yerba Z", 495_000+int64(i), codigoProducto(800+i), 1, nil)
		l.debe(t, http.StatusOK, "POST", "/api/caja/ticket/escanear", map[string]any{"codigo": codigoProducto(800 + i), "origen": "lector", "multiplicador": 1})
		l.debe(t, http.StatusOK, "POST", "/api/caja/ticket/cobrar", map[string]any{"pagos": []map[string]any{{"medio": "EFECTIVO", "monto_centavos": 495_000 + int64(i), "efectivo_recibido_centavos": 495_000 + int64(i)}}})
		esperarOutboxDrenado(t, dir)
		cerrarZPorAPI(t, l)
	}

	// 1. Primer Z, con la frase cargada y su backup.
	e := arrancar(t, env)
	l := nuevoLlamador(e.addr, cookie)
	l.debe(t, http.StatusNoContent, "POST", "/api/backups/frase", map[string]any{"pin": pinBueno, "frase": frase, "confirmacion": frase})
	jornada(l, 1)
	esperarOutboxDrenado(t, dir) // T3: lo que publicó el Z también se drena antes de apagar
	apagar(t, e)
	if b := leerBackups(t, rutaDB); len(b) != 1 || b[0].Estado != "CREADO" {
		t.Fatalf("backups después del primer Z = %+v; quiero 1 CREADO", b)
	}

	// 2. El corte: el Z quedó cerrado y el proceso murió antes de registrar el backup (ni fila ni .posbkp).
	base := abrirBase(t, dir)
	// Una sola transacción: el trigger de solo agregado no puede quedar suelto si algo falla a mitad de la siembra.
	tx, err := base.Escritor().BeginTx(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{
		`DROP TRIGGER backup_sin_delete`,
		`DELETE FROM backup`,
		`CREATE TRIGGER backup_sin_delete BEFORE DELETE ON backup BEGIN SELECT RAISE(ABORT, 'backup es de solo agregado'); END`,
	} {
		if _, err := tx.ExecContext(t.Context(), q); err != nil {
			_ = tx.Rollback()
			t.Fatalf("sembrar el corte (%s): %v", q, err)
		}
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	if err := base.Cerrar(); err != nil {
		t.Fatal(err)
	}
	for _, p := range archivosBackup(t, dirBackups) {
		if err := os.Remove(p); err != nil {
			t.Fatal(err)
		}
	}
	antes := totalesBase(t, rutaDB)

	// 3. Se vuelve a abrir: el Z cortado queda anotado como FALLIDO y avisa.
	e = arrancar(t, env)
	l = nuevoLlamador(e.addr, cookie)
	b := leerBackups(t, rutaDB)
	if len(b) != 1 || b[0].Estado != "FALLIDO" || b[0].Error.String != "fallo_crear" {
		t.Fatalf("backups después de reabrir con el Z cortado = %+v; quiero exactamente 1 FALLIDO con error fallo_crear", b)
	}
	if !avisoBackupNoCreado(t, l) {
		t.Error("después de reabrir con el Z cortado no hay aviso BACKUP_NO_CREADO")
	}
	// T3: cada arranque pide la exportación de PLU a la balanza (PLUBalanzaExportacionPedida). Si se apaga con ese evento
	// EN_PROCESO, el arranque siguiente depende de RecuperarHuerfanos y la prueba deja de ser sobre el backup del Z.
	// Se espera el drenaje antes de apagar; la recuperación de huérfanos la prueban las pruebas del outbox y de proceso.
	esperarOutboxDrenado(t, dir)
	apagar(t, e)
	exigirSinDiferencias(t, "el Z, sus ventas y sus totales no cambian", antes.diferenciasDinero(totalesBase(t, rutaDB)))

	// 4. Un tercer arranque no agrega nada.
	e = arrancar(t, env)
	esperarOutboxDrenado(t, dir)
	apagar(t, e)
	if b := leerBackups(t, rutaDB); len(b) != 1 {
		t.Errorf("backups después de otro arranque = %+v; quiero 1 (idempotente)", b)
	}

	// 5. El Z siguiente, ya con la frase, deja su backup CREADO y saca el aviso.
	e = arrancar(t, env)
	l = nuevoLlamador(e.addr, cookie)
	jornada(l, 2)
	if avisoBackupNoCreado(t, l) {
		t.Error("después de un Z con backup CREADO sigue el aviso BACKUP_NO_CREADO")
	}
	esperarOutboxDrenado(t, dir) // T3: lo que publicó el Z también se drena antes de apagar
	apagar(t, e)
	b = leerBackups(t, rutaDB)
	if len(b) != 2 || b[0].Estado != "FALLIDO" || b[1].Estado != "CREADO" {
		t.Fatalf("backups después del segundo Z = %+v; quiero FALLIDO y CREADO", b)
	}

	// 6. Caso negativo: un Z que ya tiene su fila no cambia al arrancar.
	e = arrancar(t, env)
	esperarOutboxDrenado(t, dir)
	apagar(t, e)
	if despues := leerBackups(t, rutaDB); len(despues) != 2 || despues[0] != b[0] || despues[1] != b[1] {
		t.Errorf("backups después de arrancar con ambos Z registrados = %+v; quiero los mismos %+v", despues, b)
	}
}
