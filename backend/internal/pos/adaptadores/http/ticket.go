package http

import (
	"bytes"
	"encoding/json"
	"net/http"
	"strconv"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/servidor"
)

type itemVentaSalida struct {
	ID          int64  `json:"id"`
	VentaID     int64  `json:"venta_id"`
	ProductoID  *int64 `json:"producto_id"`
	RubroID     *int64 `json:"rubro_id"`
	RubroNombre string `json:"rubro_nombre,omitempty"`
	OfertaID    *int64 `json:"oferta_id"`
	// PRECIO, CANTIDAD, COMBO o CRUZADA; null sin oferta. La caja pone «Oferta» en las de PRECIO (propuesta 0130).
	OfertaTipo             *string `json:"oferta_tipo"`
	OfertaVeces            int64   `json:"oferta_veces,omitempty"` // en el AJUSTE: cuántas veces entró la oferta en el ticket
	ItemAjustadoID         *int64  `json:"item_ajustado_id"`
	Tipo                   string  `json:"tipo"`
	Descripcion            string  `json:"descripcion"`
	CantidadMilesimas      int64   `json:"cantidad_milesimas"`
	UnidadesPorPack        int64   `json:"unidades_por_pack"`
	PrecioUnitarioCentavos int64   `json:"precio_unitario_centavos"`
	ImporteCentavos        int64   `json:"importe_centavos"`
	CostoUnitarioCentavos  int64   `json:"costo_unitario_centavos"`
	CostoEstimado          bool    `json:"costo_estimado"`
	DevueltoMilesimas      int64   `json:"devuelto_milesimas"`
	TieneAjuste            bool    `json:"tiene_ajuste"`
	CreatedAt              string  `json:"created_at"`
	// Fecha de vencimiento de la ficha (AAAA-MM-DD): la caja avisa si ya pasó, sin frenar la venta (RF-36).
	VenceEl string `json:"vence_el,omitempty"`
}

type clienteVentaSalida struct {
	ID             int64   `json:"id"`
	Nombre         string  `json:"nombre"`
	Telefono       *string `json:"telefono"`
	LimiteCentavos int64   `json:"limite_centavos"`
	SaldoCentavos  int64   `json:"saldo_centavos"`
	EstadoDeuda    string  `json:"estado_deuda"`
}

type ventaSalida struct {
	ID                 int64               `json:"id"`
	NumeroTicket       int64               `json:"numero_ticket"`
	TurnoID            int64               `json:"turno_id"`
	UsuarioID          int64               `json:"usuario_id"`
	DispositivoID      int64               `json:"dispositivo_id"`
	ClienteID          *int64              `json:"cliente_id"`
	Cliente            *clienteVentaSalida `json:"cliente"`
	FechaHora          string              `json:"fecha_hora"`
	TotalBrutoCentavos int64               `json:"total_bruto_centavos"`
	AjustesCentavos    int64               `json:"ajustes_centavos"`
	TotalFinalCentavos int64               `json:"total_final_centavos"`
	Estado             string              `json:"estado"`
	FacturarManual     bool                `json:"facturar_manual"`
	MotivoCancelacion  *string             `json:"motivo_cancelacion"`
	Nota               *string             `json:"nota"`
	Sena               *string             `json:"sena"`
	Unidades           int64               `json:"unidades"`
	UltimoItemID       *int64              `json:"ultimo_item_id"`
	CreatedAt          string              `json:"created_at"`
	Items              []itemVentaSalida   `json:"items"`
	// El descuento por monto puesto (null si no hay) y los descuentos a mano que no suman (T-NUE-160, RN-18).
	DescuentoMonto    *descuentoMontoSalida `json:"descuento_monto"`
	DescuentosEnPausa []enPausaSalida       `json:"descuentos_en_pausa"`
}

type descuentoMontoSalida struct {
	OfertaID            int64 `json:"oferta_id"`
	DescuentoPB         int64 `json:"descuento_pb"`
	MontoMinimoCentavos int64 `json:"monto_minimo_centavos"`
	BaseCentavos        int64 `json:"base_centavos"`
	ImporteCentavos     int64 `json:"importe_centavos"` // negativo
}

type enPausaSalida struct {
	ItemID          int64  `json:"item_id"`
	Descripcion     string `json:"descripcion"`
	ImporteCentavos int64  `json:"importe_centavos"` // negativo
}

type respuestaVenta struct {
	Venta *ventaSalida `json:"venta"`
}

type productoRapidoSalida struct {
	ID                  int64   `json:"id"`
	RubroID             int64   `json:"rubro_id"`
	Nombre              string  `json:"nombre"`
	Marca               *string `json:"marca"`
	CategoriaID         int64   `json:"categoria_id"`
	PrecioVentaCentavos int64   `json:"precio_venta_centavos"`
	CostoCentavos       int64   `json:"costo_centavos"`
	CostoReal           bool    `json:"costo_real"`
	Codigo              string  `json:"codigo"`
}

type respuestaProductoRapido struct {
	Venta    *ventaSalida         `json:"venta"`
	Producto productoRapidoSalida `json:"producto"`
}

func salidaVenta(v *dominio.Venta) *ventaSalida {
	if v == nil {
		return nil
	}
	items := make([]itemVentaSalida, 0, len(v.Items))
	pausados := []enPausaSalida{}
	for _, it := range v.Items {
		if it.EnPausa { // no es una línea del ticket: va aparte
			pausados = append(pausados, enPausaSalida{ItemID: it.ID, Descripcion: it.Descripcion,
				ImporteCentavos: int64(it.PrecioUnitarioCentavos)})
			continue
		}
		var veces int64
		if it.Tipo == dominio.ItemAjuste && it.OfertaID != nil && it.CantidadMilesimas > 0 {
			veces = dominio.VecesDeOferta(v.Items, *it.OfertaID)
		}
		items = append(items, itemVentaSalida{
			ID:                     it.ID,
			VentaID:                it.VentaID,
			ProductoID:             it.ProductoID,
			RubroID:                it.RubroID,
			RubroNombre:            it.RubroNombre,
			OfertaID:               it.OfertaID,
			OfertaTipo:             textoONulo(string(it.OfertaTipo)),
			OfertaVeces:            veces,
			ItemAjustadoID:         it.ItemAjustadoID,
			Tipo:                   string(it.Tipo),
			Descripcion:            it.Descripcion,
			CantidadMilesimas:      int64(it.CantidadMilesimas),
			UnidadesPorPack:        it.UnidadesPorPack,
			PrecioUnitarioCentavos: int64(it.PrecioUnitarioCentavos),
			ImporteCentavos:        int64(it.ImporteCentavos),
			CostoUnitarioCentavos:  int64(it.CostoUnitarioCentavos),
			CostoEstimado:          it.CostoEstimado,
			DevueltoMilesimas:      int64(it.DevueltoMilesimas),
			TieneAjuste:            it.TieneAjuste,
			CreatedAt:              db.Fecha(it.CreatedAt),
			VenceEl:                it.VenceEl,
		})
	}
	var cli *clienteVentaSalida
	if v.Cliente != nil {
		cli = &clienteVentaSalida{
			ID:             v.Cliente.ID,
			Nombre:         v.Cliente.Nombre,
			Telefono:       v.Cliente.Telefono,
			LimiteCentavos: int64(v.Cliente.LimiteCentavos),
			SaldoCentavos:  int64(v.Cliente.SaldoCentavos),
			EstadoDeuda:    v.Cliente.EstadoDeuda,
		}
	}
	var monto *descuentoMontoSalida
	if d := v.DescuentoMonto(); d != nil {
		monto = &descuentoMontoSalida{OfertaID: d.OfertaID, DescuentoPB: int64(d.DescuentoPB),
			MontoMinimoCentavos: int64(d.MontoMinimoCentavos), BaseCentavos: int64(d.BaseCentavos),
			ImporteCentavos: int64(d.ImporteCentavos)}
	}
	return &ventaSalida{
		DescuentoMonto:     monto,
		DescuentosEnPausa:  pausados,
		ID:                 v.ID,
		NumeroTicket:       v.NumeroTicket,
		TurnoID:            v.TurnoID,
		UsuarioID:          v.UsuarioID,
		DispositivoID:      v.DispositivoID,
		ClienteID:          v.ClienteID,
		Cliente:            cli,
		FechaHora:          db.Fecha(v.FechaHora),
		TotalBrutoCentavos: int64(v.TotalBrutoCentavos),
		AjustesCentavos:    int64(v.AjustesCentavos),
		TotalFinalCentavos: int64(v.TotalFinalCentavos),
		Estado:             string(v.Estado),
		FacturarManual:     v.FacturarManual,
		Nota:               v.Nota,
		Sena:               v.Sena,
		MotivoCancelacion:  v.MotivoCancelacion,
		Unidades:           v.Unidades(),
		UltimoItemID:       v.UltimoItemID,
		CreatedAt:          db.Fecha(v.CreatedAt),
		Items:              items,
	}
}

func salidaProductoRapido(p servicio.ProductoRapidoCreado) productoRapidoSalida {
	return productoRapidoSalida{
		ID:                  p.ID,
		RubroID:             p.RubroID,
		Nombre:              p.Nombre,
		Marca:               p.Marca,
		CategoriaID:         p.CategoriaID,
		PrecioVentaCentavos: int64(p.PrecioVentaCentavos),
		CostoCentavos:       int64(p.CostoCentavos),
		CostoReal:           p.CostoReal,
		Codigo:              p.Codigo,
	}
}

// parcialesSalida es el cobro en tramos de la venta que espera el resto (T-PC2-07). Sin un
// tramo aprobado las tres claves no aparecen.
type parcialesSalida struct {
	PagosParciales   []pagoParcialSalida `json:"pagos_parciales,omitempty"`
	RestanteCentavos *int64              `json:"restante_centavos,omitempty"`
	CobroAbierto     *bool               `json:"cobro_abierto,omitempty"`
}

type pagoParcialSalida struct {
	Medio         string `json:"medio"`
	CuentaCobroID int64  `json:"cuenta_cobro_id"`
	MontoCentavos int64  `json:"monto_centavos"`
	PasadoManual  bool   `json:"pasado_manual,omitempty"`
}

func salidaParciales(e *servicio.EstadoCobroTicket) parcialesSalida {
	if e == nil {
		return parcialesSalida{}
	}
	out := parcialesSalida{PagosParciales: make([]pagoParcialSalida, 0, len(e.PagosParciales))}
	for _, p := range e.PagosParciales {
		out.PagosParciales = append(out.PagosParciales, pagoParcialSalida{Medio: p.Medio, CuentaCobroID: p.CuentaCobroID,
			MontoCentavos: int64(p.MontoCentavos), PasadoManual: p.PasadoManual})
	}
	restante, abierto := int64(e.RestanteCentavos), e.CobroAbierto
	out.RestanteCentavos, out.CobroAbierto = &restante, &abierto
	return out
}

func (m *manejador) verTicket(w http.ResponseWriter, r *http.Request) {
	v, err := m.svc.TicketEnCurso(r.Context())
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	estado, err := m.svc.EstadoCobroTicket(r.Context())
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, struct {
		respuestaVenta
		parcialesSalida
	}{respuestaVenta{Venta: salidaVenta(v)}, salidaParciales(estado)})
}

type escanearEntrada struct {
	Codigo          *string `json:"codigo"`
	Origen          *string `json:"origen"`
	Multiplicador   *int64  `json:"multiplicador"`
	ImporteCentavos *int64  `json:"importe_centavos"`
	GramosMilesimas *int64  `json:"gramos_milesimas"`
}

func (m *manejador) escanear(w http.ResponseWriter, r *http.Request) {
	var e escanearEntrada
	if err := servidor.LeerJSON(w, r, &e); err != nil || e.Codigo == nil || e.Origen == nil {
		m.responderFallo(w, r, dominio.DatosInvalidos("Los datos del código no son válidos."))
		return
	}
	mult := int64(1)
	if e.Multiplicador != nil {
		mult = *e.Multiplicador
	}
	var imp *dinero.Centavos
	if e.ImporteCentavos != nil {
		c := dinero.Centavos(*e.ImporteCentavos)
		imp = &c
	}
	var gr *dinero.Milesimas
	if e.GramosMilesimas != nil {
		g := dinero.Milesimas(*e.GramosMilesimas)
		gr = &g
	}
	v, err := m.svc.EscanearCodigo(r.Context(), servicio.EscanearPedido{
		Codigo:          *e.Codigo,
		Origen:          dominio.OrigenCodigo(*e.Origen),
		Multiplicador:   mult,
		ImporteCentavos: imp,
		GramosMilesimas: gr,
	})
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, respuestaVenta{Venta: salidaVenta(&v)})
}

func centavosPtr(c *dinero.Centavos) *int64 {
	if c == nil {
		return nil
	}
	v := int64(*c)
	return &v
}

type productoPanelSalida struct {
	Posicion            int     `json:"posicion,omitempty"`
	ProductoID          int64   `json:"producto_id"`
	Nombre              string  `json:"nombre"`
	Tipo                string  `json:"tipo"`
	CodigoGenerico      *string `json:"codigo_generico"`
	PLU                 *int64  `json:"plu"`
	PrecioVentaCentavos *int64  `json:"precio_venta_centavos"`
	PrecioKgCentavos    *int64  `json:"precio_kg_centavos"`
	CategoriaID         int64   `json:"categoria_id"`
	CategoriaNombre     string  `json:"categoria_nombre"`
	RubroID             int64   `json:"rubro_id"`
	RubroNombre         string  `json:"rubro_nombre"`
	Activo              bool    `json:"activo"`
	FotoURL             *string `json:"foto_url"`
	// Precio de la oferta que rige ahora (por unidad o por kilo) y su oferta; null = sin precio de oferta (propuesta 0130).
	PrecioOfertaCentavos *int64             `json:"precio_oferta_centavos"`
	OfertaID             *int64             `json:"oferta_id"`
	PorCantidad          *porCantidadSalida `json:"oferta_cantidad"`
	PorEscalera          *porEscaleraSalida `json:"oferta_escalera"`
}

type categoriaPanelSalida struct {
	CategoriaID     int64                 `json:"categoria_id"`
	CategoriaNombre string                `json:"categoria_nombre"`
	RubroID         int64                 `json:"rubro_id"`
	RubroNombre     string                `json:"rubro_nombre"`
	Atajo           *string               `json:"atajo"`
	Productos       []productoPanelSalida `json:"productos"`
}

type panelSalida struct {
	TurnoID    *int64                 `json:"turno_id"` // null sin turno abierto
	MasUsados  []productoPanelSalida  `json:"mas_usados"`
	Categorias []categoriaPanelSalida `json:"categorias"`
}

// textoONulo devuelve nil para el texto vacío.
func textoONulo(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// porEscaleraSalida es el primer escalón que mejora el precio de hoy; null = no hay (RF-14).
type porEscaleraSalida struct {
	OfertaID       int64 `json:"oferta_id"`
	CantidadDesde  int64 `json:"cantidad_desde"`
	PrecioCentavos int64 `json:"precio_centavos"`
}

func salidaPorEscalera(o *dominio.PorEscalera) *porEscaleraSalida {
	if o == nil {
		return nil
	}
	return &porEscaleraSalida{OfertaID: o.OfertaID, CantidadDesde: o.CantidadDesde, PrecioCentavos: int64(o.PrecioCentavos)}
}

// porCantidadSalida es una oferta «2 por $3.500»; null = no hay (propuesta 0146).
type porCantidadSalida struct {
	OfertaID       int64 `json:"oferta_id"`
	Cantidad       int64 `json:"cantidad"`
	PrecioCentavos int64 `json:"precio_centavos"`
}

func salidaPorCantidad(o *dominio.PorCantidad) *porCantidadSalida {
	if o == nil {
		return nil
	}
	return &porCantidadSalida{OfertaID: o.OfertaID, Cantidad: o.Cantidad, PrecioCentavos: int64(o.PrecioCentavos)}
}

func salidaPrecioOferta(o *dominio.PrecioOferta) (precio, oferta *int64) {
	if o == nil {
		return nil, nil
	}
	return centavosPtr(&o.PrecioCentavos), &o.OfertaID
}

func salidaProductoPanel(p dominio.ProductoPanel) productoPanelSalida {
	precio, oferta := salidaPrecioOferta(p.EnOferta)
	return productoPanelSalida{
		Posicion:             p.Posicion,
		ProductoID:           p.ProductoID,
		Nombre:               p.Nombre,
		Tipo:                 p.Tipo,
		CodigoGenerico:       p.CodigoGenerico,
		PLU:                  p.PLU,
		PrecioVentaCentavos:  centavosPtr(p.PrecioVentaCentavos),
		PrecioKgCentavos:     centavosPtr(p.PrecioKgCentavos),
		CategoriaID:          p.CategoriaID,
		CategoriaNombre:      p.CategoriaNombre,
		RubroID:              p.RubroID,
		RubroNombre:          p.RubroNombre,
		Activo:               p.Activo,
		FotoURL:              p.FotoURL,
		PrecioOfertaCentavos: precio,
		OfertaID:             oferta,
		PorCantidad:          salidaPorCantidad(p.PorCantidad),
		PorEscalera:          salidaPorEscalera(p.PorEscalera),
	}
}

// idONulo devuelve nil para el id 0.
func idONulo(id int64) *int64 {
	if id == 0 {
		return nil
	}
	return &id
}

func (m *manejador) panel(w http.ResponseWriter, r *http.Request) {
	p, err := m.svc.PanelLateral(r.Context())
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	masUsados := make([]productoPanelSalida, 0, len(p.MasUsados))
	for _, prod := range p.MasUsados {
		masUsados = append(masUsados, salidaProductoPanel(prod))
	}
	cats := make([]categoriaPanelSalida, 0, len(p.Categorias))
	for _, c := range p.Categorias {
		prods := make([]productoPanelSalida, 0, len(c.Productos))
		for _, prod := range c.Productos {
			prods = append(prods, salidaProductoPanel(prod))
		}
		cats = append(cats, categoriaPanelSalida{
			CategoriaID:     c.CategoriaID,
			CategoriaNombre: c.CategoriaNombre,
			RubroID:         c.RubroID,
			RubroNombre:     c.RubroNombre,
			Atajo:           c.Atajo,
			Productos:       prods,
		})
	}
	servidor.ResponderJSON(w, http.StatusOK, panelSalida{
		TurnoID:    idONulo(p.TurnoID),
		MasUsados:  masUsados,
		Categorias: cats,
	})
}

type codigoCajaSalida struct {
	ProductoID          int64   `json:"producto_id"`
	Nombre              string  `json:"nombre"`
	Tipo                string  `json:"tipo"`
	CodigoGenerico      *string `json:"codigo_generico"`
	PLU                 *int64  `json:"plu"`
	PrecioVentaCentavos *int64  `json:"precio_venta_centavos"`
	PrecioKgCentavos    *int64  `json:"precio_kg_centavos"`
	RubroID             int64   `json:"rubro_id"`
	RubroNombre         string  `json:"rubro_nombre"`
	CategoriaNombre     string  `json:"categoria_nombre"`
	// Precio de la oferta que rige ahora (por unidad o por kilo) y su oferta; null = sin precio de oferta (propuesta 0130).
	PrecioOfertaCentavos *int64             `json:"precio_oferta_centavos"`
	OfertaID             *int64             `json:"oferta_id"`
	PorCantidad          *porCantidadSalida `json:"oferta_cantidad"`
	PorEscalera          *porEscaleraSalida `json:"oferta_escalera"`
}

type respuestaCodigoCaja struct {
	Producto codigoCajaSalida `json:"producto"`
}

func (m *manejador) consultarCodigo(w http.ResponseWriter, r *http.Request) {
	prod, err := m.svc.ConsultarCodigoCaja(r.Context(), r.PathValue("codigo"))
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, respuestaCodigoCaja{Producto: salidaCodigoCaja(prod)})
}

func salidaCodigoCaja(prod dominio.ProductoTicket) codigoCajaSalida {
	precio, oferta := salidaPrecioOferta(prod.EnOferta)
	return codigoCajaSalida{
		ProductoID:           prod.ProductoID,
		Nombre:               prod.Nombre,
		Tipo:                 prod.Tipo,
		CodigoGenerico:       prod.CodigoGenerico,
		PLU:                  prod.PLU,
		PrecioVentaCentavos:  centavosPtr(prod.PrecioVentaCentavos),
		PrecioKgCentavos:     centavosPtr(prod.PrecioKgCentavos),
		RubroID:              prod.RubroID,
		RubroNombre:          prod.RubroNombre,
		CategoriaNombre:      prod.CategoriaNombre,
		PrecioOfertaCentavos: precio,
		OfertaID:             oferta,
		PorCantidad:          salidaPorCantidad(prod.PorCantidad),
		PorEscalera:          salidaPorEscalera(prod.PorEscalera),
	}
}

type agregarPesableEntrada struct {
	ProductoID      *int64 `json:"producto_id"`
	GramosMilesimas *int64 `json:"gramos_milesimas"`
	ImporteCentavos *int64 `json:"importe_centavos"`
}

func (m *manejador) agregarPesable(w http.ResponseWriter, r *http.Request) {
	var e agregarPesableEntrada
	if err := servidor.LeerJSON(w, r, &e); err != nil || e.ProductoID == nil {
		m.responderFallo(w, r, dominio.DatosInvalidos("Faltan datos del pesable."))
		return
	}
	var gr *dinero.Milesimas
	if e.GramosMilesimas != nil {
		g := dinero.Milesimas(*e.GramosMilesimas)
		gr = &g
	}
	var imp *dinero.Centavos
	if e.ImporteCentavos != nil {
		c := dinero.Centavos(*e.ImporteCentavos)
		imp = &c
	}
	v, err := m.svc.AgregarPesable(r.Context(), servicio.AgregarPesablePedido{
		ProductoID:      *e.ProductoID,
		GramosMilesimas: gr,
		ImporteCentavos: imp,
	})
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, respuestaVenta{Venta: salidaVenta(&v)})
}

type agregarProductoEntrada struct {
	ProductoID    *int64 `json:"producto_id"`
	Multiplicador *int64 `json:"multiplicador"`
}

func (m *manejador) agregarProducto(w http.ResponseWriter, r *http.Request) {
	var e agregarProductoEntrada
	if err := servidor.LeerJSON(w, r, &e); err != nil || e.ProductoID == nil {
		m.responderFallo(w, r, dominio.DatosInvalidos("Faltan datos del producto."))
		return
	}
	mult := int64(1)
	if e.Multiplicador != nil {
		mult = *e.Multiplicador
	}
	v, err := m.svc.AgregarProductoPorID(r.Context(), servicio.AgregarProductoPedido{
		ProductoID:    *e.ProductoID,
		Multiplicador: mult,
	})
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, respuestaVenta{Venta: salidaVenta(&v)})
}

func (m *manejador) suprimirItem(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		m.responderFallo(w, r, dominio.DatosInvalidos("Ese ítem no es válido."))
		return
	}
	v, err := m.svc.SuprimirItem(r.Context(), id)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, respuestaVenta{Venta: salidaVenta(&v)})
}

func (m *manejador) quitarItem(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		m.responderFallo(w, r, dominio.DatosInvalidos("Ese ítem no es válido."))
		return
	}
	v, err := m.svc.QuitarItem(r.Context(), id)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, respuestaVenta{Venta: salidaVenta(&v)})
}

func (m *manejador) restaurarItem(w http.ResponseWriter, r *http.Request) {
	ventaID, errVenta := strconv.ParseInt(r.PathValue("id"), 10, 64)
	id, err := strconv.ParseInt(r.PathValue("item_id"), 10, 64)
	if errVenta != nil || ventaID <= 0 || err != nil || id <= 0 {
		m.responderFallo(w, r, dominio.DatosInvalidos("Ese ítem no es válido."))
		return
	}
	v, err := m.svc.RestaurarItem(r.Context(), ventaID, id)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	m.svc.AvisarVisor(r.Context()) // la ruta no está bajo /api/caja/
	servidor.ResponderJSON(w, http.StatusOK, respuestaVenta{Venta: salidaVenta(&v)})
}

func (m *manejador) sumarItem(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		m.responderFallo(w, r, dominio.DatosInvalidos("Ese ítem no es válido."))
		return
	}
	v, err := m.svc.SumarItem(r.Context(), id)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, respuestaVenta{Venta: salidaVenta(&v)})
}

type productoRapidoEntrada struct {
	Codigo              *string `json:"codigo"`
	Nombre              *string `json:"nombre"`
	PrecioVentaCentavos *int64  `json:"precio_venta_centavos"`
	CategoriaID         *int64  `json:"categoria_id"`
	Marca               *string `json:"marca"`
	CostoCentavos       *int64  `json:"costo_centavos"`
	Multiplicador       *int64  `json:"multiplicador"`
	// RF-92 y RF-93 (ADR 0086), solo el Dueño.
	IVAPB               int64  `json:"iva_pb"`
	GrupoPrecioID       *int64 `json:"grupo_precio_id"`
	ConfirmarDiferencia bool   `json:"confirmar_diferencia"`
}

func (m *manejador) productoRapido(w http.ResponseWriter, r *http.Request) {
	var e productoRapidoEntrada
	if err := servidor.LeerJSON(w, r, &e); err != nil || e.Codigo == nil || e.Nombre == nil || e.PrecioVentaCentavos == nil || e.CategoriaID == nil {
		m.responderFallo(w, r, dominio.DatosInvalidos("Faltan datos del producto."))
		return
	}
	var costo dinero.Centavos
	if e.CostoCentavos != nil {
		costo = dinero.Centavos(*e.CostoCentavos)
	}
	mult := int64(1)
	if e.Multiplicador != nil {
		mult = *e.Multiplicador
	}
	res, err := m.svc.CrearProductoRapidoYAgregar(r.Context(), servicio.ProductoRapidoPedido{
		Codigo:              *e.Codigo,
		Nombre:              *e.Nombre,
		PrecioVentaCentavos: dinero.Centavos(*e.PrecioVentaCentavos),
		CategoriaID:         *e.CategoriaID,
		Marca:               e.Marca,
		CostoCentavos:       costo,
		Multiplicador:       mult,
		IVAPB:               dinero.PuntosBasicos(e.IVAPB),
		GrupoPrecioID:       e.GrupoPrecioID,
		ConfirmarDiferencia: e.ConfirmarDiferencia,
	})
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusCreated, respuestaProductoRapido{
		Venta:    salidaVenta(&res.Venta),
		Producto: salidaProductoRapido(res.Producto),
	})
}

type asignarClienteEntrada struct {
	ClienteID json.RawMessage `json:"cliente_id"`
}

func (m *manejador) asignarCliente(w http.ResponseWriter, r *http.Request) {
	var e asignarClienteEntrada
	if err := servidor.LeerJSON(w, r, &e); err != nil || len(e.ClienteID) == 0 {
		m.responderFallo(w, r, dominio.DatosInvalidos("Indicá el cliente a asignar."))
		return
	}
	var clienteID *int64
	if !bytes.Equal(bytes.TrimSpace(e.ClienteID), []byte("null")) {
		var id int64
		if err := json.Unmarshal(e.ClienteID, &id); err != nil {
			m.responderFallo(w, r, dominio.DatosInvalidos("Ese cliente no es válido."))
			return
		}
		clienteID = &id
	}
	v, err := m.svc.AsignarCliente(r.Context(), clienteID)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, respuestaVenta{Venta: salidaVenta(v)})
}

type alternarFacturaEntrada struct {
	Facturar *bool `json:"facturar"`
}

type cuitFacturableSalida struct {
	CUIT        string `json:"cuit"`
	RazonSocial string `json:"razon_social"`
}

type respuestaFactura struct {
	Venta *ventaSalida           `json:"venta"`
	Cuits []cuitFacturableSalida `json:"cuits"`
}

// alternarFactura es PUT /api/caja/ticket/factura {facturar}: la tecla C (RF-10). Devuelve el ticket con su
// marca y los CUIT con certificado y punto de venta para elegir el de la parte efectivo/fiado.
func (m *manejador) alternarFactura(w http.ResponseWriter, r *http.Request) {
	var e alternarFacturaEntrada
	if err := servidor.LeerJSON(w, r, &e); err != nil || e.Facturar == nil {
		m.responderFallo(w, r, dominio.DatosInvalidos("Indicá si el ticket va con factura."))
		return
	}
	res, err := m.svc.AlternarFactura(r.Context(), *e.Facturar)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	cuits := make([]cuitFacturableSalida, 0, len(res.Cuits))
	for _, c := range res.Cuits {
		cuits = append(cuits, cuitFacturableSalida{CUIT: c.CUIT, RazonSocial: c.RazonSocial})
	}
	servidor.ResponderJSON(w, http.StatusOK, respuestaFactura{Venta: salidaVenta(&res.Venta), Cuits: cuits})
}
