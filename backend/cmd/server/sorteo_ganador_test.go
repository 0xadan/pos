// T-NUE-161 (tanda 2a): elegir al ganador (azar inyectado, una sola vez, SHA-256), elegir otro y marcar el premio
// retirado. RN-32, RN-21, RF-51, CP-141, CP-142. Contrato de la API en sorteo_ayudas_test.go.
package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

var soElDia = time.Date(2027, 1, 6, 15, 0, 0, 0, time.UTC) // 06/01 a las 12:00 de Buenos Aires

// soHuella es el SHA-256 de los números en orden, uno por renglón.
func soHuella(nums ...int) string {
	s := make([]string, len(nums))
	for i, n := range nums {
		s[i] = fmt.Sprint(n)
	}
	h := sha256.Sum256([]byte(strings.Join(s, "\n")))
	return hex.EncodeToString(h[:])
}

// conNumeros arma el sorteo fijo con n cupones gratis y deja el reloj el día del sorteo.
func conNumeros(t *testing.T, n int) (cajaSorteo, int64) {
	t.Helper()
	c := arrancarSorteo(t, soFecha, nil, "")
	id := c.fijo()
	for i := 1; i <= n; i++ {
		c.gratisOK(id, fmt.Sprintf("g%d", i))
	}
	c.irA(soElDia)
	return c, id
}

// CP-141 RN-32: desde el día del sorteo, con PIN siempre, y un solo ganador aunque se repita el pedido.
func TestSorteo_UnSoloGanador_CP141(t *testing.T) {
	c, id := conNumeros(t, 5)
	c.azar.fijar(3)
	c.irA(time.Date(2027, 1, 6, 2, 59, 0, 0, time.UTC)) // 05/01 23:59
	s, b := c.elegir(id, map[string]any{"clave_solicitud": "w1", "pin": pinBueno})
	soQuiere(t, "antes del día", s, b, http.StatusConflict, "todavia_no", "Se elige desde el 06/01.")
	c.irA(soElDia)

	// El Dueño ya verificado no alcanza: el PIN va siempre.
	dueno := consultar(t, c.dir, "SELECT min(id) FROM usuario WHERE rol = 'DUENO'")
	if s, b := c.post("/api/operador", map[string]any{"usuario_id": dueno, "pin": pinBueno}); s != http.StatusOK {
		t.Fatalf("verificar al Dueño = %d %s", s, b)
	}
	s, b = c.elegir(id, map[string]any{"clave_solicitud": "w1"})
	soQuiere(t, "sin PIN", s, b, http.StatusConflict, "pin_requerido", "")
	s, b = c.elegir(id, map[string]any{"clave_solicitud": "w1", "pin": pinMalo})
	soQuiere(t, "PIN malo", s, b, http.StatusForbidden, "pin_incorrecto", "")
	if n := consultar(t, c.dir, "SELECT count(*) FROM sorteo_resultado"); n != 0 || len(c.azar.pedidos()) != 0 {
		t.Fatalf("se sorteó sin PIN: %d resultados, azar %v", n, c.azar.pedidos())
	}

	r := c.ganador(id, "w1", 0)
	if r.Numero != 4 || r.RetiraHasta != "2027-01-13" || !slices.Equal(c.azar.pedidos(), []int{5}) {
		t.Fatalf("ganador = %+v, azar %v; quiero el 4 de 5, hasta el 13/01", r, c.azar.pedidos())
	}
	c.azar.fijar(0)
	if otra := c.ganador(id, "w1", 0); otra.ID != r.ID || otra.Numero != 4 {
		t.Errorf("la misma clave dio %+v", otra)
	}
	s, b = c.elegir(id, map[string]any{"clave_solicitud": "w2", "pin": pinBueno})
	soQuiere(t, "otra clave", s, b, http.StatusConflict, "ya_hay_ganador", "Ya hay un ganador: el 0004.")
	if n := consultar(t, c.dir, "SELECT count(*) FROM sorteo_resultado"); n != 1 || len(c.azar.pedidos()) != 1 {
		t.Errorf("resultados %d, azar %v", n, c.azar.pedidos())
	}
	if n := consultar(t, c.dir, `SELECT count(*) FROM sorteo_resultado WHERE orden = 1 AND en_juego = 5 AND gratis = 5
		AND anulados = 0 AND indice = 3 AND lista_sha256 = ? AND autorizado_por IS NOT NULL`, soHuella(1, 2, 3, 4, 5)); n != 1 {
		t.Error("no quedó guardado con qué se sorteó")
	}
	if n := c.auditadas("SORTEO_GANADOR"); n != 1 {
		t.Errorf("SORTEO_GANADOR = %d", n)
	}
	d := c.detalle(id)
	if d.Situacion != "SORTEADO" || d.Resultado == nil || d.Resultado.Numero != 4 || d.OtroDesde == nil || *d.OtroDesde != "2027-01-14" {
		t.Errorf("ficha = %+v", d)
	}
}

// CP-141: dos pedidos a la vez guardan una sola fila.
func TestSorteo_GanadorALaVez(t *testing.T) {
	c, id := conNumeros(t, 3)
	var wg sync.WaitGroup
	estados := make([]int, 2)
	for i := range estados {
		wg.Add(1)
		go func() {
			defer wg.Done()
			estados[i], _ = c.elegir(id, map[string]any{"clave_solicitud": fmt.Sprintf("p%d", i), "pin": pinBueno})
		}()
	}
	wg.Wait()
	slices.Sort(estados)
	if (estados[0] != http.StatusOK && estados[0] != http.StatusCreated) || estados[1] != http.StatusConflict {
		t.Errorf("estados = %v; quiero uno bien y un 409", estados)
	}
	if n := consultar(t, c.dir, "SELECT count(*) FROM sorteo_resultado"); n != 1 {
		t.Errorf("resultados = %d", n)
	}
}

// RN-32: sin números válidos no se sortea.
func TestSorteo_SinNumeros(t *testing.T) {
	c, id := conNumeros(t, 0)
	s, b := c.elegir(id, map[string]any{"clave_solicitud": "w", "pin": pinBueno})
	soQuiere(t, "sin números", s, b, http.StatusConflict, "sin_numeros", "No hay números para sortear.")
}

// CP-142 RN-32: vencido el plazo se elige otro, sin el anterior; el primero queda registrado.
func TestSorteo_ElegirOtro_CP142(t *testing.T) {
	c, id := conNumeros(t, 3)
	primero := c.ganador(id, "w1", 0) // índice 0: el 1
	c.irA(time.Date(2027, 1, 14, 2, 59, 0, 0, time.UTC))
	s, b := c.elegir(id, map[string]any{"clave_solicitud": "w2", "pin": pinBueno, "reemplaza_a": primero.ID})
	soQuiere(t, "el último día del plazo", s, b, http.StatusConflict, "ya_hay_ganador", "")
	c.irA(time.Date(2027, 1, 14, 15, 0, 0, 0, time.UTC))
	s, b = c.elegir(id, map[string]any{"clave_solicitud": "w2", "pin": pinBueno})
	soQuiere(t, "sin decir a quién reemplaza", s, b, http.StatusConflict, "ya_hay_ganador", "")
	segundo := c.ganador(id, "w2", primero.ID)
	if segundo.Numero != 2 || segundo.RetiraHasta != "2027-01-21" || !slices.Equal(c.azar.pedidos(), []int{3, 2}) {
		t.Fatalf("segundo = %+v, azar %v; quiero el 2 entre 2, hasta el 21/01", segundo, c.azar.pedidos())
	}
	if n := consultar(t, c.dir, "SELECT count(*) FROM sorteo_resultado WHERE orden = 2 AND en_juego = 2 AND lista_sha256 = ?",
		soHuella(2, 3)); n != 1 {
		t.Error("la lista del segundo no excluyó al anterior")
	}
	s, b = c.elegir(id, map[string]any{"clave_solicitud": "w3", "pin": pinBueno, "reemplaza_a": primero.ID})
	soQuiere(t, "reemplaza a uno viejo", s, b, http.StatusConflict, "ya_hay_ganador", "")
	d := c.detalle(id)
	if d.Resultado == nil || d.Resultado.ID != segundo.ID || len(d.Anteriores) != 1 || d.Anteriores[0].Numero != 1 ||
		d.Anteriores[0].Motivo != "NO_RETIRADO" || d.OtroDesde == nil || *d.OtroDesde != "2027-01-22" {
		t.Errorf("ficha = %+v", d)
	}
	s, b = c.post(fmt.Sprintf("/api/sorteos/%d/retiro", id), map[string]any{"clave_solicitud": "r", "resultado_id": primero.ID})
	if s != http.StatusConflict {
		t.Errorf("retirar con el ganador reemplazado = %d %s", s, b)
	}
	if n := consultar(t, c.dir, "SELECT count(*) FROM sorteo_retiro"); n != 0 {
		t.Errorf("retiros = %d", n)
	}
}

// RN-32 RF-51: el retiro es del Dueño, sin PIN; los productos salen como consumo interno, una sola vez y al costo de
// ese momento, aunque estén inactivos y sin stock, también con el plazo vencido si no se eligió otro.
func TestSorteo_Retiro(t *testing.T) {
	c, id := conNumeros(t, 2)
	premio := consultar(t, c.dir, "SELECT producto_id FROM sorteo_premio WHERE sorteo_id = ?", id)
	r := c.ganador(id, "w1", 0)
	ejecutar(t, c.dir, "UPDATE producto SET costo_centavos = 1300000, activo = 0, deleted_at = updated_at WHERE id = ?", premio)
	c.irA(time.Date(2027, 1, 20, 15, 0, 0, 0, time.UTC))
	ruta := fmt.Sprintf("/api/sorteos/%d/retiro", id)
	for _, clave := range []string{"r1", "r1"} {
		s, b := c.post(ruta, map[string]any{"clave_solicitud": clave, "resultado_id": r.ID})
		soOK(t, "retiro", s, b, nil)
	}
	s, b := c.post(ruta, map[string]any{"clave_solicitud": "r2", "resultado_id": r.ID})
	soQuiere(t, "retirar de nuevo", s, b, http.StatusConflict, "ya_retirado", "El premio ya se retiró.")
	var filas []struct{ Producto, Cantidad, Costo int64 }
	crudo := texto(t, c.dir, `SELECT json_group_array(json_object('Producto', producto_id, 'Cantidad', cantidad_milesimas,
		'Costo', costo_unitario_centavos)) FROM merma_consumo WHERE tipo = 'CONSUMO_INTERNO' AND motivo = 'Premio de sorteo'`)
	if err := json.Unmarshal([]byte(crudo), &filas); err != nil || len(filas) != 1 ||
		filas[0].Producto != int64(premio) || filas[0].Cantidad != 2000 || filas[0].Costo != 1_300_000 {
		t.Errorf("consumo = %s", crudo)
	}
	if n := c.auditadas("SORTEO_PREMIO_RETIRADO"); n != 1 {
		t.Errorf("SORTEO_PREMIO_RETIRADO = %d", n)
	}
	d := c.detalle(id)
	if d.Situacion != "RETIRADO" || d.Retiro == nil {
		t.Errorf("ficha = %+v", d)
	}
	s, b = c.elegir(id, map[string]any{"clave_solicitud": "w2", "pin": pinBueno, "reemplaza_a": r.ID})
	if s != http.StatusConflict {
		t.Errorf("elegir otro con el premio retirado = %d %s", s, b)
	}
}
