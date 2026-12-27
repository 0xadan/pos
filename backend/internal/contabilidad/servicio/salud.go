package servicio

import (
	"context"
	"log/slog"
	"slices"
	"strings"
	"time"

	"pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/shared/db"
)

// Disco es el puerto que mide el espacio de la partición de ruta.
type Disco interface {
	Espacio(ruta string) (libre, total uint64, err error)
}

// FuenteBackups es lo que contabilidad lee de backups (lo implementa cmd/server).
type FuenteBackups interface {
	// Ultimo devuelve el último backup registrado; nil = no hay.
	Ultimo(ctx context.Context) (*dominio.EstadoBackup, error)
	// DeTurno devuelve el backup de un Z; nil = sin dato.
	DeTurno(ctx context.Context, turnoID int64) (*dominio.EstadoBackup, error)
}

// FuenteFiscal es lo que contabilidad lee de fiscal (lo implementa cmd/server).
type FuenteFiscal interface {
	// Certificados devuelve el vencimiento de los CUIT activos con certificado.
	Certificados(ctx context.Context) ([]dominio.CertificadoCUIT, error)
	// PendientesCAE cuenta los comprobantes sin CAE que esperan al Dueño, sin los rechazados (van en Rechazadas).
	PendientesCAE(ctx context.Context) (int, error)
	// Topes devuelve el % del tope anual de cada CUIT.
	Topes(ctx context.Context) ([]dominio.TopeCUIT, error)
	// Rechazadas devuelve las facturas que ARCA rechazó y siguen sin resolver (sin NumeroTicket).
	Rechazadas(ctx context.Context) ([]dominio.FacturaRechazada, error)
}

// FuenteImpresora dice si la PC puede usar la impresora (lo implementa cmd/server, sin imprimir nada).
type FuenteImpresora interface {
	Falla() bool
}

// FuentePruebaRestauracion dice si pasó más de un mes sin una restauración exitosa (lo implementa cmd/server).
type FuentePruebaRestauracion interface {
	PruebaPendiente(ahora time.Time) (bool, error)
}

// FuenteReloj dice si la PC confirmó la hora por red; sabe = false si no se pudo averiguar (lo implementa cmd/server).
type FuenteReloj func(ctx context.Context) (confirmada, sabe bool)

// salud agrupa lo conectado con ConSalud.
type salud struct {
	disco     Disco
	rutaDatos string
	backups   FuenteBackups
	fiscal    FuenteFiscal
	cfg       dominio.ConfigSalud
	prueba    FuentePruebaRestauracion // nil = sin aviso mensual
	impresora FuenteImpresora          // nil = sin aviso
	reloj     FuenteReloj              // nil = sin aviso
}

// ConSalud conecta las fuentes de los avisos de salud (RF-75). Sin esto, los avisos salen vacíos.
func (s *Servicio) ConSalud(d Disco, rutaDatos string, b FuenteBackups, f FuenteFiscal, cfg dominio.ConfigSalud) *Servicio {
	s.salud = &salud{disco: d, rutaDatos: rutaDatos, backups: b, fiscal: f, cfg: cfg}
	return s
}

// FuenteAvisos suma avisos de la pantalla «Hoy» que no salen de contabilidad.
type FuenteAvisos func(ctx context.Context) ([]dominio.Aviso, error)

// ConAvisosExtra agrega una fuente de avisos. Van en Avisos (la pantalla), no en la previa ni en el Z.
func (s *Servicio) ConAvisosExtra(f ...FuenteAvisos) *Servicio {
	s.avisosExtra = append(s.avisosExtra, f...)
	return s
}

// ConPruebaRestauracion suma el aviso mensual de restauración de prueba (RF-25). Va después de ConSalud.
func (s *Servicio) ConPruebaRestauracion(f FuentePruebaRestauracion) *Servicio {
	if s.salud != nil {
		s.salud.prueba = f
	}
	return s
}

// ConImpresora suma el aviso de impresora. Va después de ConSalud.
func (s *Servicio) ConImpresora(f FuenteImpresora) *Servicio {
	if s.salud != nil {
		s.salud.impresora = f
	}
	return s
}

// ConReloj suma el aviso de la hora de la PC (RNF-15). Va después de ConSalud.
func (s *Servicio) ConReloj(f FuenteReloj) *Servicio {
	if s.salud != nil {
		s.salud.reloj = f
	}
	return s
}

// omitida registra que una fuente falló (solo el nombre de la fuente; nunca el texto del error, que puede traer rutas).
func omitida(fuente string, _ error) {
	slog.Warn("salud: fuente omitida", "fuente", fuente)
}

// Avisos junta los avisos de salud y los extra: graves primero y después por código. Una fuente que falla se
// omite. Siempre devuelve una lista (vacía si no hay problemas).
func (s *Servicio) Avisos(ctx context.Context) ([]dominio.Aviso, error) {
	out, err := s.avisosDeSalud(ctx)
	if err != nil {
		return out, err
	}
	for _, f := range s.avisosExtra {
		if extra, err := f(ctx); err != nil {
			omitida("avisos extra", err)
		} else {
			out = append(out, extra...)
		}
	}
	ordenarAvisos(out)
	return out, ctx.Err()
}

func ordenarAvisos(out []dominio.Aviso) {
	slices.SortStableFunc(out, func(a, b dominio.Aviso) int {
		if ga, gb := a.Nivel == dominio.NivelGrave, b.Nivel == dominio.NivelGrave; ga != gb {
			if ga {
				return -1
			}
			return 1
		}
		return strings.Compare(a.Codigo, b.Codigo)
	})
}

func (s *Servicio) avisosDeSalud(ctx context.Context) ([]dominio.Aviso, error) {
	out := []dominio.Aviso{}
	h := s.salud
	if h == nil {
		return out, nil
	}
	if h.backups != nil {
		if b, err := h.backups.Ultimo(ctx); err != nil {
			omitida("backups", err)
		} else {
			if a := dominio.AvisoBackup(b); a != nil {
				out = append(out, *a)
			}
			if h.prueba != nil {
				if pendiente, err := h.prueba.PruebaPendiente(s.reloj.Ahora()); err != nil {
					omitida("restauración de prueba", err)
				} else if a := dominio.AvisoRestauracionPrueba(b, pendiente); a != nil {
					// Sin «dias» = nunca se probó (o la fuente no lo sabe).
					if f, ok := h.prueba.(interface {
						DiasSinProbar(time.Time) (int, bool)
					}); ok {
						if dias, hay := f.DiasSinProbar(s.reloj.Ahora()); hay {
							a.Datos["dias"] = dias
						}
					}
					out = append(out, *a)
				}
			}
		}
	}
	if h.disco != nil {
		if libre, total, err := h.disco.Espacio(h.rutaDatos); err != nil {
			omitida("disco", err)
		} else if a := dominio.AvisoDisco(libre, total, h.cfg.DiscoLibreMinPB); a != nil {
			out = append(out, *a)
		}
	}
	if h.fiscal != nil {
		if certs, err := h.fiscal.Certificados(ctx); err != nil {
			omitida("certificados", err)
		} else {
			ahora := s.reloj.Ahora()
			for _, c := range certs {
				if a := dominio.AvisoCertificado(c.CUIT, c.RazonSocial, c.Vence, ahora); a != nil {
					out = append(out, *a)
				}
			}
		}
		if n, err := h.fiscal.PendientesCAE(ctx); err != nil {
			omitida("comprobantes", err)
		} else if a := dominio.AvisoPendienteCAE(n); a != nil {
			out = append(out, *a)
		}
		if a, err := s.avisoRechazadas(ctx, h.fiscal); err != nil {
			omitida("rechazadas", err)
		} else if a != nil {
			out = append(out, *a)
		}
		if topes, err := h.fiscal.Topes(ctx); err != nil {
			omitida("topes", err)
		} else {
			for _, t := range topes {
				if a := dominio.AvisoTope(t); a != nil {
					out = append(out, *a)
				}
			}
		}
	}
	if h.impresora != nil {
		if a := dominio.AvisoImpresora(h.impresora.Falla()); a != nil {
			out = append(out, *a)
		}
	}
	ordenarAvisos(out)
	return out, ctx.Err()
}

// avisoRechazadas completa el número de ticket de cada factura rechazada.
func (s *Servicio) avisoRechazadas(ctx context.Context, f FuenteFiscal) (*dominio.Aviso, error) {
	l, err := f.Rechazadas(ctx)
	if err != nil {
		return nil, err
	}
	for i := range l {
		if l[i].VentaID == 0 {
			continue
		}
		if l[i].NumeroTicket, err = s.repo.NumeroTicket(ctx, s.base.Lector(), l[i].VentaID); err != nil {
			return nil, err
		}
	}
	return dominio.AvisoFacturasRechazadas(l), nil
}

// avisosSinFallar es para la previa y el Z: un fallo nunca frena el cierre.
func (s *Servicio) avisosSinFallar(ctx context.Context) []dominio.Aviso {
	av, err := s.avisosDeSalud(ctx)
	if err != nil {
		omitida("avisos", err)
		return []dominio.Aviso{}
	}
	return av
}

// backupDelTurno es el estado del backup de un Z, para su respuesta y para el resumen diario. Un fallo al leerlo
// es SIN_DATO: nunca frena el cierre.
func (s *Servicio) backupDelTurno(ctx context.Context, turnoID int64) dominio.BackupResumen {
	var bk *dominio.EstadoBackup
	if h := s.salud; h != nil && h.backups != nil {
		var err error
		if bk, err = h.backups.DeTurno(ctx, turnoID); err != nil {
			omitida("backups", err)
			bk = nil
		}
	}
	estado := dominio.EstadoBackupResumen(bk)
	return dominio.BackupResumen{Estado: estado, Texto: dominio.TextoBackupResumen(estado)}
}

// ResumenDiario arma el resumen de un turno cerrado (RF-58): ventas por medio, diferencia de caja, % de tope por
// CUIT y estado del backup, con el texto y el enlace de WhatsApp. Solo lectura. Abierto o inexistente: ErrCierreNoExiste.
func (s *Servicio) ResumenDiario(ctx context.Context, turnoID int64) (dominio.ResumenDiario, error) {
	var cierre dominio.CierreTurno
	var resumen dominio.ResumenTurno
	err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		var err error
		if cierre, err = s.repo.ObtenerCierre(ctx, q, turnoID); err != nil {
			return err
		}
		resumen, err = s.resumenEntero(ctx, q, turnoID, cierre.Cierre)
		return err
	})
	if err != nil {
		return dominio.ResumenDiario{}, err
	}
	medios := resumen.VentasPorMedio
	if medios == nil {
		medios = []dominio.VentasMedio{}
	}
	topes := []dominio.TopeCUIT{}
	if h := s.salud; h != nil {
		if h.fiscal != nil {
			if t, err := h.fiscal.Topes(ctx); err != nil {
				omitida("topes", err)
			} else if t != nil {
				topes = t
			}
		}
	}
	r := dominio.ResumenDiario{
		TurnoID: turnoID, Cierre: cierre.Cierre, VentasPorMedio: medios,
		DiferenciaCentavos: cierre.DiferenciaCentavos, Topes: topes,
		Backup: s.backupDelTurno(ctx, turnoID),
	}
	comercio := ""
	if s.nombreComercio != nil {
		comercio = s.nombreComercio()
	}
	r.Texto = dominio.TextoResumen(dominio.DatosResumen{
		Comercio: comercio, Cierre: r.Cierre, CantidadVentas: resumen.CantidadVentas, VentasPorMedio: medios,
		DiferenciaCentavos: r.DiferenciaCentavos, Topes: topes, EstadoBackup: r.Backup.Estado,
	})
	r.URLWhatsApp = dominio.EnlaceWhatsApp(r.Texto)
	return r, nil
}

// ConNombreComercio fija de dónde sale el nombre del local del mensaje del resumen; se lee en cada pedido.
func (s *Servicio) ConNombreComercio(f func() string) *Servicio {
	s.nombreComercio = f
	return s
}
