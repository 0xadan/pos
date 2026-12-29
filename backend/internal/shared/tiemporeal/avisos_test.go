// T-AND1-01 tanda 1: qué aviso recibe quién (RF-23, H5). La caja y el visor
// reciben lo mismo que hoy, byte por byte y en orden; el celular, nada de lo publicado.
//
// Contrato:
//
//	type Conexion struct{ Dispositivo int64; Tipo string; Rol func() string } // Rol puede ser nil
//	(*Difusor) RegistrarConexion(c Conexion, cerrar func()) (<-chan []byte, func(), error)
//	Registrar(id, cerrar) sigue igual (equivale a Tipo "CAJA").
package tiemporeal_test

import (
	"fmt"
	"testing"

	"pos/backend/internal/shared/tiemporeal"
)

// avisosPublicados son los tipos que hoy se publican (docs/sistema/generado/eventos.md) y uno sin decidir.
var avisosPublicados = []string{
	"cobro_cc_cambio", "cobro_point_cuotas", "cobro_qr", "cobro_qr_pagado", "cobro_qr_sin_venta", "cobro_visor",
	"cobros_recibidos_estado", "cobros_recibidos_nuevos", "configuracion_cambiada", "esperas_cuenta_cambio",
	"impresora", "ticket_visor", "venta_visor", "dispositivos_cambio", "aviso_inventado",
}

func rol(r string) func() string { return func() string { return r } }

func registrarAviso(t *testing.T, d *tiemporeal.Difusor, c tiemporeal.Conexion, cortada *bool) <-chan []byte {
	t.Helper()
	cola, _, err := d.RegistrarConexion(c, func() { *cortada = true })
	if err != nil {
		t.Fatal(err)
	}
	return cola
}

// H5: caja (Dueño o Cajero) y visor igual que hoy; PWA (sin operador, Cajero o Dueño), nada.
func TestAvisos_QuienRecibeQue(t *testing.T) {
	for _, tipo := range avisosPublicados {
		t.Run(tipo, func(t *testing.T) {
			d := tiemporeal.NuevoDifusor()
			deHoy, _, err := d.Registrar(1, nil)
			if err != nil {
				t.Fatal(err)
			}
			var cortada bool
			todas := map[string]<-chan []byte{
				"caja Dueño":   registrarAviso(t, d, tiemporeal.Conexion{Dispositivo: 1, Tipo: "CAJA", Rol: rol("DUENO")}, &cortada),
				"caja Cajero":  registrarAviso(t, d, tiemporeal.Conexion{Dispositivo: 1, Tipo: "CAJA", Rol: rol("CAJERO")}, &cortada),
				"caja sin rol": registrarAviso(t, d, tiemporeal.Conexion{Dispositivo: 1, Tipo: "CAJA"}, &cortada),
				"visor":        registrarAviso(t, d, tiemporeal.Conexion{Dispositivo: 2, Tipo: "VISOR"}, &cortada),
			}
			celulares := []<-chan []byte{
				registrarAviso(t, d, tiemporeal.Conexion{Dispositivo: 3, Tipo: "PWA", Rol: rol("")}, &cortada),
				registrarAviso(t, d, tiemporeal.Conexion{Dispositivo: 4, Tipo: "PWA", Rol: rol("CAJERO")}, &cortada),
				registrarAviso(t, d, tiemporeal.Conexion{Dispositivo: 5, Tipo: "PWA", Rol: rol("DUENO")}, &cortada),
				registrarAviso(t, d, tiemporeal.Conexion{Dispositivo: 6, Tipo: "PWA"}, &cortada),
			}
			for i := 1; i <= 2; i++ {
				if err := d.Publicar(tipo, map[string]int{"n": i}); err != nil {
					t.Fatal(err)
				}
			}
			todas["Registrar"] = deHoy
			for nombre, cola := range todas {
				for i := 1; i <= 2; i++ {
					quiero := fmt.Sprintf(`{"tipo":%q,"datos":{"n":%d}}`, tipo, i)
					select {
					case b := <-cola:
						if string(b) != quiero {
							t.Errorf("%s: %s; quiero %s", nombre, b, quiero)
						}
					default:
						t.Errorf("%s: no recibió el mensaje %d", nombre, i)
					}
				}
			}
			for i, cola := range celulares {
				if len(cola) != 0 {
					t.Errorf("celular %d recibió %d avisos", i, len(cola))
				}
			}
			if cortada {
				t.Error("se cortó una conexión")
			}
		})
	}
}

// H5: lo que no va al celular no le llena la cola (no lo desconecta), y CerrarDispositivo lo sigue cortando.
func TestAvisos_CelularNoSeLlenaYSeCorta(t *testing.T) {
	d := tiemporeal.NuevoDifusor()
	var cortada bool
	registrarAviso(t, d, tiemporeal.Conexion{Dispositivo: 3, Tipo: "PWA"}, &cortada)
	for range 3 * tiemporeal.TamanoCola {
		if err := d.Publicar("ticket_visor", nil); err != nil {
			t.Fatal(err)
		}
	}
	if cortada || d.Cantidad() != 1 {
		t.Fatalf("cortada %v, conexiones %d", cortada, d.Cantidad())
	}
	d.CerrarDispositivo(3)
	if !cortada || d.Cantidad() != 0 {
		t.Errorf("tras CerrarDispositivo: cortada %v, conexiones %d", cortada, d.Cantidad())
	}
}
