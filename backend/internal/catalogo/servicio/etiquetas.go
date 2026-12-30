package servicio

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

// motivoPorOrigen dice con qué motivo encola un cambio de precio: MANUAL →
// PRECIO_MANUAL y AUMENTO_MASIVO → AUMENTO_MASIVO; los demás orígenes no
// encolan (decisión 5).
func motivoPorOrigen(o dominio.OrigenPrecio) (dominio.MotivoEtiqueta, bool) {
	switch o {
	case dominio.OrigenManual:
		return dominio.MotivoPrecioManual, true
	case dominio.OrigenAumentoMasivo:
		return dominio.MotivoAumentoMasivo, true
	}
	return "", false
}

// encolarTx deja una PENDIENTE del producto dentro de tx (una sola por
// producto, hueco 14). Si ya hay una, la devuelve y, con actualizar, le pone
// el motivo nuevo.
func (s *Servicio) encolarTx(ctx context.Context, tx db.Ejecutor, productoID int64, motivo dominio.MotivoEtiqueta, actualizar bool, ahora time.Time) (int64, error) {
	et, hay, err := s.repo.LeerEtiquetaPendiente(ctx, tx, productoID)
	if err != nil {
		return 0, err
	}
	if hay {
		if actualizar && et.Motivo != motivo {
			if err := s.repo.ActualizarMotivoEtiqueta(ctx, tx, et.ID, motivo, ahora); err != nil {
				return 0, err
			}
		}
		return et.ID, nil
	}
	return s.repo.InsertarEtiqueta(ctx, tx, productoID, motivo, ahora)
}

// EncolarEtiqueta agrega a mano la etiqueta de un producto (MANUAL); si ya
// hay una PENDIENTE la devuelve. PRECIO_LIBRE no lleva etiqueta. RF-15.
func (s *Servicio) EncolarEtiqueta(ctx context.Context, productoID int64) (dominio.Etiqueta, error) {
	var et dominio.Etiqueta
	err := s.base.EnTransaccion(ctx, func(tx db.Ejecutor) (err error) {
		et, err = s.pedirEtiquetaTx(ctx, tx, productoID)
		return err
	})
	if err != nil {
		return dominio.Etiqueta{}, fmt.Errorf("encolar etiqueta del producto %d: %w", productoID, err)
	}
	return et, nil
}

// pedirEtiquetaTx es EncolarEtiqueta dentro de una transacción.
func (s *Servicio) pedirEtiquetaTx(ctx context.Context, tx db.Ejecutor, productoID int64) (dominio.Etiqueta, error) {
	p, err := s.repo.LeerProducto(ctx, tx, productoID)
	if err != nil {
		return dominio.Etiqueta{}, err
	}
	if !p.Activo {
		return dominio.Etiqueta{}, dominio.ErrProductoDeBaja
	}
	if p.Tipo == dominio.TipoPrecioLibre {
		return dominio.Etiqueta{}, dominio.ErrEtiquetaSinPrecio
	}
	_, hay, err := s.repo.LeerEtiquetaPendiente(ctx, tx, productoID)
	if err != nil {
		return dominio.Etiqueta{}, err
	}
	id, err := s.encolarTx(ctx, tx, productoID, dominio.MotivoManual, false, s.ahora())
	if err != nil {
		return dominio.Etiqueta{}, err
	}
	et, err := s.repo.LeerEtiqueta(ctx, tx, id)
	et.YaEstaba = hay
	return et, err
}

// EncolarEtiquetaPorCodigo es EncolarEtiqueta con un código de barras o una
// referencia de un producto activo. RF-15.
func (s *Servicio) EncolarEtiquetaPorCodigo(ctx context.Context, codigo string) (dominio.Etiqueta, error) {
	q := s.base.Lector()
	pv, ok, err := s.repo.BuscarActivoPorCodigoBarra(ctx, q, codigo)
	if err != nil {
		return dominio.Etiqueta{}, err
	}
	if !ok {
		if pv, ok, err = s.repo.BuscarActivoPorReferencia(ctx, q, codigo); err != nil {
			return dominio.Etiqueta{}, err
		}
	}
	if !ok {
		return dominio.Etiqueta{}, dominio.ErrNoExiste
	}
	return s.EncolarEtiqueta(ctx, pv.Producto.ID)
}

// Etiquetas lista la cola en un estado, en orden de alta.
func (s *Servicio) Etiquetas(ctx context.Context, estado dominio.EstadoEtiqueta) ([]dominio.Etiqueta, error) {
	if !estado.Valido() {
		return nil, dominio.DatosInvalidos("Ese estado de etiqueta no existe.")
	}
	ls, err := s.repo.ListarEtiquetas(ctx, s.base.Lector(), estado)
	for i := range ls {
		ls[i].SinPrecioAnteriorSiNoCorresponde()
	}
	return ls, err
}

// DescartarEtiqueta pasa una PENDIENTE a DESCARTADA (final).
func (s *Servicio) DescartarEtiqueta(ctx context.Context, id int64) error {
	err := s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		et, err := s.repo.LeerEtiqueta(ctx, tx, id)
		if err != nil {
			return err
		}
		if et.Estado != dominio.EtiquetaPendiente {
			return dominio.ErrEtiquetaNoPendiente
		}
		ok, err := s.repo.CerrarEtiqueta(ctx, tx, id, dominio.EtiquetaDescartada, nil, s.ahora())
		if err == nil && !ok {
			err = dominio.ErrEtiquetaNoPendiente
		}
		return err
	})
	if err != nil {
		return fmt.Errorf("descartar etiqueta %d: %w", id, err)
	}
	return nil
}

// ResultadoImpresion dice qué etiquetas salieron y, si la impresora falló, en
// cuál se cortó la tanda.
type ResultadoImpresion struct {
	Impresas  []int64
	FallidaID int64
	Mensaje   string
}

// ImprimirEtiquetas imprime las PENDIENTE pedidas, en orden, con el precio y
// la fecha actuales. Llama a la impresora fuera de toda transacción; marca
// IMPRESA solo lo que salió; ante una falla corta la tanda (lo demás queda
// PENDIENTE). Una tanda a la vez. RF-15, hueco 13.
func (s *Servicio) ImprimirEtiquetas(ctx context.Context, ids []int64) (ResultadoImpresion, error) {
	if len(ids) == 0 {
		return ResultadoImpresion{}, dominio.DatosInvalidos("Elegí al menos una etiqueta.")
	}
	for _, id := range ids {
		if id <= 0 {
			return ResultadoImpresion{}, dominio.DatosInvalidos("Ese número de etiqueta no es válido.")
		}
	}
	s.muEtiq.Lock()
	defer s.muEtiq.Unlock()

	res := ResultadoImpresion{Impresas: []int64{}}
	for _, id := range ids {
		et, err := s.repo.LeerEtiqueta(ctx, s.base.Lector(), id)
		if errors.Is(err, dominio.ErrNoExiste) {
			continue
		}
		if err != nil {
			return res, err
		}
		if et.Estado != dominio.EtiquetaPendiente {
			continue
		}
		d, err := s.datosEtiqueta(ctx, et.ProductoID)
		if e, ok := errors.AsType[*dominio.Error](err); ok {
			res.FallidaID, res.Mensaje = id, e.Mensaje
			return res, nil
		}
		if err != nil {
			return res, err
		}
		if s.impEtiq == nil {
			res.FallidaID, res.Mensaje = id, "No hay impresora para etiquetas."
			return res, nil
		}
		if err := s.impEtiq.ImprimirEtiqueta(ctx, d); err != nil {
			slog.Warn("etiquetas: falló la impresión", "etiqueta", id, "error", err)
			res.FallidaID = id
			res.Mensaje = "No se pudo imprimir la etiqueta de " + d.Nombre + ". Revisá la impresora y probá de nuevo."
			return res, nil
		}
		var marcada bool
		err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
			ahora := s.ahora()
			var err error
			marcada, err = s.repo.CerrarEtiqueta(ctx, tx, id, dominio.EtiquetaImpresa, &ahora, ahora)
			return err
		})
		if err != nil {
			return res, fmt.Errorf("marcar etiqueta %d impresa: %w", id, err)
		}
		if marcada {
			res.Impresas = append(res.Impresas, id)
		}
	}
	return res, nil
}

// datosEtiqueta arma lo que se imprime del producto: precio actual (por kg en
// PESABLE), fecha del precio y el primer EAN-13/EAN-8 válido de una unidad.
func (s *Servicio) datosEtiqueta(ctx context.Context, productoID int64) (dominio.DatosEtiqueta, error) {
	q := s.base.Lector()
	p, err := s.repo.LeerProducto(ctx, q, productoID)
	if err != nil {
		return dominio.DatosEtiqueta{}, err
	}
	d := dominio.DatosEtiqueta{Nombre: p.Nombre, PrecioActualizadoEn: p.PrecioActualizadoEn}
	switch {
	case p.Tipo == dominio.TipoPesable && p.PrecioKgCentavos != nil:
		d.Pesable, d.PrecioCentavos = true, *p.PrecioKgCentavos
	case p.PrecioVentaCentavos != nil:
		d.PrecioCentavos = *p.PrecioVentaCentavos
	default:
		return dominio.DatosEtiqueta{}, dominio.ErrEtiquetaSinPrecio
	}
	// RF-15, RF-16: el precio por kilo o litro de la góndola sale del contenido neto (el pesable ya es por kilo).
	if !d.Pesable && p.ContenidoMilesimas != nil && p.UnidadContenido != nil && *p.ContenidoMilesimas > 0 {
		m, err := dinero.PrecioPorMedida(d.PrecioCentavos, *p.ContenidoMilesimas)
		if err != nil {
			return dominio.DatosEtiqueta{}, err
		}
		d.PorMedidaCentavos, d.Medida = m.PorMil, "kilo"
		if *p.UnidadContenido == "ML" {
			d.Medida = "litro"
		}
	}
	cods, err := s.repo.ListarCodigosProducto(ctx, q, productoID)
	if err != nil {
		return dominio.DatosEtiqueta{}, err
	}
	for _, c := range cods {
		if c.UnidadesPorPack == 1 && dominio.EsEANConsultable(c.Codigo) {
			d.CodigoBarras = c.Codigo
			break
		}
	}
	return d, nil
}

type claveSinEtiquetas struct{}

// SinEtiquetas marca el pedido en el que el Dueño destildó «Mandar las
// etiquetas a la cola»: el cambio de precio no encola (RF-13, T-NUE-31). El
// cartel viejo queda a su cargo; todo lo demás (historial, auditoría) sigue igual.
func SinEtiquetas(ctx context.Context) context.Context {
	return context.WithValue(ctx, claveSinEtiquetas{}, true)
}

func sinEtiquetas(ctx context.Context) bool {
	v, _ := ctx.Value(claveSinEtiquetas{}).(bool)
	return v
}
