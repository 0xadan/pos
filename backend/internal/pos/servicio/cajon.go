package servicio

import (
	"context"
	"errors"
	"strings"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/registro"
)

const entidadCajon = "cajon"

type detalleCajonAbierto struct {
	Origen string `json:"origen"`
}

// AbrirCajonSinVenta abre el cajón sin venta ni movimiento (tecla G, RF-39, RN-21, ADR 0020):
// exige PIN del Dueño fuera de la transacción, funciona con o sin turno abierto,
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

	if strings.TrimSpace(string(pin)) == "" {
		return dominio.PINRequerido("Ingresá el PIN del Dueño para abrir el cajón.")
	}
	if s.pin == nil {
		return dominio.ErrFaltaDueno
	}
	duenoID, err := s.pin.VerificarDueno(ctx, AccionCajonAbierto, operadorID, disp.ID, pin)
	if err != nil {
		return err
	}

	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		aut := duenoID
		if _, err := s.aud.Registrar(ctx, tx, auditoria.Entrada{
			UsuarioID:     operadorID,
			AutorizadoPor: &aut,
			DispositivoID: disp.ID,
			Accion:        AccionCajonAbierto,
			Entidad:       entidadCajon,
			EntidadID:     nil,
			Detalle:       detalleCajonAbierto{Origen: "caja"},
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
