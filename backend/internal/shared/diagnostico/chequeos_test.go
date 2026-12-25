// T-PC6-12 tanda A: chequeos del diagnóstico de puesta en marcha.
// RNF-05 (hardware), RNF-04 (secretos), RNF-15 (reloj), RNF-01/RNF-02
// (búsqueda y RAM), RN-07 (backup), sec. 13 (verificaciones de instalación).
package diagnostico_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	d "pos/backend/internal/shared/diagnostico"
	"pos/backend/internal/shared/diagnostico/adaptadores/falso"
)

const (
	datos    = "/srv/pos"
	cfg      = "/srv/pos/config"
	backups  = "/srv/pos/backups"
	secretos = "/srv/pos/secretos"
	clave    = "/srv/pos/secretos/clave-datos"
	baseDB   = "/srv/pos/pos.db"
	udev     = "/etc/udev/rules.d/99-epson-pos.rules"
	nutConf  = "/etc/nut/nut.conf"
	upsmon   = "/etc/nut/upsmon.conf"
	cmdReloj = "timedatectl show -p NTPSynchronized -p Timezone"
	cmdUnid  = "systemctl show pos.service -p LoadState -p User -p SupplementaryGroups -p Environment -p MainPID"
)

var ctx = context.Background()

func esperar(t *testing.T, r d.Resultado, etiqueta string, marca d.Marca, contiene ...string) {
	t.Helper()
	if r.Etiqueta != etiqueta {
		t.Errorf("etiqueta = %q, quiero %q", r.Etiqueta, etiqueta)
	}
	if r.Marca != marca {
		t.Errorf("marca = %d (%q), quiero %d", r.Marca, r.Detalle, marca)
	}
	for _, c := range contiene {
		if !strings.Contains(r.Detalle, c) {
			t.Errorf("detalle %q no contiene %q", r.Detalle, c)
		}
	}
}

// RNF-05 CP-hardware @PC-6 "Impresora"
func TestImpresora(t *testing.T) {
	casos := []struct {
		nombre string
		prep   func(*falso.Sistema)
		ruta   string
		marca  d.Marca
		texto  string
	}{
		{"dispositivo y escribible", func(s *falso.Sistema) { s.Dispositivo("/dev/impresora-prueba") }, "/dev/impresora-prueba", d.OK, "/dev/impresora-prueba"},
		{"no existe", func(*falso.Sistema) {}, "/dev/impresora-prueba", d.Falla, "/dev/impresora-prueba"},
		{"es un archivo común", func(s *falso.Sistema) { s.Archivo("/dev/impresora-prueba", "", 0, 0, 0o660) }, "/dev/impresora-prueba", d.Falla, "dispositivo"},
		{"sin permiso de escritura", func(s *falso.Sistema) {
			s.Dispositivo("/dev/impresora-prueba")
			s.SinEscritura("/dev/impresora-prueba")
		}, "/dev/impresora-prueba", d.Falla, "permiso"},
		{"simulada", func(*falso.Sistema) {}, "falso", d.Aviso, "simulada"},
		{"sin ruta configurada", func(*falso.Sistema) {}, "", d.Falla, "POS_IMPRESORA"},
		{"stat sin permiso", func(s *falso.Sistema) {
			s.Dispositivo("/dev/impresora-prueba")
			s.Denegar("/dev/impresora-prueba")
		}, "/dev/impresora-prueba", d.Falla, "sin permiso para verla"},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			s := falso.Nuevo()
			c.prep(s)
			esperar(t, d.ChequearImpresora(s, c.ruta), d.EtImpresora, c.marca, c.texto)
		})
	}
}

// RNF-05 "Regla udev"
func TestReglaUdev(t *testing.T) {
	casos := []struct {
		nombre string
		prep   func(*falso.Sistema)
		marca  d.Marca
		texto  string
	}{
		{"ok", func(s *falso.Sistema) { s.Archivo(udev, `SYMLINK+="epson-pos"`, 0, 0, 0o644) }, d.OK, ""},
		{"falta", func(*falso.Sistema) {}, d.Falla, udev},
		{"ilegible", func(s *falso.Sistema) { s.Archivo(udev, `epson-pos`, 0, 0, 0o600); s.SinLectura(udev) }, d.Falla, udev},
		{"sin epson-pos", func(s *falso.Sistema) { s.Archivo(udev, `SUBSYSTEM=="usb"`, 0, 0, 0o644) }, d.Falla, "epson-pos"},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			s := falso.Nuevo()
			c.prep(s)
			esperar(t, d.ChequearReglaUdev(s), d.EtUdev, c.marca, c.texto)
		})
	}
}

// RNF-05 "Grupos lp y dialout"
func TestGrupos(t *testing.T) {
	casos := []struct {
		nombre string
		grupos map[string][]string
		unidad d.Unidad
		marca  d.Marca
		texto  string
		no     string
	}{
		{"ok por /etc/group", map[string][]string{"pos": {"pos", "lp", "dialout"}}, d.Unidad{}, d.OK, "", ""},
		{"ok por la unidad", map[string][]string{"pos": {"pos"}}, d.Unidad{Existe: true, GruposSuplementarios: []string{"lp", "dialout"}}, d.OK, "", ""},
		{"sin lp", map[string][]string{"pos": {"pos", "dialout"}}, d.Unidad{}, d.Falla, "lp", "dialout"},
		{"sin dialout", map[string][]string{"pos": {"pos", "lp"}}, d.Unidad{}, d.Falla, "dialout", ""},
		{"usuario inexistente", map[string][]string{}, d.Unidad{}, d.Falla, "pos", ""},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			s := falso.Nuevo()
			s.GruposDe = c.grupos
			r := d.ChequearGrupos(s, "pos", c.unidad)
			esperar(t, r, d.EtGrupos, c.marca, c.texto)
			if c.no != "" && strings.Contains(r.Detalle, c.no) {
				t.Errorf("detalle %q no debería nombrar %q", r.Detalle, c.no)
			}
		})
	}
}

// RNF-05, sec. 13.2: lectura solo; nunca modprobe ni se imprime lpstat.
func TestCUPS(t *testing.T) {
	ok := func(s *falso.Sistema) {
		s.Comando("lpstat -v", "device for Otra: ipp://u:SECRETO@servidor/p\n", nil)
		s.Dir("/etc/modprobe.d", 0, 0, 0o755)
		s.Archivo("/etc/modprobe.d/ruido.conf", "options snd_hda_intel power_save=1\n", 0, 0, 0o644)
		s.Archivo("/proc/modules", "usblp 24576 0 - Live 0x0\n", 0, 0, 0o444)
	}
	casos := []struct {
		nombre string
		cambia func(*falso.Sistema)
		marca  d.Marca
	}{
		{"ok", func(*falso.Sistema) {}, d.OK},
		{"lpstat con usb://", func(s *falso.Sistema) { s.Comando("lpstat -v", "device for E: usb://EPSON/TM-T20II\n", nil) }, d.Falla},
		{"lpstat con epson", func(s *falso.Sistema) { s.Comando("lpstat -v", "device for X: file:///dev/Epson\n", nil) }, d.Falla},
		{"lpstat con tm-t20", func(s *falso.Sistema) { s.Comando("lpstat -v", "device for TM-T20II: socket://h\n", nil) }, d.Falla},
		{"blacklist usblp", func(s *falso.Sistema) {
			s.Archivo("/etc/modprobe.d/bl.conf", "# x\nblacklist usblp\n", 0, 0, 0o644)
		}, d.Falla},
		{"blacklist comentada no cuenta", func(s *falso.Sistema) {
			s.Archivo("/etc/modprobe.d/bl.conf", "# blacklist usblp\n", 0, 0, 0o644)
		}, d.OK},
		{"usblp no cargado", func(s *falso.Sistema) { s.Archivo("/proc/modules", "snd 1 0 - Live 0x0\n", 0, 0, 0o444) }, d.Falla},
		{"/proc/modules ilegible", func(s *falso.Sistema) { s.SinLectura("/proc/modules") }, d.Falla},
		{"sin lpstat es OK", func(s *falso.Sistema) { s.Comando("lpstat -v", "", d.ErrSinComando) }, d.OK},
		{"lpstat con error y sin líneas es OK", func(s *falso.Sistema) { s.Comando("lpstat -v", "", errors.New("exit status 1")) }, d.OK},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			s := falso.Nuevo()
			ok(s)
			c.cambia(s)
			r := d.ChequearCUPS(ctx, s)
			esperar(t, r, d.EtCUPS, c.marca)
			if strings.Contains(r.Detalle, "SECRETO") || strings.Contains(r.Detalle, "ipp://") {
				t.Errorf("el detalle muestra la salida de lpstat: %q", r.Detalle)
			}
			for _, e := range s.Ejecutados {
				if strings.Contains(e, "modprobe") {
					t.Errorf("ejecutó %q", e)
				}
			}
		})
	}
}

func sembrarPermisos(s *falso.Sistema) d.Rutas {
	s.Dir(datos, 1000, 1000, 0o750)
	s.Dir(cfg, 1000, 1000, 0o750)
	s.Dir(backups, 1000, 1000, 0o750)
	s.Dir(secretos, 1000, 1000, 0o700)
	s.Archivo(clave, "no-se-lee", 1000, 1000, 0o600)
	s.Archivo(baseDB, "", 1000, 1000, 0o640)
	return d.Rutas{Datos: datos, Config: cfg, Backups: backups, Secretos: secretos}
}

// RNF-04 "Carpetas y permisos": solo stat, nunca lee clave-datos.
func TestPermisos(t *testing.T) {
	casos := []struct {
		nombre string
		cambia func(*falso.Sistema)
		marca  d.Marca
		texto  string
	}{
		{"ok", func(*falso.Sistema) {}, d.OK, ""},
		{"datos falta", func(s *falso.Sistema) { delete0(s, datos) }, d.Falla, datos},
		{"config falta", func(s *falso.Sistema) { delete0(s, cfg) }, d.Falla, cfg},
		{"backups falta", func(s *falso.Sistema) { delete0(s, backups) }, d.Falla, backups},
		{"secretos falta", func(s *falso.Sistema) { delete0(s, secretos) }, d.Falla, secretos},
		{"dueño ajeno", func(s *falso.Sistema) { s.Dir(backups, 0, 0, 0o750) }, d.Falla, backups},
		{"escribible por otros", func(s *falso.Sistema) { s.Dir(cfg, 1000, 1000, 0o757) }, d.Falla, cfg},
		{"escribible por el grupo", func(s *falso.Sistema) { s.Dir(datos, 1000, 1000, 0o770) }, d.Falla, datos},
		{"secretos abierta", func(s *falso.Sistema) { s.Dir(secretos, 1000, 1000, 0o750) }, d.Falla, secretos},
		{"clave-datos falta", func(s *falso.Sistema) { delete0(s, clave) }, d.Falla, "clave-datos"},
		{"clave-datos 0640", func(s *falso.Sistema) { s.Archivo(clave, "x", 1000, 1000, 0o640) }, d.Falla, "0640"},
		{"clave-datos de otro", func(s *falso.Sistema) { s.Archivo(clave, "x", 0, 0, 0o600) }, d.Falla, "clave-datos"},
		{"pos.db ajena", func(s *falso.Sistema) { s.Archivo(baseDB, "", 0, 0, 0o640) }, d.Falla, "pos.db"},
		{"sin pos.db es OK", func(s *falso.Sistema) { delete0(s, baseDB) }, d.OK, ""},
		{"datos no es carpeta", func(s *falso.Sistema) { s.Archivo(datos, "", 1000, 1000, 0o750) }, d.Falla, datos + " no es una carpeta"},
		{"EACCES", func(s *falso.Sistema) { s.Denegar(secretos) }, d.Falla, "corré el diagnóstico como pos"},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			s := falso.Nuevo()
			r := sembrarPermisos(s)
			c.cambia(s)
			esperar(t, d.ChequearPermisos(s, r, "pos"), d.EtPermisos, c.marca, c.texto)
		})
	}
}

// RNF-15 "Reloj sincronizado y zona de Buenos Aires"
func TestReloj(t *testing.T) {
	casos := []struct {
		nombre string
		salida string
		err    error
		marca  d.Marca
		texto  string
	}{
		{"ok", "NTPSynchronized=yes\nTimezone=America/Argentina/Buenos_Aires\n", nil, d.OK, "Buenos_Aires"},
		{"sin sincronizar", "NTPSynchronized=no\nTimezone=America/Argentina/Buenos_Aires\n", nil, d.Falla, "sincroniz"},
		{"otra zona", "NTPSynchronized=yes\nTimezone=UTC\n", nil, d.Falla, "UTC"},
		{"sin timedatectl", "", d.ErrSinComando, d.Falla, "no se pudo comprobar"},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			s := falso.Nuevo()
			s.Comando(cmdReloj, c.salida, c.err)
			esperar(t, d.ChequearReloj(ctx, s), d.EtReloj, c.marca, c.texto)
		})
	}
}

// RNF-15 (auditoría M122): lo que usa el aviso de la caja; sin respuesta clara, no se sabe.
func TestHoraConfirmada_M122(t *testing.T) {
	for _, c := range []struct {
		salida           string
		err              error
		confirmada, sabe bool
	}{
		{"NTPSynchronized=yes\nTimezone=UTC\n", nil, true, true},
		{"NTPSynchronized=no\nTimezone=UTC\n", nil, false, true},
		{"", nil, false, false},
		{"", d.ErrSinComando, false, false},
	} {
		s := falso.Nuevo()
		s.Comando(cmdReloj, c.salida, c.err)
		if conf, sabe := d.HoraConfirmada(ctx, s); conf != c.confirmada || sabe != c.sabe {
			t.Errorf("%q %v: %v, %v; quiero %v, %v", c.salida, c.err, conf, sabe, c.confirmada, c.sabe)
		}
	}
}

// RNF-02 / sec. 13: libre >= 5 GiB y >= 10 %; escritura de 1 MiB + fsync < 250 ms.
func TestEspacioYEscritura(t *testing.T) {
	const gib = uint64(1) << 30
	espacio := []struct {
		nombre       string
		libre, total uint64
		err          error
		marca        d.Marca
	}{
		{"ok justo en ambos", 5 * gib, 50 * gib, nil, d.OK},
		{"menos de 5 GiB", 4 * gib, 20 * gib, nil, d.Falla},
		{"un byte menos de 5 GiB", 5*gib - 1, 50 * gib, nil, d.Falla},
		{"menos de 10 %", 5 * gib, 100 * gib, nil, d.Falla},
		{"error de statfs", 0, 0, errors.New("statfs"), d.Falla},
	}
	for _, c := range espacio {
		t.Run("espacio "+c.nombre, func(t *testing.T) {
			s := falso.Nuevo()
			s.Libre, s.Total, s.ErrEspacio = c.libre, c.total, c.err
			esperar(t, d.ChequearEspacio(s, datos), d.EtEspacio, c.marca)
		})
	}
	escritura := []struct {
		nombre string
		dur    time.Duration
		err    error
		marca  d.Marca
	}{
		{"249 ms ok", 249 * time.Millisecond, nil, d.OK},
		{"250 ms falla", 250 * time.Millisecond, nil, d.Falla},
		{"no se pudo crear", 0, errors.New("sin permiso"), d.Falla},
	}
	for _, c := range escritura {
		t.Run("escritura "+c.nombre, func(t *testing.T) {
			s := falso.Nuevo()
			s.DuracionEscritura, s.ErrEscritura = c.dur, c.err
			esperar(t, d.ChequearEscritura(s, datos), d.EtEscritura, c.marca)
		})
	}
}

// RNF-02 (RAM <= 100 MiB) y RNF-01 (búsqueda < 50 ms, SQLite < 10 ms).
func TestRAMYBusqueda(t *testing.T) {
	const mib = uint64(1) << 20
	ram := []struct {
		nombre string
		m      d.Medicion
		err    error
		marca  d.Marca
	}{
		{"100 MiB ok", d.Medicion{RSSBytes: 100 * mib}, nil, d.OK},
		{"100 MiB + 1 falla", d.Medicion{RSSBytes: 100*mib + 1}, nil, d.Falla},
		{"carga falló", d.Medicion{}, errors.New("no arrancó"), d.Falla},
	}
	for _, c := range ram {
		t.Run("ram "+c.nombre, func(t *testing.T) {
			esperar(t, d.ChequearRAM(falso.Nuevo(), d.Unidad{}, c.m, c.err), d.EtRAM, c.marca)
		})
	}
	t.Run("ram del servicio es solo dato", func(t *testing.T) {
		s := falso.Nuevo()
		s.RSSDe[4242] = 300 * mib
		r := d.ChequearRAM(s, d.Unidad{Existe: true, MainPID: 4242}, d.Medicion{RSSBytes: 80 * mib}, nil)
		esperar(t, r, d.EtRAM, d.OK, "300")
	})
	ms := time.Millisecond
	busq := []struct {
		nombre string
		m      d.Medicion
		err    error
		marca  d.Marca
	}{
		{"ok", d.Medicion{PeorBusqueda: 49 * ms, PeorSQLite: 9 * ms}, nil, d.OK},
		{"búsqueda 50 ms falla", d.Medicion{PeorBusqueda: 50 * ms, PeorSQLite: 1 * ms}, nil, d.Falla},
		{"sqlite 10 ms falla", d.Medicion{PeorBusqueda: 1 * ms, PeorSQLite: 10 * ms}, nil, d.Falla},
		{"carga falló", d.Medicion{}, errors.New("import"), d.Falla},
	}
	for _, c := range busq {
		t.Run("busqueda "+c.nombre, func(t *testing.T) {
			esperar(t, d.ChequearBusqueda(c.m, c.err), d.EtBusqueda, c.marca)
		})
	}
	// El motivo de la falla de la carga se explica sin repetir el error.
	motivos := []struct {
		nombre, contiene string
		err              error
	}{
		{"configuración", "configuración no es válida", fmt.Errorf("%w: MARCA-ERROR", d.ErrConfigCarga)},
		{"plazo", "tardó demasiado", fmt.Errorf("carga: %w", context.DeadlineExceeded)},
		{"otro", "la carga de prueba falló", errors.New("MARCA-ERROR")},
	}
	for _, c := range motivos {
		t.Run("motivo "+c.nombre, func(t *testing.T) {
			for _, r := range []d.Resultado{
				d.ChequearRAM(falso.Nuevo(), d.Unidad{}, d.Medicion{}, c.err),
				d.ChequearBusqueda(d.Medicion{}, c.err),
			} {
				if r.Marca != d.Falla || !strings.Contains(r.Detalle, c.contiene) || strings.Contains(r.Detalle, "MARCA-ERROR") {
					t.Errorf("%s: %q", r.Etiqueta, r.Detalle)
				}
			}
		})
	}
}

// RN-07, sec. 13.9 "Último backup".
func TestUltimoBackup(t *testing.T) {
	ahora := time.Date(2026, 12, 16, 13, 0, 0, 0, time.UTC)
	hace := func(h float64) time.Time { return ahora.Add(-time.Duration(h * float64(time.Hour))) }
	nuevo := backups + "/pos-backup-nuevo.posbkp"
	viejo := backups + "/pos-backup-viejo.posbkp"
	casos := []struct {
		nombre string
		prep   func(*falso.Sistema)
		marca  d.Marca
		texto  []string
	}{
		{"sin carpeta", func(*falso.Sistema) {}, d.Falla, []string{backups}},
		{"carpeta ilegible", func(s *falso.Sistema) {
			s.Dir(backups, 1000, 1000, 0o750)
			s.SinLectura(backups)
		}, d.Falla, []string{"no se pudo leer", backups}},
		{"sin backups (solo temporal)", func(s *falso.Sistema) {
			s.Dir(backups, 1000, 1000, 0o750)
			s.ArchivoDe(backups+"/.backup-x.tmp", 999, hace(1))
		}, d.Falla, nil},
		{"vacío", func(s *falso.Sistema) {
			s.Dir(backups, 1000, 1000, 0o750)
			s.ArchivoDe(nuevo, 0, hace(1))
		}, d.Falla, []string{"pos-backup-nuevo.posbkp"}},
		{"ilegible", func(s *falso.Sistema) {
			s.Dir(backups, 1000, 1000, 0o750)
			s.ArchivoDe(nuevo, 10, hace(1))
			s.SinLectura(nuevo)
		}, d.Falla, []string{"pos-backup-nuevo.posbkp"}},
		{"de más de 48 h avisa", func(s *falso.Sistema) {
			s.Dir(backups, 1000, 1000, 0o750)
			s.ArchivoDe(nuevo, 10, hace(49))
		}, d.Aviso, []string{"pos-backup-nuevo.posbkp"}},
		{"justo 48 h es OK", func(s *falso.Sistema) {
			s.Dir(backups, 1000, 1000, 0o750)
			s.ArchivoDe(nuevo, 10, hace(48))
		}, d.OK, nil},
		{"el más nuevo, con fecha local y tamaño", func(s *falso.Sistema) {
			s.Dir(backups, 1000, 1000, 0o750)
			s.ArchivoDe(viejo, 5, hace(100))
			s.ArchivoDe(nuevo, 3355443, time.Date(2026, 12, 16, 11, 5, 0, 0, time.UTC))
			s.ArchivoDe(backups+"/.backup-z.tmp", 1, hace(0.1))
		}, d.OK, []string{"pos-backup-nuevo.posbkp", "16/12/2026 08:05", "3,2 MiB"}},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			s := falso.Nuevo()
			c.prep(s)
			r := d.ChequearUltimoBackup(s, backups, ahora)
			esperar(t, r, d.EtBackup, c.marca, c.texto...)
			if strings.Contains(r.Detalle, "viejo") {
				t.Errorf("informó el backup viejo: %q", r.Detalle)
			}
		})
	}
}

func sembrarUPS(s *falso.Sistema) {
	s.Archivo(nutConf, "# comentario\nMODE=standalone\n", 0, 0, 0o644)
	s.Archivo(upsmon, "MONITOR ups@localhost 1 upsmon SECRETO-UPS primary\nSHUTDOWNCMD \"/sbin/shutdown -h +0\"\n", 0, 0, 0o640)
	s.Comando("systemctl is-active nut-monitor", "active\n", nil)
}

// Parada 1: UPS sin configurar = aviso, nunca falla (sec. 13.7, T-PC6-17).
func TestUPS(t *testing.T) {
	casos := []struct {
		nombre string
		cambia func(*falso.Sistema)
		marca  d.Marca
	}{
		{"ok", func(*falso.Sistema) {}, d.OK},
		{"sin nut.conf", func(s *falso.Sistema) { delete0(s, nutConf) }, d.Aviso},
		{"MODE=none", func(s *falso.Sistema) { s.Archivo(nutConf, "MODE=none\n", 0, 0, 0o644) }, d.Aviso},
		{"MODE comentado", func(s *falso.Sistema) { s.Archivo(nutConf, "#MODE=standalone\n", 0, 0, 0o644) }, d.Aviso},
		{"sin upsmon.conf", func(s *falso.Sistema) { delete0(s, upsmon) }, d.Aviso},
		{"sin MONITOR activo", func(s *falso.Sistema) {
			s.Archivo(upsmon, "#MONITOR ups@localhost 1 u p primary\nSHUTDOWNCMD \"x\"\n", 0, 0, 0o640)
		}, d.Aviso},
		{"sin SHUTDOWNCMD activo", func(s *falso.Sistema) {
			s.Archivo(upsmon, "MONITOR ups@localhost 1 u SECRETO-UPS primary\n#SHUTDOWNCMD x\n", 0, 0, 0o640)
		}, d.Aviso},
		{"nut-monitor inactivo", func(s *falso.Sistema) {
			s.Comando("systemctl is-active nut-monitor", "inactive\n", errors.New("exit status 3"))
		}, d.Aviso},
		{"sin systemctl", func(s *falso.Sistema) {
			s.Comando("systemctl is-active nut-monitor", "", d.ErrSinComando)
		}, d.Aviso},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			s := falso.Nuevo()
			sembrarUPS(s)
			c.cambia(s)
			r := d.ChequearUPS(ctx, s)
			esperar(t, r, d.EtUPS, c.marca)
			if r.Marca == d.Falla {
				t.Errorf("la UPS nunca es falla")
			}
			if strings.Contains(r.Detalle, "SECRETO-UPS") || strings.Contains(r.Detalle, "MONITOR ups") {
				t.Errorf("el detalle muestra la línea MONITOR: %q", r.Detalle)
			}
		})
	}
}

// RN-11 / T-PC6-17, Parada 1: falso = aviso; inválido = falla sin repetir el valor.
func TestModoARCA(t *testing.T) {
	env := func(v string) func(string) string {
		return func(k string) string {
			if k == "POS_ARCA" {
				return v
			}
			return ""
		}
	}
	casos := []struct {
		nombre string
		u      d.Unidad
		getenv func(string) string
		marca  d.Marca
		texto  string
	}{
		{"homologacion por la unidad", d.Unidad{Existe: true, POSARCA: "homologacion"}, env("produccion"), d.OK, "homologacion"},
		{"produccion por la unidad", d.Unidad{Existe: true, POSARCA: "produccion"}, env(""), d.OK, "produccion"},
		{"falso avisa", d.Unidad{Existe: true, POSARCA: "falso"}, env(""), d.Aviso, "no factura"},
		{"inválido falla sin repetir", d.Unidad{Existe: true, POSARCA: "prodcuccion"}, env(""), d.Falla, ""},
		{"sin unidad usa el proceso", d.Unidad{}, env("produccion"), d.OK, "produccion"},
		{"sin unidad ni variable: por defecto", d.Unidad{}, env(""), d.OK, "homologacion"},
		{"sin unidad, inválido", d.Unidad{}, env("zzz"), d.Falla, ""},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			r := d.ChequearModoARCA(c.u, c.getenv)
			esperar(t, r, d.EtARCA, c.marca, c.texto)
			if c.marca == d.Falla && (strings.Contains(r.Detalle, "prodcuccion") || strings.Contains(r.Detalle, "zzz")) {
				t.Errorf("repite el valor inválido: %q", r.Detalle)
			}
		})
	}
}

// RNF-04: del Environment solo se toma POS_ARCA.
func TestParsearUnidad(t *testing.T) {
	casos := []struct {
		nombre, salida string
		quiero         d.Unidad
	}{
		{"cargada", "LoadState=loaded\nUser=pos\nSupplementaryGroups=lp dialout\nEnvironment=POS_ARCA=homologacion POS_MP_TOKEN=APP_USR-1\nMainPID=4242\n",
			d.Unidad{Existe: true, Usuario: "pos", GruposSuplementarios: []string{"lp", "dialout"}, POSARCA: "homologacion", MainPID: 4242}},
		{"entre comillas", "LoadState=loaded\nUser=pos\nSupplementaryGroups=\nEnvironment=\"POS_ARCA=produccion\" \"X=y\"\nMainPID=0\n",
			d.Unidad{Existe: true, Usuario: "pos", POSARCA: "produccion"}},
		{"sin unidad", "LoadState=not-found\nUser=\nSupplementaryGroups=\nEnvironment=\nMainPID=0\n", d.Unidad{}},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			got := d.ParsearUnidad(c.salida)
			if got.Existe != c.quiero.Existe || got.Usuario != c.quiero.Usuario || got.POSARCA != c.quiero.POSARCA ||
				got.MainPID != c.quiero.MainPID || strings.Join(got.GruposSuplementarios, ",") != strings.Join(c.quiero.GruposSuplementarios, ",") {
				t.Errorf("got %+v, quiero %+v", got, c.quiero)
			}
		})
	}
}

// delete0 quita un nodo del falso: se emula reemplazándolo por uno inexistente.
func delete0(s *falso.Sistema, ruta string) { s.Quitar(ruta) }
