package servicio

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"pos/backend/internal/ofertas/dominio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/operador"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/sesion"
)

// ItemPedido es un producto del pedido de alta o edición.
type ItemPedido struct {
	ProductoID        int64
	CantidadMilesimas dinero.Milesimas
	Rol               dominio.Rol
}

// PedidoOferta es el cuerpo de un alta, una edición o una simulación.
type PedidoOferta struct {
	Titulo            string
	Tipo              dominio.TipoOferta
	PrecioCentavos    dinero.Centavos
	DescuentoCentavos dinero.Centavos
	CantidadMinima    int64
	DescuentoPB       dinero.PuntosBasicos
	MargenMinimoPB    *dinero.PuntosBasicos // nil = el del flag oferta_margen_minimo_pb
	VigenciaDesde     time.Time
	VigenciaHasta     time.Time
	DiasSemana        uint8 // 0 = todos los días
	OfertaID          int64 // solo al simular: la oferta que se está editando
	Items             []ItemPedido
	// Escalones es de la oferta por escalera, de menor a mayor cantidad.
	Escalones []dominio.Escalon
	// GrupoPrecioID: la oferta es para todo ese grupo (propuesta 0144) y Items no se mira; 0 = sin grupo.
	GrupoPrecioID  int64
	Estado         Estado // "" = ACTIVA; solo en el alta
	ForzarBajoPiso bool
	PIN            registro.Secreto
	// CategoriaID es de la oferta por categoría (RF-14).
	CategoriaID int64
	// MontoMinimoCentavos es de la oferta por monto: desde qué importe vale.
	MontoMinimoCentavos dinero.Centavos
	// ClaveSolicitud solo en el alta: repetir el envío devuelve la oferta que ya se creó; nil = sin clave.
	ClaveSolicitud *string
}

// Oferta es una oferta guardada con los datos vigentes de sus productos y su evaluación.
type Oferta struct {
	ID int64
	dominio.Oferta
	Estado Estado
	Origen string
	// AsistentePasoID: ver Guardada.
	AsistentePasoID *int64
	ArmadaPorID     int64
	ArmadaPor       string
	Vigente         bool
	Evaluacion      dominio.Evaluacion
	CreatedAt       time.Time
	UpdatedAt       time.Time
	// Apagada: quedó bajo el costo y no rige (nil = no). Su costo ya viene como se muestra (paraMostrar).
	Apagada *dominio.Apagada
	// CartelSacado: de la apagada ya se tocó «Ya lo saqué».
	CartelSacado bool
	// Categoria y Participantes van solo en una oferta por categoría.
	Categoria     *CategoriaRef
	Participantes *Participantes
}

// Forzado dice si se guarda o activa bajo el piso, con el PIN del Dueño.
type Forzado struct {
	Forzar bool
	PIN    registro.Secreto
}

// Alerta avisa que una oferta activa quedó bajo el piso porque subió un costo (CP-60).
type Alerta struct {
	OfertaID   int64
	Titulo     string
	Evaluacion dominio.Evaluacion
	Apagada    bool
}

// autorizacion es el resultado de un PIN correcto para guardar bajo el piso.
type autorizacion struct {
	operadorID, duenoID, dispositivoID int64
}

// resolverItems completa los ítems (producto, cantidad y rol) con los datos vigentes del
// catálogo. Estricto: un producto ausente es un error de validación; si no, queda marcado.
func (s *Servicio) resolverItems(ctx context.Context, q db.Ejecutor, items []dominio.ItemOferta, estricto bool) ([]dominio.ItemOferta, error) {
	ids := make([]int64, 0, len(items))
	for _, it := range items {
		ids = append(ids, it.ProductoID)
	}
	var datos map[int64]dominio.ItemOferta
	if len(ids) > 0 {
		var err error
		if datos, err = s.cat.ProductosParaOferta(ctx, q, ids); err != nil {
			return nil, err
		}
	}
	out := make([]dominio.ItemOferta, 0, len(items))
	for _, it := range items {
		d, ok := datos[it.ProductoID]
		if !ok {
			if estricto {
				return nil, dominio.DatosInvalidos("Ese producto no existe o está dado de baja.")
			}
			d = dominio.ItemOferta{ProductoID: it.ProductoID, Nombre: "Producto dado de baja", TipoProducto: dominio.TipoProductoNormal}
		}
		d.Rol, d.CantidadMilesimas = it.Rol, it.CantidadMilesimas
		out = append(out, d)
	}
	return out, nil
}

// armar convierte el pedido en una oferta de dominio con los datos vigentes y la valida. Sin estricto admite
// productos dados de baja (una oferta con ventas los conserva, AD-5).
func (s *Servicio) armar(ctx context.Context, q db.Ejecutor, p PedidoOferta, estricto bool) (dominio.Oferta, error) {
	margen := s.margenPB
	if p.MargenMinimoPB != nil {
		margen = *p.MargenMinimoPB
	}
	items := make([]dominio.ItemOferta, 0, len(p.Items))
	for _, it := range p.Items {
		rol := it.Rol
		if p.Tipo != dominio.TipoCruzada {
			rol = dominio.RolItem
		}
		items = append(items, dominio.ItemOferta{ProductoID: it.ProductoID, CantidadMilesimas: it.CantidadMilesimas, Rol: rol})
	}
	var grupo dominio.GrupoOferta
	if p.GrupoPrecioID != 0 {
		var err error
		if grupo, items, err = s.itemsDeGrupo(ctx, q, p.GrupoPrecioID); err != nil {
			return dominio.Oferta{}, err
		}
	}
	items, err := s.resolverItems(ctx, q, items, estricto)
	if err != nil {
		return dominio.Oferta{}, err
	}
	o := dominio.Oferta{
		Titulo: strings.TrimSpace(p.Titulo), Tipo: p.Tipo, PrecioCentavos: p.PrecioCentavos,
		CantidadMinima: p.CantidadMinima, DescuentoCentavos: p.DescuentoCentavos, DescuentoPB: p.DescuentoPB,
		MargenMinimoPB: margen, VigenciaDesde: p.VigenciaDesde.UTC().Truncate(time.Millisecond),
		VigenciaHasta: p.VigenciaHasta.UTC().Truncate(time.Millisecond), DiasSemana: p.DiasSemana, Items: items, Grupo: grupo,
		Escalones: p.Escalones, CategoriaID: p.CategoriaID, MontoMinimoCentavos: p.MontoMinimoCentavos,
	}
	if o.PorKilo() {
		o.Items[0].CantidadMilesimas = 1000 // el precio es por 1 kg, venga la cantidad que venga
	}
	if err := o.Validar(); err != nil {
		return dominio.Oferta{}, err
	}
	if o.Tipo == dominio.TipoCategoria && estricto {
		if _, ok, err := s.cat.NombreCategoria(ctx, q, o.CategoriaID); err != nil {
			return dominio.Oferta{}, err
		} else if !ok {
			return dominio.Oferta{}, &dominio.Error{Codigo: dominio.CodigoDatosInvalidos, Mensaje: "Elegí una categoría.", Campo: "categoria_id"}
		}
	}
	vistos := map[int64]bool{}
	for _, it := range o.Items {
		if it.CantidadMilesimas <= 0 {
			return dominio.Oferta{}, dominio.DatosInvalidos("La cantidad de cada producto tiene que ser mayor a 0.")
		}
		if vistos[it.ProductoID] {
			return dominio.Oferta{}, dominio.DatosInvalidos("Un producto no puede estar dos veces en la misma oferta.")
		}
		vistos[it.ProductoID] = true
		if o.Tipo == dominio.TipoCruzada && it.Rol != dominio.RolDisparador && it.Rol != dominio.RolComplemento {
			return dominio.Oferta{}, dominio.DatosInvalidos("Una venta cruzada lleva al menos un disparador y un complemento.")
		}
	}
	if estricto { // con ventas no: el precio normal puede haber cambiado desde que se armó
		if err := o.ValidarContraPrecioNormal(); err != nil {
			return dominio.Oferta{}, err
		}
	}
	return o, nil
}

// componer arma la oferta con los datos vigentes de sus productos y su evaluación.
func (s *Servicio) componer(ctx context.Context, q db.Ejecutor, g Guardada) (Oferta, error) {
	items, err := s.resolverItems(ctx, q, g.Items, false)
	if err != nil {
		return Oferta{}, err
	}
	g.Items = items
	var categoria *CategoriaRef
	var participantes *Participantes
	if dominio.EnPorcentaje(g.Tipo) {
		h, err := s.participantesGuardados(ctx, q, g)
		if err != nil {
			return Oferta{}, err
		}
		g.Oferta.Participantes, participantes = h.participan, &h.Participantes
	}
	if g.Tipo == dominio.TipoCategoria {
		nombre, _, err := s.cat.NombreCategoria(ctx, q, g.CategoriaID)
		if err != nil {
			return Oferta{}, err
		}
		categoria = &CategoriaRef{ID: g.CategoriaID, Nombre: nombre}
	}
	ev, err := dominio.Evaluar(g.Oferta)
	if err != nil {
		return Oferta{}, err
	}
	ahora := s.ahora()
	var apagada *dominio.Apagada
	if g.Estado == EstadoActiva && !ahora.After(g.VigenciaHasta) {
		apagada = s.apagadaDe(g)
	}
	if err := s.nombrar(ctx, q, apagada); err != nil {
		return Oferta{}, err
	}
	return Oferta{ID: g.ID, Oferta: g.Oferta, Estado: g.Estado, Origen: g.Origen, AsistentePasoID: g.AsistentePasoID, Evaluacion: ev,
		ArmadaPorID: g.ArmadaPorID, ArmadaPor: g.ArmadaPor, Categoria: categoria, Participantes: participantes,
		Vigente:   apagada == nil && g.Estado == EstadoActiva && !ahora.Before(g.VigenciaDesde) && !ahora.After(g.VigenciaHasta) && g.RigeEn(ahora, zonaLocal),
		CreatedAt: g.CreatedAt, UpdatedAt: g.UpdatedAt, Apagada: apagada, CartelSacado: apagada != nil && g.ApagadaSacada}, nil
}

func idsDe(o dominio.Oferta) []int64 {
	ids := make([]int64, 0, len(o.Items))
	for _, it := range o.Items {
		ids = append(ids, it.ProductoID)
	}
	return ids
}

// productosDe son los ítems de o o, en una oferta en porcentaje, sus participantes.
func productosDe(o dominio.Oferta) []int64 {
	if !dominio.EnPorcentaje(o.Tipo) {
		return idsDe(o)
	}
	return idsDe(dominio.Oferta{Items: o.Participantes})
}

// SePisaCon devuelve las otras ofertas ACTIVA que comparten un producto con o en sus fechas, una vez cada una.
// No impide guardar: en la caja se aplica la que más le conviene al cliente (T-NUE-33).
func (s *Servicio) SePisaCon(ctx context.Context, o dominio.Oferta, excluirID int64) ([]Conflicto, error) {
	out := []Conflicto{}
	if o.Tipo == dominio.TipoMonto { // se calcula al final del ticket: no se pisa con ninguna
		return out, nil
	}
	err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		cs, err := s.repo.Solapadas(ctx, q, productosDe(o), o.VigenciaDesde, o.VigenciaHasta, excluirID, false)
		for _, c := range cs {
			if !slices.ContainsFunc(out, func(x Conflicto) bool { return x.OfertaID == c.OfertaID }) {
				out = append(out, c)
			}
		}
		return err
	})
	return out, err
}

func porcentaje(pb dinero.PuntosBasicos) string { return dominio.FormatearPorcentaje(pb) }

// autorizarPiso decide qué pasa con una oferta que no cumple el piso o queda bajo el costo (RN-25; en un grupo un
// producto puede quedar bajo el costo aunque el piso cumpla): sin forzar es 409; forzada pide el PIN del Dueño (fuera
// de la transacción, RN-21). Si no hace falta, devuelve nil.
func (s *Servicio) autorizarPiso(ctx context.Context, o dominio.Oferta, ev dominio.Evaluacion, f Forzado) (*autorizacion, error) {
	if dominio.EnPorcentaje(o.Tipo) { // el piso va producto por producto y no se puede forzar (RN-31)
		return nil, nil
	}
	costo, bajo, err := dominio.BajoCosto(o)
	if err != nil {
		return nil, err
	}
	if ev.CumplePiso && !bajo {
		return nil, nil
	}
	if !f.Forzar {
		if ev.CumplePiso {
			return nil, errBajoCosto(costo)
		}
		var cola string
		if o.Tipo == dominio.TipoEscalera {
			return nil, errEscalonBajoPiso(ev)
		} else if o.Tipo == dominio.TipoCruzada {
			cola = "El descuento máximo seguro es " + dinero.FormatearPantalla(ev.DescuentoMaximoSeguroCentavos) + "."
		} else {
			cola = "El precio mínimo seguro es " + dinero.FormatearPantalla(ev.PrecioNormalCentavos-ev.DescuentoMaximoSeguroCentavos) + "."
		}
		return nil, dominio.NuevoError(dominio.CodigoBajoPiso,
			"La oferta queda por debajo del margen mínimo ("+porcentaje(o.MargenMinimoPB)+"). "+cola)
	}
	if ev.CumplePiso {
		return s.autorizarConPIN(ctx, f, msgBajoCosto(costo))
	}
	return s.autorizarConPIN(ctx, f, "Ingresá el PIN del Dueño para guardar la oferta bajo el margen mínimo.")
}

// errEscalonBajoPiso nombra el escalón más barato que no llega al margen mínimo.
func errEscalonBajoPiso(ev dominio.Evaluacion) error {
	var e dominio.EscalonEvaluado
	for _, x := range ev.Escalones { // de más caro a más barato
		if !x.CumplePiso {
			e = x
		}
	}
	return dominio.NuevoError(dominio.CodigoBajoPiso, "El escalón de "+strconv.FormatInt(e.CantidadDesde, 10)+
		" o más pide al menos "+dinero.FormatearPantalla(e.PrecioMinimoCentavos)+".")
}

func msgBajoCosto(a dominio.Apagada) string {
	return "El precio queda por debajo del costo (" + dinero.FormatearPantalla(a.CostoCentavos) + ")."
}

func errBajoCosto(a dominio.Apagada) error {
	return dominio.NuevoError(dominio.CodigoBajoPiso, msgBajoCosto(a))
}

// autorizarConPIN pide el PIN del Dueño, salvo que ya esté verificado; pedido es lo que se muestra al pedirlo.
func (s *Servicio) autorizarConPIN(ctx context.Context, f Forzado, pedido string) (*autorizacion, error) {
	v, sabe := s.pin.(interface{ DuenoVerificado(context.Context) bool })
	if strings.TrimSpace(string(f.PIN)) == "" && !(sabe && v.DuenoVerificado(ctx)) {
		return nil, dominio.NuevoError(dominio.CodigoPINRequerido, pedido)
	}
	disp, ok := sesion.DispositivoDe(ctx)
	if !ok {
		return nil, ErrSinDispositivo
	}
	op := operador.ID(ctx, 0)
	if op == 0 {
		return nil, errSinOperador
	}
	dueno, err := s.pin.VerificarDueno(ctx, AccionOfertaBajoPiso, op, disp.ID, f.PIN)
	if err != nil {
		return nil, err
	}
	return &autorizacion{operadorID: op, duenoID: dueno, dispositivoID: disp.ID}, nil
}

// auditarPiso deja OFERTA_BAJO_PISO en la transacción de la oferta (RN-21).
func (s *Servicio) auditarPiso(ctx context.Context, tx db.Ejecutor, a *autorizacion, id int64, o dominio.Oferta, ev dominio.Evaluacion, accion string) error {
	if a == nil {
		return nil
	}
	aut := a.duenoID
	detalle := map[string]any{
		"oferta_id": id, "titulo": o.Titulo, "accion": accion,
		"costo_total_centavos":      int64(ev.CostoTotalCentavos),
		"margen_centavos":           int64(ev.MargenCentavos),
		"margen_requerido_centavos": int64(ev.MargenRequeridoCentavos),
		"margen_minimo_pb":          int64(o.MargenMinimoPB),
		"costo_estimado":            ev.CostoEstimado,
	}
	if len(ev.Escalones) > 0 { // RN-31: cada escalón con lo que deja
		escalones := make([]map[string]any, 0, len(ev.Escalones))
		for _, e := range ev.Escalones {
			escalones = append(escalones, map[string]any{"cantidad_desde": e.CantidadDesde,
				"precio_centavos": int64(e.PrecioCentavos), "margen_centavos": int64(e.MargenCentavos), "cumple_piso": e.CumplePiso})
		}
		detalle["escalones"] = escalones
	}
	_, err := s.aud.Registrar(ctx, tx, auditoria.Entrada{
		UsuarioID: a.operadorID, AutorizadoPor: &aut, DispositivoID: a.dispositivoID,
		Accion: AccionOfertaBajoPiso, Entidad: "oferta", EntidadID: &id,
		Detalle: detalle,
	})
	return err
}

// Crear da de alta una oferta ACTIVA (por defecto) o en BORRADOR (RF-14, RN-25). Con ClaveSolicitud, repetir el envío
// devuelve la primera; con otros datos es clave_repetida.
func (s *Servicio) Crear(ctx context.Context, p PedidoOferta) (Oferta, error) {
	if p.ClaveSolicitud != nil {
		return s.crearUnaVez(ctx, p, *p.ClaveSolicitud)
	}
	return s.crear(ctx, p, "MANUAL", nil, nil)
}

// crear es Crear con el origen de la oferta y controles extra dentro de la transacción de escritura.
// tras corre en la misma transacción, justo después de insertar la oferta (T-PC6-09).
func (s *Servicio) crear(ctx context.Context, p PedidoOferta, origen string, enTx func(tx db.Ejecutor, o dominio.Oferta) error,
	tras func(tx db.Ejecutor, id int64, o dominio.Oferta, ev dominio.Evaluacion) error) (Oferta, error) {
	estado := p.Estado
	switch estado {
	case "":
		estado = EstadoActiva
	case EstadoBorrador, EstadoActiva:
	default:
		return Oferta{}, dominio.DatosInvalidos("Elegí si la oferta empieza en borrador o activa.")
	}
	var o dominio.Oferta
	if err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		var err error
		o, err = s.armar(ctx, q, p, true)
		return err
	}); err != nil {
		return Oferta{}, err
	}
	ev, err := dominio.Evaluar(o)
	if err != nil {
		return Oferta{}, err
	}
	aut, err := s.autorizarPiso(ctx, o, ev, Forzado{Forzar: p.ForzarBajoPiso, PIN: p.PIN})
	if err != nil {
		return Oferta{}, err
	}
	aprobados, err := costosAprobados(aut, o)
	if err != nil {
		return Oferta{}, err
	}
	var id int64
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		if enTx != nil {
			if err := enTx(tx, o); err != nil {
				return err
			}
		}
		var err error
		id, err = s.repo.Insertar(ctx, tx, Guardada{Oferta: o, Estado: estado, Origen: origen, ArmadaPorID: operador.ID(ctx, 0)}, s.ahora())
		if err != nil {
			return err
		}
		if err := s.prender(ctx, tx, id, aprobados); err != nil {
			return err
		}
		if dominio.EnPorcentaje(o.Tipo) && estado == EstadoActiva {
			if err := s.fijar(ctx, tx, id, o); err != nil {
				return err
			}
		}
		if tras != nil {
			if err := tras(tx, id, o, ev); err != nil {
				return err
			}
		}
		return s.auditarPiso(ctx, tx, aut, id, o, ev, "alta")
	})
	if err != nil {
		return Oferta{}, err
	}
	return s.Oferta(ctx, id)
}

func errNoExiste() error { return dominio.NuevoError(dominio.CodigoNoExiste, "Esa oferta no existe.") }

func errFinalizada(mensaje string) error {
	return dominio.NuevoError(dominio.CodigoOfertaFinalizada, mensaje)
}

// Modificar edita una oferta BORRADOR o ACTIVA. Con ventas solo admite cambiar el título
// y acortar el fin de la vigencia (AD-5).
func (s *Servicio) Modificar(ctx context.Context, id int64, p PedidoOferta) (Oferta, error) {
	return s.modificar(ctx, id, p, nil, nil)
}

// modificar es Modificar con un control sobre la oferta guardada, que corre al leerla (puede ajustar el pedido) y otra
// vez dentro de la transacción de escritura, y algo más que se hace en esa transacción.
func (s *Servicio) modificar(ctx context.Context, id int64, p PedidoOferta, control func(Guardada, *PedidoOferta) error,
	tras func(tx db.Ejecutor, o dominio.Oferta) error) (Oferta, error) {
	var (
		g      Guardada
		o      dominio.Oferta
		ventas bool
	)
	if err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		var ok bool
		var err error
		if g, ok, err = s.repo.Leer(ctx, q, id); err != nil {
			return err
		} else if !ok {
			return errNoExiste()
		}
		if control != nil {
			if err := control(g, &p); err != nil {
				return err
			}
		}
		if g.Estado == EstadoFinalizada {
			return errFinalizada("Esa oferta ya terminó: no se puede editar.")
		}
		if ventas, err = s.repo.TieneVentas(ctx, q, id); err != nil {
			return err
		}
		o, err = s.armar(ctx, q, p, !ventas)
		return err
	}); err != nil {
		return Oferta{}, err
	}
	if ventas {
		return s.modificarConVentas(ctx, g, o, Forzado{Forzar: p.ForzarBajoPiso, PIN: p.PIN})
	}
	ev, err := dominio.Evaluar(o)
	if err != nil {
		return Oferta{}, err
	}
	aut, err := s.autorizarPiso(ctx, o, ev, Forzado{Forzar: p.ForzarBajoPiso, PIN: p.PIN})
	if err != nil {
		return Oferta{}, err
	}
	aprobados, err := costosAprobados(aut, o)
	if err != nil {
		return Oferta{}, err
	}
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		actual, ok, err := s.repo.Leer(ctx, tx, id)
		if err != nil {
			return err
		}
		if !ok {
			return errNoExiste()
		}
		if control != nil {
			pedido := p
			if err := control(actual, &pedido); err != nil {
				return err
			}
			// El piso se evaluó con el margen leído antes: si mientras tanto subió, hay que volver a mirarlo (RN-25).
			if pedido.MargenMinimoPB != nil && *pedido.MargenMinimoPB > o.MargenMinimoPB {
				return dominio.NuevoError("oferta_cambio", "El Dueño cambió esa oferta. Abrila de nuevo.")
			}
		}
		if actual.Estado == EstadoFinalizada {
			return errFinalizada("Esa oferta ya terminó: no se puede editar.")
		}
		if conVentas, err := s.repo.TieneVentas(ctx, tx, id); err != nil {
			return err
		} else if conVentas {
			return dominio.NuevoError(dominio.CodigoOfertaConVentas, "Esa oferta ya tuvo ventas: terminala y creá una nueva.")
		}
		otroUniverso := actual.Tipo != o.Tipo || actual.CategoriaID != o.CategoriaID
		refijar := actual.Estado == EstadoActiva && dominio.EnPorcentaje(o.Tipo) && otroUniverso
		// Antes de guardar: las salidas se anotan mientras la oferta todavía es en porcentaje.
		if dominio.EnPorcentaje(actual.Tipo) && otroUniverso {
			if err := s.sacarTodos(ctx, tx, actual); err != nil {
				return err
			}
		}
		if err := s.repo.Actualizar(ctx, tx, Guardada{ID: id, Oferta: o}, s.ahora()); err != nil {
			return err
		}
		if err := s.prender(ctx, tx, id, aprobados); err != nil {
			return err
		}
		if refijar {
			if err := s.fijar(ctx, tx, id, o); err != nil {
				return err
			}
		} else if err := s.revisarAlEditar(ctx, tx, actual, o); err != nil {
			return err
		}
		if tras != nil {
			if err := tras(tx, o); err != nil {
				return err
			}
		}
		return s.auditarPiso(ctx, tx, aut, id, o, ev, "edicion")
	})
	if err != nil {
		return Oferta{}, err
	}
	return s.Oferta(ctx, id)
}

// modificarConVentas aplica AD-5: solo título y acortar el fin (no antes de ahora). Guardar, aun sin cambios, prende
// una oferta apagada; si sigue bajo el costo hay que forzarla con el PIN del Dueño (RN-25), que aprueba el costo de hoy.
// La que ya estaba forzada y sigue prendida conserva su autorización, porque el precio no cambia; una vez apagada, la
// pierde.
func (s *Servicio) modificarConVentas(ctx context.Context, g Guardada, o dominio.Oferta, f Forzado) (Oferta, error) {
	errVentas := dominio.NuevoError(dominio.CodigoOfertaConVentas, "Esa oferta ya tuvo ventas: terminala y creá una nueva.")
	if o.Tipo != g.Tipo || o.PrecioCentavos != g.PrecioCentavos || o.CantidadMinima != g.CantidadMinima ||
		o.DescuentoCentavos != g.DescuentoCentavos || o.DescuentoPB != g.DescuentoPB ||
		o.MargenMinimoPB != g.MargenMinimoPB || o.DiasSemana != g.DiasSemana || o.Grupo.ID != g.Grupo.ID || !o.VigenciaDesde.Equal(g.VigenciaDesde) || !mismosItems(o.Items, g.Items) ||
		!slices.Equal(o.Escalones, g.Escalones) || o.CategoriaID != g.CategoriaID || o.MontoMinimoCentavos != g.MontoMinimoCentavos {
		return Oferta{}, errVentas
	}
	ahora := s.ahora()
	switch {
	case o.VigenciaHasta.After(g.VigenciaHasta):
		return Oferta{}, errVentas
	case o.VigenciaHasta.Before(g.VigenciaHasta) && o.VigenciaHasta.Before(ahora):
		return Oferta{}, dominio.DatosInvalidos("La oferta no puede terminar antes de ahora.")
	}
	costo, bajo, err := dominio.BajoCosto(o)
	if err != nil {
		return Oferta{}, err
	}
	_, sinAutorizar, err := dominio.BajoCostoSinAutorizar(o, g.CostosAutorizados)
	if err != nil {
		return Oferta{}, err
	}
	var (
		aut *autorizacion
		ev  dominio.Evaluacion
	)
	if bajo && (g.Apagada != nil || sinAutorizar) {
		if !f.Forzar {
			return Oferta{}, errBajoCosto(costo)
		}
		if aut, err = s.autorizarConPIN(ctx, f, msgBajoCosto(costo)); err != nil {
			return Oferta{}, err
		}
		if ev, err = dominio.Evaluar(o); err != nil {
			return Oferta{}, err
		}
	}
	aprobados, err := costosAprobados(aut, o)
	if err != nil {
		return Oferta{}, err
	}
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		actual, ok, err := s.repo.Leer(ctx, tx, g.ID)
		if err != nil {
			return err
		}
		if !ok {
			return errNoExiste()
		}
		if actual.Estado == EstadoFinalizada {
			return errFinalizada("Esa oferta ya terminó: no se puede editar.")
		}
		if err := s.repo.ActualizarTituloYHasta(ctx, tx, g.ID, o.Titulo, o.VigenciaHasta, ahora); err != nil {
			return err
		}
		if aut == nil && actual.Apagada == nil {
			aprobados = actual.CostosAutorizados
		}
		if err := s.prender(ctx, tx, g.ID, aprobados); err != nil {
			return err
		}
		guardada, _, err := s.repo.Leer(ctx, tx, g.ID)
		if err != nil {
			return err
		}
		if err := s.revisarParticipantes(ctx, tx, guardada, nil); err != nil {
			return err
		}
		return s.auditarPiso(ctx, tx, aut, g.ID, o, ev, "reactivacion")
	})
	if err != nil {
		return Oferta{}, err
	}
	return s.Oferta(ctx, g.ID)
}

func mismosItems(a, b []dominio.ItemOferta) bool {
	if len(a) != len(b) {
		return false
	}
	clave := func(it dominio.ItemOferta) string {
		return fmt.Sprintf("%012d|%d|%s", it.ProductoID, it.CantidadMilesimas, it.Rol)
	}
	ka, kb := make([]string, 0, len(a)), make([]string, 0, len(b))
	for i := range a {
		ka, kb = append(ka, clave(a[i])), append(kb, clave(b[i]))
	}
	slices.Sort(ka)
	slices.Sort(kb)
	return slices.Equal(ka, kb)
}

// Activar pasa un borrador a ACTIVA: controla solapes y piso con los datos de hoy (RN-25).
func (s *Servicio) Activar(ctx context.Context, id int64, f Forzado) (Oferta, error) {
	var o dominio.Oferta
	if err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		g, ok, err := s.repo.Leer(ctx, q, id)
		if err != nil {
			return err
		}
		if !ok {
			return errNoExiste()
		}
		if g.Estado != EstadoBorrador {
			return dominio.NuevoError(dominio.CodigoTransicionInvalida, "Solo se activa una oferta en borrador.")
		}
		if g.Items, err = s.resolverItems(ctx, q, g.Items, true); err != nil {
			return err
		}
		o = g.Oferta
		if err := o.Validar(); err != nil {
			return err
		}
		return o.ValidarContraPrecioNormal()
	}); err != nil {
		return Oferta{}, err
	}
	ev, err := dominio.Evaluar(o)
	if err != nil {
		return Oferta{}, err
	}
	aut, err := s.autorizarPiso(ctx, o, ev, f)
	if err != nil {
		return Oferta{}, err
	}
	aprobados, err := costosAprobados(aut, o)
	if err != nil {
		return Oferta{}, err
	}
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		actual, ok, err := s.repo.Leer(ctx, tx, id)
		if err != nil {
			return err
		}
		if !ok {
			return errNoExiste()
		}
		if actual.Estado != EstadoBorrador {
			return dominio.NuevoError(dominio.CodigoTransicionInvalida, "Solo se activa una oferta en borrador.")
		}
		if err := s.repo.CambiarEstado(ctx, tx, id, EstadoBorrador, EstadoActiva, s.ahora()); err != nil {
			return err
		}
		if err := s.prender(ctx, tx, id, aprobados); err != nil {
			return err
		}
		// Con lo guardado ahora: el borrador se pudo editar después de la lectura de arriba.
		if dominio.EnPorcentaje(actual.Tipo) {
			if err := s.fijar(ctx, tx, id, actual.Oferta); err != nil {
				return err
			}
		}
		return s.auditarPiso(ctx, tx, aut, id, o, ev, "activacion")
	})
	if err != nil {
		return Oferta{}, err
	}
	return s.Oferta(ctx, id)
}

// Finalizar termina una oferta BORRADOR o ACTIVA, sin PIN. FINALIZADA es final.
func (s *Servicio) Finalizar(ctx context.Context, id int64) (Oferta, error) {
	err := s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		g, ok, err := s.repo.Leer(ctx, tx, id)
		if err != nil {
			return err
		}
		if !ok {
			return errNoExiste()
		}
		if g.Estado == EstadoFinalizada {
			return errFinalizada("Esa oferta ya terminó.")
		}
		return s.repo.CambiarEstado(ctx, tx, id, g.Estado, EstadoFinalizada, s.ahora())
	})
	if err != nil {
		return Oferta{}, err
	}
	return s.Oferta(ctx, id)
}

// Oferta devuelve una oferta con su evaluación de hoy.
func (s *Servicio) Oferta(ctx context.Context, id int64) (Oferta, error) {
	var out Oferta
	err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		g, ok, err := s.repo.Leer(ctx, q, id)
		if err != nil {
			return err
		}
		if !ok {
			return errNoExiste()
		}
		out, err = s.componer(ctx, q, g)
		return err
	})
	if err != nil {
		return out, err
	}
	return out, s.ordenarPorVentas(ctx, out.Tipo, out.Participantes)
}

// Ofertas lista las ofertas, la más nueva primero; estado "" = todas.
func (s *Servicio) Ofertas(ctx context.Context, estado Estado) ([]Oferta, error) {
	var out []Oferta
	err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		gs, err := s.repo.Listar(ctx, q, estado)
		if err != nil {
			return err
		}
		for _, g := range gs {
			o, err := s.componer(ctx, q, g)
			if err != nil {
				return err
			}
			out = append(out, o)
		}
		return nil
	})
	return out, err
}

// Simular evalúa el piso y el simulador de un pedido sin guardar ni auditar (RF-85 b).
func (s *Servicio) Simular(ctx context.Context, p PedidoOferta) (dominio.Evaluacion, error) {
	_, ev, err := s.simular(ctx, p)
	return ev, err
}

func (s *Servicio) simular(ctx context.Context, p PedidoOferta) (dominio.Oferta, dominio.Evaluacion, error) {
	var o dominio.Oferta
	if err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		var err error
		o, err = s.armar(ctx, q, p, true)
		if err != nil || !dominio.EnPorcentaje(o.Tipo) {
			return err
		}
		h, err := s.participantesDeBorrador(ctx, q, o, p.OfertaID)
		o.Participantes = h.participan
		return err
	}); err != nil {
		return o, dominio.Evaluacion{}, err
	}
	ev, err := dominio.Evaluar(o)
	return o, ev, err
}

// Alertas lista las ofertas ACTIVA no vencidas que, con el costo vigente, quedaron bajo
// el piso (CP-60) o apagadas por el costo (RN-25). Se deriva al leer: no escribe.
func (s *Servicio) Alertas(ctx context.Context) ([]Alerta, error) {
	var out []Alerta
	err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		gs, err := s.repo.Listar(ctx, q, EstadoActiva)
		if err != nil {
			return err
		}
		ahora := s.ahora()
		for _, g := range gs {
			// En porcentaje nunca entra en «bajo el piso»: el que no cumple sale solo (RN-31).
			if g.VigenciaHasta.Before(ahora) || dominio.EnPorcentaje(g.Tipo) {
				continue
			}
			o, err := s.componer(ctx, q, g)
			if err != nil {
				return err
			}
			if !o.Evaluacion.CumplePiso || o.Apagada != nil {
				out = append(out, Alerta{OfertaID: o.ID, Titulo: o.Titulo, Evaluacion: o.Evaluacion, Apagada: o.Apagada != nil})
			}
		}
		return nil
	})
	return out, err
}
