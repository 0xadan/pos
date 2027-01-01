package servicio

import (
	"context"
	"log/slog"
	"slices"
	"strconv"
	"strings"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

// AvisoOferta es la fila de OFERTA_AVISO de una venta y una oferta (RF-84).
type AvisoOferta struct {
	ID       int64
	OfertaID int64
	VentaID  int64
	Aceptado bool
}

// Ofertas es el puerto a las ofertas (T-PC5-01, RF-14, RN-18). nil = sin ofertas:
// el ticket se comporta como antes. Sin red ni IA: solo la base y el reloj.
type Ofertas interface {
	// Aplicables devuelve las ofertas ACTIVA vigentes ahora más las de presentes (ids
	// de item_venta.oferta_id del ticket, aunque estén finalizadas o vencidas: lo puesto
	// se mantiene), con los precios normales de hoy. q es la transacción del ticket.
	Aplicables(ctx context.Context, q db.Ejecutor, presentes []int64) ([]dominio.OfertaTicket, error)
	// Oferta devuelve una oferta en cualquier estado: la devolución la lee tal como era (AD-2).
	Oferta(ctx context.Context, q db.Ejecutor, id int64) (dominio.OfertaTicket, bool, error)
	MarcarAviso(ctx context.Context, ventaID, ofertaID int64, aceptado bool) (AvisoOferta, error)
	// AvisoDe lee con q: quien llama ya tiene una conexión de lectura y no puede pedir otra.
	AvisoDe(ctx context.Context, q db.Ejecutor, ventaID, ofertaID int64) (AvisoOferta, bool, error)
	// ParticipaEnMonto son las ofertas por monto vigentes en las que hoy participa ese producto: es la marca que se
	// guarda en el renglón al cargarlo (RN-31). Mira solo ese producto, no el catálogo.
	ParticipaEnMonto(ctx context.Context, q db.Ejecutor, productoID int64) ([]int64, error)
}

// avisoMontoPBPorDefecto es desde qué parte del monto sale «Le faltan…» si no se configuró (RF-84).
const avisoMontoPBPorDefecto dinero.PuntosBasicos = 9000

// ConAvisoMonto hace que la parte del monto desde la que se avisa se lea en cada uso (oferta_monto_aviso_pb).
func (s *Servicio) ConAvisoMonto(desde func() dinero.PuntosBasicos) *Servicio {
	s.avisoMontoPB = desde
	return s
}

// marcarMonto le pone al producto que se va a cargar las ofertas por monto en las que participa. Sin ninguna vigente no
// consulta nada.
func (s *Servicio) marcarMonto(ctx context.Context, q db.Ejecutor, ofertas []dominio.OfertaTicket, p *dominio.ProductoTicket) error {
	if s.ofertas == nil || !slices.ContainsFunc(ofertas, func(o dominio.OfertaTicket) bool { return o.Tipo == dominio.OfertaMonto && o.Vigente }) {
		return nil
	}
	ids, err := s.ofertas.ParticipaEnMonto(ctx, q, p.ProductoID)
	if err != nil {
		return err
	}
	p.MontoOfertas = dominio.MarcarMonto(ids...)
	return nil
}

// conAnulados suma a v los descuentos por monto que tuvo y hoy están en 0: con ellos se sabe qué renglones lo conservan
// si la oferta terminó (decisión 36). quitar los vuelve a sacar.
func (s *Servicio) conAnulados(ctx context.Context, q db.Ejecutor, v *dominio.Venta) (quitar func(), err error) {
	if s.ofertas == nil || v.ID == 0 {
		return func() {}, nil
	}
	anulados, err := s.repo.AjustesMontoAnulados(ctx, q, v.ID)
	if err != nil {
		return nil, err
	}
	sumados := map[int64]bool{}
	for _, a := range anulados {
		if !slices.ContainsFunc(v.Items, func(it dominio.ItemVenta) bool { return it.ID == a.ID }) {
			v.Items = append(v.Items, a)
			sumados[a.ID] = true
		}
	}
	return func() {
		v.Items = slices.DeleteFunc(v.Items, func(it dominio.ItemVenta) bool { return sumados[it.ID] })
	}, nil
}

// fotoItems es cómo estaban las líneas antes de un cálculo, para guardar solo lo que cambió.
func fotoItems(v *dominio.Venta) map[int64]dominio.ItemVenta {
	foto := make(map[int64]dominio.ItemVenta, len(v.Items))
	for _, it := range v.Items {
		foto[it.ID] = it
	}
	return foto
}

// guardarCambios guarda las líneas de v que cambiaron respecto de antes (cantidad, importe o pausa) y agrega las nuevas,
// a las que les pone su id. Devuelve los ids de las nuevas, en orden; si algo cambió, actualiza los totales.
func (s *Servicio) guardarCambios(ctx context.Context, tx db.Ejecutor, v *dominio.Venta, antes map[int64]dominio.ItemVenta) ([]int64, error) {
	cambio := false
	var nuevas []int
	for i, it := range v.Items {
		previo, estaba := antes[it.ID]
		if !estaba {
			nuevas = append(nuevas, i)
			continue
		}
		if it.CantidadMilesimas == previo.CantidadMilesimas && it.ImporteCentavos == previo.ImporteCentavos && it.EnPausa == previo.EnPausa {
			continue
		}
		cambio = true
		it.VentaID = v.ID
		if err := s.repo.ActualizarCantidadItem(ctx, tx, it); err != nil {
			return nil, err
		}
	}
	var ultimo int64
	if v.UltimoItemID != nil {
		ultimo = *v.UltimoItemID
	}
	ids := make([]int64, 0, len(nuevas))
	for _, i := range nuevas {
		item := v.Items[i]
		item.VentaID = v.ID
		id, err := s.repo.InsertarItem(ctx, tx, item)
		if err != nil {
			return nil, err
		}
		if item.ID == ultimo {
			v.UltimoItemID = &id
		}
		v.Items[i].ID, v.Items[i].VentaID = id, v.ID
		ids = append(ids, id)
		cambio = true
	}
	if !cambio {
		return ids, nil
	}
	return ids, s.repo.ActualizarTotalesVenta(ctx, tx, *v)
}

// ConOfertas configura el puerto Ofertas (nil = sin ofertas).
func (s *Servicio) ConOfertas(o Ofertas) *Servicio {
	s.ofertas = o
	return s
}

// ofertasDelTicket lee las ofertas que cuentan para el ticket v: las vigentes y las ya puestas.
func (s *Servicio) ofertasDelTicket(ctx context.Context, q db.Ejecutor, v *dominio.Venta) ([]dominio.OfertaTicket, error) {
	if s.ofertas == nil {
		return nil, nil
	}
	var presentes []int64
	for _, it := range v.Items {
		if it.OfertaID != nil && it.CantidadMilesimas > 0 && !slices.Contains(presentes, *it.OfertaID) {
			presentes = append(presentes, *it.OfertaID)
		}
	}
	// El Supr de una unidad anula el AJUSTE antes de recalcular: si la oferta está apagada igual hay que leerla (RN-25).
	// Las terminadas que solo estaban en esos AJUSTE se siguen sin leer.
	var bajadas []int64
	for _, id := range v.OfertasBajadas() {
		if !slices.Contains(presentes, id) && !slices.Contains(bajadas, id) {
			bajadas = append(bajadas, id)
		}
	}
	// Un descuento por monto que hoy está en 0 puede volver: su oferta se lee aunque haya terminado (decisión 36).
	if v.ID != 0 {
		anulados, err := s.repo.AjustesMontoAnulados(ctx, q, v.ID)
		if err != nil {
			return nil, err
		}
		for _, a := range anulados {
			if a.OfertaID != nil && !slices.Contains(presentes, *a.OfertaID) {
				presentes = append(presentes, *a.OfertaID)
			}
		}
	}
	ofertas, err := s.ofertas.Aplicables(ctx, q, slices.Concat(presentes, bajadas))
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(ofertas, func(o dominio.OfertaTicket) bool {
		// Una categoría terminada se sigue leyendo: con ella se rehace lo que quedó puesto (CP-135).
		return !o.Vigente && !o.Apagada && o.Tipo != dominio.OfertaCategoria && o.Tipo != dominio.OfertaMonto &&
			slices.Contains(bajadas, o.ID)
	}), nil
}

// vigentesDe deja las ofertas que aplican a líneas nuevas.
func vigentesDe(ofertas []dominio.OfertaTicket) []dominio.OfertaTicket {
	out := make([]dominio.OfertaTicket, 0, len(ofertas))
	for _, o := range ofertas {
		if o.Vigente {
			out = append(out, o)
		}
	}
	return out
}

// paraLineaNueva son las vigentes más las apagadas puestas en el ticket: ConOferta no pone las apagadas, pero las
// necesita para que la unidad nueva no se junte con lo que ellas descuentan (RN-25). Lo mismo con una categoría
// terminada (CP-135).
func paraLineaNueva(ofertas []dominio.OfertaTicket) []dominio.OfertaTicket {
	out := make([]dominio.OfertaTicket, 0, len(ofertas))
	for _, o := range ofertas {
		if o.Vigente || o.Apagada || o.Tipo == dominio.OfertaCategoria {
			out = append(out, o)
		}
	}
	return out
}

// ofertasVigentes lee las ofertas que rigen ahora, sin ticket: para mostrar el precio de oferta en las consultas.
func (s *Servicio) ofertasVigentes(ctx context.Context, q db.Ejecutor) ([]dominio.OfertaTicket, error) {
	if s.ofertas == nil {
		return nil, nil
	}
	ofertas, err := s.ofertas.Aplicables(ctx, q, nil)
	return vigentesDe(ofertas), err
}

// conPrecioDeOferta completa EnOferta del producto consultado (propuesta 0130).
func (s *Servicio) conPrecioDeOferta(ctx context.Context, q db.Ejecutor, p *dominio.ProductoTicket) error {
	ofertas, err := s.ofertasVigentes(ctx, q)
	if err != nil {
		return err
	}
	p.EnOferta = dominio.EnOferta(ofertas, p.ProductoID, p.Tipo, p.PrecioVentaCentavos, p.PrecioKgCentavos, p.UnidadesPorPack > 1 || p.PrecioPackCentavos != nil)
	p.PorCantidad = dominio.MejorPorCantidad(ofertas, p.ProductoID, p.Tipo, p.PrecioVentaCentavos, p.UnidadesPorPack > 1 || p.PrecioPackCentavos != nil)
	p.PorEscalera = dominio.MejorEscalon(ofertas, p.ProductoID, p.Tipo, p.PrecioVentaCentavos, p.UnidadesPorPack > 1 || p.PrecioPackCentavos != nil)
	return nil
}

// buscarConOferta busca en el catálogo y completa EnOferta de cada fila.
func (s *Servicio) buscarConOferta(ctx context.Context, q db.Ejecutor, f dominio.FiltroBusqueda) (dominio.ResultadoBusqueda, error) {
	r, err := s.cat.BuscarProductos(ctx, q, f)
	if err != nil || len(r.Filas) == 0 {
		return r, err
	}
	ofertas, err := s.ofertasVigentes(ctx, q)
	if err != nil {
		return dominio.ResultadoBusqueda{}, err
	}
	for i := range r.Filas {
		p := &r.Filas[i]
		p.EnOferta = dominio.EnOferta(ofertas, p.ProductoID, p.Tipo, p.PrecioVentaCentavos, p.PrecioKgCentavos, p.UnidadesPorPack > 1 || p.PrecioPackCentavos != nil)
		p.PorCantidad = dominio.MejorPorCantidad(ofertas, p.ProductoID, p.Tipo, p.PrecioVentaCentavos, p.UnidadesPorPack > 1 || p.PrecioPackCentavos != nil)
		p.PorEscalera = dominio.MejorEscalon(ofertas, p.ProductoID, p.Tipo, p.PrecioVentaCentavos, p.UnidadesPorPack > 1 || p.PrecioPackCentavos != nil)
	}
	return r, nil
}

// aplicarOfertas recalcula los ajustes de oferta del ticket y los guarda en la misma
// transacción: anula (cantidad 0, sin borrar) los que ya no van y agrega los nuevos.
// Actualiza los totales solo si algo cambió. Si una línea quedara en $0 o menos, falla
// y la transacción entera se deshace.
func (s *Servicio) aplicarOfertas(ctx context.Context, tx db.Ejecutor, v *dominio.Venta, ofertas []dominio.OfertaTicket) error {
	if s.ofertas == nil || len(ofertas) == 0 {
		return nil
	}
	quitar, err := s.conAnulados(ctx, tx, v)
	if err != nil {
		return err
	}
	defer quitar()
	antes := fotoItems(v)
	cambios, err := v.AplicarOfertas(ofertas, s.ahora())
	if err != nil {
		return err
	}
	if len(cambios) == 0 {
		return nil
	}
	_, err = s.guardarCambios(ctx, tx, v, antes)
	return err
}

// ofertasBajoMargen nombra, para la previa de un descuento a mano, los renglones con oferta que quedarían bajo el
// margen (RN-31). copia ya lleva el descuento y antes no. Es un aviso: si falla, queda en el registro y no frena el ajuste.
func (s *Servicio) ofertasBajoMargen(ctx context.Context, q db.Ejecutor, antes, copia *dominio.Venta) ([]string, error) {
	ofertas, err := s.ofertasDelTicket(ctx, q, copia)
	if err != nil {
		return nil, err
	}
	margenes := make(map[int64]dinero.PuntosBasicos, len(ofertas))
	for _, o := range ofertas {
		margenes[o.ID] = o.MargenMinimoPB
	}
	nombres, err := copia.OfertasBajoMargen(antes, margenes)
	if err != nil {
		slog.Error("pos: no se pudo comparar el descuento con el margen de las ofertas", "venta_id", copia.ID, "error", err)
		return nil, nil
	}
	return nombres, nil
}

// controlarDevolucionConOferta aplica AD-2: una devolución parcial que toca una oferta con
// AJUSTE (cantidad, combo o cruzada) tiene que devolver todo lo de esa oferta junto. Una oferta por kilo no lo pide.
func (s *Servicio) controlarDevolucionConOferta(ctx context.Context, q db.Ejecutor, v *dominio.Venta, res dominio.ResumenDevolucion) error {
	if s.ofertas == nil || res.Total {
		return nil
	}
	nuevoDevuelto := make(map[int64]dinero.Milesimas, len(res.Items))
	for _, it := range res.Items {
		nuevoDevuelto[it.ItemID] = it.NuevoDevueltoMilesimas
	}
	var conAjuste []int64
	for _, it := range v.Items {
		if it.Tipo == dominio.ItemAjuste && it.OfertaID != nil && it.CantidadMilesimas > 0 && !slices.Contains(conAjuste, *it.OfertaID) {
			conAjuste = append(conAjuste, *it.OfertaID)
		}
	}
	for _, ofertaID := range conAjuste {
		o, ok, err := s.ofertas.Oferta(ctx, q, ofertaID)
		if err != nil {
			return err
		}
		if !ok || o.Tipo == dominio.OfertaCategoria || o.Tipo == dominio.OfertaMonto {
			continue // va línea por línea; el descuento por monto lo recalcula el dominio (RN-18)
		}
		var lineas []dominio.ItemVenta
		for _, it := range v.Items {
			if it.Tipo == dominio.ItemAjuste || it.CantidadMilesimas <= 0 || it.ProductoID == nil {
				continue
			}
			if o.Tipo == dominio.OfertaPrecio && it.Tipo == dominio.ItemPesable {
				continue // por kilo descuenta por gramo: cada pesada se devuelve sola por lo que se pagó (ADR 0125)
			}
			if o.Tipo == dominio.OfertaCruzada {
				if !ofertaIncluyeProducto(o, *it.ProductoID) {
					continue
				}
			} else if (it.OfertaID == nil || *it.OfertaID != ofertaID) && !ajustadaPor(v, it.ID, ofertaID) {
				continue
			}
			lineas = append(lineas, it)
		}
		tocada := false
		for _, l := range lineas {
			if _, ok := nuevoDevuelto[l.ID]; ok {
				tocada = true
			}
		}
		if !tocada {
			continue
		}
		for _, l := range lineas {
			devuelto, ok := nuevoDevuelto[l.ID]
			if !ok {
				devuelto = l.DevueltoMilesimas
			}
			if devuelto < l.CantidadMilesimas {
				return &dominio.Error{Codigo: dominio.CodigoOfertaIncompleta, Mensaje: `Ese producto entró en la oferta "` + o.Titulo + `": devolvé todo lo de esa oferta junto y volvé a cobrar lo que el cliente se queda.`}
			}
		}
	}
	return nil
}

// ajustadaPor dice si la línea tiene un AJUSTE activo de la oferta (las que se pisan no van en la línea).
func ajustadaPor(v *dominio.Venta, lineaID, ofertaID int64) bool {
	return slices.ContainsFunc(v.Items, func(a dominio.ItemVenta) bool {
		return a.Tipo == dominio.ItemAjuste && a.CantidadMilesimas > 0 && a.OfertaID != nil && *a.OfertaID == ofertaID &&
			a.ItemAjustadoID != nil && *a.ItemAjustadoID == lineaID
	})
}

func ofertaIncluyeProducto(o dominio.OfertaTicket, productoID int64) bool {
	for _, it := range o.Items {
		if it.ProductoID == productoID {
			return true
		}
	}
	return false
}

// ComplementoAviso es el producto que la venta cruzada propone sumar.
type ComplementoAviso struct {
	ProductoID        int64
	Nombre            string
	Tipo              string
	PLU               *int64
	CantidadMilesimas dinero.Milesimas
}

// AvisoCaja es la oferta que la caja propone para el ticket en curso (RF-84).
type AvisoCaja struct {
	OfertaID int64
	Titulo   string
	Texto    string
	// Motivo dice por qué sale la oferta; vacío si no se pudo leer algún disparador.
	Motivo            string
	DescuentoCentavos dinero.Centavos
	YaMostrado        bool
	// FaltaUna: es una oferta por cantidad y el complemento es una más de lo que ya lleva (propuesta 0145).
	FaltaUna    bool
	Complemento ComplementoAviso
	// Tipo es TipoAvisoCruzada, TipoAvisoFaltaUna o TipoAvisoMonto. El de monto no tiene complemento: FaltaCentavos
	// es lo que falta para llegar.
	Tipo          string
	FaltaCentavos dinero.Centavos
}

// Los tipos de aviso de la caja.
const (
	TipoAvisoCruzada  = "CRUZADA"
	TipoAvisoFaltaUna = "FALTA_UNA"
	TipoAvisoMonto    = "MONTO"
)

// candidatoAviso calcula la oferta que corresponde avisar en el ticket EnCurso del dispositivo: una venta cruzada o una
// por cantidad a la que le falta una; entre las dos, la que más ahorra. Mira solo las que pasan el filtro. nil si no hay
// ticket, el cobro está abierto o no hay candidata. Solo lectura.
func (s *Servicio) candidatoAviso(ctx context.Context, q db.Ejecutor, dispositivoID int64, pasa func(ofertaID int64) bool) (*dominio.Venta, *dominio.AvisoCruzada, error) {
	if s.ofertas == nil {
		return nil, nil, nil
	}
	v, err := s.repo.LeerEnCurso(ctx, q, dispositivoID)
	if err != nil || v == nil {
		return nil, nil, err
	}
	ofertas, err := s.ofertasDelTicket(ctx, q, v)
	if err != nil {
		return nil, nil, err
	}
	vigentes := vigentesDe(ofertas)
	// Los dos se calculan con todas, para que el ahorro cuente las que se pisan, y se filtran después.
	cruzada := v.AvisoCruzada(vigentes, pasa)
	falta := v.AvisoFaltaUna(vigentes, pasa)
	mejor := cruzada
	if falta != nil && (cruzada == nil || falta.DescuentoCentavos > cruzada.DescuentoCentavos) {
		mejor = falta
	}
	desde := avisoMontoPBPorDefecto
	if s.avisoMontoPB != nil {
		desde = s.avisoMontoPB()
	}
	if monto := v.AvisoMonto(ofertas, desde, pasa); monto != nil && (mejor == nil || monto.DescuentoCentavos > mejor.DescuentoCentavos) {
		mejor = monto
	}
	return v, mejor, nil
}

// AvisoCruzada devuelve la oferta a proponer en el ticket en curso o nil (RF-84). omitir son las que el cajero ya cerró.
func (s *Servicio) AvisoCruzada(ctx context.Context, omitir ...int64) (*AvisoCaja, error) {
	disp, err := dispositivoDe(ctx)
	if err != nil {
		return nil, err
	}
	var out *AvisoCaja
	err = s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		if _, err := s.turno.ExigirTurnoAbierto(ctx, q); err != nil {
			return err
		}
		v, cand, err := s.candidatoAviso(ctx, q, disp.ID, func(id int64) bool { return !slices.Contains(omitir, id) })
		if err != nil || cand == nil {
			return err
		}
		if cand.FaltaCentavos > 0 {
			_, mostrado, err := s.ofertas.AvisoDe(ctx, q, v.ID, cand.OfertaID)
			if err != nil {
				return err
			}
			out = &AvisoCaja{
				Tipo: TipoAvisoMonto, OfertaID: cand.OfertaID, Titulo: cand.Titulo, DescuentoCentavos: cand.DescuentoCentavos,
				YaMostrado: mostrado, FaltaCentavos: cand.FaltaCentavos,
				// 1 punto básico = 0,01 %: en milésimas es ×10.
				Texto: "Le faltan " + dinero.FormatearPantalla(cand.FaltaCentavos) + " para el " +
					dinero.FormatearCantidadCSV(dinero.Milesimas(cand.DescuentoPB*10)) + " % de descuento.",
			}
			return nil
		}
		prod, ok, err := s.cat.BuscarActivoPorID(ctx, q, cand.ComplementoProductoID)
		if err != nil || !ok {
			return err
		}
		_, mostrado, err := s.ofertas.AvisoDe(ctx, q, v.ID, cand.OfertaID)
		if err != nil {
			return err
		}
		motivo, err := s.motivoAviso(ctx, q, cand)
		if err != nil {
			return err
		}
		tipo := TipoAvisoCruzada
		if cand.FaltaUna != nil {
			tipo = TipoAvisoFaltaUna
		}
		out = &AvisoCaja{
			Tipo:     tipo,
			Motivo:   motivo,
			OfertaID: cand.OfertaID, Titulo: cand.Titulo, DescuentoCentavos: cand.DescuentoCentavos, YaMostrado: mostrado,
			Texto: textoAviso(prod, cand), FaltaUna: cand.FaltaUna != nil,
			Complemento: ComplementoAviso{ProductoID: prod.ProductoID, Nombre: prod.Nombre, Tipo: prod.Tipo, PLU: prod.PLU,
				CantidadMilesimas: cand.ComplementoCantidadMilesimas},
		}
		return nil
	})
	return out, err
}

func textoAviso(prod dominio.ProductoTicket, cand *dominio.AvisoCruzada) string {
	if o := cand.FaltaUna; o != nil {
		nombre := prod.Nombre
		if o.Mezcla && len(o.Items) > 1 && o.GrupoNombre != "" {
			nombre = o.GrupoNombre
		}
		return "Llevando 1 más: " + strconv.FormatInt(o.CantidadMinima, 10) + " x " + nombre + " por " + dinero.FormatearPantalla(o.PrecioCentavos) + "."
	}
	cantidad := ""
	if prod.Tipo == "PESABLE" {
		cantidad = strconv.FormatInt(int64(cand.ComplementoCantidadMilesimas), 10) + " g de "
	} else if cand.ComplementoCantidadMilesimas != 1000 && cand.ComplementoCantidadMilesimas%1000 == 0 {
		cantidad = strconv.FormatInt(int64(cand.ComplementoCantidadMilesimas)/1000, 10) + " x "
	}
	return "Llevando " + cantidad + prod.Nombre + ": " + dinero.FormatearPantalla(cand.DescuentoCentavos) + " menos."
}

// motivoAviso arma «Oferta porque lleva 2 X y 200 g de Y» con los disparadores de la oferta.
func (s *Servicio) motivoAviso(ctx context.Context, q db.Ejecutor, cand *dominio.AvisoCruzada) (string, error) {
	if o := cand.FaltaUna; o != nil {
		motivo := "Ahorra " + dinero.FormatearPantalla(cand.DescuentoCentavos) + "."
		if o.Mezcla && len(o.Items) > 1 {
			motivo += " Puede ser cualquiera del grupo."
		}
		return motivo, nil
	}
	items := make([]dominio.ItemOfertaTicket, 0, len(cand.Disparadores))
	for _, d := range cand.Disparadores {
		items = append(items, dominio.ItemOfertaTicket{ProductoID: d.ProductoID, CantidadMilesimas: d.CantidadMilesimas})
	}
	lista, err := s.listaConCantidad(ctx, q, items)
	if err != nil || lista == "" {
		return "", err
	}
	return "Oferta porque lleva " + lista, nil
}

// listaConCantidad escribe «2 X y 200 g de Y». Si un producto ya no está activo, "".
func (s *Servicio) listaConCantidad(ctx context.Context, q db.Ejecutor, items []dominio.ItemOfertaTicket) (string, error) {
	partes := make([]string, 0, len(items))
	for _, d := range items {
		p, ok, err := s.cat.BuscarActivoPorID(ctx, q, d.ProductoID)
		if err != nil || !ok {
			return "", err
		}
		cantidad := strconv.FormatInt(int64(d.CantidadMilesimas)/1000, 10) + " "
		if p.Tipo == "PESABLE" {
			cantidad = strconv.FormatInt(int64(d.CantidadMilesimas), 10) + " g de "
		}
		partes = append(partes, cantidad+p.Nombre)
	}
	n := len(partes)
	if n == 0 {
		return "", nil
	}
	if n == 1 {
		return partes[0], nil
	}
	return strings.Join(partes[:n-1], ", ") + " y " + partes[n-1], nil
}

// MarcarAvisoCruzada registra que se mostró (o aceptó) la venta cruzada en el ticket en curso.
// Es idempotente: una fila por venta y oferta. Sin ticket abierto: sin_ticket.
func (s *Servicio) MarcarAvisoCruzada(ctx context.Context, ofertaID int64, aceptado bool) (AvisoOferta, error) {
	disp, err := dispositivoDe(ctx)
	if err != nil {
		return AvisoOferta{}, err
	}
	if s.ofertas == nil {
		return AvisoOferta{}, dominio.ErrSinTicketCobro
	}
	var ventaID int64
	err = s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		if _, err := s.turno.ExigirTurnoAbierto(ctx, q); err != nil {
			return err
		}
		v, cand, err := s.candidatoAviso(ctx, q, disp.ID, func(id int64) bool { return id == ofertaID })
		if err != nil {
			return err
		}
		if v == nil {
			return dominio.ErrSinTicketCobro
		}
		ventaID = v.ID
		if cand != nil && cand.OfertaID == ofertaID {
			return nil
		}
		// Ya mostrada en esta venta: seguir con «mostrado» o «aceptado» es idempotente.
		if _, hay, err := s.ofertas.AvisoDe(ctx, q, v.ID, ofertaID); err != nil {
			return err
		} else if hay {
			return nil
		}
		return &dominio.Error{Codigo: dominio.CodigoAvisoNoCorresponde, Mensaje: "Ese aviso ya no corresponde."}
	})
	if err != nil {
		return AvisoOferta{}, err
	}
	return s.ofertas.MarcarAviso(ctx, ventaID, ofertaID, aceptado)
}
