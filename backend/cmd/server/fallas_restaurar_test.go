// T-PC6-11 (pruebas de fallas, RNF-11, RN-07, CP-19, CP-44, ADR 0063): el backup del Cierre Z real se restaura en
// una carpeta limpia (sin base ni clave) y los totales coinciden con los del original; el servidor arranca sobre lo
// restaurado, drena su outbox y sigue cumpliendo las invariantes.
package main

import (
	"encoding/json"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// cerrarZPorAPI hace la previa y el Z con lo contado igual a lo esperado.
func cerrarZPorAPI(t *testing.T, l llamador) {
	t.Helper()
	var previa struct {
		Esperado int64 `json:"esperado_efectivo_centavos"`
	}
	if err := json.Unmarshal(l.debe(t, http.StatusOK, "POST", "/api/caja/turno/cierre-z/previa", map[string]any{"contado_efectivo_centavos": 0}), &previa); err != nil {
		t.Fatal(err)
	}
	l.debe(t, http.StatusOK, "POST", "/api/caja/turno/cierre-z", map[string]any{
		"contado_efectivo_centavos": previa.Esperado, "esperado_visto_centavos": previa.Esperado,
	})
}

// RNF-11 RN-07 CP-19 CP-44 @PC-6.
func TestFallas_RestaurarCierreZEnCarpetaLimpia(t *testing.T) {
	const frase = "CENTINELA fallas del molino"
	env, dir := envMigrada(t)
	fijarPINPrevio(t, env)
	dirBackups := crearDirBackups(t, dir)
	rutaOrig := filepath.Join(dir, "pos.db")
	e := arrancar(t, env)
	defer apagar(t, e)
	l := nuevoLlamador(e.addr, sembrarSesion(t, dir))

	// Escenario: CUIT, PV y certificado de prueba; efectivo, fiado, QR manual con factura, cobro de cuenta y devolución.
	cuenta := prepararCuentaFiscal(t, l)
	cli := crearClienteFallas(t, l, "Cliente Restaurar")
	l.debe(t, http.StatusCreated, "POST", "/api/caja/turno/apertura", json.RawMessage(aperturaCuerpo))
	for i, precio := range []int64{113_000, 495_000, 600_000} {
		sembrarNormalPorAPI(t, l.cliente(t), []string{"Aceite R", "Jamón R", "Queso R"}[i], precio, codigoProducto(700+i), 1, nil)
	}
	vender := func(i int, precio int64, asignarCliente bool, pagos []map[string]any) ticketResp {
		t.Helper()
		l.debe(t, http.StatusOK, "POST", "/api/caja/ticket/escanear", map[string]any{"codigo": codigoProducto(700 + i), "origen": "lector", "multiplicador": 1})
		if asignarCliente {
			l.debe(t, http.StatusOK, "POST", "/api/caja/ticket/cliente", map[string]any{"cliente_id": cli})
		}
		var tk ticketResp
		if err := json.Unmarshal(l.debe(t, http.StatusOK, "GET", "/api/caja/ticket", nil), &tk); err != nil || tk.Venta == nil {
			t.Fatalf("ticket = %v", err)
		}
		l.debe(t, http.StatusOK, "POST", "/api/caja/ticket/cobrar", map[string]any{"pagos": pagos})
		return tk
	}
	ventaEfectivo := vender(0, 113_000, false, []map[string]any{{"medio": "EFECTIVO", "monto_centavos": 113_000, "efectivo_recibido_centavos": 113_000}})
	vender(1, 495_000, true, []map[string]any{{"medio": "FIADO", "monto_centavos": 495_000}})
	vender(2, 600_000, false, []map[string]any{
		{"medio": "EFECTIVO", "monto_centavos": 100_000, "efectivo_recibido_centavos": 100_000},
		{"medio": "QR", "monto_centavos": 500_000, "cuenta_cobro_id": cuenta},
	})
	l.debe(t, http.StatusCreated, "POST", "/api/clientes/"+itoa(cli)+"/pagos", map[string]any{"clave_solicitud": "k-restaurar", "monto_centavos": 200_000, "efectivo_recibido_centavos": 200_000, "nota": "cobro de cuenta"})
	l.debe(t, http.StatusCreated, "POST", "/api/ventas/"+itoa(ventaEfectivo.Venta.ID)+"/devoluciones", map[string]any{
		"clave_solicitud": "k-dev-restaurar", "motivo": "Producto vencido", "total": false, "pin": pinBueno,
		"items": []map[string]any{{"item_id": ventaEfectivo.Venta.Items[0].ID, "cantidad_milesimas": 1000}},
	})

	// Frase cargada (ADR 0063), outbox vacío y Cierre Z: el backup del Z sale sin pedirla.
	l.debe(t, http.StatusNoContent, "POST", "/api/backups/frase", map[string]any{"pin": pinBueno, "frase": frase, "confirmacion": frase})
	esperarOutboxDrenado(t, dir)
	cerrarZPorAPI(t, l)
	var paquete string
	esperarConTope(t, 15*time.Second, "existe el .posbkp del Cierre Z", func() bool {
		if p := archivosBackup(t, dirBackups); len(p) == 1 {
			paquete = p[0]
			return true
		}
		return false
	})

	// Restaurar en una carpeta vacía, sin base ni clave.
	dirNueva := t.TempDir()
	envNueva := map[string]string{
		"POS_DIR_DATOS": dirNueva, "POS_DIR_CONFIG": filepath.Join(dirNueva, "config"),
		"POS_DIR_SECRETOS": filepath.Join(dirNueva, "secretos"), "POS_DIR_BACKUPS": filepath.Join(dirNueva, "backups"),
		"POS_DIRECCION": "127.0.0.1:0", "POS_LOG_FORMATO": "json",
	}
	for _, d := range []string{envNueva["POS_DIR_CONFIG"], envNueva["POS_DIR_SECRETOS"], envNueva["POS_DIR_BACKUPS"]} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	var out, errOut bufferSeguro
	if err := runRestaurarBackup(t.Context(), entorno(envNueva), nuevoLectorFalso(frase), []string{paquete}, &out, &errOut); err != nil {
		t.Fatalf("restaurar = %v\n%s", err, errOut.String())
	}
	verificarSinSecretosEnSalida(t, "salida de restaurar", out.String()+errOut.String(), frase, pinBueno)

	// Totales: ventas, pagos, comprobantes y saldo de CC iguales; outbox por tipo y cantidad y auditoría solo con
	// id ≤ máximo del restaurado (el original sigue procesando después del VACUUM INTO).
	rutaRest := filepath.Join(dirNueva, "pos.db")
	rest := totalesBase(t, rutaRest)
	orig := totalesBaseHasta(t, rutaOrig, rest.MaxOutbox, rest.MaxAud)
	exigirSinDiferencias(t, "totales del restaurado vs el original", orig.diferenciasDinero(rest))
	exigirSinDiferencias(t, "outbox del restaurado vs el original (por tipo y cantidad, id ≤ máx)", orig.diferenciasOutbox(rest))
	// RN-21: restaurar deja exactamente una fila RESTAURAR_BACKUP en la base restaurada; el resto de la auditoría
	// es la del original hasta el corte del backup.
	todoRest := totalesBaseHasta(t, rutaRest, rest.MaxOutbox, math.MaxInt64)
	if n := todoRest.Auditoria["RESTAURAR_BACKUP"] - orig.Auditoria["RESTAURAR_BACKUP"]; n != 1 {
		t.Errorf("RESTAURAR_BACKUP en el restaurado: %d de más, se esperaba 1", n)
	}
	audRest := totalesBaseHasta(t, rutaRest, rest.MaxOutbox, rest.MaxAud)
	exigirSinDiferencias(t, "auditoría del restaurado vs el original (id ≤ máx)", orig.diferenciasAuditoria(audRest))
	if rest.Ventas["Confirmada"][0] == 0 && rest.Ventas["DevueltaParcial"][0] == 0 {
		t.Fatalf("la base restaurada no trae ventas: %+v", rest.Ventas)
	}

	// Arrancar sobre lo restaurado, drenar, invariantes y totales otra vez.
	e2 := arrancar(t, envNueva)
	defer apagar(t, e2)
	if resp, err := http.Get("http://" + e2.addr + "/salud"); err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /salud sobre lo restaurado = %v %v", resp, err)
	}
	// RN-07: el VACUUM INTO del Z es anterior a su fila de backup; arrancar sobre lo restaurado no es un corte entre el
	// Z y su registro: ni fila FALLIDO nueva ni aviso BACKUP_NO_CREADO.
	if n := contarSQL(t, abrirPlano(t, rutaRest), "SELECT count(*) FROM backup WHERE estado = 'FALLIDO'"); n != 0 {
		t.Errorf("el arranque sobre lo restaurado anotó %d backup(s) FALLIDO", n)
	}
	if avisoBackupNoCreado(t, nuevoLlamador(e2.addr, sembrarSesion(t, dirNueva))) {
		t.Error("el arranque sobre lo restaurado dejó el aviso BACKUP_NO_CREADO")
	}
	esperarOutboxDrenado(t, dirNueva)
	esperarOutboxDrenado(t, dir)
	verificarInvariantes(t, rutaRest, invDrenado)
	rest2 := totalesBase(t, rutaRest)
	orig2 := totalesBase(t, rutaOrig)
	exigirSinDiferencias(t, "totales finales", orig2.diferenciasDinero(rest2))
	// Cada arranque pide una exportación de PLU a la balanza (conectarBalanza): ese evento es del arranque, no de lo
	// restaurado, y el servidor restaurado arrancó una vez más que el original.
	delete(orig2.Outbox, "PLUBalanzaExportacionPedida")
	delete(rest2.Outbox, "PLUBalanzaExportacionPedida")
	exigirSinDiferencias(t, "outbox final (por tipo y cantidad)", orig2.diferenciasOutbox(rest2))
}
