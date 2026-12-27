package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"sync/atomic"

	catalogo "pos/backend/internal/catalogo/servicio"
	"pos/backend/internal/hardware"
	hwdominio "pos/backend/internal/hardware/dominio"
	hwservicio "pos/backend/internal/hardware/servicio"
	pagosdominio "pos/backend/internal/pagos/dominio"
	pagos "pos/backend/internal/pagos/servicio"
	pos "pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/atajos"
	"pos/backend/internal/shared/configuracion"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/flags"
	"pos/backend/internal/shared/outbox"
	"pos/backend/internal/shared/tiemporeal"
)

// avisoConfiguracion es el tipo del mensaje de /ws tras un guardado.
const avisoConfiguracion = "configuracion_cambiada"

// armarConfiguracion registra las secciones editables y a quién aplica cada
// cambio en caliente (T-PC1-24, RNF-10).
func armarConfiguracion(base *db.Base, dir string, ini *arranque, vigentes *flags.Vigente, teclas *atomic.Pointer[atajos.Mapa],
	cobrosVigentes *atomic.Pointer[pagosdominio.ConfigCobrosRecibidos],
	svcPOS *pos.Servicio, modHardware *hardware.Modulo, etiquetas *hwservicio.ImpresoraEtiquetas,
	svcCatalogo *catalogo.Servicio, cola *outbox.Outbox, dirDatos, dirSecretos string,
) (*configuracion.Servicio, error) {
	secFlags := configuracion.SeccionFlags(func(f flags.Features) error {
		if err := svcPOS.FijarImpresion(f.ImpresionModo, f.ImpresionDefault); err != nil {
			return err
		}
		svcPOS.FijarFormatoBalanza(formatoBalanzaDe(f.BalanzaEAN))
		vigentes.Fijar(f)
		return nil
	})
	comercio, err := seccionComercio(modHardware, svcCatalogo)
	if err != nil {
		return nil, err
	}
	impresora, err := seccionImpresora(modHardware, etiquetas)
	if err != nil {
		return nil, err
	}
	cobrosRecibidos, err := seccionCobrosRecibidos(cobrosVigentes)
	if err != nil {
		return nil, err
	}
	balanza, err := seccionBalanza(svcCatalogo, cola, dirDatos, dirSecretos, dir)
	if err != nil {
		return nil, err
	}
	recargos, err := seccionRecargosCuotas(svcPOS, dir)
	if err != nil {
		return nil, err
	}
	return configuracion.Nuevo(base, dir, ini.usuarios, ini.auditoria,
		secFlags, comercio, impresora, cobrosRecibidos, balanza, recargos, configuracion.SeccionAtajos(func(m atajos.Mapa) { teclas.Store(&m) }))
}

func seccionCobrosRecibidos(vigente *atomic.Pointer[pagosdominio.ConfigCobrosRecibidos]) (configuracion.Seccion, error) {
	porDefecto, err := pagos.SerializarConfigCobrosRecibidos(pagosdominio.ConfigCobrosRecibidosPorDefecto())
	return configuracion.Seccion{
		Nombre:     "cobros_recibidos",
		Archivo:    "cobros_recibidos.json",
		PorDefecto: porDefecto,
		Validar: func(anterior, nuevo []byte) ([]byte, error) {
			c, err := pagos.DecodificarConfigCobrosRecibidos(conLoAnterior(anterior, nuevo))
			if err != nil {
				return nil, err
			}
			return pagos.SerializarConfigCobrosRecibidos(c)
		},
		Aplicar: func(b []byte) error {
			c, err := pagos.DecodificarConfigCobrosRecibidos(b)
			if err != nil {
				return err
			}
			vigente.Store(&c)
			return nil
		},
	}, err
}

func seccionComercio(modHardware *hardware.Modulo, svcCatalogo *catalogo.Servicio) (configuracion.Seccion, error) {
	porDefecto, err := hwservicio.SerializarComercio(hwdominio.Comercio{})
	return configuracion.Seccion{
		Nombre:     "comercio",
		Archivo:    "comercio.json",
		PorDefecto: porDefecto,
		Validar: func(anterior, nuevo []byte) ([]byte, error) {
			c, err := hwservicio.DecodificarComercio(nuevo)
			if err != nil {
				return nil, err
			}
			return hwservicio.SerializarComercio(hwservicio.CompletarMensajePie(anterior, nuevo, c))
		},
		Aplicar: func(b []byte) error {
			c, err := hwservicio.DecodificarComercio(b)
			if err != nil {
				return err
			}
			if err := modHardware.FijarComercio(c); err != nil {
				return err
			}
			svcCatalogo.FijarComercio(c.NombreFantasia) // encabezado del pedido al proveedor (RF-90)
			return nil
		},
	}, err
}

func seccionImpresora(modHardware *hardware.Modulo, etiquetas *hwservicio.ImpresoraEtiquetas) (configuracion.Seccion, error) {
	porDefecto, err := hwservicio.SerializarConfigImpresora(hwdominio.ConfigImpresoraPorDefecto())
	return configuracion.Seccion{
		Nombre:     "impresora",
		Archivo:    "impresora.json",
		PorDefecto: porDefecto,
		Validar: func(_, nuevo []byte) ([]byte, error) {
			c, err := hwservicio.DecodificarConfigImpresora(nuevo)
			if err != nil {
				return nil, err
			}
			return hwservicio.SerializarConfigImpresora(c)
		},
		Aplicar: func(b []byte) error {
			c, err := hwservicio.DecodificarConfigImpresora(b)
			if err != nil {
				return err
			}
			if err := modHardware.FijarConfig(c); err != nil {
				return err
			}
			return etiquetas.FijarConfig(c)
		},
	}, err
}

// avisarConfiguracion publica el cambio a las pantallas conectadas.
func avisarConfiguracion(difusor *tiemporeal.Difusor, logger *slog.Logger) func(string) {
	return func(seccion string) {
		if err := difusor.Publicar(avisoConfiguracion, map[string]string{"seccion": seccion}); err != nil {
			logger.Error("no se pudo avisar el cambio de configuración", "seccion", seccion, "error", err)
		}
	}
}

// seccionRecargosCuotas es recargos_cuotas.json: el recargo por cantidad de cuotas (RF-53).
func seccionRecargosCuotas(svcPOS *pos.Servicio, dir string) (configuracion.Seccion, error) {
	porDefecto, err := serializarRecargosCuotas(nil)
	// Lo guardado rige desde el arranque. Uno ilegible deja la tabla vacía y queda en el registro.
	if b, errLeer := os.ReadFile(filepath.Join(dir, "recargos_cuotas.json")); errLeer == nil {
		if t, errDec := decodificarRecargosCuotas(b); errDec != nil {
			slog.Warn("recargos por cuotas: recargos_cuotas.json inválido; no se usa", "error", errDec)
		} else {
			svcPOS.FijarRecargosCuotas(t)
		}
	} else if !errors.Is(errLeer, fs.ErrNotExist) {
		return configuracion.Seccion{}, fmt.Errorf("leer recargos_cuotas.json: %w", errLeer)
	}
	return configuracion.Seccion{
		Nombre:     "recargos_cuotas",
		Archivo:    "recargos_cuotas.json",
		PorDefecto: porDefecto,
		Validar: func(_, nuevo []byte) ([]byte, error) {
			t, err := decodificarRecargosCuotas(nuevo)
			if err != nil {
				return nil, err
			}
			return serializarRecargosCuotas(t)
		},
		Aplicar: func(b []byte) error {
			t, err := decodificarRecargosCuotas(b)
			if err != nil {
				return err
			}
			svcPOS.FijarRecargosCuotas(t)
			return nil
		},
	}, err
}

// conLoAnterior completa las claves que el pedido no manda con las que ya estaban (la pantalla edita solo el
// intervalo y no tiene que volver el margen de aviso a sus valores por defecto). Ante un JSON raro devuelve nuevo.
func conLoAnterior(anterior, nuevo []byte) []byte {
	var a, n map[string]json.RawMessage
	if json.Unmarshal(anterior, &a) != nil || json.Unmarshal(nuevo, &n) != nil || n == nil {
		return nuevo
	}
	for k, v := range a {
		if _, ok := n[k]; !ok && (k == "monto_cercano_pb" || k == "monto_cercano_centavos") {
			n[k] = v
		}
	}
	b, err := json.Marshal(n)
	if err != nil {
		return nuevo
	}
	return b
}
