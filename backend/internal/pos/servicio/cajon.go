package servicio

import (
	"context"
	"errors"
	"pos/backend/internal/shared/operador"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/registro"
)

const entidadCajon = "cajon"

type detalleCajonAbierto struct {
	Origen     string `json:"origen"`
	PorPermiso bool   `json:"por_permiso,omitempty"` // sin PIN, por el permiso del cajero
}

// AbrirCajonSinVenta abre el cajón sin venta ni movimiento (tecla G, RF-39, RN-21, ADR 0020):
// exige PIN del Dueño (o el permiso del cajero) fuera de la transacción, funciona con o sin turno abierto,
// audita CAJON_ABIERTO y publica CajonAperturaPedida (60 s).
func (s *Servicio) AbrirCajonSinVenta(ctx context.Context, pin registro.Secreto) error {
	disp, err := dispositivoDe(ctx)
	if err != nil {
		return err
	}
	if s.outbox == nil {
		return errors.New("pos: publicador de outbox sin configurar")
	}

	var operadorID int64
	if err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		var err error
		operadorID, err = s.repo.DuenoConPIN(ctx, q)
		return err
	}); err != nil {
		return err
	}
	operadorID = operador.ID(ctx, operadorID)

	faltaPIN := dominio.PINRequerido("Ingresá el PIN del Dueño para abrir el cajón.")
	aut, err := s.autorizarConPermiso(ctx, PermisoAbrirCajon, AccionCajonAbierto, operadorID, disp.ID, pin, faltaPIN)
	if err != nil {
		return err
	}

	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		if err := s.revalidarPermiso(ctx, tx, aut, PermisoAbrirCajon, faltaPIN); err != nil {
			return err
		}
		if _, err := s.aud.Registrar(ctx, tx, auditoria.Entrada{
			UsuarioID:     operadorID,
			AutorizadoPor: aut.dueno,
			DispositivoID: disp.ID,
			Accion:        AccionCajonAbierto,
			Entidad:       entidadCajon,
			EntidadID:     nil,
			Detalle:       detalleCajonAbierto{Origen: "caja", PorPermiso: aut.porPermiso},
		}); err != nil {
			return err
		}
		if _, err := s.outbox.Publicar(ctx, tx, EventoCajonAperturaPedida, payloadCajon{
			DispositivoID: disp.ID,
			VenceEn:       s.ahora().Add(VentanaCajon),
		}); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return err
	}
	s.outbox.Despertar()
	return nil
}
