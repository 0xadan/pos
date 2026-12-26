package diagnostico_test

import (
	"strings"
	"testing"
	"time"

	d "pos/backend/internal/shared/diagnostico"
	"pos/backend/internal/shared/diagnostico/adaptadores/falso"
)

// RNF-05 (ADR 0092): la tabla de la pantalla sale de chequeos de solo lectura y del estado ya conocido.
func TestPantalla(t *testing.T) {
	ahora := time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC)
	rutas := d.Rutas{Datos: datos, Config: cfg, Backups: backups, Secretos: secretos, Impresora: "falso"}
	s := falso.Nuevo()
	s.Comando(cmdReloj, "NTPSynchronized=yes\nTimezone=America/Argentina/Buenos_Aires\n", nil)
	s.Archivo("/proc/net/route", "Iface Destination Gateway Flags\neth0 00000000 0101A8C0 0003\n", 0, 0, 0o444)

	filas := func(rutas d.Rutas, e d.EstadoServidor) map[string]d.Renglon {
		m := map[string]d.Renglon{}
		for _, r := range d.Pantalla(ctx, d.ParametrosPantalla{Sis: s, Rutas: rutas, Version: "1.6.0", Ahora: ahora, Estado: e}) {
			m[r.Que] = r
			if d.NombreRenglon(r.Que) == "" || r.Detalle == "" {
				t.Errorf("renglón sin rótulo o sin detalle: %+v", r)
			}
		}
		return m
	}
	quiero := func(m map[string]d.Renglon, que, estado, texto string) {
		t.Helper()
		if r := m[que]; r.Estado != estado || !strings.Contains(r.Detalle, texto) {
			t.Errorf("%s = %+v; quiero %s con %q", que, r, estado, texto)
		}
	}

	bien := filas(rutas, d.EstadoServidor{
		MercadoPago: &d.EstadoMP{Cuentas: 2},
		ARCA:        &d.EstadoARCA{Modo: "produccion", Certificados: 1, PrimerVencimiento: ahora.AddDate(1, 0, 0)},
		Drive:       d.DriveConectado,
	})
	if len(bien) != 11 {
		t.Errorf("renglones = %d, quiero 11 (sin los de instalación con la impresora simulada)", len(bien))
	}
	quiero(bien, "impresora", "AVISO", "Simulada")
	quiero(bien, "internet", "OK", "Conectado")
	quiero(bien, "mercado_pago", "OK", "2 cuentas")
	quiero(bien, "arca", "OK", "Producción")
	quiero(bien, "drive", "OK", "Conectado")
	quiero(bien, "reloj", "OK", "En hora")
	quiero(bien, "version", "OK", "1.6.0")
	// Respuestas cortas (lienzo H-Diagnostico): sin rutas ni nombres de archivo.
	for que, r := range bien {
		if len([]rune(r.Detalle)) > 40 || strings.Contains(r.Detalle, "/etc") || strings.Contains(r.Detalle, ".posbkp") {
			t.Errorf("%s: respuesta larga o técnica: %q", que, r.Detalle)
		}
	}

	sinNada := filas(rutas, d.EstadoServidor{})
	for _, que := range []string{"mercado_pago", "arca", "drive"} {
		quiero(sinNada, que, "AVISO", "No se pudo revisar")
	}

	mal := filas(rutas, d.EstadoServidor{
		MercadoPago: &d.EstadoMP{Cuentas: 1, ParaRevisar: 1},
		ARCA:        &d.EstadoARCA{Modo: "homologacion", Certificados: 1, PrimerVencimiento: ahora.Add(-time.Hour)},
		Drive:       d.DriveReautorizar,
	})
	quiero(mal, "mercado_pago", "AVISO", "1 cuenta para revisar")
	quiero(mal, "arca", "FALLA", "vencido")
	quiero(mal, "drive", "FALLA", "Volver a conectar")

	// Auditoría M174: en modo prueba, con todo lo demás bien, avisa igual que las facturas no valen.
	prueba := filas(rutas, d.EstadoServidor{
		ARCA: &d.EstadoARCA{Modo: "homologacion", Certificados: 1, PrimerVencimiento: ahora.AddDate(1, 0, 0)},
	})
	quiero(prueba, "arca", "AVISO", "Modo prueba · las facturas no valen")

	// Con una impresora real que no está: fallan impresora y cajón, y aparece lo de la instalación.
	rutas.Impresora = "/dev/impresora-prueba"
	real := filas(rutas, d.EstadoServidor{})
	quiero(real, "impresora", "FALLA", "No responde")
	quiero(real, "cajon", "FALLA", "no abre")
	quiero(real, "udev", "FALLA", "Falta la regla")
}
