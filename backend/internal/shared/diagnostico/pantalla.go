package diagnostico

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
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
	"udev": EtUdev, "grupos": EtGrupos, "cups": EtCUPS, "carpetas": EtPermisos, "celulares": EtCelulares,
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
	// CelularesCaido: la entrada de celulares está configurada y no anda (no arrancó o se cayó).
	CelularesCaido bool
}

// ParametrosPantalla de Pantalla.
type ParametrosPantalla struct {
	Sis     Sistema
	Rutas   Rutas
	Version string
	Ahora   time.Time
	Estado  EstadoServidor
	// Entrada de celulares: sin origen no hay renglón ni se consulta Tailscale.
	OrigenRemoto    string
	DireccionRemota string
}

const sinRevisar = "No se pudo revisar"

// Pantalla arma los renglones en el orden de la tabla. Las respuestas son cortas, para el Dueño (lienzo
// H-Diagnostico): el detalle técnico queda en `pos-server diagnostico`. Los de instalación (udev, grupos, CUPS,
// carpetas) solo aparecen si algo está mal.
func Pantalla(ctx context.Context, p ParametrosPantalla) []Renglon {
	imp := ChequearImpresora(p.Sis, p.Rutas.Impresora)
	impresora := renglon("impresora", imp, "Conectada", "Simulada", "No responde")
	cajon := renglon("cajon", imp, "Se abre con la impresora", "Simulado", "Sin impresora no abre")
	reloj := ChequearReloj(ctx, p.Sis)
	relojMal := "No está en hora"
	if strings.HasPrefix(reloj.Detalle, "la zona horaria") {
		relojMal = "Zona horaria equivocada"
	}
	out := []Renglon{
		impresora,
		cajon,
		renglonRed(p.Sis),
		renglonMP(p.Estado.MercadoPago),
		renglonARCA(p.Estado.ARCA, p.Ahora),
		renglonDrive(p.Estado.Drive),
		renglon("reloj", reloj, "En hora", relojMal, relojMal),
		renglonCopia(p),
		renglonDisco(p),
		renglon("ups", ChequearUPS(ctx, p.Sis), "Detectada", "No se detecta", "No se detecta"),
		{"version", PantallaOK, p.Version},
	}
	switch {
	case p.Estado.CelularesCaido:
		out = append(out, Renglon{"celulares", PantallaAviso, "La entrada de celulares no arrancó"})
	case p.OrigenRemoto != "":
		r, corto := chequearAcceso(ctx, p.Sis, p.OrigenRemoto, p.DireccionRemota, p.Ahora)
		out = append(out, renglon("celulares", r, corto, corto, corto))
	}
	if p.Rutas.Impresora == "falso" {
		return out
	}
	usuario, _ := p.Sis.UsuarioActual()
	for _, c := range []struct {
		que, mal string
		r        Resultado
	}{
		{"udev", "Falta la regla", ChequearReglaUdev(p.Sis)},
		{"grupos", "Faltan permisos", ChequearGrupos(p.Sis, usuario, Unidad{})},
		{"cups", "Revisar la impresora en CUPS", ChequearCUPS(ctx, p.Sis)},
		{"carpetas", "Permisos mal puestos", ChequearPermisos(p.Sis, p.Rutas, usuario)},
	} {
		if c.r.Marca != OK {
			out = append(out, renglon(c.que, c.r, "", c.mal, c.mal))
		}
	}
	return out
}

// renglon pasa un chequeo de consola a la pantalla con la respuesta corta de su estado.
func renglon(que string, r Resultado, bien, aviso, mal string) Renglon {
	switch r.Marca {
	case OK:
		return Renglon{que, PantallaOK, bien}
	case Falla:
		return Renglon{que, PantallaFalla, mal}
	}
	return Renglon{que, PantallaAviso, aviso}
}

// renglonCopia dice cuándo se hizo la última copia.
func renglonCopia(p ParametrosPantalla) Renglon {
	r := ChequearUltimoBackup(p.Sis, p.Rutas.Backups, p.Ahora)
	bk, err := backupsEn(p.Sis, p.Rutas.Backups)
	switch {
	// La carpeta se crea con la primera copia: si no está, todavía no hay ninguna.
	case err != nil && !errors.Is(err, fs.ErrNotExist):
		return renglon("ultima_copia", r, "", "No se puede leer", "No se puede leer")
	case len(bk) == 0:
		return renglon("ultima_copia", r, "", "No hay ninguna", "No hay ninguna")
	}
	cuando := bk[0].ModTime.In(BuenosAires).Format("02/01 15:04")
	return renglon("ultima_copia", r, cuando, cuando+" · hacé una copia", cuando+" · no se puede leer")
}

// renglonDisco dice cuánto queda libre (un decimal solo por debajo de 10 GB).
func renglonDisco(p ParametrosPantalla) Renglon {
	r := ChequearEspacio(p.Sis, p.Rutas.Datos)
	libre, total, err := p.Sis.Espacio(p.Rutas.Datos)
	if err != nil || total == 0 {
		return renglon("disco", r, "", sinRevisar, "No se pudo medir")
	}
	n := gib(libre)
	if libre >= 10<<30 {
		n, _, _ = strings.Cut(n, ",")
	}
	queda := "Quedan " + n + " GB libres"
	return renglon("disco", r, queda, queda, "Poco espacio: "+strings.ToLower(queda))
}

// renglonRed mira si la PC tiene salida configurada (ruta por defecto). No manda nada a ningún lado.
func renglonRed(sis Sistema) Renglon {
	b, err := sis.Leer("/proc/net/route")
	if err != nil {
		return Renglon{"internet", PantallaAviso, sinRevisar}
	}
	for _, l := range strings.Split(string(b), "\n") {
		if f := strings.Fields(l); len(f) > 1 && f[1] == "00000000" {
			return Renglon{"internet", PantallaOK, "Conectado"}
		}
	}
	return Renglon{"internet", PantallaAviso, "Sin red"}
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
		return Renglon{que, PantallaAviso, cuantos(e.ParaRevisar, "cuenta para revisar", "cuentas para revisar")}
	case e.Cuentas == 0:
		return Renglon{que, PantallaAviso, "Sin cuentas conectadas"}
	}
	return Renglon{que, PantallaOK, cuantos(e.Cuentas, "cuenta conectada", "cuentas conectadas")}
}

// diasAvisoCertificado es el umbral de RF-09.
const diasAvisoCertificado = 30

func renglonARCA(e *EstadoARCA, ahora time.Time) Renglon {
	const que = "arca"
	if e == nil {
		return Renglon{que, PantallaAviso, sinRevisar}
	}
	if e.Modo == "falso" {
		return Renglon{que, PantallaAviso, "Simulado"}
	}
	modo := "Pruebas"
	if e.Modo == "produccion" {
		modo = "Producción"
	}
	vence := e.PrimerVencimiento.In(BuenosAires).Format("02/01/2006")
	switch {
	case e.Certificados == 0:
		return Renglon{que, PantallaAviso, modo + " · falta el certificado"}
	case !e.PrimerVencimiento.After(ahora):
		return Renglon{que, PantallaFalla, modo + " · certificado vencido el " + vence}
	case e.FacturasTrabadas > 0:
		return Renglon{que, PantallaAviso, modo + " · " + cuantos(e.FacturasTrabadas, "factura para revisar", "facturas para revisar")}
	case e.PrimerVencimiento.Before(ahora.AddDate(0, 0, diasAvisoCertificado)):
		return Renglon{que, PantallaAviso, modo + " · certificado vence el " + vence}
	}
	if e.Modo != "produccion" {
		return Renglon{que, PantallaAviso, "Modo prueba · las facturas no valen"}
	}
	return Renglon{que, PantallaOK, modo + " · certificado al día"}
}

func renglonDrive(estado string) Renglon {
	const que = "drive"
	switch estado {
	case DriveConectado:
		return Renglon{que, PantallaOK, "Conectado"}
	case DriveReautorizar:
		return Renglon{que, PantallaFalla, "Volver a conectar"}
	case DriveSinConectar:
		return Renglon{que, PantallaAviso, "Sin conectar"}
	}
	return Renglon{que, PantallaAviso, sinRevisar}
}
