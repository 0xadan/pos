package servicio

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"pos/backend/internal/ofertas/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/solicitud"
)

// El alta de una oferta con la clave del envío (RNF-08), desde la PC y desde el celular: repetirla devuelve la que ya
// se creó, sin escribir nada.

// crearUnaVez es Crear con la clave del envío. Con otros datos es clave_repetida.
func (s *Servicio) crearUnaVez(ctx context.Context, p PedidoOferta, clave string) (Oferta, error) {
	if !solicitud.ClaveValida(clave) {
		return Oferta{}, dominio.DatosInvalidos("La clave de la solicitud no es válida.")
	}
	huella, err := huellaAlta(p)
	if err != nil {
		return Oferta{}, err
	}
	o, _, err := s.crearConClave(ctx, clave, huella, func() (PedidoOferta, error) { return p, nil }, nil)
	return o, err
}

// huellaAlta resume todos los datos de la oferta. El PIN y el permiso para forzar el piso no son datos de la oferta:
// quedan afuera, y así nada derivado del PIN llega a la base.
func huellaAlta(p PedidoOferta) (string, error) {
	p.PIN, p.ForzarBajoPiso, p.OfertaID, p.ClaveSolicitud = "", false, 0, nil
	p.Titulo = strings.TrimSpace(p.Titulo)
	p.VigenciaDesde, p.VigenciaHasta = p.VigenciaDesde.UTC(), p.VigenciaHasta.UTC()
	if p.Estado == "" {
		p.Estado = EstadoActiva
	}
	return huellaDe("ALTA_PC", p)
}

func huellaDe(partes ...any) (string, error) {
	b, err := json.Marshal(partes)
	if err != nil {
		return "", fmt.Errorf("armar la huella: %w", err)
	}
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:]), nil
}

// yaCargada corta el alta dentro de la transacción: esa clave ya dejó una oferta.
type yaCargada struct{ id int64 }

func (yaCargada) Error() string { return "oferta ya cargada" }

func (s *Servicio) solicitudPrevia(ctx context.Context, q db.Ejecutor, clave, huella string) error {
	id, guardada, hay, err := s.repo.SolicitudDeClave(ctx, q, clave)
	switch {
	case err != nil || !hay:
		return err
	case guardada != huella:
		return dominio.NuevoError("clave_repetida", "Ese pedido ya se usó con otros datos. Probá de nuevo.")
	}
	return yaCargada{id}
}

// crearConClave da de alta una oferta una sola vez por clave; repetida = ya estaba y no se escribió nada. preparar arma
// el pedido solo si la clave es nueva, y tras (opcional) corre en la transacción del alta.
func (s *Servicio) crearConClave(ctx context.Context, clave, huella string, preparar func() (PedidoOferta, error),
	tras func(tx db.Ejecutor, id int64, o dominio.Oferta) error) (o Oferta, repetida bool, err error) {
	// Antes de evaluar: una clave repetida no vuelve a pasar por el piso. Se mira otra vez al escribir.
	err = s.base.EnLectura(ctx, func(q db.Ejecutor) error { return s.solicitudPrevia(ctx, q, clave, huella) })
	if err == nil {
		var pedido PedidoOferta
		if pedido, err = preparar(); err == nil {
			o, err = s.crear(ctx, pedido, "MANUAL",
				func(tx db.Ejecutor, _ dominio.Oferta) error { return s.solicitudPrevia(ctx, tx, clave, huella) },
				func(tx db.Ejecutor, id int64, o dominio.Oferta, _ dominio.Evaluacion) error {
					if err := s.repo.FijarSolicitud(ctx, tx, id, clave, huella); err != nil || tras == nil {
						return err
					}
					return tras(tx, id, o)
				})
		}
	}
	if previa, ok := errors.AsType[yaCargada](err); ok {
		o, err = s.Oferta(ctx, previa.id)
		return o, true, err
	}
	return o, false, err
}
