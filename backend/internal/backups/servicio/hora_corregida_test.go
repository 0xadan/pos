// RF-25 RN-07 RNF-15 (FIX-20261229-simulacion-3, M7): la copia que quedó esperando una fecha falsa sube al corregir la hora.
package servicio_test

import (
	"testing"
	"time"
)

func TestHoraCorregida_LaCopiaSube(t *testing.T) {
	e := nuevoEntorno(t)
	e.conectar()
	e.reloj.Avanzar(720 * time.Hour)
	e.drv.SinRed(true)
	id, _ := e.registrar(7)
	e.procesar()
	e.reloj.Avanzar(-720 * time.Hour)
	e.drv.SinRed(false)
	if !e.procesar() {
		t.Fatal("la copia quedó esperando la fecha falsa")
	}
	if s := e.subida(id); s.estado != "SUBIDO" {
		t.Fatalf("subida = %+v; quiero SUBIDO", s)
	}
}

// Una subida que quedó cortada con la hora adelantada también se retoma sin reiniciar.
func TestHoraCorregida_SubidaCortadaSeRetoma(t *testing.T) {
	e := nuevoEntorno(t)
	e.conectar()
	id, _ := e.registrar(7)
	e.exec(`UPDATE backup_subida SET estado = 'SUBIENDO', ultimo_intento_en = '2027-06-01T12:00:00.000Z' WHERE backup_id = ?`, id)
	if !e.procesar() || e.subida(id).estado != "SUBIDO" {
		t.Fatalf("subida = %+v; quiero SUBIDO", e.subida(id))
	}
}

// Un Retry-After de una hora es la espera más larga: no se confunde con una hora corregida.
func TestHoraCorregida_EsperaDeUnaHoraSeRespeta(t *testing.T) {
	e := nuevoEntorno(t)
	e.conectar()
	id, _ := e.registrar(7)
	e.exec(`UPDATE backup_subida SET proximo_intento = strftime('%Y-%m-%dT%H:%M:%fZ', ?, '+1 hour') WHERE backup_id = ?`,
		e.ahora().Format("2006-01-02T15:04:05.000Z"), id)
	if e.procesar() {
		t.Error("no respetó la espera de una hora")
	}
}
