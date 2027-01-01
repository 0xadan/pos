package servicio

import (
	"context"
	"strconv"
	"time"

	"pos/backend/internal/pagos/dominio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/registro"
)

// ErrCuentaInactiva: la cuenta está dada de baja, no admite comisiones nuevas.
var ErrCuentaInactiva = &dominio.Error{Codigo: "cuenta_inactiva", Mensaje: "Esa cuenta está dada de baja."}

// HistorialComisiones es lo que ve el Dueño de una cuenta (RN-26).
type HistorialComisiones struct {
	Vigentes  []dominio.ComisionCobro // una por medio y cuotas, la que rige hoy
	Historial []dominio.ComisionCobro // más nueva primero
	// Informadas es lo que cobra Mercado Pago según los pagos que informó, por medio y cuotas.
	Informadas []dominio.ComparacionComision
}

// CargarComision agrega una fila de comisión a una cuenta (RN-26). Pide el PIN
// del Dueño y audita CONFIGURACION_CAMBIADA en la misma transacción (RN-21).
// La primera fila de cuenta + medio (+ cuotas) puede traer una vigencia pasada;
// las siguientes rigen desde hoy o más adelante.
func (s *Servicio) CargarComision(ctx context.Context, cuentaID int64, d dominio.DatosComision, pin registro.Secreto) (dominio.ComisionCobro, error) {
	d, err := dominio.ValidarComision(d)
	if err != nil {
		return dominio.ComisionCobro{}, err
	}
	if err := s.base.EnLectura(ctx, func(q db.Ejecutor) error { return s.cuentaActivaComision(ctx, q, cuentaID) }); err != nil {
		return dominio.ComisionCobro{}, err
	}
	disp, operadorID, duenoID, err := s.verificarPIN(ctx, pin, "Ingresá el PIN del Dueño.")
	if err != nil {
		return dominio.ComisionCobro{}, err
	}

	var creada dominio.ComisionCobro
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		if err := s.cuentaActivaComision(ctx, tx, cuentaID); err != nil {
			return err
		}
		ahora := s.ahora()
		filas, err := s.repo.ListarComisiones(ctx, tx, cuentaID)
		if err != nil {
			return err
		}
		clave := dominio.CuotasEfectivas(d.Medio, d.Cuotas)
		var mismas []dominio.ComisionCobro
		for _, f := range filas {
			if f.Medio == d.Medio && dominio.CuotasEfectivas(f.Medio, f.Cuotas) == clave {
				mismas = append(mismas, f)
			}
		}
		desde := ahora
		if d.VigenteDesde != nil {
			desde = d.VigenteDesde.UTC().Truncate(time.Millisecond)
			if len(mismas) > 0 && desde.Before(ahora) {
				// Rige desde hoy: el día de hoy vale como ahora; antes de hoy, no.
				if desde.Before(inicioDiaLocal(ahora)) {
					return dominio.DatosInvalidos("Ya hay una comisión cargada: la nueva rige desde hoy o más adelante.")
				}
				desde = ahora
			}
		}
		var anterior any
		if t, ok := dominio.TarifaVigente(mismas, cuentaID, d.Medio, d.Cuotas, ahora); ok {
			anterior = int64(t.ComisionPB)
		}
		if creada, err = s.repo.InsertarComision(ctx, tx, cuentaID, d, desde, operadorID, ahora); err != nil {
			return err
		}
		if err := s.avisarComisiones(ctx, tx); err != nil {
			return err
		}
		entID := cuentaID
		aut := duenoID
		detalle := map[string]any{
			"accion": "comision", "cuenta_cobro_id": cuentaID, "medio": d.Medio,
			"cuotas": d.Cuotas, "comision_pb_nueva": d.ComisionPB, "comision_pb_anterior": anterior,
			"vigente_desde": db.Fecha(desde),
		}
		_, err = s.aud.Registrar(ctx, tx, auditoria.Entrada{
			UsuarioID: operadorID, AutorizadoPor: &aut, DispositivoID: disp.ID,
			Accion: auditoria.AccionConfiguracionCambiada, Entidad: entidadCuenta, EntidadID: &entID, Detalle: detalle,
		})
		return err
	})
	return creada, err
}

func inicioDiaLocal(t time.Time) time.Time {
	l := t.In(dominio.ZonaBuenosAires)
	return time.Date(l.Year(), l.Month(), l.Day(), 0, 0, 0, 0, dominio.ZonaBuenosAires).UTC()
}

func (s *Servicio) cuentaActivaComision(ctx context.Context, q db.Ejecutor, id int64) error {
	c, ok, err := s.repo.ObtenerCuenta(ctx, q, id)
	if err != nil {
		return err
	}
	if !ok {
		return dominio.NoExiste("No encontramos esa cuenta de cobro.")
	}
	if !c.Activo {
		return ErrCuentaInactiva
	}
	return nil
}

// ListarComisiones devuelve las comisiones vigentes hoy y el historial de una cuenta.
func (s *Servicio) ListarComisiones(ctx context.Context, cuentaID int64) (HistorialComisiones, error) {
	var out HistorialComisiones
	err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		if _, ok, err := s.repo.ObtenerCuenta(ctx, q, cuentaID); err != nil {
			return err
		} else if !ok {
			return dominio.NoExiste("No encontramos esa cuenta de cobro.")
		}
		filas, err := s.repo.ListarComisiones(ctx, q, cuentaID)
		if err != nil {
			return err
		}
		ahora := s.ahora()
		visto := map[string]bool{}
		for i := len(filas) - 1; i >= 0; i-- {
			f := filas[i]
			out.Historial = append(out.Historial, f)
			k := f.Medio + "/" + strconv.Itoa(dominio.CuotasEfectivas(f.Medio, f.Cuotas))
			if visto[k] {
				continue
			}
			if t, ok := dominio.TarifaVigente(filasDe(filas, f), cuentaID, f.Medio, f.Cuotas, ahora); ok {
				visto[k] = true
				out.Vigentes = append(out.Vigentes, t)
			}
		}
		out.Informadas, err = s.compararComisiones(ctx, q, cuentaID, filas)
		return err
	})
	return out, err
}

func filasDe(filas []dominio.ComisionCobro, ref dominio.ComisionCobro) []dominio.ComisionCobro {
	var out []dominio.ComisionCobro
	for _, f := range filas {
		if f.Medio == ref.Medio && dominio.CuotasEfectivas(f.Medio, f.Cuotas) == dominio.CuotasEfectivas(ref.Medio, ref.Cuotas) {
			out = append(out, f)
		}
	}
	return out
}

// TodasLasComisiones devuelve todas las filas de todas las cuentas (lo usa el
// informe de rentabilidad de pos).
func (s *Servicio) TodasLasComisiones(ctx context.Context) ([]dominio.ComisionCobro, error) {
	var out []dominio.ComisionCobro
	err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		var err error
		out, err = s.repo.ListarComisiones(ctx, q, 0)
		return err
	})
	return out, err
}
