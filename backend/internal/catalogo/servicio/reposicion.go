package servicio

import (
	"context"
	"errors"
	"sort"
	"strings"
	"time"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/whatsapp"
)

// Lista de reposición y pedidos al proveedor (T-PC6-02, RF-18, RF-90, CP-70, ADR 0064).
// Todo corre en la base local: sin internet. Sin PIN ni auditoría (propuesta 0028, RN-21); el
// permiso «solo Dueño» lo aplica shared/permisos.

// FiltroReposicion es la ventana [Desde, Hasta) en UTC y, opcional, un proveedor.
type FiltroReposicion struct {
	Desde       time.Time
	Hasta       time.Time
	ProveedorID int64
	// DesdeDe reemplaza a Desde en los productos de esos proveedores.
	DesdeDe map[int64]time.Time
	// ConMinimo suma los productos con control de stock que están en su «Avisar con» o abajo.
	ConMinimo bool
	// Anotados suma los productos con «Se acabó» que no se vendieron (T-NUE-136).
	Anotados []int64
}

// FilaReposicion es un producto de la lista con su proveedor (nil = «Sin proveedor»).
type FilaReposicion struct {
	dominio.ItemReposicion
	ProveedorID       *int64
	ProveedorNombre   string
	ProveedorActivo   bool
	ProveedorTelefono *string
	// Marcas de stock del producto y su categoría, y el saldo guardado (RF-19).
	ProductoControlaStock  bool
	CategoriaControlaStock bool
	Saldo                  dinero.Milesimas
	Minimo                 *dinero.Milesimas
}

// FiltroPedidos filtra el historial. Los ceros son «sin filtro»; DesdeID es exclusivo (se pide
// de id menor, orden id DESC).
type FiltroPedidos struct {
	Estado      dominio.EstadoPedido
	ProveedorID int64
	DesdeID     int64
	Limite      int
	UsuarioID   int64 // 0 = de cualquiera
}

// ItemPedidoNuevo es un renglón listo para guardar, con el nombre del producto de ese momento.
type ItemPedidoNuevo struct {
	ProductoID      int64
	Descripcion     string
	Cantidad        dinero.Milesimas
	UnidadesPorPack int64
	Sugerida        *dinero.Milesimas
	Piezas          *int64
	Motivo          dominio.MotivoPedido
}

// EnvioPedido son los datos opcionales del envío. Medio "" = WhatsApp si hay teléfono válido lo decide la
// API; Llega "" = el próximo día de visita del proveedor.
type EnvioPedido struct {
	Medio string
	Llega string
}

// PedidoVista es un pedido con el texto de WhatsApp. En BORRADOR el texto se arma al momento
// (con los costos de hoy); desde ENVIADO es el guardado y los costos no se informan.
type PedidoVista struct {
	dominio.Pedido
	TextoVistaPrevia   string
	TotalCostoEstimado *dinero.Centavos
}

// FijarComercio fija el nombre de fantasía del encabezado del pedido (comercio.json, RF-90). Se
// llama al armar y al guardar la configuración.
func (s *Servicio) FijarComercio(nombreFantasia string) { s.comercio.Store(&nombreFantasia) }

func (s *Servicio) nombreComercio() string {
	if p := s.comercio.Load(); p != nil {
		return *p
	}
	return ""
}

// ventanaReposicion devuelve [desde, hasta) en UTC de los últimos dias días locales, hoy incluido.
func ventanaReposicion(ahora time.Time, dias int) (desde, hasta time.Time, desdeFecha, hastaFecha string) {
	hoy := ahora.In(zonaCompras)
	medianoche := time.Date(hoy.Year(), hoy.Month(), hoy.Day(), 0, 0, 0, 0, zonaCompras)
	ini := medianoche.AddDate(0, 0, -(dias - 1))
	fin := medianoche.AddDate(0, 0, 1)
	return ini.UTC(), fin.UTC(), ini.Format(time.DateOnly), medianoche.Format(time.DateOnly)
}

// diasDesde cuenta los días de esa fecha (AAAA-MM-DD) a hoy, incluidos los dos, hasta el máximo; 0 sin fecha o si es
// futura.
func diasDesde(fecha string, ahora time.Time) int {
	desde, err := time.Parse(time.DateOnly, fecha)
	if err != nil {
		return 0
	}
	hoy, _ := time.Parse(time.DateOnly, ahora.In(zonaCompras).Format(time.DateOnly))
	return min(max(int(hoy.Sub(desde)/(24*time.Hour))+1, 0), dominio.DiasReposicionMaximo)
}

// conservarMotivos completa el motivo de los renglones que ya estaban en el borrador y vinieron sin él.
func conservarMotivos(nuevos []dominio.DatosItemPedido, antes []dominio.ItemPedido) {
	for i := range nuevos {
		for _, it := range antes {
			if it.ProductoID == nuevos[i].ProductoID && nuevos[i].Motivo == "" {
				nuevos[i].Motivo = it.Motivo
			}
		}
	}
}

// Reposicion arma la lista sugerida de los últimos dias días (0 = 7; 1 a 90), agrupada por
// proveedor (los que tienen algo anotado, primero) y con «Sin proveedor» aparte. Con proveedorID, solo ese proveedor y
// sin_proveedor vacío; sin días, mira desde la última compra a ese proveedor (RF-18).
func (s *Servicio) Reposicion(ctx context.Context, dias int, proveedorID int64) (dominio.Reposicion, error) {
	if dias < 0 || dias > dominio.DiasReposicionMaximo {
		return dominio.Reposicion{}, dominio.DatosInvalidos("Elegí entre 1 y 90 días.")
	}
	q := s.base.Lector()
	desdeCompra := false
	if proveedorID > 0 {
		if _, err := s.repo.LeerProveedor(ctx, q, proveedorID); err != nil {
			return dominio.Reposicion{}, err
		}
		if dias == 0 {
			fecha, err := s.repo.UltimaCompraAProveedor(ctx, q, proveedorID)
			if err != nil {
				return dominio.Reposicion{}, err
			}
			dias = diasDesde(fecha, s.ahora())
			desdeCompra = dias > 0
		}
	}
	if dias == 0 {
		dias = dominio.DiasReposicionPorDefecto
	}
	return s.armarReposicion(ctx, dias, desdeCompra, proveedorID, nil)
}

// ReposicionDesdeCompras es la lista de todos los proveedores mirando, en cada uno, desde su última compra; sin
// compras, los días por defecto (RF-18).
func (s *Servicio) ReposicionDesdeCompras(ctx context.Context) (dominio.Reposicion, error) {
	fechas, err := s.repo.UltimasCompras(ctx, s.base.Lector())
	if err != nil {
		return dominio.Reposicion{}, err
	}
	diasDe := make(map[int64]int, len(fechas))
	for id, fecha := range fechas {
		if d := diasDesde(fecha, s.ahora()); d > 0 {
			diasDe[id] = d
		}
	}
	return s.armarReposicion(ctx, dominio.DiasReposicionPorDefecto, false, 0, diasDe)
}

// armarReposicion mira los últimos dias días; en los proveedores de diasDe, los suyos.
func (s *Servicio) armarReposicion(ctx context.Context, dias int, desdeCompra bool, proveedorID int64, diasDe map[int64]int) (dominio.Reposicion, error) {
	q := s.base.Lector()
	desde, hasta, df, hf := ventanaReposicion(s.ahora(), dias)
	desdeDe := make(map[int64]time.Time, len(diasDe))
	for id, d := range diasDe {
		desdeDe[id], _, _, _ = ventanaReposicion(s.ahora(), d)
	}
	faltantes, err := s.repo.ListarFaltantes(ctx, q, 0, s.ahora())
	if err != nil {
		return dominio.Reposicion{}, err
	}
	anotados := make(map[int64]*dominio.Faltante, len(faltantes))
	idsAnotados := make([]int64, 0, len(faltantes))
	for i, f := range faltantes {
		anotados[f.ProductoID] = &faltantes[i]
		idsAnotados = append(idsAnotados, f.ProductoID)
	}
	filas, err := s.repo.ListarReposicion(ctx, q, FiltroReposicion{Desde: desde, Hasta: hasta, ProveedorID: proveedorID, DesdeDe: desdeDe,
		ConMinimo: s.StockGlobal(), Anotados: idsAnotados})
	if err != nil {
		return dominio.Reposicion{}, err
	}
	// Lo anotado va primero; el resto queda en el orden de siempre.
	sort.SliceStable(filas, func(a, b int) bool {
		return anotados[filas[a].ProductoID] != nil && anotados[filas[b].ProductoID] == nil
	})
	rep := dominio.Reposicion{Dias: dias, DesdeUltimaCompra: desdeCompra, DesdeFecha: df, HastaFecha: hf,
		Grupos: []dominio.GrupoReposicion{}, SinProveedor: []dominio.ItemReposicion{}}
	indice := map[int64]int{}
	for _, f := range filas {
		it := f.ItemReposicion
		it.CantidadSugerida = it.Vendido
		if it.Tipo == dominio.TipoPesable || it.UnidadesPorPack < 1 {
			it.UnidadesPorPack = 1
		}
		if dominio.ControlaStockEfectivo(s.StockGlobal(), f.ProductoControlaStock, f.CategoriaControlaStock, it.Tipo) {
			saldo := f.Saldo
			it.StockMilesimas = &saldo
			// Sin «Avisar con» no hay límite de aviso: la lista no lo marca.
			if f.Minimo != nil {
				it.StockAvisoMilesimas, it.StockMinimoMilesimas = f.Minimo, f.Minimo
				if saldo <= *f.Minimo {
					it.CantidadSugerida = max(it.CantidadSugerida, dominio.SugeridaPorMinimo(*f.Minimo, saldo, it.Tipo))
				}
			}
		}
		if it.Anotado = anotados[it.ProductoID]; it.Anotado != nil {
			it.CantidadSugerida = dominio.SugeridaAnotado(it.CantidadSugerida)
		}
		if it.Tipo == dominio.TipoNormal {
			it.CantidadSugerida = dominio.SugeridaEnPacks(it.CantidadSugerida, it.UnidadesPorPack)
		}
		if f.ProveedorID == nil {
			rep.SinProveedor = append(rep.SinProveedor, it)
			continue
		}
		i, ok := indice[*f.ProveedorID]
		if !ok {
			i = len(rep.Grupos)
			indice[*f.ProveedorID] = i
			g := dominio.GrupoReposicion{ProveedorID: *f.ProveedorID, ProveedorNombre: f.ProveedorNombre, Activo: f.ProveedorActivo,
				Telefono: f.ProveedorTelefono, Dias: dias, DesdeUltimaCompra: desdeCompra}
			if d, si := diasDe[g.ProveedorID]; si {
				g.Dias, g.DesdeUltimaCompra = d, true
			}
			rep.Grupos = append(rep.Grupos, g)
		}
		rep.Grupos[i].Items = append(rep.Grupos[i].Items, it)
		if it.Anotado != nil {
			rep.Grupos[i].Anotados++
		}
	}
	for i := range rep.Grupos {
		g := &rep.Grupos[i]
		if g.Anotados == 0 {
			continue
		}
		if g.FueraDelBorrador, err = s.faltaEnBorrador(ctx, q, g.ProveedorID, g.Items); err != nil {
			return dominio.Reposicion{}, err
		}
	}
	sort.SliceStable(rep.Grupos, func(a, b int) bool {
		if x, y := rep.Grupos[a].Anotados > 0, rep.Grupos[b].Anotados > 0; x != y {
			return x
		}
		x, y := strings.ToLower(rep.Grupos[a].ProveedorNombre), strings.ToLower(rep.Grupos[b].ProveedorNombre)
		if x != y {
			return x < y
		}
		return rep.Grupos[a].ProveedorID < rep.Grupos[b].ProveedorID
	})
	return rep, nil
}

// Pedidos lista el historial de pedidos (id DESC), sin renglones.
func (s *Servicio) Pedidos(ctx context.Context, f FiltroPedidos) ([]dominio.ResumenPedido, error) {
	if f.Estado != "" && !f.Estado.Valido() {
		return nil, dominio.DatosInvalidos("Elegí un estado válido.")
	}
	if f.Limite == 0 {
		f.Limite = 100
	}
	if f.Limite < 1 || f.Limite > 500 || f.DesdeID < 0 || f.ProveedorID < 0 {
		return nil, dominio.DatosInvalidos("Ese número no es válido.")
	}
	q := s.base.Lector()
	out, err := s.repo.ListarPedidos(ctx, q, f)
	if err != nil {
		return nil, err
	}
	for i := range out {
		if out[i].Estado != dominio.PedidoBorrador {
			continue
		}
		p, err := s.repo.LeerPedido(ctx, q, out[i].ID)
		if err != nil {
			return nil, err
		}
		// Un total que no entra no rompe la lista: queda sin importe.
		if total, err := dominio.TotalPedido(lineasTexto(p)); err == nil {
			out[i].TotalEstimado = total
		}
	}
	return out, nil
}

// Pedido devuelve un pedido con su texto.
func (s *Servicio) Pedido(ctx context.Context, id int64) (PedidoVista, error) {
	p, err := s.repo.LeerPedido(ctx, s.base.Lector(), id)
	if err != nil {
		return PedidoVista{}, err
	}
	return s.vistaPedido(p, false)
}

// vistaPedido arma el texto y los totales. En BORRADOR usa los costos de hoy; con estricto, un total
// que no entra es un error (al guardar o enviar), y sin estricto (al leer) se omiten los costos.
// Desde ENVIADO el texto, los costos y el total son los guardados al enviar.
func (s *Servicio) vistaPedido(p dominio.Pedido, estricto bool) (PedidoVista, error) {
	v := PedidoVista{Pedido: p}
	if p.Estado != dominio.PedidoBorrador {
		v.TotalCostoEstimado = p.TotalEnviado
		if p.TextoEnviado != nil {
			v.TextoVistaPrevia = *p.TextoEnviado
		}
		return v, nil
	}
	texto, _, err := s.textoBorrador(p, p.IncluyeCostos)
	var total *dinero.Centavos
	if err == nil {
		total, err = dominio.TotalPedido(lineasTexto(p))
	}
	if err != nil {
		if estricto {
			return PedidoVista{}, err
		}
		texto, _, err = s.textoBorrador(p, false)
		if err != nil {
			return PedidoVista{}, err
		}
		total = nil
	}
	v.TextoVistaPrevia, v.TotalCostoEstimado = texto, total
	return v, nil
}

func lineasTexto(p dominio.Pedido) []dominio.LineaTexto {
	lineas := make([]dominio.LineaTexto, 0, len(p.Items))
	for _, it := range p.Items {
		l := dominio.LineaTexto{Nombre: it.Descripcion, Tipo: it.Tipo, Cantidad: it.Cantidad,
			UnidadesPorPack: it.UnidadesPorPack, Piezas: it.Piezas}
		if it.UltimoCosto != nil {
			l.UltimoCosto = *it.UltimoCosto
		}
		lineas = append(lineas, l)
	}
	return lineas
}

func (s *Servicio) textoBorrador(p dominio.Pedido, incluyeCostos bool) (string, *dinero.Centavos, error) {
	contacto := ""
	if p.ProveedorContacto != nil {
		contacto = *p.ProveedorContacto
	}
	return dominio.TextoPedido(s.nombreComercio(), contacto, incluyeCostos, lineasTexto(p))
}

// armarItemsPedido valida el pedido contra el catálogo: proveedor y productos activos, tipos y rangos.
func (s *Servicio) armarItemsPedido(ctx context.Context, q db.Ejecutor, d dominio.DatosPedido) ([]ItemPedidoNuevo, error) {
	if err := dominio.ValidarPedido(d); err != nil {
		return nil, err
	}
	prov, err := s.repo.LeerProveedor(ctx, q, d.ProveedorID)
	if err != nil {
		return nil, err
	}
	if !prov.Activo {
		return nil, dominio.ErrProveedorDeBaja
	}
	items := make([]ItemPedidoNuevo, 0, len(d.Items))
	for _, it := range d.Items {
		prod, err := s.repo.LeerProducto(ctx, q, it.ProductoID)
		if errors.Is(err, dominio.ErrNoExiste) {
			return nil, dominio.DatosInvalidos("Ese producto no existe.")
		}
		if err != nil {
			return nil, err
		}
		if !prod.Activo {
			return nil, dominio.ErrProductoDeBaja
		}
		if err := dominio.ValidarItemPedido(prod.Tipo, it); err != nil {
			return nil, err
		}
		items = append(items, ItemPedidoNuevo{ProductoID: it.ProductoID, Descripcion: prod.Nombre,
			Cantidad: it.Cantidad, UnidadesPorPack: it.UnidadesPorPack, Sugerida: it.Sugerida, Piezas: it.Piezas, Motivo: it.Motivo})
	}
	return items, nil
}

// CrearPedido guarda un borrador de pedido al proveedor (RF-90).
func (s *Servicio) CrearPedido(ctx context.Context, d dominio.DatosPedido) (PedidoVista, error) {
	var v PedidoVista
	err := s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		act, err := s.actor(ctx, tx)
		if err != nil {
			return err
		}
		items, err := s.armarItemsPedido(ctx, tx, d)
		if err != nil {
			return err
		}
		id, err := s.repo.InsertarPedido(ctx, tx, d.ProveedorID, act.UsuarioID, d.IncluyeCostos, items, s.ahora())
		if err != nil {
			return err
		}
		v, err = s.leerVistaEstricta(ctx, tx, id)
		return err
	})
	return v, err
}

func (s *Servicio) leerVistaEstricta(ctx context.Context, q db.Ejecutor, id int64) (PedidoVista, error) {
	p, err := s.repo.LeerPedido(ctx, q, id)
	if err != nil {
		return PedidoVista{}, err
	}
	return s.vistaPedido(p, true)
}

// ModificarPedido reemplaza por completo un borrador. El proveedor no cambia.
func (s *Servicio) ModificarPedido(ctx context.Context, id int64, d dominio.DatosPedido) (PedidoVista, error) {
	var v PedidoVista
	err := s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		if _, err := s.actor(ctx, tx); err != nil {
			return err
		}
		actual, err := s.repo.LeerPedido(ctx, tx, id)
		if err != nil {
			return err
		}
		if actual.Estado != dominio.PedidoBorrador {
			return dominio.ErrPedidoNoEditable
		}
		if d.ProveedorID != actual.ProveedorID {
			return dominio.DatosInvalidos("El proveedor del pedido no se puede cambiar.")
		}
		conservarMotivos(d.Items, actual.Items)
		items, err := s.armarItemsPedido(ctx, tx, d)
		if err != nil {
			return err
		}
		ok, err := s.repo.ReemplazarBorrador(ctx, tx, id, d.IncluyeCostos, items, s.ahora())
		if err != nil {
			return err
		}
		if !ok {
			return dominio.ErrPedidoNoEditable
		}
		v, err = s.leerVistaEstricta(ctx, tx, id)
		return err
	})
	return v, err
}

// DescartarPedido borra un borrador (único estado con borrado físico).
func (s *Servicio) DescartarPedido(ctx context.Context, id int64) error {
	return s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		if _, err := s.actor(ctx, tx); err != nil {
			return err
		}
		actual, err := s.repo.LeerPedido(ctx, tx, id)
		if err != nil {
			return err
		}
		if actual.Estado != dominio.PedidoBorrador {
			return dominio.ErrPedidoNoEditable
		}
		ok, err := s.repo.DescartarBorrador(ctx, tx, id)
		if err != nil {
			return err
		}
		if !ok {
			return dominio.ErrPedidoNoEditable
		}
		return nil
	})
}

// DatosEnvio es lo que se congela al enviar, además del texto.
type DatosEnvio struct {
	Total    *dinero.Centavos
	Contacto *string
	Medio    string
	Llega    *string
}

// listoParaEnviar lee un borrador que se puede enviar, con el texto y el total que van a quedar fijos.
func (s *Servicio) listoParaEnviar(ctx context.Context, tx db.Ejecutor, id int64, incluyeCostos *bool) (p dominio.Pedido, texto string, total *dinero.Centavos, err error) {
	if p, err = s.repo.LeerPedido(ctx, tx, id); err != nil {
		return p, "", nil, err
	}
	if p.Estado != dominio.PedidoBorrador {
		return p, "", nil, dominio.ErrPedidoYaEnviado
	}
	prov, err := s.repo.LeerProveedor(ctx, tx, p.ProveedorID)
	if err != nil {
		return p, "", nil, err
	}
	if !prov.Activo {
		return p, "", nil, dominio.ErrProveedorDeBaja
	}
	if incluyeCostos != nil {
		p.IncluyeCostos = *incluyeCostos
	}
	if texto, _, err = s.textoBorrador(p, p.IncluyeCostos); err != nil {
		return p, "", nil, err
	}
	total, err = dominio.TotalPedido(lineasTexto(p))
	return p, texto, total, err
}

// EnviarPedido congela el texto, la fecha y el usuario y pasa el pedido a ENVIADO. Sin teléfono válido
// pasa igual (el texto queda para copiar: CP-70). Con incluyeCostos distinto de nil cambia la marca del borrador.
func (s *Servicio) EnviarPedido(ctx context.Context, id int64, incluyeCostos *bool, envio ...EnvioPedido) (PedidoVista, error) {
	var v PedidoVista
	var e EnvioPedido
	if len(envio) > 0 {
		e = envio[0]
	}
	if e.Medio != "" && e.Medio != dominio.MedioWhatsApp && e.Medio != dominio.MedioCopiado {
		return v, dominio.DatosInvalidos("Los datos enviados no son válidos.")
	}
	err := s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		act, err := s.actor(ctx, tx)
		if err != nil {
			return err
		}
		p, texto, total, err := s.listoParaEnviar(ctx, tx, id, incluyeCostos)
		if err != nil {
			return err
		}
		ahora := s.ahora()
		datos := DatosEnvio{Total: total, Contacto: p.ProveedorContacto, Medio: e.Medio, Llega: nil}
		if datos.Medio == "" {
			datos.Medio = dominio.MedioCopiado
			if p.ProveedorTelefono != nil && whatsapp.NormalizarTelefonoAR(*p.ProveedorTelefono) != "" {
				datos.Medio = dominio.MedioWhatsApp
			}
		}
		local := ahora.In(zonaCompras)
		switch {
		case e.Llega != "":
			if !fechaValida(e.Llega) || e.Llega < local.Format(time.DateOnly) {
				return dominio.DatosInvalidos("La fecha en que llega no es válida.")
			}
			datos.Llega = &e.Llega
		case p.ProveedorDiasVisita != nil:
			datos.Llega = dominio.ProximaVisita(*p.ProveedorDiasVisita, local)
		}
		ok, err := s.repo.MarcarEnviado(ctx, tx, id, act.UsuarioID, p.IncluyeCostos, texto, datos, ahora)
		if err != nil {
			return err
		}
		if !ok {
			return dominio.ErrPedidoYaEnviado
		}
		v, err = s.leerVistaEstricta(ctx, tx, id)
		return err
	})
	return v, err
}
