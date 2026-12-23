package diagnostico

import (
	"context"
	"fmt"
	"strings"
	"time"
)

// Diagnóstico en pantalla (RNF-05, ADR 0092): los chequeos de solo lectura de la consola más el estado que el
// servidor ya conoce. No mide con carga, no escribe nada y no sale a la red.

// Estados de un renglón en pantalla.
const (
	PantallaOK    = "OK"
	PantallaFalla = "FALLA"
	PantallaAviso = "AVISO"
)

// Renglon de la tabla «Cómo está todo».
type Renglon struct {
	Que     string `json:"que"`
	Estado  string `json:"estado"`
	Detalle string `json:"detalle"`
}

// NombreRenglon es el rótulo de un renglón (se usa al imprimir).
func NombreRenglon(que string) string { return nombresRenglon[que] }

var nombresRenglon = map[string]string{
	"impresora": "Impresora", "cajon": "Cajón", "internet": "Internet", "mercado_pago": "Mercado Pago",
	"arca": "ARCA", "drive": "Google Drive", "reloj": "Reloj de la PC", "ultima_copia": "Última copia",
	"disco": "Disco", "ups": "Batería (UPS)", "version": "Versión del sistema",
	"udev": EtUdev, "grupos": EtGrupos, "cups": EtCUPS, "carpetas": EtPermisos,
}

// EstadoMP resume las cuentas de Mercado Pago conectadas.
type EstadoMP struct{ Cuentas, ParaRevisar int }

// EstadoARCA resume la facturación sin consultar a ARCA.
type EstadoARCA struct {
	Modo              string // falso | homologacion | produccion
	Certificados      int
	PrimerVencimiento time.Time
	FacturasTrabadas  int
}

// Conexiones de Google Drive.
const (
	DriveConectado   = "conectado"
	DriveReautorizar = "reautorizar"
	DriveSinConectar = "sin_conectar"
)

// EstadoServidor es lo que sabe el servidor; nil o "" = no se pudo leer.
type EstadoServidor struct {
	MercadoPago *EstadoMP
	ARCA        *EstadoARCA
	Drive       string
}

// ParametrosPantalla de Pantalla.
type ParametrosPantalla struct {
	Sis     Sistema
	Rutas   Rutas
	Version string
	Ahora   time.Time
	Estado  EstadoServidor
}

const sinRevisar = "No se pudo revisar."

// Pantalla arma los renglones en el orden de la tabla. Los de instalación (udev, grupos, CUPS, carpetas) solo
// aparecen si algo está mal.
func Pantalla(ctx context.Context, p ParametrosPantalla) []Renglon {
	impresora := ChequearImpresora(p.Sis, p.Rutas.Impresora)
	cajon := Renglon{"cajon", PantallaOK, "Se abre por la impresora."}
	switch impresora.Marca {
	case Falla:
		cajon = Renglon{"cajon", PantallaFalla, "Sin la impresora no se abre."}
	case Aviso:
		cajon = Renglon{"cajon", PantallaAviso, "Simulado, como la impresora."}
	}
	out := []Renglon{
		renglon("impresora", impresora, "Conectada."),
		cajon,
		renglonRed(p.Sis),
		renglonMP(p.Estado.MercadoPago),
		renglonARCA(p.Estado.ARCA, p.Ahora),
		renglonDrive(p.Estado.Drive),
		renglon("reloj", ChequearReloj(ctx, p.Sis), "En hora."),
		renglon("ultima_copia", ChequearUltimoBackup(p.Sis, p.Rutas.Backups, p.Ahora), ""),
		renglon("disco", ChequearEspacio(p.Sis, p.Rutas.Datos), ""),
		renglon("ups", ChequearUPS(ctx, p.Sis), "Detectada."),
		{"version", PantallaOK, p.Version},
	}
	if p.Rutas.Impresora == "falso" {
		return out
	}
	usuario, _ := p.Sis.UsuarioActual()
	for _, c := range []struct {
		que string
		r   Resultado
	}{
		{"udev", ChequearReglaUdev(p.Sis)},
		{"grupos", ChequearGrupos(p.Sis, usuario, Unidad{})},
		{"cups", ChequearCUPS(ctx, p.Sis)},
		{"carpetas", ChequearPermisos(p.Sis, p.Rutas, usuario)},
	} {
		if c.r.Marca != OK {
			out = append(out, renglon(c.que, c.r, ""))
		}
	}
	return out
}

// renglon pasa un chequeo de consola a la pantalla; detalleOK, si no está vacío, reemplaza al técnico.
func renglon(que string, r Resultado, detalleOK string) Renglon {
	estado, det := PantallaAviso, r.Detalle
	switch r.Marca {
	case OK:
		estado = PantallaOK
		if detalleOK != "" {
			det = detalleOK
		}
	case Falla:
		estado = PantallaFalla
	}
	if det != "" {
		det = strings.ToUpper(det[:1]) + det[1:]
	}
	return Renglon{que, estado, det}
}

// renglonRed mira si la PC tiene salida configurada (ruta por defecto). No manda nada a ningún lado.
func renglonRed(sis Sistema) Renglon {
	b, err := sis.Leer("/proc/net/route")
	if err != nil {
		return Renglon{"internet", PantallaAviso, sinRevisar}
	}
	for _, l := range strings.Split(string(b), "\n") {
		if f := strings.Fields(l); len(f) > 1 && f[1] == "00000000" {
			return Renglon{"internet", PantallaOK, "La PC está conectada a la red."}
		}
	}
	return Renglon{"internet", PantallaAviso, "Sin red. El efectivo y el fiado siguen andando."}
}

func cuantos(n int, uno, varios string) string {
	if n == 1 {
		return "1 " + uno
	}
	return fmt.Sprintf("%d %s", n, varios)
}

func renglonMP(e *EstadoMP) Renglon {
	const que = "mercado_pago"
	switch {
	case e == nil:
		return Renglon{que, PantallaAviso, sinRevisar}
	case e.ParaRevisar > 0:
		return Renglon{que, PantallaAviso, cuantos(e.ParaRevisar, "cuenta para revisar.", "cuentas para revisar.")}
	case e.Cuentas == 0:
		return Renglon{que, PantallaAviso, "No hay cuentas conectadas."}
	}
	return Renglon{que, PantallaOK, cuantos(e.Cuentas, "cuenta conectada.", "cuentas conectadas.")}
}

// diasAvisoCertificado es el umbral de RF-09.
const diasAvisoCertificado = 30

func renglonARCA(e *EstadoARCA, ahora time.Time) Renglon {
	const que = "arca"
	if e == nil {
		return Renglon{que, PantallaAviso, sinRevisar}
	}
	if e.Modo == "falso" {
		return Renglon{que, PantallaAviso, "Simulado: no factura."}
	}
	modo := "Homologación (pruebas)"
	if e.Modo == "produccion" {
		modo = "Producción"
	}
	vence := e.PrimerVencimiento.In(BuenosAires).Format("02/01/2006")
	switch {
	case e.Certificados == 0:
		return Renglon{que, PantallaAviso, modo + " · falta cargar el certificado."}
	case !e.PrimerVencimiento.After(ahora):
		return Renglon{que, PantallaFalla, modo + " · el certificado venció el " + vence + "."}
	case e.FacturasTrabadas > 0:
		return Renglon{que, PantallaAviso, modo + " · " + cuantos(e.FacturasTrabadas, "factura para revisar.", "facturas para revisar.")}
	case e.PrimerVencimiento.Before(ahora.AddDate(0, 0, diasAvisoCertificado)):
		return Renglon{que, PantallaAviso, modo + " · el certificado vence el " + vence + "."}
	}
	return Renglon{que, PantallaOK, modo + " · certificado al día."}
}

func renglonDrive(estado string) Renglon {
	const que = "drive"
	switch estado {
	case DriveConectado:
		return Renglon{que, PantallaOK, "Conectado."}
	case DriveReautorizar:
		return Renglon{que, PantallaFalla, "Hay que volver a conectarlo."}
	case DriveSinConectar:
		return Renglon{que, PantallaAviso, "Sin conectar: las copias quedan solo en esta PC."}
	}
	return Renglon{que, PantallaAviso, sinRevisar}
}
