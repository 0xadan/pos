// RF-75 RF-58 CP-19 CP-09 @PC-4 HU-19 "Aviso de backup fallido" y "Resumen diario por WhatsApp"
// (T-PC4-04, tanda dominio): reglas puras de los avisos de salud y del texto del resumen.
//
// Contrato que asumen estas pruebas (backend/internal/contabilidad/dominio/salud.go; el plan
// solo nombra Aviso, ConfigSalud y las funciones puras, las firmas son las de este archivo):
//
//	const NivelAdvertencia, NivelGrave = "advertencia", "grave"
//	const CodigoBackupNoSubido, CodigoBackupNoCreado, CodigoDiscoCasiLleno,
//	      CodigoCertificadoPorVencer, CodigoCertificadoVencido, CodigoPendienteCAE string
//	type Aviso struct { Codigo, Nivel, Texto string; Datos map[string]any }
//	type EstadoBackup struct {
//		TurnoID      int64
//		Estado       string // CREADO | FALLIDO | SIN_FRASE
//		EstadoSubida string // PENDIENTE | SUBIENDO | SUBIDO | ERROR; vacío = sin cola
//		Intentos     int
//		Reautorizar  bool // conexión Drive en REAUTORIZAR
//	}
//	func AvisoBackup(b *EstadoBackup) *Aviso            // nil = sin aviso (o sin backups)
//	func EstadoBackupResumen(b *EstadoBackup) string    // SUBIDO|PENDIENTE|NO_SUBIDO|LOCAL|NO_CREADO|SIN_FRASE|SIN_DATO
//	func AvisoDisco(libre, total uint64, minPB int) *Aviso
//	func AvisoCertificado(cuit, razon string, vence, ahora time.Time) *Aviso // vence cero = nil
//	func AvisoPendienteCAE(cantidad int) *Aviso
//	type ConfigSalud struct{ DiscoLibreMinPB int }
//	func ParsearConfigSalud(datos []byte) (ConfigSalud, error) // nil/vacío = defecto 1000
//	type TopeCUIT struct { CUIT, RazonSocial string; PorcentajePB *int }
//	type DatosResumen struct {
//		Cierre             time.Time
//		VentasPorMedio     []VentasMedio
//		DiferenciaCentavos dinero.Centavos
//		Topes              []TopeCUIT
//		TextoBackup        string
//	}
//	func TextoResumen(d DatosResumen) string
//	func EnlaceWhatsApp(texto string) string
//	func PorcentajeTexto(pb int) string // 8050 → "80,5 %" (1 decimal truncado)
package dominio_test

import (
	"net/url"
	"strings"
	"testing"
	"time"

	"pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/shared/dinero"
)

// RF-75 CP-19 @PC-4 HU-19 "Aviso de backup fallido": tabla de la decisión 3 del plan.
func TestAvisoBackup(t *testing.T) {
	casos := []struct {
		nombre string
		b      *dominio.EstadoBackup
		codigo string // "" = sin aviso
		nivel  string
		estado string // backup.estado del resumen
	}{
		{"sin backups", nil, "", "", "SIN_DATO"},
		{"FALLIDO", &dominio.EstadoBackup{TurnoID: 7, Estado: "FALLIDO"}, dominio.CodigoBackupNoCreado, dominio.NivelGrave, "NO_CREADO"},
		{"SIN_FRASE", &dominio.EstadoBackup{TurnoID: 7, Estado: "SIN_FRASE"}, dominio.CodigoBackupNoCreado, dominio.NivelGrave, "SIN_FRASE"},
		{"subida ERROR", &dominio.EstadoBackup{TurnoID: 7, Estado: "CREADO", EstadoSubida: "ERROR", Intentos: 5}, dominio.CodigoBackupNoSubido, dominio.NivelAdvertencia, "NO_SUBIDO"},
		{"PENDIENTE con 0 intentos", &dominio.EstadoBackup{TurnoID: 7, Estado: "CREADO", EstadoSubida: "PENDIENTE"}, "", "", "PENDIENTE"},
		{"PENDIENTE con 1 intento", &dominio.EstadoBackup{TurnoID: 7, Estado: "CREADO", EstadoSubida: "PENDIENTE", Intentos: 1}, dominio.CodigoBackupNoSubido, dominio.NivelAdvertencia, "NO_SUBIDO"},
		{"PENDIENTE con REAUTORIZAR", &dominio.EstadoBackup{TurnoID: 7, Estado: "CREADO", EstadoSubida: "PENDIENTE", Reautorizar: true}, dominio.CodigoBackupNoSubido, dominio.NivelAdvertencia, "NO_SUBIDO"},
		{"SUBIENDO con REAUTORIZAR", &dominio.EstadoBackup{TurnoID: 7, Estado: "CREADO", EstadoSubida: "SUBIENDO", Reautorizar: true}, dominio.CodigoBackupNoSubido, dominio.NivelAdvertencia, "NO_SUBIDO"},
		{"SUBIENDO con conexión bien", &dominio.EstadoBackup{TurnoID: 7, Estado: "CREADO", EstadoSubida: "SUBIENDO"}, "", "", "PENDIENTE"},
		{"SUBIDO", &dominio.EstadoBackup{TurnoID: 7, Estado: "CREADO", EstadoSubida: "SUBIDO", Intentos: 2}, "", "", "SUBIDO"},
		{"SUBIDO aunque REAUTORIZAR", &dominio.EstadoBackup{TurnoID: 7, Estado: "CREADO", EstadoSubida: "SUBIDO", Reautorizar: true}, "", "", "SUBIDO"},
		{"sin cola (Drive sin conectar)", &dominio.EstadoBackup{TurnoID: 7, Estado: "CREADO"}, "", "", "LOCAL"},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			a := dominio.AvisoBackup(c.b)
			if c.codigo == "" {
				if a != nil {
					t.Errorf("AvisoBackup = %+v; quiero sin aviso", *a)
				}
			} else {
				if a == nil || a.Codigo != c.codigo || a.Nivel != c.nivel {
					t.Fatalf("AvisoBackup = %+v; quiero %s/%s", a, c.codigo, c.nivel)
				}
				if a.Datos["turno_id"] != int64(7) {
					t.Errorf("datos.turno_id = %v; quiero 7", a.Datos["turno_id"])
				}
			}
			if got := dominio.EstadoBackupResumen(c.b); got != c.estado {
				t.Errorf("EstadoBackupResumen = %q; quiero %q", got, c.estado)
			}
		})
	}
	t.Run("textos del plan", func(t *testing.T) {
		quiero := map[string]*dominio.EstadoBackup{
			"El último backup no se subió a Drive.":     {TurnoID: 1, Estado: "CREADO", EstadoSubida: "ERROR"},
			"El último backup no se pudo crear.":        {TurnoID: 1, Estado: "FALLIDO"},
			"Falta cargar la contraseña de las copias.": {TurnoID: 1, Estado: "SIN_FRASE"},
		}
		for texto, b := range quiero {
			if a := dominio.AvisoBackup(b); a == nil || a.Texto != texto {
				t.Errorf("AvisoBackup(%s).Texto = %+v; quiero %q", b.Estado, a, texto)
			}
		}
	})
}

// RF-75 hueco 1: libre < umbral avisa; exactamente el umbral no.
func TestAvisoDisco(t *testing.T) {
	const total = 1_000_000_000
	casos := []struct {
		nombre string
		libre  uint64
		total  uint64
		aviso  bool
	}{
		{"umbral exacto 10 %", 100_000_000, total, false},
		{"999 pb", 99_900_000, total, true},
		{"7,5 % libre", 75_000_000, total, true},
		{"casi todo libre", 900_000_000, total, false},
		{"total 0 no avisa ni divide por cero", 0, 0, false},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			a := dominio.AvisoDisco(c.libre, c.total, 1000)
			if !c.aviso {
				if a != nil {
					t.Errorf("AvisoDisco = %+v; quiero sin aviso", *a)
				}
				return
			}
			if a == nil || a.Codigo != dominio.CodigoDiscoCasiLleno || a.Nivel != dominio.NivelAdvertencia {
				t.Fatalf("AvisoDisco = %+v; quiero DISCO_CASI_LLENO/advertencia", a)
			}
		})
	}
	a := dominio.AvisoDisco(75_000_000, total, 1000)
	if a == nil || a.Texto != "Queda poco espacio en el disco (7,5 % libre)." {
		t.Errorf("texto = %+v; quiero «Queda poco espacio en el disco (7,5 %% libre).»", a)
	}
	if a != nil && (a.Datos["libre_pb"] != 750 || a.Datos["libre_bytes"] != uint64(75_000_000) || a.Datos["total_bytes"] != uint64(total)) {
		t.Errorf("datos = %v", a.Datos)
	}
}

// RF-75 hueco 2 (RF-09): 30 días o menos por vencer; vencido grave; sin certificado nada.
func TestAvisoCertificado(t *testing.T) {
	// 2026-12-14 12:00 en Buenos Aires.
	ahora := time.Date(2026, 12, 14, 15, 0, 0, 0, time.UTC)
	dias := func(n int) time.Time { return ahora.AddDate(0, 0, n) }
	casos := []struct {
		nombre string
		vence  time.Time
		codigo string
		nivel  string
	}{
		{"31 días", dias(31), "", ""},
		{"30 días", dias(30), dominio.CodigoCertificadoPorVencer, dominio.NivelAdvertencia},
		{"1 día", dias(1), dominio.CodigoCertificadoPorVencer, dominio.NivelAdvertencia},
		{"vence hoy más tarde (0 días)", ahora.Add(2 * time.Hour), dominio.CodigoCertificadoPorVencer, dominio.NivelAdvertencia},
		{"vencido", ahora.Add(-time.Hour), dominio.CodigoCertificadoVencido, dominio.NivelGrave},
		{"sin certificado", time.Time{}, "", ""},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			a := dominio.AvisoCertificado("20111111112", "Almacén Don Pepe", c.vence, ahora)
			if c.codigo == "" {
				if a != nil {
					t.Errorf("AvisoCertificado = %+v; quiero sin aviso", *a)
				}
				return
			}
			if a == nil || a.Codigo != c.codigo || a.Nivel != c.nivel || a.Datos["cuit"] != "20111111112" {
				t.Fatalf("AvisoCertificado = %+v; quiero %s/%s con cuit", a, c.codigo, c.nivel)
			}
			if !strings.Contains(a.Texto, "Almacén Don Pepe") {
				t.Errorf("texto %q no nombra la razón social", a.Texto)
			}
		})
	}
	if a := dominio.AvisoCertificado("20111111112", "Don Pepe", dias(10), ahora); a == nil ||
		a.Texto != "El certificado de ARCA de Don Pepe vence en 10 días." || a.Datos["dias"] != 10 {
		t.Errorf("por vencer = %+v; quiero «…vence en 10 días» con datos.dias 10", a)
	}
}

// RF-75 hueco 4: sin comprobantes viejos no hay aviso; con N, un aviso con la cantidad.
func TestAvisoPendienteCAE(t *testing.T) {
	if a := dominio.AvisoPendienteCAE(0); a != nil {
		t.Errorf("con 0 = %+v; quiero sin aviso", *a)
	}
	a := dominio.AvisoPendienteCAE(3)
	if a == nil || a.Codigo != dominio.CodigoPendienteCAE || a.Nivel != dominio.NivelAdvertencia ||
		a.Texto != "Hay 3 facturas trabadas hace más de 24 h." || a.Datos["cantidad"] != 3 {
		t.Errorf("con 3 = %+v", a)
	}
}

// RF-75: singular y textos con punto final, sin jerga.
func TestAvisosTextosNuevos(t *testing.T) {
	if a := dominio.AvisoPendienteCAE(1); a == nil || a.Texto != "Hay 1 factura trabada hace más de 24 h." {
		t.Errorf("con 1 = %+v", a)
	}
	if a := dominio.AvisoBackup(&dominio.EstadoBackup{TurnoID: 1, Estado: "SIN_FRASE"}); a == nil ||
		a.Texto != "Falta cargar la contraseña de las copias." || a.Codigo != dominio.CodigoBackupNoCreado {
		t.Errorf("SIN_FRASE = %+v", a)
	}
	ahora := time.Date(2026, 12, 14, 15, 0, 0, 0, time.UTC)
	quiero := map[time.Time]string{
		ahora.Add(-time.Hour):     "El certificado de ARCA de Don Pepe está vencido.",
		ahora.Add(2 * time.Hour):  "El certificado de ARCA de Don Pepe vence hoy.",
		ahora.Add(26 * time.Hour): "El certificado de ARCA de Don Pepe vence en 1 día.",
	}
	for vence, texto := range quiero {
		if a := dominio.AvisoCertificado("20111111112", "Don Pepe", vence, ahora); a == nil || a.Texto != texto {
			t.Errorf("certificado %v = %+v; quiero %q", vence, a, texto)
		}
	}
}

// RF-58: el CUIT del resumen lleva guiones solo con 11 dígitos; otro largo queda tal cual.
func TestTextoResumen_CUITConGuiones(t *testing.T) {
	d := dominio.DatosResumen{Cierre: time.Date(2026, 12, 15, 0, 5, 0, 0, time.UTC),
		Topes: []dominio.TopeCUIT{{CUIT: "123", RazonSocial: "Corto"}, {CUIT: "2730000002X", RazonSocial: "Letra"}}}
	txt := dominio.TextoResumen(d)
	for _, p := range []string{"Corto sin tope cargado", "Letra sin tope cargado"} {
		if !strings.Contains(txt, p) {
			t.Errorf("falta %q:\n%s", p, txt)
		}
	}
}

// RF-75 hueco 1: config/salud.json; sin archivo = 1000; fuera de 1 a 5000 o campo desconocido = error.
func TestConfigSalud(t *testing.T) {
	casos := []struct {
		nombre string
		datos  string
		quiero int
		falla  bool
	}{
		{"sin archivo", "", 1000, false},
		{"válido", `{"disco_libre_min_pb": 1000}`, 1000, false},
		{"mínimo", `{"disco_libre_min_pb": 1}`, 1, false},
		{"máximo", `{"disco_libre_min_pb": 5000}`, 5000, false},
		{"cero", `{"disco_libre_min_pb": 0}`, 0, true},
		{"sobre el máximo", `{"disco_libre_min_pb": 5001}`, 0, true},
		{"campo desconocido", `{"disco_libre_min_pb": 1000, "otro": 1}`, 0, true},
		{"no es JSON", `{`, 0, true},
		{"falta el campo", `{}`, 0, true},
		{"texto", `{"disco_libre_min_pb": "x"}`, 0, true},
		{"decimal", `{"disco_libre_min_pb": 10.5}`, 0, true},
		{"signo más", `{"disco_libre_min_pb": +5}`, 0, true},
		{"con saltos de línea", "{\n  \"disco_libre_min_pb\": 700\n}\n", 700, false},
		{"con los días de los lotes", `{"disco_libre_min_pb": 700, "lotes_dias": 5}`, 700, false},
		{"días de los lotes en 0", `{"disco_libre_min_pb": 700, "lotes_dias": 0}`, 0, true},
		{"días de los lotes sobre 60", `{"disco_libre_min_pb": 700, "lotes_dias": 61}`, 0, true},
		{"solo los días de los lotes", `{"lotes_dias": 5}`, 0, true},
		{"clave repetida", `{"disco_libre_min_pb": 700, "disco_libre_min_pb": 700}`, 0, true},
		{"coma de más", `{"disco_libre_min_pb": 700,}`, 0, true},
		{"dos objetos", `{"disco_libre_min_pb": 700} {}`, 0, true},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			cfg, err := dominio.ParsearConfigSalud([]byte(c.datos))
			if c.falla {
				if err == nil {
					t.Fatalf("ParsearConfigSalud(%q) = %+v; quiero error", c.datos, cfg)
				}
				return
			}
			if err != nil || cfg.DiscoLibreMinPB != c.quiero {
				t.Errorf("ParsearConfigSalud(%q) = %+v, %v; quiero %d", c.datos, cfg, err, c.quiero)
			}
		})
	}
}

// RF-75 (T-NUE-133): los días sin controlar un lote; una copia vieja sin la clave usa 3.
func TestConfigSalud_LotesDias(t *testing.T) {
	for datos, quiero := range map[string]int{"": 3, `{"disco_libre_min_pb": 1000}`: 3, `{"disco_libre_min_pb": 1000, "lotes_dias": 10}`: 10,
		`{"lotes_dias": 1, "disco_libre_min_pb": 1000}`: 1} {
		if cfg, err := dominio.ParsearConfigSalud([]byte(datos)); err != nil || cfg.LotesDias != quiero {
			t.Errorf("ParsearConfigSalud(%q) = %+v, %v; quiero %d días", datos, cfg, err, quiero)
		}
	}
}

// RF-58 CP-09: el 80,5 % sale con 1 decimal truncado.
func TestPorcentajeTexto(t *testing.T) {
	for pb, quiero := range map[int]string{8050: "80,5 %", 8000: "80 %", 8099: "80,9 %", 0: "0 %", 9500: "95 %", 12: "0,1 %"} {
		if got := dominio.PorcentajeTexto(pb); got != quiero {
			t.Errorf("PorcentajeTexto(%d) = %q; quiero %q", pb, got, quiero)
		}
	}
}

// RF-58 @PC-4 HU-19 "Resumen diario por WhatsApp": medios, diferencia, % de tope y backup.
func TestTextoResumen(t *testing.T) {
	// 2026-12-14 21:05 en Buenos Aires = 00:05Z del 15.
	cierre := time.Date(2026, 12, 15, 0, 5, 0, 0, time.UTC)
	pb := func(v int) *int { return &v }
	base := dominio.DatosResumen{
		Cierre: cierre, CantidadVentas: 2,
		VentasPorMedio: []dominio.VentasMedio{
			{Medio: "EFECTIVO", MontoCentavos: 12_000_000},
			{Medio: "QR", MontoCentavos: 4_500_050},
		},
		Topes: []dominio.TopeCUIT{
			{CUIT: "20111111112", RazonSocial: "Don Pepe", PorcentajePB: pb(8050)},
			{CUIT: "27222222223", RazonSocial: "Doña Rosa"},
		},
		EstadoBackup: "SUBIDO",
	}
	casos := []struct {
		nombre string
		dif    int64
		quiero string
	}{
		{"sobrante", 50_000, "Efectivo: sobraron $500"},
		{"faltante", -50_000, "Efectivo: faltaron $500"},
		{"sin diferencia", 0, "Efectivo: sin diferencia"},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			d := base
			d.DiferenciaCentavos = dinero.Centavos(c.dif)
			txt := dominio.TextoResumen(d)
			for _, parte := range []string{
				"Resumen del día · lunes 14/12", // fecha de Buenos Aires
				"$120.000", "$45.000,50",        // importes con FormatearPantalla
				c.quiero,
				"Tope anual: Don Pepe 80,5 % · Doña Rosa sin tope cargado", // CP-09
				"Copia de seguridad: hecha",
			} {
				if !strings.Contains(txt, parte) {
					t.Errorf("el texto no contiene %q:\n%s", parte, txt)
				}
			}
		})
	}
}

// RF-58: el enlace usa wa.me sin teléfono; el texto se codifica con %20 (no +), & y \n escapados, ñ en UTF-8.
func TestEnlaceWhatsApp(t *testing.T) {
	texto := "Resumen & cierre\nDoña Rosa: 80,5 %"
	enlace := dominio.EnlaceWhatsApp(texto)
	const pref = "https://wa.me/?text="
	if !strings.HasPrefix(enlace, pref) {
		t.Fatalf("enlace = %q; quiero prefijo %q", enlace, pref)
	}
	codificado := strings.TrimPrefix(enlace, pref)
	if strings.Contains(codificado, "+") || strings.ContainsAny(codificado, " \n&") {
		t.Errorf("texto mal codificado: %q", codificado)
	}
	for _, parte := range []string{"%20", "%26", "%0A", "%C3%B1"} {
		if !strings.Contains(codificado, parte) {
			t.Errorf("falta %s en %q", parte, codificado)
		}
	}
	if vuelta, err := url.QueryUnescape(codificado); err != nil || vuelta != texto {
		t.Errorf("al decodificar = %q, %v; quiero el texto original", vuelta, err)
	}
}

// RF-58 (T-NUE-90): el mensaje de la lámina, renglón por renglón.
func TestTextoResumen_MensajeCorto(t *testing.T) {
	pb := func(v int) *int { return &v }
	got := dominio.TextoResumen(dominio.DatosResumen{
		Comercio: "El Molino", Cierre: time.Date(2026, 12, 22, 23, 0, 0, 0, time.UTC), CantidadVentas: 75,
		VentasPorMedio: []dominio.VentasMedio{
			{Medio: "EFECTIVO", MontoCentavos: 31_240_000}, {Medio: "TRANSFERENCIA", MontoCentavos: 17_640_000},
			{Medio: "QR", MontoCentavos: 9_630_000}, {Medio: "TARJETA", MontoCentavos: 11_875_000}, {Medio: "FIADO", MontoCentavos: 3_120_000},
		},
		DiferenciaCentavos: -200_000, EstadoBackup: "SUBIDO",
		Topes: []dominio.TopeCUIT{{RazonSocial: "El Molino", PorcentajePB: pb(6200)}, {RazonSocial: "Verdulería", PorcentajePB: pb(3100)}},
	})
	want := "El Molino · martes 22/12\nVendido: $735.050 en 75 ventas\nEfectivo $312.400 · Transferencia $176.400\n" +
		"QR $96.300 · Tarjeta $118.750 · Fiado $31.200\nEfectivo: faltaron $2.000\n" +
		"Tope anual: El Molino 62 % · Verdulería 31 %\nCopia de seguridad: hecha"
	if got != want {
		t.Errorf("resumen =\n%s\nquiero\n%s", got, want)
	}
}
