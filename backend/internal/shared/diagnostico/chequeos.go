package diagnostico

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"sort"
	"strconv"
	"strings"
	"time"
)

func ok(et, det string) Resultado    { return Resultado{OK, et, det} }
func falla(et, det string) Resultado { return Resultado{Falla, et, det} }
func aviso(et, det string) Resultado { return Resultado{Aviso, et, det} }

// mib formatea bytes en MiB con una decimal y coma (3,2 MiB).
func mib(b uint64) string {
	d := (b*10 + (1 << 19)) >> 20
	return fmt.Sprintf("%d,%d MiB", d/10, d%10)
}

// gib formatea bytes en GiB con una decimal y coma.
func gib(b uint64) string {
	d := (b*10 + (1 << 29)) >> 30
	return fmt.Sprintf("%d,%d", d/10, d%10)
}

func contiene(l []string, v string) bool {
	for _, x := range l {
		if x == v {
			return true
		}
	}
	return false
}

// lineasActivas devuelve las líneas sin comentarios ni vacías, recortadas.
func lineasActivas(b []byte) []string {
	var out []string
	for _, l := range strings.Split(string(b), "\n") {
		if i := strings.Index(l, "#"); i >= 0 {
			l = l[:i]
		}
		if l = strings.TrimSpace(l); l != "" {
			out = append(out, l)
		}
	}
	return out
}

func ChequearImpresora(sis Sistema, impresora string) Resultado {
	if impresora == "falso" {
		return aviso(EtImpresora, "simulada: no imprime en papel.")
	}
	if impresora == "" {
		return falla(EtImpresora, "no hay impresora configurada (POS_IMPRESORA).")
	}
	info, err := sis.Stat(impresora)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return falla(EtImpresora, "no existe "+impresora+". Revisá el cable USB y la regla udev.")
		}
		return falla(EtImpresora, "no se pudo comprobar "+impresora+": sin permiso para verla.")
	}
	if !info.EsDispositivo {
		return falla(EtImpresora, impresora+" no es un dispositivo de impresora.")
	}
	if err := sis.PuedeEscribir(impresora); err != nil {
		return falla(EtImpresora, "sin permiso para escribir en "+impresora+". Revisá los grupos del usuario.")
	}
	return ok(EtImpresora, impresora+" es un dispositivo y se puede escribir.")
}

const reglaUdev = "/etc/udev/rules.d/99-epson-pos.rules"

func ChequearReglaUdev(sis Sistema) Resultado {
	b, err := sis.Leer(reglaUdev)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return falla(EtUdev, "falta "+reglaUdev+". Corré el instalador.")
		}
		return falla(EtUdev, "no se pudo leer "+reglaUdev+".")
	}
	if !strings.Contains(string(b), "epson-pos") {
		return falla(EtUdev, reglaUdev+" no nombra epson-pos. Corré el instalador.")
	}
	return ok(EtUdev, reglaUdev+" está en su lugar.")
}

func ChequearGrupos(sis Sistema, usuario string, u Unidad) Resultado {
	gs, err := sis.Grupos(usuario)
	if err != nil && len(u.GruposSuplementarios) == 0 {
		return falla(EtGrupos, "no se encontró el usuario "+usuario+".")
	}
	var faltan []string
	for _, g := range []string{"lp", "dialout"} {
		if !contiene(gs, g) && !contiene(u.GruposSuplementarios, g) {
			faltan = append(faltan, g)
		}
	}
	if len(faltan) > 0 {
		return falla(EtGrupos, usuario+" no está en "+strings.Join(faltan, " ni ")+". Corré el instalador.")
	}
	return ok(EtGrupos, usuario+" está en lp y dialout.")
}

// ChequearCUPS: solo lectura; nunca ejecuta modprobe ni muestra la salida de lpstat.
func ChequearCUPS(ctx context.Context, sis Sistema) Resultado {
	var problemas []string
	salida, _ := sis.Ejecutar(ctx, "lpstat", "-v")
	bajo := strings.ToLower(salida)
	for _, m := range []string{"usb://", "epson", "tm-t20"} {
		if strings.Contains(bajo, m) {
			problemas = append(problemas, "CUPS tiene dada de alta la Epson; quitala de CUPS")
			break
		}
	}
	if es, err := sis.Listar("/etc/modprobe.d"); err == nil {
		for _, e := range es {
			if e.EsDir {
				continue
			}
			b, err := sis.Leer(path.Join("/etc/modprobe.d", e.Nombre))
			if err != nil {
				continue
			}
			for _, l := range lineasActivas(b) {
				f := strings.Fields(l)
				if len(f) >= 2 && f[0] == "blacklist" && f[1] == "usblp" {
					problemas = append(problemas, "usblp está en una lista negra de /etc/modprobe.d")
				}
			}
		}
	}
	mods, err := sis.Leer("/proc/modules")
	cargado := false
	if err == nil {
		for _, l := range strings.Split(string(mods), "\n") {
			if f := strings.Fields(l); len(f) > 0 && f[0] == "usblp" {
				cargado = true
			}
		}
	}
	if err != nil {
		problemas = append(problemas, "no se pudo leer /proc/modules")
	} else if !cargado {
		problemas = append(problemas, "el módulo usblp no está cargado")
	}
	if len(problemas) > 0 {
		return falla(EtCUPS, strings.Join(problemas, "; ")+".")
	}
	return ok(EtCUPS, "CUPS no toca la impresora y usblp está cargado.")
}

func ChequearPermisos(sis Sistema, r Rutas, usuario string) Resultado {
	uid, err := sis.UIDDe(usuario)
	if err != nil {
		return falla(EtPermisos, "no se encontró el usuario "+usuario+".")
	}
	var problemas []string
	sinPermiso := false
	stat := func(ruta string) (InfoArchivo, bool) {
		info, err := sis.Stat(ruta)
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				problemas = append(problemas, "falta "+ruta)
			} else {
				sinPermiso = true
			}
			return info, false
		}
		return info, true
	}
	carpetas := []struct {
		ruta   string
		cerrad bool // sin bits de grupo ni otros
	}{{r.Datos, false}, {r.Config, false}, {r.Backups, false}, {r.Secretos, true}}
	for _, c := range carpetas {
		info, existe := stat(c.ruta)
		if !existe {
			continue
		}
		switch {
		case !info.EsDir:
			problemas = append(problemas, c.ruta+" no es una carpeta")
		case info.UID != uid:
			problemas = append(problemas, c.ruta+" no es de "+usuario)
		case c.cerrad && info.Modo&0o077 != 0:
			problemas = append(problemas, fmt.Sprintf("%s tiene modo %04o y tiene que ser 0700", c.ruta, info.Modo))
		case info.Modo&0o022 != 0:
			problemas = append(problemas, fmt.Sprintf("%s tiene modo %04o y otros pueden escribir", c.ruta, info.Modo))
		}
	}
	clave := path.Join(r.Secretos, "clave-datos")
	if info, existe := stat(clave); existe {
		switch {
		case info.UID != uid:
			problemas = append(problemas, "clave-datos no es de "+usuario)
		case info.Modo != 0o600:
			problemas = append(problemas, fmt.Sprintf("clave-datos tiene modo %04o y tiene que ser 0600", info.Modo))
		}
	}
	db := path.Join(r.Datos, "pos.db")
	if info, existe := sisStatOpcional(sis, db, &sinPermiso); existe && info.UID != uid {
		problemas = append(problemas, "pos.db no es de "+usuario)
	}
	if sinPermiso {
		problemas = append(problemas, "no se pudo comprobar todo: corré el diagnóstico como "+usuario)
	}
	if len(problemas) > 0 {
		return falla(EtPermisos, strings.Join(problemas, "; ")+".")
	}
	return ok(EtPermisos, "carpetas y clave-datos con dueño y modos correctos.")
}

// sisStatOpcional: un archivo que puede no existir (no es problema).
func sisStatOpcional(sis Sistema, ruta string, sinPermiso *bool) (InfoArchivo, bool) {
	info, err := sis.Stat(ruta)
	if err != nil {
		if !errors.Is(err, fs.ErrNotExist) {
			*sinPermiso = true
		}
		return info, false
	}
	return info, true
}

func leerReloj(ctx context.Context, sis Sistema) (sync, zona string, err error) {
	salida, err := sis.Ejecutar(ctx, "timedatectl", "show", "-p", "NTPSynchronized", "-p", "Timezone")
	if err != nil {
		return "", "", err
	}
	for _, l := range strings.Split(salida, "\n") {
		k, v, _ := strings.Cut(strings.TrimSpace(l), "=")
		switch k {
		case "NTPSynchronized":
			sync = v
		case "Timezone":
			zona = v
		}
	}
	return sync, zona, nil
}

// HoraConfirmada dice si la PC confirmó la hora por red; sabe = false si no se pudo averiguar.
func HoraConfirmada(ctx context.Context, sis Sistema) (confirmada, sabe bool) {
	sync, _, err := leerReloj(ctx, sis)
	return sync == "yes", err == nil && sync != ""
}

func ChequearReloj(ctx context.Context, sis Sistema) Resultado {
	sync, zona, err := leerReloj(ctx, sis)
	if err != nil {
		return falla(EtReloj, "no se pudo comprobar el reloj (timedatectl).")
	}
	var problemas []string
	if sync != "yes" {
		problemas = append(problemas, "el reloj no está sincronizado por red")
	}
	if zona != "America/Argentina/Buenos_Aires" {
		problemas = append(problemas, "la zona horaria es "+zona+" y tiene que ser America/Argentina/Buenos_Aires")
	}
	if len(problemas) > 0 {
		return falla(EtReloj, strings.Join(problemas, "; ")+".")
	}
	return ok(EtReloj, "sincronizado, zona America/Argentina/Buenos_Aires.")
}

func ChequearEspacio(sis Sistema, datos string) Resultado {
	libre, total, err := sis.Espacio(datos)
	if err != nil || total == 0 {
		return falla(EtEspacio, "no se pudo medir el espacio de "+datos+".")
	}
	det := fmt.Sprintf("libre %s GiB de %s GiB", gib(libre), gib(total))
	if libre < MinLibreBytes || libre*1000 < total*MinLibrePorMil {
		return falla(EtEspacio, det+": hace falta al menos 5 GiB y el 10 % libre.")
	}
	return ok(EtEspacio, det+".")
}

func ChequearEscritura(sis Sistema, datos string) Resultado {
	dur, err := sis.EscribirPrueba(datos, BytesEscritura)
	if err != nil {
		return falla(EtEscritura, "no se pudo escribir en "+datos+".")
	}
	if dur >= MaxEscritura {
		return falla(EtEscritura, fmt.Sprintf("escribir 1 MiB tardó %d ms (el tope es %d ms): el disco está lento.", dur.Milliseconds(), MaxEscritura.Milliseconds()))
	}
	return ok(EtEscritura, fmt.Sprintf("1 MiB con fsync en %d ms.", dur.Milliseconds()))
}

// motivoCarga explica por qué no se pudo medir, sin repetir el texto del error.
func motivoCarga(errCarga error) string {
	switch {
	case errors.Is(errCarga, ErrConfigCarga):
		return "no se pudo medir: la configuración no es válida. Revisá los archivos de la carpeta de configuración."
	case errors.Is(errCarga, context.DeadlineExceeded):
		return "no se pudo medir: la carga de prueba tardó demasiado."
	default:
		return "no se pudo medir: la carga de prueba falló."
	}
}

func ChequearRAM(sis Sistema, u Unidad, m Medicion, errCarga error) Resultado {
	if errCarga != nil {
		return falla(EtRAM, motivoCarga(errCarga))
	}
	det := fmt.Sprintf("%s con 4.000 productos y 50 ítems (tope %s)", mib(m.RSSBytes), mib(MaxRSSBytes))
	if u.Existe && u.MainPID > 0 {
		if rss, err := sis.RSS(u.MainPID); err == nil {
			det += "; el servicio en marcha usa " + mib(rss)
		}
	}
	if m.RSSBytes > MaxRSSBytes {
		return falla(EtRAM, det+".")
	}
	return ok(EtRAM, det+".")
}

func ChequearBusqueda(m Medicion, errCarga error) Resultado {
	if errCarga != nil {
		return falla(EtBusqueda, motivoCarga(errCarga))
	}
	det := fmt.Sprintf("la peor búsqueda tardó %d ms y la peor consulta a la base %d ms", m.PeorBusqueda.Milliseconds(), m.PeorSQLite.Milliseconds())
	if m.PeorBusqueda >= MaxBusqueda || m.PeorSQLite >= MaxSQLite {
		return falla(EtBusqueda, det+" (topes: 50 ms y 10 ms).")
	}
	return ok(EtBusqueda, det+".")
}

// backupsEn devuelve los backups de la carpeta, del más nuevo al más viejo.
func backupsEn(sis Sistema, dir string) ([]Entrada, error) {
	es, err := sis.Listar(dir)
	if err != nil {
		return nil, err
	}
	var bk []Entrada
	for _, e := range es {
		if !e.EsDir && strings.HasPrefix(e.Nombre, "pos-backup-") && strings.HasSuffix(e.Nombre, ".posbkp") {
			bk = append(bk, e)
		}
	}
	sort.Slice(bk, func(a, b int) bool { return bk[a].ModTime.After(bk[b].ModTime) })
	return bk, nil
}

func ChequearUltimoBackup(sis Sistema, dir string, ahora time.Time) Resultado {
	bk, err := backupsEn(sis, dir)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return falla(EtBackup, "falta la carpeta "+dir+".")
		}
		return falla(EtBackup, "no se pudo leer la carpeta "+dir+".")
	}
	if len(bk) == 0 {
		return falla(EtBackup, "no hay ningún backup en "+dir+".")
	}
	e := bk[0]
	if e.Tamano <= 0 {
		return falla(EtBackup, e.Nombre+" está vacío.")
	}
	if err := sis.PuedeLeer(path.Join(dir, e.Nombre)); err != nil {
		return falla(EtBackup, "no se puede leer "+e.Nombre+".")
	}
	edad := ahora.Sub(e.ModTime)
	cuando := "hace " + strconv.Itoa(int(edad.Hours())) + " h"
	if edad >= 48*time.Hour {
		cuando = "hace " + strconv.Itoa(int(edad.Hours()/24)) + " días"
	}
	det := fmt.Sprintf("%s del %s, %s (%s)", e.Nombre, e.ModTime.In(BuenosAires).Format("02/01/2006 15:04"), mib(uint64(e.Tamano)), cuando)
	if edad > BackupViejoHoras*time.Hour {
		return aviso(EtBackup, det+". Hacé un backup.")
	}
	return ok(EtBackup, det+".")
}

func ChequearUPS(ctx context.Context, sis Sistema) Resultado {
	const sinUPS = "Si el local tiene UPS, corré el instalador."
	nut, err := sis.Leer("/etc/nut/nut.conf")
	if err != nil {
		return aviso(EtUPS, "no hay /etc/nut/nut.conf: NUT no está configurado. "+sinUPS)
	}
	modo := ""
	for _, l := range lineasActivas(nut) {
		if k, v, hay := strings.Cut(l, "="); hay && strings.TrimSpace(k) == "MODE" {
			modo = strings.Trim(strings.TrimSpace(v), `"'`)
		}
	}
	if modo != "standalone" && modo != "netserver" && modo != "netclient" {
		return aviso(EtUPS, "NUT no está en un modo que apague la PC. "+sinUPS)
	}
	mon, err := sis.Leer("/etc/nut/upsmon.conf")
	if err != nil {
		return aviso(EtUPS, "falta /etc/nut/upsmon.conf. "+sinUPS)
	}
	var tieneMon, tieneApagado bool
	for _, l := range lineasActivas(mon) {
		f := strings.Fields(l)
		if len(f) >= 2 && f[0] == "MONITOR" {
			tieneMon = true
		}
		if len(f) >= 2 && f[0] == "SHUTDOWNCMD" {
			tieneApagado = true
		}
	}
	if !tieneMon || !tieneApagado {
		return aviso(EtUPS, "upsmon.conf no tiene la UPS y el apagado activos. "+sinUPS)
	}
	act, err := sis.Ejecutar(ctx, "systemctl", "is-active", "nut-monitor")
	if err != nil || strings.TrimSpace(act) != "active" {
		return aviso(EtUPS, "el servicio nut-monitor no está activo.")
	}
	return ok(EtUPS, "NUT en modo "+modo+" y nut-monitor activo.")
}

func ChequearModoARCA(u Unidad, getenv func(string) string) Resultado {
	v := ""
	if u.Existe {
		v = u.POSARCA
	} else if getenv != nil {
		v = getenv("POS_ARCA")
	}
	if v == "" {
		v = "homologacion"
	}
	switch v {
	case "homologacion", "produccion":
		return ok(EtARCA, "POS_ARCA="+v+".")
	case "falso":
		return aviso(EtARCA, "POS_ARCA=falso: simulado, no factura.")
	}
	return falla(EtARCA, "POS_ARCA tiene un valor que no sirve: usá homologacion o produccion.")
}

// ParsearUnidad lee la salida de `systemctl show pos.service -p LoadState -p User
// -p SupplementaryGroups -p Environment -p MainPID`. Del Environment toma solo POS_ARCA y las dos de los celulares.
func ParsearUnidad(salida string) Unidad {
	var u Unidad
	for _, l := range strings.Split(salida, "\n") {
		k, v, _ := strings.Cut(strings.TrimSpace(l), "=")
		switch k {
		case "LoadState":
			u.Existe = v == "loaded"
		case "User":
			u.Usuario = v
		case "SupplementaryGroups":
			u.GruposSuplementarios = strings.Fields(v)
		case "Environment":
			for _, t := range strings.Fields(v) {
				variable, valor, _ := strings.Cut(strings.Trim(t, `"'`), "=")
				switch variable {
				case "POS_ARCA":
					u.POSARCA = valor
				case "POS_ORIGEN_REMOTO":
					u.OrigenRemoto = valor
				case "POS_DIRECCION_REMOTA":
					u.DireccionRemota = valor
				}
			}
		case "MainPID":
			u.MainPID, _ = strconv.Atoi(v)
		}
	}
	if !u.Existe {
		return Unidad{}
	}
	return u
}
