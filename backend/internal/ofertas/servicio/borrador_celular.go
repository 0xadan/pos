package servicio

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"pos/backend/internal/ofertas/dominio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/operador"
	"pos/backend/internal/shared/sesion"
)

// Ofertas en borrador desde el celular (RF-99, RN-25, RN-30): el Encargado ve y toca solo las suyas; el Dueño, todos
// los borradores. Nunca se activan ni se guardan bajo el piso desde acá.

const maxClaveBorrador = 100

// OfertaCelular es una oferta como la necesita el celular: con las activas que se le pisan y si se puede editar.
type OfertaCelular struct {
	Oferta
	Editable  bool
	SePisaCon []Conflicto
}

// editableEnCelular: de precio o por cantidad, de un solo producto y sin grupo.
func editableEnCelular(o dominio.Oferta) bool {
	return (o.Tipo == dominio.TipoPrecio || o.Tipo == dominio.TipoCantidad) && !o.DeGrupo() && len(o.Items) == 1
}

// alcanza dice si quien opera puede ver esa oferta: el Dueño cualquiera, el resto solo la suya.
func alcanza(ctx context.Context, armadaPorID int64) bool {
	op, ok := operador.De(ctx)
	return ok && (op.Rol == operador.RolDueno || (op.UsuarioID != 0 && op.UsuarioID == armadaPorID))
}

func errYaNoEsBorrador() error {
	return dominio.NuevoError("ya_no_es_borrador", "El Dueño ya activó o terminó esa oferta.")
}

// controlBorrador es el control de autor, estado y forma de una oferta que se toca desde el celular.
func controlBorrador(ctx context.Context, g Guardada) error {
	switch {
	case !alcanza(ctx, g.ArmadaPorID):
		return errNoExiste()
	case g.Estado != EstadoBorrador:
		return errYaNoEsBorrador()
	case !editableEnCelular(g.Oferta):
		return dominio.NuevoError("solo_en_pc", "Esta oferta se edita en la PC.")
	}
	return nil
}

// sinPorcentaje cambia el texto del piso: el de la PC dice el mínimo (RN-30).
func sinPorcentaje(err error) error {
	if e, ok := errors.AsType[*dominio.Error](err); ok && e.Codigo == dominio.CodigoBajoPiso {
		return dominio.NuevoError(dominio.CodigoBajoPiso, "Queda por debajo del mínimo. Probá con un precio más alto.")
	}
	return err
}

// borrador deja el pedido del celular como se guarda: BORRADOR, un producto, sin forzar ni PIN y con el margen del
// sistema. Sin título va el nombre del producto.
func (s *Servicio) borrador(ctx context.Context, p PedidoOferta) (PedidoOferta, error) {
	if (p.Tipo != dominio.TipoPrecio && p.Tipo != dominio.TipoCantidad) || len(p.Items) != 1 || p.Items[0].ProductoID <= 0 {
		return p, dominio.DatosInvalidos("Los datos enviados no son válidos.")
	}
	p.Estado, p.ForzarBajoPiso, p.PIN, p.MargenMinimoPB, p.GrupoPrecioID = EstadoBorrador, false, "", nil, 0
	if strings.TrimSpace(p.Titulo) == "" {
		id := p.Items[0].ProductoID
		err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
			datos, err := s.cat.ProductosParaOferta(ctx, q, []int64{id})
			p.Titulo = datos[id].Nombre
			return err
		})
		if err != nil {
			return p, err
		}
	}
	return p, nil
}

func (s *Servicio) vistaCelular(ctx context.Context, o Oferta) (OfertaCelular, error) {
	pisa, err := s.SePisaCon(ctx, o.Oferta, o.ID)
	return OfertaCelular{Oferta: o, Editable: editableEnCelular(o.Oferta), SePisaCon: pisa}, err
}

// BorradoresCelular lista los borradores que alcanza quien opera, el más nuevo primero.
func (s *Servicio) BorradoresCelular(ctx context.Context) ([]OfertaCelular, error) {
	todas, err := s.Ofertas(ctx, EstadoBorrador)
	if err != nil {
		return nil, err
	}
	out := []OfertaCelular{}
	for _, o := range todas {
		if !alcanza(ctx, o.ArmadaPorID) {
			continue
		}
		v, err := s.vistaCelular(ctx, o)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, nil
}

// BorradorCelular devuelve un borrador; lo ajeno y lo que ya no es borrador no existe.
func (s *Servicio) BorradorCelular(ctx context.Context, id int64) (OfertaCelular, error) {
	o, err := s.Oferta(ctx, id)
	if err != nil {
		return OfertaCelular{}, err
	}
	if o.Estado != EstadoBorrador || !alcanza(ctx, o.ArmadaPorID) {
		return OfertaCelular{}, errNoExiste()
	}
	return s.vistaCelular(ctx, o)
}

// VistaCelular completa una oferta recién guardada.
func (s *Servicio) VistaCelular(ctx context.Context, o Oferta) (OfertaCelular, error) {
	return s.vistaCelular(ctx, o)
}

// SimularBorradorCelular evalúa sin guardar. Con OfertaID propia usa su margen si es mayor que el del sistema.
func (s *Servicio) SimularBorradorCelular(ctx context.Context, p PedidoOferta) (dominio.Evaluacion, []Conflicto, error) {
	p, err := s.borrador(ctx, p)
	if err != nil {
		return dominio.Evaluacion{}, nil, err
	}
	if p.OfertaID > 0 {
		g, ok, err := s.repo.Leer(ctx, s.base.Lector(), p.OfertaID)
		if err != nil {
			return dominio.Evaluacion{}, nil, err
		}
		if ok && alcanza(ctx, g.ArmadaPorID) {
			m := max(g.MargenMinimoPB, s.margenPB)
			p.MargenMinimoPB = &m
		}
	}
	o, ev, err := s.simular(ctx, p)
	if err != nil {
		return dominio.Evaluacion{}, nil, err
	}
	pisa, err := s.SePisaCon(ctx, o, p.OfertaID)
	return ev, pisa, err
}

// huellaBorrador incluye a quien pide: la misma clave de otra persona es otro pedido.
func huellaBorrador(usuarioID int64, p PedidoOferta) (string, error) {
	b, err := json.Marshal([]any{usuarioID, p.Titulo, p.Tipo, p.Items[0].ProductoID, p.PrecioCentavos, p.CantidadMinima,
		p.VigenciaDesde.UTC(), p.VigenciaHasta.UTC(), p.DiasSemana})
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

// auditarBorrador anota en la transacción lo que hace un Encargado (RN-21).
func (s *Servicio) auditarBorrador(ctx context.Context, tx db.Ejecutor, accion string, id int64, o dominio.Oferta) error {
	if !esEncargado(ctx) {
		return nil
	}
	disp, ok := sesion.DispositivoDe(ctx)
	if !ok {
		return ErrSinDispositivo
	}
	_, err := s.aud.Registrar(ctx, tx, auditoria.Entrada{
		UsuarioID: operador.ID(ctx, 0), DispositivoID: disp.ID, Accion: AccionOfertaBorrador, Entidad: "oferta", EntidadID: &id,
		Detalle: map[string]any{"accion": accion, "titulo": o.Titulo, "precio_centavos": int64(o.PrecioCentavos)},
	})
	return err
}

// CrearBorradorCelular da de alta un borrador una sola vez por clave; repetida = ya estaba y no se escribió nada.
func (s *Servicio) CrearBorradorCelular(ctx context.Context, p PedidoOferta, clave string) (Oferta, bool, error) {
	usuarioID := operador.ID(ctx, 0)
	if n := utf8.RuneCountInString(clave); n < 1 || n > maxClaveBorrador || usuarioID == 0 || len(p.Items) != 1 {
		return Oferta{}, false, dominio.DatosInvalidos("Los datos enviados no son válidos.")
	}
	huella, err := huellaBorrador(usuarioID, p)
	if err != nil {
		return Oferta{}, false, err
	}
	// Antes de evaluar: una clave repetida no vuelve a pasar por el piso. Se mira otra vez al escribir.
	var o Oferta
	err = s.base.EnLectura(ctx, func(q db.Ejecutor) error { return s.solicitudPrevia(ctx, q, clave, huella) })
	if err == nil {
		var pedido PedidoOferta
		if pedido, err = s.borrador(ctx, p); err == nil {
			o, err = s.crear(ctx, pedido, "MANUAL",
				func(tx db.Ejecutor, _ dominio.Oferta) error { return s.solicitudPrevia(ctx, tx, clave, huella) },
				func(tx db.Ejecutor, id int64, o dominio.Oferta, _ dominio.Evaluacion) error {
					if err := s.repo.FijarSolicitud(ctx, tx, id, clave, huella); err != nil {
						return err
					}
					return s.auditarBorrador(ctx, tx, "alta", id, o)
				})
		}
	}
	if previa, ok := errors.AsType[yaCargada](err); ok {
		o, err = s.Oferta(ctx, previa.id)
		return o, true, err
	}
	return o, false, sinPorcentaje(err)
}

// ModificarBorradorCelular cambia un borrador sin bajarle el margen mínimo que ya tenía.
func (s *Servicio) ModificarBorradorCelular(ctx context.Context, id int64, p PedidoOferta) (Oferta, error) {
	p, err := s.borrador(ctx, p)
	if err != nil {
		return Oferta{}, err
	}
	p.Estado = ""
	o, err := s.modificar(ctx, id, p,
		func(g Guardada, pedido *PedidoOferta) error {
			m := max(g.MargenMinimoPB, s.margenPB)
			pedido.MargenMinimoPB = &m
			return controlBorrador(ctx, g)
		},
		func(tx db.Ejecutor, o dominio.Oferta) error { return s.auditarBorrador(ctx, tx, "edicion", id, o) })
	return o, sinPorcentaje(err)
}

// DescartarBorradorCelular termina un borrador. Si ya estaba terminado no hace nada.
func (s *Servicio) DescartarBorradorCelular(ctx context.Context, id int64) error {
	return s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		g, ok, err := s.repo.Leer(ctx, tx, id)
		if err != nil {
			return err
		}
		if !ok || !alcanza(ctx, g.ArmadaPorID) {
			return errNoExiste()
		}
		if g.Estado == EstadoFinalizada {
			return nil
		}
		if err := controlBorrador(ctx, g); err != nil {
			return err
		}
		if err := s.repo.CambiarEstado(ctx, tx, id, EstadoBorrador, EstadoFinalizada, s.ahora()); err != nil {
			return err
		}
		return s.auditarBorrador(ctx, tx, "descarte", id, g.Oferta)
	})
}
