package servicio

import (
	"context"
	"strings"

	"pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/operador"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/sesion"
)

// entidadLimiteDefecto es LOG_AUDITORIA.entidad del cambio del límite de deuda por defecto.
const entidadLimiteDefecto = "limite_fiado_defecto"

type detalleLimiteDefecto struct {
	AnteriorCentavos *dinero.Centavos `json:"anterior_centavos"`
	NuevoCentavos    *dinero.Centavos `json:"nuevo_centavos"`
}

// LimiteFiadoDefecto es el límite de deuda que toma un cliente nuevo; nil = sin límite (RF-71).
func (s *Servicio) LimiteFiadoDefecto(ctx context.Context) (*dinero.Centavos, error) {
	return s.repo.LimiteFiadoDefecto(ctx, s.base.Lector())
}

// FijarLimiteFiadoDefecto guarda (o quita, con nil) el límite de los clientes nuevos con el PIN del Dueño y lo
// audita (RN-21). No cambia a los clientes que ya existen.
func (s *Servicio) FijarLimiteFiadoDefecto(ctx context.Context, limite *dinero.Centavos, pin registro.Secreto) error {
	if limite != nil && (*limite <= 0 || *limite > dinero.MaxImporteCentavos) {
		return dominio.DatosInvalidos("El límite tiene que ser mayor a $0 y hasta $100.000.000. Para no poner límite, dejalo vacío.")
	}
	disp, ok := sesion.DispositivoDe(ctx)
	if !ok {
		return ErrSinDispositivo
	}
	usuarioID, err := s.repo.DuenoConPIN(ctx, s.base.Lector())
	if err != nil {
		return err
	}
	usuarioID = operador.ID(ctx, usuarioID)
	var autorizo int64
	// Con el Dueño verificado en esta pantalla no se vuelve a escribir el PIN (RN-21).
	if strings.TrimSpace(string(pin)) == "" && s.duenoVerificado(ctx) {
		autorizo = usuarioID
	} else if autorizo, err = s.autorizarConPIN(ctx, auditoria.AccionConfiguracionCambiada,
		"Ingresá el PIN del Dueño para cambiar el límite de fiado.", usuarioID, pin); err != nil {
		return err
	}
	return s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		previo, err := s.repo.LimiteFiadoDefecto(ctx, tx)
		if err != nil {
			return err
		}
		if previo == limite || (previo != nil && limite != nil && *previo == *limite) {
			return nil
		}
		if err := s.repo.GuardarLimiteFiadoDefecto(ctx, tx, limite, s.reloj.Ahora()); err != nil {
			return err
		}
		_, err = s.aud.Registrar(ctx, tx, auditoria.Entrada{
			UsuarioID: usuarioID, AutorizadoPor: &autorizo, DispositivoID: disp.ID,
			Accion: auditoria.AccionConfiguracionCambiada, Entidad: entidadLimiteDefecto,
			Detalle: detalleLimiteDefecto{AnteriorCentavos: previo, NuevoCentavos: limite},
		})
		return err
	})
}

// duenoVerificado dice si el Dueño ya entró con su PIN en esta pantalla (lo sabe *usuarios.Servicio).
func (s *Servicio) duenoVerificado(ctx context.Context) bool {
	e, ok := s.pin.(interface{ Exento(context.Context) bool })
	return ok && e.Exento(ctx)
}
