package diagnostico

import (
	"context"
	"fmt"
	"strings"
	"time"

	"pos/backend/internal/shared/reloj"
)

// BuenosAires es la zona en la que se muestran las horas (shared/reloj).
var BuenosAires = reloj.ZonaAR()

// Parametros de Diagnosticar.
type Parametros struct {
	Sis     Sistema
	Carga   Carga
	Rutas   Rutas
	Version string
	Ahora   time.Time // UTC; el texto lo muestra en hora de Buenos Aires
	Getenv  func(string) string
}

// Informe es el resultado completo. Los campos de cabecera salen en Texto.
type Informe struct {
	Version         string
	Ahora           time.Time
	UsuarioActual   string
	UsuarioServicio string
	SinUnidad       bool
	Datos           string
	Resultados      []Resultado
}

// Diagnosticar corre los 14 chequeos en orden fijo.
func Diagnosticar(ctx context.Context, e Parametros) Informe {
	actual, _ := e.Sis.UsuarioActual()
	i := Informe{Version: e.Version, Ahora: e.Ahora, UsuarioActual: actual, UsuarioServicio: actual, Datos: e.Rutas.Datos}

	var u Unidad
	salida, err := e.Sis.Ejecutar(ctx, "systemctl", "show", "pos.service",
		"-p", "LoadState", "-p", "User", "-p", "SupplementaryGroups", "-p", "Environment", "-p", "MainPID")
	if err == nil {
		u = ParsearUnidad(salida)
	}
	if !u.Existe {
		i.SinUnidad = true
	} else if u.Usuario != "" {
		i.UsuarioServicio = u.Usuario
	}

	m, errCarga := e.Carga.Medir(ctx, e.Rutas.Datos, e.Rutas.Config)
	r := e.Rutas
	i.Resultados = []Resultado{
		ChequearImpresora(e.Sis, r.Impresora),
		ChequearReglaUdev(e.Sis),
		ChequearGrupos(e.Sis, i.UsuarioServicio, u),
		ChequearCUPS(ctx, e.Sis),
		ChequearPermisos(e.Sis, r, i.UsuarioServicio),
		ChequearReloj(ctx, e.Sis),
		ChequearEspacio(e.Sis, r.Datos),
		ChequearEscritura(e.Sis, r.Datos),
		ChequearRAM(e.Sis, u, m, errCarga),
		ChequearBusqueda(m, errCarga),
		ChequearUltimoBackup(e.Sis, r.Backups, e.Ahora),
		ChequearUPS(ctx, e.Sis),
		ChequearModoARCA(u, e.Getenv),
		ChequearCelulares(ctx, e.Sis, u, e.Getenv, e.Ahora),
	}
	return i
}

func (i Informe) cuenta() (oks, fallas, avisos int) {
	for _, r := range i.Resultados {
		switch r.Marca {
		case OK:
			oks++
		case Falla:
			fallas++
		case Aviso:
			avisos++
		}
	}
	return
}

func plural(n int, uno, varios string) string {
	if n == 1 {
		return fmt.Sprintf("%d %s", n, uno)
	}
	return fmt.Sprintf("%d %s", n, varios)
}

// Texto es el stdout (cabecera, un renglón por resultado, resumen).
func (i Informe) Texto() string {
	var b strings.Builder
	fmt.Fprintf(&b, "Diagnóstico del POS — %s — %s (hora de Buenos Aires)\n", i.Version, i.Ahora.In(BuenosAires).Format("02/01/2006 15:04"))
	fmt.Fprintf(&b, "Usuario: %s · servicio: %s", i.UsuarioActual, i.UsuarioServicio)
	if i.SinUnidad {
		b.WriteString(" · sin unidad pos.service")
	}
	fmt.Fprintf(&b, " · datos: %s\n", i.Datos)
	b.WriteString("Midiendo con 4.000 productos y un ticket de 50 ítems…\n")
	for _, r := range i.Resultados {
		marca := "⚠ AVISO  "
		switch r.Marca {
		case OK:
			marca = "✅ OK     "
		case Falla:
			marca = "❌ FALLA  "
		}
		fmt.Fprintf(&b, "%s%s: %s\n", marca, r.Etiqueta, r.Detalle)
	}
	oks, fallas, avisos := i.cuenta()
	fmt.Fprintf(&b, "Resultado: %d OK, %s, %s.\n", oks, plural(fallas, "falla", "fallas"), plural(avisos, "aviso", "avisos"))
	return b.String()
}

// Codigo: 0 sin Falla (Aviso no cuenta), 1 con alguna.
func (i Informe) Codigo() int {
	if _, f, _ := i.cuenta(); f > 0 {
		return 1
	}
	return 0
}
