package servicio

import (
	"context"
	"maps"
	"slices"
	"time"

	"pos/backend/internal/ofertas/dominio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/operador"
	"pos/backend/internal/shared/sesion"
)

// Las ofertas en porcentaje, por categoría y por monto (RF-14, RN-31, CP-134 a CP-136): quién participa se guarda al
// activar; después un producto solo sale, y entra únicamente con «Sumarlo». La de monto mira todo el catálogo.

// AccionOfertaProductoAceptado: el Dueño sumó un producto a una oferta en porcentaje (RN-21).
const AccionOfertaProductoAceptado = "OFERTA_PRODUCTO_ACEPTADO"

// Comisiones da la comisión más alta cargada, leída con q (la transacción de quien llama).
type Comisiones interface {
	ComisionMasAlta(ctx context.Context, q db.Ejecutor) (dominio.ComisionAlta, error)
}

// ConComisiones configura el puerto Comisiones (sin él, comisión 0).
func (s *Servicio) ConComisiones(c Comisiones) *Servicio {
	s.comisiones = c
	return s
}

func (s *Servicio) comisionMasAlta(ctx context.Context, q db.Ejecutor) (dominio.ComisionAlta, error) {
	if s.comisiones == nil {
		return dominio.ComisionAlta{}, nil
	}
	return s.comisiones.ComisionMasAlta(ctx, q)
}

// Participacion es una fila de oferta_participante.
type Participacion struct {
	OfertaID       int64
	ProductoID     int64
	Participa      bool
	Motivo         dominio.Motivo
	SubioCosto     bool
	PrecioCentavos dinero.Centavos
	CostoCentavos  dinero.Centavos // 0 = sin costo
	ComisionPB     dinero.PuntosBasicos
	UsuarioID      int64 // 0 = lo anotó el sistema
	CreadoEn       time.Time
}

// CategoriaRef es la categoría de una oferta.
type CategoriaRef struct {
	ID     int64
	Nombre string
}

// Participantes es la lista de una oferta en porcentaje, con la comisión con la que se miró.
type Participantes struct {
	dominio.Resumen
	Comision dominio.ComisionAlta
}

// participantesHoy es una oferta en porcentaje mirada con los datos de hoy.
type participantesHoy struct {
	Participantes
	participan []dominio.ItemOferta
}

func evaluar(it dominio.ItemOferta, o dominio.Oferta, c dominio.ComisionAlta) dominio.ProductoEvaluado {
	return dominio.EvaluarParaOferta(it, o, c)
}

// universo son los productos que o mira: su categoría o, la de monto, todos los activos.
func (s *Servicio) universo(ctx context.Context, q db.Ejecutor, o dominio.Oferta) ([]dominio.ItemOferta, error) {
	if o.Tipo == dominio.TipoMonto {
		return s.cat.ProductosActivos(ctx, q)
	}
	return s.cat.ProductosDeCategoria(ctx, q, o.CategoriaID)
}

// mirarParticipantes evalúa los productos de o. Con vigentes nil (borrador o simulación) participan los que cumplen.
func (s *Servicio) mirarParticipantes(ctx context.Context, q db.Ejecutor, o dominio.Oferta, vigentes map[int64]dominio.FilaParticipante) (participantesHoy, error) {
	var h participantesHoy
	items, err := s.universo(ctx, q, o)
	if err != nil {
		return h, err
	}
	if h.Comision, err = s.comisionMasAlta(ctx, q); err != nil {
		return h, err
	}
	evaluados := make([]dominio.ProductoEvaluado, 0, len(items))
	calculadas := vigentes == nil
	if calculadas {
		vigentes = map[int64]dominio.FilaParticipante{}
	}
	for _, it := range items {
		e := evaluar(it, o, h.Comision)
		evaluados = append(evaluados, e)
		if calculadas && e.Participa {
			vigentes[e.ProductoID] = dominio.FilaParticipante{ProductoID: e.ProductoID, Participa: true, Participo: true}
		}
		if e.Participa && vigentes[e.ProductoID].Participa {
			it.Rol, it.CantidadMilesimas = dominio.RolItem, 1000
			h.participan = append(h.participan, it)
		}
	}
	h.Resumen = dominio.Resumir(evaluados, vigentes)
	return h, nil
}

// participantesGuardados mira una oferta guardada. Una que no está activa y no tiene filas se calcula entera.
func (s *Servicio) participantesGuardados(ctx context.Context, q db.Ejecutor, g Guardada) (participantesHoy, error) {
	filas, err := s.repo.Participantes(ctx, q, g.ID)
	if err != nil {
		return participantesHoy{}, err
	}
	if g.Estado != EstadoActiva && len(filas) == 0 {
		filas = nil
	}
	return s.mirarParticipantes(ctx, q, g.Oferta, filas)
}

// itemsDeCaja son los productos que la caja tiene que conocer: los que alguna vez entraron, con Fuera en los que hoy no
// participan, aunque falte la fila de salida.
func (s *Servicio) itemsDeCaja(ctx context.Context, q db.Ejecutor, g Guardada, comision dominio.ComisionAlta) ([]dominio.ItemOferta, error) {
	filas, err := s.repo.Participantes(ctx, q, g.ID)
	if err != nil {
		return nil, err
	}
	var ids []int64
	for _, id := range slices.Sorted(maps.Keys(filas)) {
		if filas[id].Participo {
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 {
		return nil, nil
	}
	deCategoria, err := s.porID(ctx, q, g.CategoriaID)
	if err != nil {
		return nil, err
	}
	var otros []int64
	for _, id := range ids {
		if _, ok := deCategoria[id]; !ok {
			otros = append(otros, id)
		}
	}
	var fuera map[int64]dominio.ItemOferta
	if len(otros) > 0 { // de otra categoría o de baja: conservan lo puesto
		if fuera, err = s.cat.ProductosPorID(ctx, q, otros); err != nil {
			return nil, err
		}
	}
	out := make([]dominio.ItemOferta, 0, len(ids))
	for _, id := range ids {
		it, ok := deCategoria[id]
		if ok {
			it.Fuera = !filas[id].Participa || !evaluar(it, g.Oferta, comision).Participa
		} else {
			it = fuera[id]
			it.ProductoID, it.Fuera = id, true
		}
		it.Rol, it.CantidadMilesimas = dominio.RolItem, 1000
		out = append(out, it)
	}
	return out, nil
}

func (s *Servicio) porID(ctx context.Context, q db.Ejecutor, categoriaID int64) (map[int64]dominio.ItemOferta, error) {
	items, err := s.cat.ProductosDeCategoria(ctx, q, categoriaID)
	if err != nil {
		return nil, err
	}
	out := make(map[int64]dominio.ItemOferta, len(items))
	for _, it := range items {
		out[it.ProductoID] = it
	}
	return out, nil
}

func (s *Servicio) anotarParticipante(ctx context.Context, tx db.Ejecutor, ofertaID int64, e dominio.ProductoEvaluado,
	comision dominio.ComisionAlta, cambios Participacion) error {
	cambios.OfertaID, cambios.ProductoID, cambios.PrecioCentavos = ofertaID, e.ProductoID, e.PrecioCentavos
	if e.CostoCentavos != nil && !e.CostoEstimado {
		cambios.CostoCentavos = *e.CostoCentavos
	}
	cambios.ComisionPB, cambios.CreadoEn = comision.PB, s.ahora()
	return s.repo.AgregarParticipante(ctx, tx, cambios)
}

func (s *Servicio) errSinParticipantes(ctx context.Context, q db.Ejecutor, o dominio.Oferta, total int) error {
	if o.Tipo == dominio.TipoMonto {
		return dominio.NuevoError(dominio.CodigoSinParticipantes, "Ningún producto llega a tu margen con ese descuento.")
	}
	nombre, _, err := s.cat.NombreCategoria(ctx, q, o.CategoriaID)
	if err != nil {
		return err
	}
	if total == 0 {
		return dominio.NuevoError(dominio.CodigoSinParticipantes, nombre+" no tiene productos para esta oferta.")
	}
	return dominio.NuevoError(dominio.CodigoSinParticipantes, "Ningún producto de "+nombre+" llega a tu margen con ese descuento.")
}

// fijar evalúa sus productos y guarda una fila por producto, también la de los que quedan afuera. Con ninguno adentro es
// sin_participantes y la transacción se deshace.
func (s *Servicio) fijar(ctx context.Context, tx db.Ejecutor, id int64, o dominio.Oferta) error {
	items, err := s.universo(ctx, tx, o)
	if err != nil {
		return err
	}
	comision, err := s.comisionMasAlta(ctx, tx)
	if err != nil {
		return err
	}
	entran := 0
	for _, it := range items {
		e := evaluar(it, o, comision)
		if e.Participa {
			entran++
		}
		if err := s.anotarParticipante(ctx, tx, id, e, comision, Participacion{Participa: e.Participa, Motivo: e.Motivo}); err != nil {
			return err
		}
	}
	if entran == 0 {
		return s.errSinParticipantes(ctx, tx, o, len(items))
	}
	return nil
}

// adentro son los productos con fila de entrada vigente, en orden.
func adentro(filas map[int64]dominio.FilaParticipante) []int64 {
	var ids []int64
	for _, id := range slices.Sorted(maps.Keys(filas)) {
		if filas[id].Participa {
			ids = append(ids, id)
		}
	}
	return ids
}

// sacarTodos anota la salida de todos los que estaban: la oferta cambia de categoría o de tipo.
func (s *Servicio) sacarTodos(ctx context.Context, tx db.Ejecutor, g Guardada) error {
	filas, err := s.repo.Participantes(ctx, tx, g.ID)
	if err != nil {
		return err
	}
	ids := adentro(filas)
	if len(ids) == 0 {
		return nil
	}
	datos, err := s.cat.ProductosParaOferta(ctx, tx, ids)
	if err != nil {
		return err
	}
	comision, err := s.comisionMasAlta(ctx, tx)
	if err != nil {
		return err
	}
	for _, id := range ids {
		it, ok := datos[id]
		motivo := dominio.MotivoOtraCategoria
		if !ok {
			it, motivo = dominio.ItemOferta{ProductoID: id}, dominio.MotivoDadoDeBaja
		}
		if err := s.anotarParticipante(ctx, tx, g.ID, evaluar(it, g.Oferta, comision), comision, Participacion{Motivo: motivo}); err != nil {
			return err
		}
	}
	return nil
}

// revisarParticipantes saca, en la transacción de quien llama, a los que ya no cumplen en una oferta en porcentaje ACTIVA
// no vencida; nunca hace entrar. subio dice qué productos cambiaron en el catálogo y de cuáles subió el costo; nil =
// mirar todos.
func (s *Servicio) revisarParticipantes(ctx context.Context, tx db.Ejecutor, g Guardada, subio map[int64]bool) error {
	if !dominio.EnPorcentaje(g.Tipo) || g.Estado != EstadoActiva || g.VigenciaHasta.Before(s.ahora()) {
		return nil
	}
	filas, err := s.repo.Participantes(ctx, tx, g.ID)
	if err != nil {
		return err
	}
	ids := adentro(filas)
	if subio != nil && !slices.ContainsFunc(ids, func(id int64) bool { _, cambio := subio[id]; return cambio }) {
		return nil
	}
	deMonto := g.Tipo == dominio.TipoMonto
	if deMonto && subio != nil { // la de monto tiene todo el catálogo: se leen solo los que cambiaron
		ids = slices.DeleteFunc(ids, func(id int64) bool { _, cambio := subio[id]; return !cambio })
	}
	if len(ids) == 0 {
		return nil
	}
	var deUniverso map[int64]dominio.ItemOferta
	if deMonto {
		deUniverso, err = s.cat.ProductosPorID(ctx, tx, ids)
	} else {
		deUniverso, err = s.porID(ctx, tx, g.CategoriaID)
	}
	if err != nil {
		return err
	}
	comision, err := s.comisionMasAlta(ctx, tx)
	if err != nil {
		return err
	}
	for _, id := range ids {
		it, ok := deUniverso[id]
		var motivo dominio.Motivo
		switch {
		case !ok && deMonto:
			it, motivo = dominio.ItemOferta{ProductoID: id}, dominio.MotivoDadoDeBaja
		case !ok:
			datos, err := s.cat.ProductosParaOferta(ctx, tx, []int64{id})
			if err != nil {
				return err
			}
			motivo = dominio.MotivoOtraCategoria
			if it, ok = datos[id]; !ok {
				it, motivo = dominio.ItemOferta{ProductoID: id}, dominio.MotivoDadoDeBaja
			}
		}
		e := evaluar(it, g.Oferta, comision)
		if motivo == "" {
			if e.Participa {
				continue
			}
			motivo = e.Motivo
		}
		if err := s.anotarParticipante(ctx, tx, g.ID, e, comision, Participacion{Motivo: motivo, SubioCosto: subio[id]}); err != nil {
			return err
		}
	}
	return nil
}

// revisarAlEditar saca a los que dejan de cumplir con lo recién guardado. Si el cambio de porcentaje o de margen deja la
// oferta sin ninguno, no se guarda; la que ya estaba vacía se puede seguir editando.
func (s *Servicio) revisarAlEditar(ctx context.Context, tx db.Ejecutor, antes Guardada, o dominio.Oferta) error {
	if antes.Estado != EstadoActiva || !dominio.EnPorcentaje(o.Tipo) {
		return nil
	}
	filas, err := s.repo.Participantes(ctx, tx, antes.ID)
	if err != nil {
		return err
	}
	habia := len(adentro(filas)) > 0
	g, ok, err := s.repo.Leer(ctx, tx, antes.ID)
	if err != nil || !ok {
		return err
	}
	if err := s.revisarParticipantes(ctx, tx, g, nil); err != nil {
		return err
	}
	if !habia || (antes.DescuentoPB == o.DescuentoPB && antes.MargenMinimoPB == o.MargenMinimoPB) {
		return nil
	}
	if filas, err = s.repo.Participantes(ctx, tx, antes.ID); err != nil {
		return err
	}
	if len(adentro(filas)) > 0 {
		return nil
	}
	items, err := s.universo(ctx, tx, o)
	if err != nil {
		return err
	}
	return s.errSinParticipantes(ctx, tx, o, len(items))
}

// sinProductosDesde dice desde cuándo una oferta en porcentaje está sin ningún participante; nil si no lo está.
func (s *Servicio) sinProductosDesde(ctx context.Context, q db.Ejecutor, id int64, ahora time.Time) (*time.Time, error) {
	g, ok, err := s.repo.Leer(ctx, q, id)
	if err != nil || !ok || !dominio.EnPorcentaje(g.Tipo) || g.VigenciaHasta.Before(ahora) {
		return nil, err
	}
	h, err := s.participantesGuardados(ctx, q, g)
	if err != nil || h.Participan > 0 {
		return nil, err
	}
	filas, err := s.repo.Participantes(ctx, q, id)
	if err != nil {
		return nil, err
	}
	var desde time.Time
	for _, f := range filas {
		if f.Participo && f.CreadoEn.After(desde) {
			desde = f.CreadoEn
		}
	}
	if desde.IsZero() {
		desde = ahora
	}
	return &desde, nil
}

// sinParticipantes dice si g es una oferta en porcentaje en la que hoy no participa ningún producto: la caja cobra el
// precio normal, así que no se imprime ni se publica.
func (s *Servicio) sinParticipantes(ctx context.Context, q db.Ejecutor, g Guardada) (bool, error) {
	if !dominio.EnPorcentaje(g.Tipo) {
		return false, nil
	}
	h, err := s.participantesGuardados(ctx, q, g)
	return h.Participan == 0, err
}

// ComisionesCambiadas revisa las ofertas en porcentaje en la transacción que cambió una comisión o una cuenta (RN-31).
func (s *Servicio) ComisionesCambiadas(ctx context.Context, tx db.Ejecutor) error {
	gs, err := s.repo.Listar(ctx, tx, EstadoActiva)
	if err != nil {
		return err
	}
	for _, g := range gs {
		if err := s.revisarParticipantes(ctx, tx, g, nil); err != nil {
			return err
		}
	}
	return nil
}

// RevisarComisiones saca a los que dejaron de cumplir porque una comisión con fecha empezó a regir, que no avisa a nadie:
// la corre el servidor cada tanto. Solo escribe si la comisión más alta cambió desde la última vez; repetirla no hace nada.
// Sin la salida anotada el producto volvería solo, sin «Sumarlo», al bajar la comisión.
func (s *Servicio) RevisarComisiones(ctx context.Context) error {
	var hoy dominio.ComisionAlta
	if err := s.base.EnLectura(ctx, func(q db.Ejecutor) (err error) {
		hoy, err = s.comisionMasAlta(ctx, q)
		return err
	}); err != nil {
		return err
	}
	if antes := s.comisionRevisada.Load(); antes != nil && *antes == hoy {
		return nil
	}
	if err := s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error { return s.ComisionesCambiadas(ctx, tx) }); err != nil {
		return err
	}
	s.comisionRevisada.Store(&hoy)
	return nil
}

// ParticipantesDePedido son los participantes que tendría el pedido al guardarlo; nil si no es en porcentaje.
func (s *Servicio) ParticipantesDePedido(ctx context.Context, p PedidoOferta) (*Participantes, error) {
	if !dominio.EnPorcentaje(p.Tipo) {
		return nil, nil
	}
	var out *Participantes
	var o dominio.Oferta
	if err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		var err error
		if o, err = s.armar(ctx, q, p, true); err != nil {
			return err
		}
		h, err := s.participantesDeBorrador(ctx, q, o, p.OfertaID)
		out = &h.Participantes
		return err
	}); err != nil {
		return nil, err
	}
	return out, s.ordenarPorVentas(ctx, o.Tipo, out)
}

// participantesDeBorrador mira el pedido con lo ya guardado de la oferta que se edita, si sigue siendo la misma.
func (s *Servicio) participantesDeBorrador(ctx context.Context, q db.Ejecutor, o dominio.Oferta, ofertaID int64) (participantesHoy, error) {
	var filas map[int64]dominio.FilaParticipante
	if ofertaID != 0 {
		g, ok, err := s.repo.Leer(ctx, q, ofertaID)
		if err != nil {
			return participantesHoy{}, err
		}
		if ok && g.Estado == EstadoActiva && g.Tipo == o.Tipo && g.CategoriaID == o.CategoriaID {
			if filas, err = s.repo.Participantes(ctx, q, ofertaID); err != nil {
				return participantesHoy{}, err
			}
		}
	}
	return s.mirarParticipantes(ctx, q, o, filas)
}

func errNoCumple() error {
	return dominio.NuevoError(dominio.CodigoNoCumple, "Ese producto ya no llega a tu margen.")
}

// AceptarParticipante es «Sumarlo»: vuelve a evaluar dentro de la transacción, anota quién lo sumó y lo audita. Repetirlo
// no cambia nada.
func (s *Servicio) AceptarParticipante(ctx context.Context, ofertaID, productoID int64) (Participantes, error) {
	var out Participantes
	var tipo dominio.TipoOferta
	usuario := operador.ID(ctx, 0)
	disp, ok := sesion.DispositivoDe(ctx)
	if !ok {
		return out, ErrSinDispositivo
	}
	if usuario == 0 {
		return out, errSinOperador
	}
	err := s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		g, ok, err := s.repo.Leer(ctx, tx, ofertaID)
		if err != nil {
			return err
		}
		if !ok || !dominio.EnPorcentaje(g.Tipo) {
			return errNoExiste()
		}
		if g.Estado != EstadoActiva || g.VigenciaHasta.Before(s.ahora()) {
			return dominio.NuevoError(dominio.CodigoTransicionInvalida, "Esa oferta no está vigente.")
		}
		var deUniverso map[int64]dominio.ItemOferta
		if g.Tipo == dominio.TipoMonto {
			deUniverso, err = s.cat.ProductosPorID(ctx, tx, []int64{productoID})
		} else {
			deUniverso, err = s.porID(ctx, tx, g.CategoriaID)
		}
		if err != nil {
			return err
		}
		it, ok := deUniverso[productoID]
		if !ok {
			return errNoCumple()
		}
		comision, err := s.comisionMasAlta(ctx, tx)
		if err != nil {
			return err
		}
		e := evaluar(it, g.Oferta, comision)
		if !e.Participa {
			return errNoCumple()
		}
		filas, err := s.repo.Participantes(ctx, tx, ofertaID)
		if err != nil {
			return err
		}
		if !filas[productoID].Participa {
			if err := s.anotarParticipante(ctx, tx, ofertaID, e, comision, Participacion{Participa: true, UsuarioID: usuario}); err != nil {
				return err
			}
			id := ofertaID
			if _, err := s.aud.Registrar(ctx, tx, auditoria.Entrada{
				UsuarioID: usuario, DispositivoID: disp.ID, Accion: AccionOfertaProductoAceptado, Entidad: "oferta", EntidadID: &id,
				Detalle: map[string]any{"oferta_id": ofertaID, "titulo": g.Titulo, "producto_id": productoID, "producto": it.Nombre,
					"precio_centavos": int64(e.PrecioCentavos), "costo_centavos": int64(*e.CostoCentavos),
					"margen_centavos": int64(*e.MargenCentavos), "margen_minimo_pb": int64(g.MargenMinimoPB),
					"comision_pb": int64(comision.PB)},
			}); err != nil {
				return err
			}
		}
		h, err := s.participantesGuardados(ctx, tx, g)
		out, tipo = h.Participantes, g.Tipo
		return err
	})
	if err != nil {
		return out, err
	}
	return out, s.ordenarPorVentas(ctx, tipo, &out)
}

// Salida son los productos que salieron solos de una oferta y el Dueño todavía no vio.
type Salida struct {
	OfertaID  int64
	Titulo    string
	PorCosto  bool // todos salieron porque subió su costo
	Productos []string
}

// Salidas lista las ofertas activas no vencidas con salidas sin ver.
func (s *Servicio) Salidas(ctx context.Context) ([]Salida, error) {
	out := []Salida{}
	err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		gs, err := s.repo.Listar(ctx, q, EstadoActiva)
		if err != nil {
			return err
		}
		ahora := s.ahora()
		for _, g := range gs {
			if !dominio.EnPorcentaje(g.Tipo) || g.VigenciaHasta.Before(ahora) {
				continue
			}
			filas, err := s.repo.Participantes(ctx, q, g.ID)
			if err != nil {
				return err
			}
			if !slices.ContainsFunc(slices.Collect(maps.Values(filas)), func(f dominio.FilaParticipante) bool {
				return !f.Participa && f.Participo && f.ID > g.SalidasVistasID
			}) {
				continue
			}
			h, err := s.mirarParticipantes(ctx, q, g.Oferta, filas)
			if err != nil {
				return err
			}
			x := Salida{OfertaID: g.ID, Titulo: g.Titulo, PorCosto: true}
			for _, a := range h.Afuera {
				if a.SalioEn != nil && filas[a.ProductoID].ID > g.SalidasVistasID {
					x.Productos, x.PorCosto = append(x.Productos, a.Nombre), x.PorCosto && a.SubioCosto
				}
			}
			if len(x.Productos) > 0 {
				out = append(out, x)
			}
		}
		return nil
	})
	return out, err
}

// MarcarSalidasVistas anota la última salida que el Dueño vio. Idempotente: nunca baja.
func (s *Servicio) MarcarSalidasVistas(ctx context.Context, ofertaID, hasta int64) error {
	return s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		g, ok, err := s.repo.Leer(ctx, tx, ofertaID)
		if err != nil {
			return err
		}
		if !ok {
			return errNoExiste()
		}
		filas, err := s.repo.Participantes(ctx, tx, ofertaID)
		if err != nil {
			return err
		}
		var ultima int64
		for _, f := range filas {
			ultima = max(ultima, f.ID)
		}
		hasta = min(hasta, ultima) // un número inventado no tapa las salidas que vengan
		if g.Estado == EstadoFinalizada || hasta <= g.SalidasVistasID {
			return nil
		}
		return s.repo.FijarSalidasVistas(ctx, tx, ofertaID, hasta)
	})
}

// salidos cuenta los que entraron, salieron solos y siguen sin aceptar (no los de otra categoría ni los de baja).
func (p Participantes) Salidos() int {
	n := 0
	for _, a := range p.Afuera {
		if a.SalioEn != nil {
			n++
		}
	}
	return n
}
