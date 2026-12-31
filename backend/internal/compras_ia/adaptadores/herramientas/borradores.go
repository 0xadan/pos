package herramientas

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	catdominio "pos/backend/internal/catalogo/dominio"
	catservicio "pos/backend/internal/catalogo/servicio"
	"pos/backend/internal/compras_ia/dominio"
	"pos/backend/internal/compras_ia/servicio"
	ofdominio "pos/backend/internal/ofertas/dominio"
	ofservicio "pos/backend/internal/ofertas/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

// Borradores del asistente (RF-83, RN-24, T-PC6-09). Cada función crea un borrador sin aplicar nada: no
// toca precios, costos, stock, cobros, cajón, impresión, ARCA ni configuración, y nunca envía un pedido.
// El paso se registra dentro de la transacción del borrador (PasoEnCurso.Registrar). De los errores solo
// llegan al modelo los *dominio.ErrorAlModelo; los demás vuelven como el genérico.

// Etiquetador es lo que el asistente usa de catalogo/servicio para encolar etiquetas.
type Etiquetador interface {
	EncolarEtiquetasAsistente(ctx context.Context, productoIDs []int64, registrar catservicio.RegistrarEtiquetasAsistente) (catservicio.ResultadoEtiquetasAsistente, error)
}

// OfertasBorrador es lo que el asistente usa de ofertas/servicio.
type OfertasBorrador interface {
	CrearBorradorAsistente(ctx context.Context, p ofservicio.PedidoOferta, registrar ofservicio.RegistrarOfertaAsistente) (ofservicio.Oferta, error)
	Cartel(ctx context.Context, id int64) (ofdominio.Cartel, error)
}

// Reposiciones es lo que el asistente usa de catalogo/servicio para armar el pedido de reposición.
type Reposiciones interface {
	Reposicion(ctx context.Context, dias int, proveedorID int64) (catdominio.Reposicion, error)
	CrearPedidoAsistente(ctx context.Context, d catdominio.DatosPedido, registrar catservicio.RegistrarPedidoAsistente) (catservicio.PedidoVista, bool, error)
	Proveedores(ctx context.Context, incluirBajas bool) ([]catdominio.Proveedor, error)
}

// LectorBoletas es lo que el asistente usa de compras_ia/servicio para leer la foto adjunta.
type LectorBoletas interface {
	LeerBoletaAsistente(ctx context.Context, mensajeID int64, foto []byte) (servicio.ResultadoLectura, error)
}

const (
	maxProductosOferta = 5
	maxEtiquetasPedido = 20
	maxItemsResultado  = 30
	maxNombresError    = 10
	diasReposicion     = 7
)

// borrador es una función BORRADOR declarada con una función.
type borrador struct {
	decl dominio.Declaracion
	fn   func(context.Context, dominio.Argumentos, servicio.PasoEnCurso) (dominio.Resultado, error)
}

var _ servicio.HerramientaBorrador = borrador{}

func (b borrador) Declaracion() dominio.Declaracion { return b.decl }

// Ejecutar nunca escribe: un borrador sin su paso no existe.
func (b borrador) Ejecutar(context.Context, dominio.Argumentos) (dominio.Resultado, error) {
	return dominio.Resultado{}, errors.New("una función BORRADOR no escribe sin su paso")
}

func (b borrador) EjecutarBorrador(ctx context.Context, a dominio.Argumentos, p servicio.PasoEnCurso) (dominio.Resultado, error) {
	return b.fn(ctx, a, p)
}

func nuevaBorrador(nombre, desc string, ps []dominio.Parametro, fn func(context.Context, dominio.Argumentos, servicio.PasoEnCurso) (dominio.Resultado, error)) dominio.Herramienta {
	return borrador{decl: dominio.Declaracion{Nombre: nombre, Descripcion: desc, Clase: dominio.ClaseBorrador, Parametros: ps}, fn: fn}
}

func alModelo(f string, a ...any) error {
	return &dominio.ErrorAlModelo{Mensaje: fmt.Sprintf(f, a...)}
}

// registrar guarda el paso en la transacción del borrador; sin gancho (no debería pasar) no hay borrador.
func registrar(ctx context.Context, tx db.Ejecutor, p servicio.PasoEnCurso, r dominio.Resultado) (int64, error) {
	if p.Registrar == nil {
		return 0, errors.New("falta registrar el paso")
	}
	return p.Registrar(ctx, tx, r)
}

// --- encolar_etiquetas ---

type dtoEtiquetaBorrador struct {
	EtiquetaID int64  `json:"etiqueta_id"`
	ProductoID int64  `json:"producto_id"`
	Nombre     string `json:"nombre"`
}

type dtoOmitidoBorrador struct {
	ProductoID int64  `json:"producto_id"`
	Motivo     string `json:"motivo"`
}

func resultadoEtiquetas(r catservicio.ResultadoEtiquetasAsistente) dominio.Resultado {
	conv := func(es []catservicio.EtiquetaAsistente) []dtoEtiquetaBorrador {
		out := make([]dtoEtiquetaBorrador, 0, len(es))
		for _, e := range es {
			out = append(out, dtoEtiquetaBorrador{EtiquetaID: e.ID, ProductoID: e.ProductoID, Nombre: e.Nombre})
		}
		return out
	}
	omitidos := make([]dtoOmitidoBorrador, 0, len(r.Omitidos))
	for _, o := range r.Omitidos {
		omitidos = append(omitidos, dtoOmitidoBorrador{ProductoID: o.ProductoID, Motivo: o.Motivo})
	}
	return dominio.Resultado{
		Datos: map[string]any{"encoladas": conv(r.Encoladas), "ya_estaban": conv(r.YaEstaban), "omitidos": omitidos},
		Filas: len(r.Encoladas) + len(r.YaEstaban) + len(r.Omitidos),
	}
}

func encolarEtiquetas(d Dependencias) dominio.Herramienta {
	return nuevaBorrador(dominio.FuncEncolarEtiquetas,
		"Deja en la cola de etiquetas (pendientes, sin imprimir) las de hasta 20 productos para que el Dueño las imprima. No imprime ni cambia precios.",
		[]dominio.Parametro{{Nombre: "producto_ids", Descripcion: "ids de los productos", Tipo: dominio.TipoListaEnteros, Obligatorio: true, Min: 1, Max: maxEtiquetasPedido}},
		func(ctx context.Context, a dominio.Argumentos, p servicio.PasoEnCurso) (dominio.Resultado, error) {
			r, err := d.Etiquetas.EncolarEtiquetasAsistente(ctx, a.ListaEnteros("producto_ids"),
				func(ctx context.Context, tx db.Ejecutor, r catservicio.ResultadoEtiquetasAsistente) (int64, error) {
					return registrar(ctx, tx, p, resultadoEtiquetas(r))
				})
			if err != nil {
				return dominio.Resultado{}, err
			}
			return resultadoEtiquetas(r), nil
		})
}

// --- proponer_oferta ---

// traducirOferta deja pasar al modelo solo los errores de oferta de la lista cerrada: bajo el piso de
// margen y solape (mensajes del propio servicio). Los datos inválidos pueden llevar nombres: mensaje fijo.
func traducirOferta(err error) error {
	if e, ok := errors.AsType[*ofdominio.Error](err); ok {
		switch e.Codigo {
		case ofdominio.CodigoBajoPiso, ofdominio.CodigoOfertaSolapada:
			return &dominio.ErrorAlModelo{Mensaje: e.Mensaje}
		case ofdominio.CodigoDatosInvalidos:
			return &dominio.ErrorAlModelo{Mensaje: "Los datos de la oferta no son válidos."}
		}
	}
	return err
}

func resultadoOferta(o ofservicio.Oferta) dominio.Resultado {
	return dominio.Resultado{Datos: map[string]any{
		"oferta_id": o.ID, "titulo": o.Titulo, "tipo": string(o.Tipo),
		"precio_centavos": int64(o.PrecioCentavos), "precio": texto(o.PrecioCentavos),
		"desde": dia(o.VigenciaDesde), "hasta": dia(o.VigenciaHasta), "estado": "BORRADOR",
		"costo_estimado": o.Evaluacion.CostoEstimado,
	}, Filas: 1}
}

// vigenciaOferta convierte los días locales: desde las 00:00 del primer día hasta el último milisegundo del
// último. El primer día no puede ser anterior a hoy y la vigencia dura hasta 92 días.
func vigenciaOferta(d Dependencias, desde, hasta string) (time.Time, time.Time, error) {
	di, e1 := time.ParseInLocation(time.DateOnly, desde, zona)
	ha, e2 := time.ParseInLocation(time.DateOnly, hasta, zona)
	if err := errors.Join(e1, e2); err != nil {
		return time.Time{}, time.Time{}, args("fechas")
	}
	hoy := hoyLocal(d.Reloj)
	diaDesde := time.Date(di.Year(), di.Month(), di.Day(), 0, 0, 0, 0, time.UTC)
	diaHasta := time.Date(ha.Year(), ha.Month(), ha.Day(), 0, 0, 0, 0, time.UTC)
	if diaDesde.Before(hoy) || diaHasta.Before(diaDesde) || diaHasta.Sub(diaDesde) > (maxDiasRango-1)*24*time.Hour {
		return time.Time{}, time.Time{}, dominio.ErrBorradorVigencia
	}
	return time.Date(di.Year(), di.Month(), di.Day(), 0, 0, 0, 0, zona).UTC(),
		time.Date(ha.Year(), ha.Month(), ha.Day(), 23, 59, 59, 999_000_000, zona).UTC(), nil
}

func proponerOferta(d Dependencias) dominio.Herramienta {
	return nuevaBorrador(dominio.FuncProponerOferta,
		"Deja una oferta en BORRADOR (no se activa sola) de tipo PRECIO (un producto a un precio), CANTIDAD (llevando N unidades a un precio total) o COMBO (varios productos a un precio). El Dueño la revisa y activa. Si queda bajo el margen mínimo o se superpone con otra oferta, no se guarda.",
		[]dominio.Parametro{
			{Nombre: "titulo", Descripcion: "título de la oferta", Tipo: dominio.TipoTexto, Obligatorio: true},
			{Nombre: "tipo", Descripcion: "PRECIO, CANTIDAD o COMBO", Tipo: dominio.TipoTexto, Obligatorio: true},
			{Nombre: "producto_ids", Descripcion: "ids de los productos (uno para PRECIO y CANTIDAD)", Tipo: dominio.TipoListaEnteros, Obligatorio: true, Min: 1, Max: maxProductosOferta},
			{Nombre: "precio_centavos", Descripcion: "precio de la oferta en centavos (en CANTIDAD, el de las N unidades)", Tipo: dominio.TipoEntero, Obligatorio: true, Min: 1, Max: int64(dinero.MaxImporteCentavos)},
			{Nombre: "unidades_minimas", Descripcion: "N de «llevando N pagás $X» (solo CANTIDAD, desde 2)", Tipo: dominio.TipoEntero, Min: 2, Max: 100000},
			fechaP("desde", "primer día de la oferta, AAAA-MM-DD, desde hoy"),
			fechaP("hasta", "último día de la oferta, AAAA-MM-DD, hasta 92 días"),
		},
		func(ctx context.Context, a dominio.Argumentos, p servicio.PasoEnCurso) (dominio.Resultado, error) {
			tipo := ofdominio.TipoOferta(strings.ToUpper(a.Texto("tipo")))
			ids := a.ListaEnteros("producto_ids")
			pedido := ofservicio.PedidoOferta{Titulo: a.Texto("titulo"), Tipo: tipo}
			switch tipo {
			case ofdominio.TipoPrecio:
				if len(ids) != 1 {
					return dominio.Resultado{}, args("una oferta de precio lleva un solo producto")
				}
			case ofdominio.TipoCantidad:
				n, ok := a.Entero("unidades_minimas")
				if len(ids) != 1 || !ok {
					return dominio.Resultado{}, args("una oferta por cantidad lleva un producto y unidades_minimas")
				}
				pedido.CantidadMinima = n
			case ofdominio.TipoCombo:
				if len(ids) < 2 {
					return dominio.Resultado{}, args("un combo lleva al menos dos productos")
				}
			default:
				return dominio.Resultado{}, args("el tipo tiene que ser PRECIO, CANTIDAD o COMBO")
			}
			precio, _ := a.Entero("precio_centavos")
			pedido.PrecioCentavos = dinero.Centavos(precio)
			var err error
			if pedido.VigenciaDesde, pedido.VigenciaHasta, err = vigenciaOferta(d, a.Fecha("desde"), a.Fecha("hasta")); err != nil {
				return dominio.Resultado{}, err
			}
			for _, id := range ids {
				pedido.Items = append(pedido.Items, ofservicio.ItemPedido{ProductoID: id, CantidadMilesimas: 1000, Rol: ofdominio.RolItem})
			}
			o, err := d.OfertasBorrador.CrearBorradorAsistente(ctx, pedido,
				func(ctx context.Context, tx db.Ejecutor, o ofservicio.Oferta) (int64, error) {
					return registrar(ctx, tx, p, resultadoOferta(o))
				})
			if err != nil {
				return dominio.Resultado{}, traducirOferta(err)
			}
			return resultadoOferta(o), nil
		})
}

// --- armar_cartel (lectura) ---

func armarCartel(d Dependencias) dominio.Herramienta {
	return nueva(dominio.HerrArmarCartel,
		"Arma los textos del cartel de una oferta (cualquier estado). No escribe nada.",
		[]dominio.Parametro{{Nombre: "oferta_id", Descripcion: "id de la oferta", Tipo: dominio.TipoEntero, Obligatorio: true, Min: 1, Max: 1 << 53}},
		func(ctx context.Context, a dominio.Argumentos) (dominio.Resultado, error) {
			id, _ := a.Entero("oferta_id")
			c, err := d.OfertasBorrador.Cartel(ctx, id)
			if err != nil {
				return dominio.Resultado{}, err
			}
			productos := c.Productos
			if productos == nil {
				productos = []string{}
			}
			return dominio.Resultado{Datos: map[string]any{
				"oferta_id": id, "comercio": c.Comercio, "titulo": c.Titulo, "productos": productos,
				"destacado": c.Destacado, "detalle": c.Detalle, "vigencia": c.Vigencia,
			}, Filas: 1}, nil
		})
}

// --- cargar_boleta ---

func cargarBoleta(d Dependencias) dominio.Herramienta {
	return nuevaBorrador(dominio.FuncCargarBoleta,
		"Lee la foto de la boleta que el Dueño adjuntó a este pedido y deja una compra a revisar (no se carga sola: el Dueño la revisa y confirma en 24 horas). Solo funciona si hay una foto adjunta. Devuelve cantidades, nunca el contenido de la boleta.",
		nil,
		func(ctx context.Context, _ dominio.Argumentos, p servicio.PasoEnCurso) (dominio.Resultado, error) {
			if len(p.Foto) == 0 {
				return dominio.Resultado{}, dominio.ErrBorradorSinAdjunto
			}
			if p.Restante < servicio.MinRestanteBoleta {
				return dominio.Resultado{}, dominio.ErrBorradorSinTiempo
			}
			r, err := d.Boletas.LeerBoletaAsistente(ctx, p.MensajeID, p.Foto)
			if err != nil {
				if errors.Is(err, dominio.ErrTopeLecturas) {
					return dominio.Resultado{}, dominio.ErrBorradorCupoBoleta
				}
				return dominio.Resultado{}, err
			}
			dudosas := 0
			for _, l := range r.Lineas {
				if l.Dudosa {
					dudosas++
				}
			}
			return dominio.Resultado{Datos: map[string]any{
				"lectura_id": r.LecturaID, "proveedor_id": r.ProveedorID, "lineas": len(r.Lineas), "dudosas": dudosas,
				"descartadas": r.Descartadas, "ya_cargada": r.YaCargada != nil,
				"vence_en": db.Fecha(r.LeidaEn.Add(servicio.VigenciaPendiente)),
				"aviso":    "Quedó una compra a revisar: el Dueño tiene 24 horas para revisarla y confirmarla.",
			}, Filas: 1}, nil
		})
}

// --- armar_reposicion ---

func nombresActivos(ps []catdominio.Proveedor) string {
	nombres := make([]string, 0, maxNombresError)
	for _, p := range ps {
		if len(nombres) == maxNombresError {
			break
		}
		nombres = append(nombres, sinNumerosLargos(p.Nombre))
	}
	return strings.Join(nombres, ", ")
}

// proveedorPorNombre elige el único proveedor activo con ese nombre normalizado.
func proveedorPorNombre(ctx context.Context, d Dependencias, nombre string) (catdominio.Proveedor, error) {
	ps, err := d.Reposiciones.Proveedores(ctx, false)
	if err != nil {
		return catdominio.Proveedor{}, err
	}
	buscado := catdominio.NormalizarTexto(nombre)
	var coinciden []catdominio.Proveedor
	for _, p := range ps {
		// El modelo pudo ver el nombre con los números tapados: también se encuentra así.
		if catdominio.NormalizarTexto(p.Nombre) == buscado || catdominio.NormalizarTexto(sinNumerosLargos(p.Nombre)) == buscado {
			coinciden = append(coinciden, p)
		}
	}
	switch {
	case len(coinciden) == 1:
		return coinciden[0], nil
	case len(coinciden) > 1:
		return catdominio.Proveedor{}, alModelo("Hay más de un proveedor con ese nombre. Proveedores: %s.", nombresActivos(coinciden))
	case len(ps) == 0:
		return catdominio.Proveedor{}, alModelo("No hay proveedores cargados.")
	}
	return catdominio.Proveedor{}, alModelo("No encontré ese proveedor. Proveedores: %s.", nombresActivos(ps))
}

func resultadoPedido(v catservicio.PedidoVista, yaHabia bool, omitidos int) dominio.Resultado {
	type item struct {
		Nombre   string `json:"nombre"`
		Cantidad string `json:"cantidad"`
	}
	items := make([]item, 0, min(len(v.Items), maxItemsResultado))
	for _, it := range slices.Clone(v.Items) {
		if len(items) == maxItemsResultado {
			break
		}
		unidad := ""
		if it.Tipo == catdominio.TipoPesable {
			unidad = "kg"
		}
		items = append(items, item{Nombre: it.Descripcion, Cantidad: cantidadTexto(it.Cantidad, unidad)})
	}
	return dominio.Resultado{Datos: map[string]any{
		"pedido_id": v.ID, "proveedor": sinNumerosLargos(v.ProveedorNombre), "items": items, "total_items": len(v.Items), "ya_habia": yaHabia, "omitidos": omitidos,
	}, Filas: len(items), Recortado: len(v.Items) > len(items)}
}

func armarReposicion(d Dependencias) dominio.Herramienta {
	return nuevaBorrador(dominio.FuncArmarReposicion,
		"Deja un pedido de reposición en BORRADOR para un proveedor, con las cantidades sugeridas por lo vendido en los últimos días (7 por defecto). No lo envía y no lleva costos. Si ya hay un borrador de ese proveedor, lo devuelve.",
		[]dominio.Parametro{
			{Nombre: "proveedor", Descripcion: "nombre del proveedor", Tipo: dominio.TipoTexto, Obligatorio: true},
			{Nombre: "dias", Descripcion: "días de ventas a mirar, de 1 a 90 (7 por defecto)", Tipo: dominio.TipoEntero, Min: 1, Max: catdominio.DiasReposicionMaximo},
		},
		func(ctx context.Context, a dominio.Argumentos, p servicio.PasoEnCurso) (dominio.Resultado, error) {
			prov, err := proveedorPorNombre(ctx, d, a.Texto("proveedor"))
			if err != nil {
				return dominio.Resultado{}, err
			}
			rep, err := d.Reposiciones.Reposicion(ctx, int(entero(a, "dias", diasReposicion)), prov.ID)
			if err != nil {
				return dominio.Resultado{}, err
			}
			datos := catdominio.DatosPedido{ProveedorID: prov.ID}
			for _, g := range rep.Grupos {
				if g.ProveedorID != prov.ID {
					continue
				}
				for _, it := range g.Items {
					cant := it.CantidadSugerida
					if cant < 1 {
						continue
					}
					if it.Tipo != catdominio.TipoPesable && cant%1000 != 0 { // un normal se pide en unidades enteras
						cant += 1000 - cant%1000
					}
					cant = min(cant, catdominio.MaxCantidadPedido)
					sug := it.CantidadSugerida
					datos.Items = append(datos.Items, catdominio.DatosItemPedido{ProductoID: it.ProductoID, Cantidad: cant,
						UnidadesPorPack: it.UnidadesPorPack, Sugerida: &sug})
				}
			}
			if len(datos.Items) == 0 {
				return dominio.Resultado{}, dominio.ErrBorradorSinItems
			}
			omitidos := 0
			if len(datos.Items) > catdominio.MaxItemsPedido {
				omitidos = len(datos.Items) - catdominio.MaxItemsPedido
				datos.Items = datos.Items[:catdominio.MaxItemsPedido]
			}
			v, yaHabia, err := d.Reposiciones.CrearPedidoAsistente(ctx, datos,
				func(ctx context.Context, tx db.Ejecutor, v catservicio.PedidoVista) (int64, error) {
					return registrar(ctx, tx, p, resultadoPedido(v, false, omitidos))
				})
			if err != nil {
				return dominio.Resultado{}, err
			}
			return resultadoPedido(v, yaHabia, omitidos), nil
		})
}
