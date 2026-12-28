package http

import (
	"errors"
	"io"
	"net/http"
	"strconv"

	"pos/backend/internal/compras_ia/dominio"
	"pos/backend/internal/compras_ia/servicio"
	"pos/backend/internal/shared/cifrado"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/servidor"
	"pos/backend/internal/shared/usuarios"
)

// Mensajes de las listas de corredores (plan T-PC6-01, «Contrato de la API»).
const (
	msjListaInvalida   = "Ese archivo no se puede leer. Subí un PDF o una foto JPG o PNG."
	msjListaMuyGrande  = "El archivo es muy pesado (hasta 10 MB)."
	msjLeyendoLista    = "Ya se está leyendo una lista. Esperá que termine."
	msjTopeListas      = "Llegaste al tope de lecturas de listas de hoy."
	msjListaNoExiste   = "Esa lista no existe. Subila de nuevo."
	msjListaVencida    = "Pasaron más de 24 horas desde que leíste la lista. Subila de nuevo."
	msjListaRepetida   = "Ese mismo archivo ya se cargó como lista. Confirmá si querés guardarlo de nuevo."
	msjListaOtroProv   = "Esa lista se leyó para otro proveedor."
	msjListaYaGuardada = "Esa lista ya se guardó."
	msjListaCortada    = "La lista es muy larga y no se llegó a leer entera. Subila por partes."

	// maxCuerpoConfirmarLista es el tope del POST confirmar: 500 líneas no entran en los 64 KiB de la API.
	maxCuerpoConfirmarLista = 1 << 20
)

type mejorOtraJSON struct {
	ProveedorID           int64  `json:"proveedor_id"`
	ProveedorNombre       string `json:"proveedor_nombre"`
	CostoUnitarioCentavos int64  `json:"costo_unitario_centavos"`
	VigenciaDesde         string `json:"vigencia_desde"`
}

type propuestaListaJSON struct {
	UnidadesPorPack       int64 `json:"unidades_por_pack"`
	PrecioCostoCentavos   int64 `json:"precio_costo_centavos"`
	CostoUnitarioCentavos int64 `json:"costo_unitario_centavos"`
}

type revisionListaJSON struct {
	CostoVigenteCentavos int64 `json:"costo_vigente_centavos"`
	VariacionGrande      bool  `json:"variacion_grande"`
	FactorSospechoso     bool  `json:"factor_sospechoso"`
}

type lineaListaJSON struct {
	Indice              int                 `json:"indice"`
	Descripcion         string              `json:"descripcion"`
	CodigoProveedor     *string             `json:"codigo_proveedor"`
	PrecioTexto         *string             `json:"precio_texto"`
	PackTexto           *string             `json:"pack_texto"`
	UnidadPack          *int64              `json:"unidad_pack"`
	PrecioCostoCentavos *int64              `json:"precio_costo_centavos"`
	ConfianzaPB         *int                `json:"confianza_pb"`
	Dudosa              bool                `json:"dudosa"`
	Tildable            bool                `json:"tildable"`
	Motivos             []string            `json:"motivos"`
	Producto            *productoLineaJSON  `json:"producto"`
	Candidatos          []candidatoJSON     `json:"candidatos"`
	Propuesta           *propuestaListaJSON `json:"propuesta"`
	Revision            *revisionListaJSON  `json:"revision"`
	MejorOtraCotizacion *mejorOtraJSON      `json:"mejor_otra_cotizacion"`
}

type yaCargadaListaJSON struct {
	CargaID       int64  `json:"carga_id"`
	ProveedorID   int64  `json:"proveedor_id"`
	VigenciaDesde string `json:"vigencia_desde"`
}

type lecturaListaJSON struct {
	ListaToken           string              `json:"lista_token"`
	ProveedorID          int64               `json:"proveedor_id"`
	Formato              string              `json:"formato"`
	Lineas               []lineaListaJSON    `json:"lineas"`
	Descartadas          int                 `json:"descartadas"`
	YaCargada            *yaCargadaListaJSON `json:"ya_cargada"`
	LecturasRestantesHoy int                 `json:"lecturas_restantes_hoy"`
}

func aLineaListaJSON(l servicio.LineaListaLeida) lineaListaJSON {
	out := lineaListaJSON{
		Indice: l.Indice, Descripcion: l.Descripcion, CodigoProveedor: l.Codigo, PrecioTexto: l.PrecioTexto,
		PackTexto: l.PackTexto, UnidadPack: l.UnidadPack, PrecioCostoCentavos: entero(l.PrecioCostoCentavos),
		Dudosa: l.Dudosa, Tildable: l.Tildable, Motivos: l.Motivos, Candidatos: make([]candidatoJSON, 0, len(l.Candidatos)),
	}
	if l.Confianza != nil {
		pb := *l.Confianza * 100 // 0 a 100 % → 0 a 10000 puntos básicos
		out.ConfianzaPB = &pb
	}
	if out.Motivos == nil {
		out.Motivos = []string{}
	}
	if l.Producto != nil {
		out.Producto = &productoLineaJSON{ID: l.Producto.ID, Nombre: l.Producto.Nombre, Tipo: l.Producto.Tipo, CategoriaID: l.Producto.CategoriaID}
	}
	for _, c := range l.Candidatos {
		out.Candidatos = append(out.Candidatos, candidatoJSON{ID: c.ID, Nombre: c.Nombre})
	}
	if p := l.Propuesta; p != nil {
		out.Propuesta = &propuestaListaJSON{UnidadesPorPack: p.UnidadesPorPack, PrecioCostoCentavos: int64(p.PrecioCostoCentavos),
			CostoUnitarioCentavos: int64(p.CostoUnitarioCentavos)}
	}
	if r := l.Revision; r != nil {
		out.Revision = &revisionListaJSON{CostoVigenteCentavos: int64(r.CostoVigenteCentavos), VariacionGrande: r.VariacionGrande, FactorSospechoso: r.FactorSospechoso}
		if o := r.MejorOtra; o != nil {
			out.MejorOtraCotizacion = &mejorOtraJSON{ProveedorID: o.ProveedorID, ProveedorNombre: o.ProveedorNombre,
				CostoUnitarioCentavos: int64(o.CostoUnitarioCentavos), VigenciaDesde: o.VigenciaDesde}
		}
	}
	return out
}

// leerLista: POST /api/compras/listas/leer?proveedor_id=N con el archivo crudo (RF-17).
func (m *manejador) leerLista(w http.ResponseWriter, r *http.Request) {
	prov, err := strconv.ParseInt(r.URL.Query().Get("proveedor_id"), 10, 64)
	if err != nil || prov < 1 {
		servidor.ResponderError(w, http.StatusBadRequest, "datos_invalidos", msjElegiProveedor)
		return
	}
	archivo, err := io.ReadAll(http.MaxBytesReader(w, r.Body, servicio.MaxListaBytes))
	if err != nil {
		if _, grande := errors.AsType[*http.MaxBytesError](err); grande {
			servidor.ResponderError(w, http.StatusRequestEntityTooLarge, "lista_muy_grande", msjListaMuyGrande)
			return
		}
		servidor.ResponderError(w, http.StatusBadRequest, "lista_invalida", msjListaInvalida)
		return
	}
	res, err := m.svc.LeerLista(r.Context(), prov, archivo)
	if err != nil {
		m.responderErrorLista(w, err)
		return
	}
	out := lecturaListaJSON{
		ListaToken: res.Token, ProveedorID: res.ProveedorID, Formato: res.Formato, Descartadas: res.Descartadas,
		LecturasRestantesHoy: res.LecturasRestantesHoy, Lineas: make([]lineaListaJSON, 0, len(res.Lineas)),
	}
	if y := res.YaCargada; y != nil {
		out.YaCargada = &yaCargadaListaJSON{CargaID: y.CargaID, ProveedorID: y.ProveedorID, VigenciaDesde: y.VigenciaDesde}
	}
	for _, l := range res.Lineas {
		out.Lineas = append(out.Lineas, aLineaListaJSON(l))
	}
	servidor.ResponderJSON(w, http.StatusOK, out)
}

type lineaConfirmarListaEntrada struct {
	ProductoID          int64           `json:"producto_id"`
	CodigoProveedor     string          `json:"codigo_proveedor"`
	Descripcion         string          `json:"descripcion"`
	UnidadesPorPack     int64           `json:"unidades_por_pack"`
	PrecioCostoCentavos dinero.Centavos `json:"precio_costo_centavos"`
	ConfianzaPB         int             `json:"confianza_pb"`
}

type confirmarListaEntrada struct {
	ClaveSolicitud       string                       `json:"clave_solicitud"`
	ListaToken           string                       `json:"lista_token"`
	ProveedorID          int64                        `json:"proveedor_id"`
	VigenciaDesde        string                       `json:"vigencia_desde"`
	AceptarListaRepetida bool                         `json:"aceptar_lista_repetida"`
	PreciosConIVA        *bool                        `json:"precios_con_iva"`
	Lineas               []lineaConfirmarListaEntrada `json:"lineas"`
}

type itemListaJSON struct {
	ID                    int64  `json:"id"`
	ProductoID            int64  `json:"producto_id"`
	ProductoNombre        string `json:"producto_nombre"`
	ProductoTipo          string `json:"producto_tipo"`
	CodigoProveedor       string `json:"codigo_proveedor"`
	Descripcion           string `json:"descripcion"`
	UnidadesPorPack       int64  `json:"unidades_por_pack"`
	PrecioCostoCentavos   int64  `json:"precio_costo_centavos"`
	CostoUnitarioCentavos int64  `json:"costo_unitario_centavos"`
	VigenciaDesde         string `json:"vigencia_desde"`
	ConfianzaPB           int    `json:"confianza_pb"`
}

type cargaListaJSON struct {
	ID              int64           `json:"id"`
	ListaToken      string          `json:"lista_token"`
	ProveedorID     int64           `json:"proveedor_id"`
	ProveedorNombre string          `json:"proveedor_nombre"`
	UsuarioID       int64           `json:"usuario_id"`
	VigenciaDesde   string          `json:"vigencia_desde"`
	ItemsGuardados  int             `json:"items_guardados"`
	CreatedAt       string          `json:"created_at"`
	Items           []itemListaJSON `json:"items"`
	AvisoArchivo    *string         `json:"aviso_archivo"`
}

// confirmarLista: POST /api/compras/listas/confirmar. 201, o 200 si la clave ya se había usado.
func (m *manejador) confirmarLista(w http.ResponseWriter, r *http.Request) {
	var e confirmarListaEntrada
	if err := servidor.LeerJSONHasta(w, r, &e, maxCuerpoConfirmarLista); err != nil {
		servidor.ResponderError(w, http.StatusBadRequest, "datos_invalidos", msjDatosInvalidos)
		return
	}
	lineas := make([]servicio.LineaGuardar, len(e.Lineas))
	for i, l := range e.Lineas {
		lineas[i] = servicio.LineaGuardar{ProductoID: l.ProductoID, CodigoProveedor: l.CodigoProveedor, Descripcion: l.Descripcion,
			UnidadesPorPack: l.UnidadesPorPack, PrecioCostoCentavos: l.PrecioCostoCentavos, ConfianzaPB: l.ConfianzaPB}
	}
	res, err := m.svc.ConfirmarLista(r.Context(), servicio.PedidoConfirmacionLista{
		ClaveSolicitud: e.ClaveSolicitud, ListaToken: e.ListaToken, ProveedorID: e.ProveedorID, VigenciaDesde: e.VigenciaDesde,
		AceptarListaRepetida: e.AceptarListaRepetida, Lineas: lineas, PreciosConIVA: e.PreciosConIVA,
	})
	if err != nil {
		m.responderErrorLista(w, err)
		return
	}
	c := res.Carga
	out := cargaListaJSON{
		ID: c.ID, ListaToken: c.ListaToken, ProveedorID: c.ProveedorID, ProveedorNombre: c.ProveedorNombre, UsuarioID: c.UsuarioID,
		VigenciaDesde: c.VigenciaDesde, ItemsGuardados: c.ItemsGuardados, CreatedAt: c.CreatedAt.UTC().Format(formatoFechaCompras),
		Items: make([]itemListaJSON, 0, len(c.Items)),
	}
	for _, it := range c.Items {
		out.Items = append(out.Items, itemListaJSON{ID: it.ID, ProductoID: it.ProductoID, ProductoNombre: it.ProductoNombre,
			ProductoTipo: it.ProductoTipo, CodigoProveedor: it.CodigoProveedor, Descripcion: it.Descripcion,
			UnidadesPorPack: it.UnidadesPorPack, PrecioCostoCentavos: int64(it.PrecioCostoCentavos),
			CostoUnitarioCentavos: int64(it.CostoUnitarioCentavos), VigenciaDesde: it.VigenciaDesde, ConfianzaPB: it.ConfianzaPB})
	}
	if res.AvisoArchivo != "" {
		aviso := res.AvisoArchivo
		out.AvisoArchivo = &aviso
	}
	estado := http.StatusOK
	if res.Nueva {
		estado = http.StatusCreated
	}
	servidor.ResponderJSON(w, estado, out)
}

// estadoErrorLista es el estado HTTP de un error del catálogo al guardar una lista.
func estadoErrorLista(codigo string) int {
	switch codigo {
	case "padre_inactivo", "lista_ya_cargada", "clave_repetida":
		return http.StatusConflict
	case "no_existe":
		return http.StatusNotFound
	}
	return http.StatusBadRequest
}

func (m *manejador) responderErrorLista(w http.ResponseWriter, err error) {
	if usuarios.ResponderBloqueado(w, err) {
		return
	}
	if e, ok := errors.AsType[*dominio.ErrorCompra](err); ok {
		servidor.ResponderError(w, estadoErrorLista(e.Codigo), e.Codigo, e.Mensaje)
		return
	}
	switch {
	case errors.Is(err, dominio.ErrLLMRespuestaCortada):
		servidor.ResponderError(w, http.StatusBadGateway, "lista_cortada", msjListaCortada)
	case errors.Is(err, dominio.ErrListaInvalida):
		servidor.ResponderError(w, http.StatusBadRequest, "lista_invalida", msjListaInvalida)
	case errors.Is(err, dominio.ErrListaMuyGrande):
		servidor.ResponderError(w, http.StatusRequestEntityTooLarge, "lista_muy_grande", msjListaMuyGrande)
	case errors.Is(err, dominio.ErrLeyendoLista):
		servidor.ResponderError(w, http.StatusConflict, "leyendo_lista", msjLeyendoLista)
	case errors.Is(err, dominio.ErrTopeLecturasLista):
		servidor.ResponderError(w, http.StatusTooManyRequests, "tope_lecturas", msjTopeListas)
	case errors.Is(err, dominio.ErrListaNoExiste):
		servidor.ResponderError(w, http.StatusNotFound, "lista_no_existe", msjListaNoExiste)
	case errors.Is(err, dominio.ErrListaVencida):
		servidor.ResponderError(w, http.StatusGone, "lista_vencida", msjListaVencida)
	case errors.Is(err, dominio.ErrListaYaCargada):
		servidor.ResponderError(w, http.StatusConflict, "lista_ya_cargada", msjListaYaGuardada)
	case errors.Is(err, dominio.ErrListaRepetida):
		servidor.ResponderError(w, http.StatusConflict, "lista_repetida", msjListaRepetida)
	case errors.Is(err, dominio.ErrListaOtroProveedor):
		servidor.ResponderError(w, http.StatusBadRequest, "datos_invalidos", msjListaOtroProv)
	case errors.Is(err, cifrado.ErrSecretoDanado):
		servidor.ResponderError(w, http.StatusConflict, "ia_clave_danada", msjIAClaveDanada)
	default:
		m.responderErrorSugerir(w, err)
	}
}
