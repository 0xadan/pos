package http

import (
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"

	"pos/backend/internal/compras_ia/dominio"
	"pos/backend/internal/compras_ia/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/servidor"
	"pos/backend/internal/shared/usuarios"
)

// Mensajes de la lectura de boletas (plan T-PC5-09, «Contrato de la API»).
const (
	msjElegiProveedor   = "Elegí el proveedor."
	msjBoletaInvalida   = "Esa imagen no se puede leer. Subí una foto JPG o PNG."
	msjBoletaMuyGrande  = "La foto es muy pesada (hasta 10 MB)."
	msjBoletaCortada    = "La boleta es muy larga y no se llegó a leer entera. Subila por partes o cargala a mano."
	msjLeyendoBoleta    = "Ya se está leyendo una boleta. Esperá que termine."
	msjTopeLecturas     = "Llegaste al tope de lecturas de hoy. Cargá la compra a mano."
	msjBoletaNoExiste   = "Esa boleta no existe. Leela de nuevo."
	msjBoletaVencida    = "Pasaron más de 24 horas desde que leíste la boleta. Leela de nuevo."
	msjBoletaIAApagada  = "La IA está desactivada. Cargá la compra a mano."
	msjBoletaIASinNet   = "No se pudo conectar con la IA. Probá más tarde o cargala a mano."
	msjBoletaYaCargada  = "Esa boleta ya se cargó como compra."
	msjBoletaRepetida   = "Esa misma foto ya se cargó como compra. Confirmá si es otra compra."
	formatoFechaCompras = "2006-01-02T15:04:05.000Z07:00"
)

type productoLineaJSON struct {
	ID          int64  `json:"id"`
	Nombre      string `json:"nombre"`
	Tipo        string `json:"tipo"`
	CategoriaID int64  `json:"categoria_id"`
}

type candidatoJSON struct {
	ID     int64  `json:"id"`
	Nombre string `json:"nombre"`
}

type propuestaJSON struct {
	Modo              string `json:"modo"`
	CantidadMilesimas int64  `json:"cantidad_milesimas"`
	CostoUnitario     int64  `json:"costo_unitario_centavos"`
	Packs             int64  `json:"packs"`
	UnidadesPorPack   int64  `json:"unidades_por_pack"`
	CostoPack         int64  `json:"costo_pack_centavos"`
}

type revisionJSON struct {
	ProductoID       int64  `json:"producto_id"`
	CostoAnterior    int64  `json:"costo_anterior_centavos"`
	CostoNuevo       int64  `json:"costo_nuevo_centavos"`
	SubaPB           *int64 `json:"suba_pb"`
	VariacionPB      *int64 `json:"variacion_pb"`
	VariacionGrande  bool   `json:"variacion_grande"`
	FactorSospechoso bool   `json:"factor_sospechoso"`
	AlertaCosto      bool   `json:"alerta_costo"`
	MargenActualPB   *int64 `json:"margen_actual_pb"`
	MargenObjetivoPB int64  `json:"margen_objetivo_pb"`
	MargenBajo       bool   `json:"margen_bajo"`
	PrecioVigente    *int64 `json:"precio_vigente_centavos"`
	PrecioSugerido   *int64 `json:"precio_sugerido_centavos"`
}

type lineaLeidaJSON struct {
	Indice            int                `json:"indice"`
	Descripcion       string             `json:"descripcion"`
	Codigo            *string            `json:"codigo"`
	PrecioTexto       *string            `json:"precio_texto"`
	CantidadTexto     *string            `json:"cantidad_texto"`
	PackTexto         *string            `json:"pack_texto"`
	UnidadPack        *int64             `json:"unidad_pack"`
	PrecioCosto       *int64             `json:"precio_costo_centavos"`
	CantidadMilesimas *int64             `json:"cantidad_milesimas"`
	Confianza         *int               `json:"confianza"`
	Dudosa            bool               `json:"dudosa"`
	Tildable          bool               `json:"tildable"`
	Motivos           []string           `json:"motivos"`
	Producto          *productoLineaJSON `json:"producto"`
	Candidatos        []candidatoJSON    `json:"candidatos"`
	Propuesta         *propuestaJSON     `json:"propuesta"`
	Revision          *revisionJSON      `json:"revision"`
	// Solo en un renglón de bonificación: lo que resta.
	DescuentoCentavos *int64 `json:"descuento_centavos,omitempty"`
}

type yaCargadaJSON struct {
	CompraID int64 `json:"compra_id"`
}

type lecturaJSON struct {
	BoletaToken          string           `json:"boleta_token"`
	ProveedorID          int64            `json:"proveedor_id"`
	Lineas               []lineaLeidaJSON `json:"lineas"`
	Descartadas          int              `json:"descartadas"`
	YaCargada            *yaCargadaJSON   `json:"ya_cargada"`
	LecturasRestantesHoy int              `json:"lecturas_restantes_hoy"`
	TotalLeidoCentavos   *int64           `json:"total_leido_centavos"`
}

func entero[T ~int64](v *T) *int64 {
	if v == nil {
		return nil
	}
	n := int64(*v)
	return &n
}

func aRevisionJSON(r servicio.RevisionCosto) revisionJSON {
	return revisionJSON{
		ProductoID: r.ProductoID, CostoAnterior: int64(r.CostoAnterior), CostoNuevo: int64(r.CostoNuevo),
		SubaPB: entero(r.SubaPB), VariacionPB: entero(r.VariacionPB), VariacionGrande: r.VariacionGrande, FactorSospechoso: r.FactorSospechoso,
		AlertaCosto: r.AlertaCosto, MargenActualPB: entero(r.MargenActualPB), MargenObjetivoPB: int64(r.MargenObjetivoPB),
		MargenBajo: r.MargenBajo, PrecioVigente: entero(r.PrecioVigente), PrecioSugerido: entero(r.PrecioSugerido),
	}
}

func aLineaLeidaJSON(l servicio.LineaLeida) lineaLeidaJSON {
	out := lineaLeidaJSON{
		Indice: l.Indice, Descripcion: l.Descripcion, Codigo: l.Codigo, PrecioTexto: l.PrecioTexto,
		CantidadTexto: l.CantidadTexto, PackTexto: l.PackTexto, UnidadPack: l.UnidadPack,
		PrecioCosto: entero(l.PrecioCostoCentavos), CantidadMilesimas: entero(l.CantidadMilesimas),
		Confianza: l.Confianza, Dudosa: l.Dudosa, Tildable: l.Tildable, Motivos: l.Motivos,
		Candidatos: make([]candidatoJSON, 0, len(l.Candidatos)), DescuentoCentavos: entero(l.DescuentoCentavos),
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
		out.Propuesta = &propuestaJSON{Modo: p.Modo, CantidadMilesimas: int64(p.CantidadMilesimas), CostoUnitario: int64(p.CostoUnitario),
			Packs: p.Packs, UnidadesPorPack: p.UnidadesPorPack, CostoPack: int64(p.CostoPack)}
	}
	if l.Revision != nil {
		r := aRevisionJSON(*l.Revision)
		out.Revision = &r
	}
	return out
}

type lecturaResumenJSON struct {
	LecturaID   int64  `json:"lectura_id"`
	ProveedorID int64  `json:"proveedor_id"`
	LeidaEn     string `json:"leida_en"`
}

func aResumenJSON(l *servicio.LecturaRegistrada) *lecturaResumenJSON {
	if l == nil {
		return nil
	}
	return &lecturaResumenJSON{LecturaID: l.ID, ProveedorID: l.ProveedorID, LeidaEn: db.Fecha(l.FechaHora)}
}

// estadoBoletas: GET /api/compras/boleta/estado?sha256= (T-NUE-36).
func (m *manejador) estadoBoletas(w http.ResponseWriter, r *http.Request) {
	sha := strings.ToLower(r.URL.Query().Get("sha256"))
	if sha != "" {
		if b, err := hex.DecodeString(sha); err != nil || len(b) != 32 {
			servidor.ResponderError(w, http.StatusBadRequest, "datos_invalidos", msjDatosInvalidos)
			return
		}
	}
	e, err := m.svc.EstadoBoletas(r.Context(), sha)
	if err != nil {
		m.responderErrorBoleta(w, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{
		"lecturas_hoy": e.Hoy, "tope": e.Tope, "ultima": aResumenJSON(e.Ultima), "lectura_previa": aResumenJSON(e.Previa),
	})
}

// leerBoleta: POST /api/compras/boleta/leer?proveedor_id=N con la foto cruda (RF-41).
func (m *manejador) leerBoleta(w http.ResponseWriter, r *http.Request) {
	prov, err := strconv.ParseInt(r.URL.Query().Get("proveedor_id"), 10, 64)
	if err != nil || prov < 1 {
		servidor.ResponderError(w, http.StatusBadRequest, "datos_invalidos", msjElegiProveedor)
		return
	}
	foto, err := io.ReadAll(http.MaxBytesReader(w, r.Body, servicio.MaxBoletaBytes))
	if err != nil {
		if _, grande := errors.AsType[*http.MaxBytesError](err); grande {
			servidor.ResponderError(w, http.StatusRequestEntityTooLarge, "boleta_muy_grande", msjBoletaMuyGrande)
			return
		}
		servidor.ResponderError(w, http.StatusBadRequest, "boleta_invalida", msjBoletaInvalida)
		return
	}
	res, err := m.svc.LeerBoleta(r.Context(), prov, foto)
	if err != nil {
		m.responderErrorBoleta(w, err)
		return
	}
	out := lecturaJSON{
		BoletaToken: res.Token, ProveedorID: res.ProveedorID, Descartadas: res.Descartadas,
		LecturasRestantesHoy: res.LecturasRestantesHoy, Lineas: make([]lineaLeidaJSON, 0, len(res.Lineas)),
		TotalLeidoCentavos: entero(res.TotalCentavos),
	}
	if res.YaCargada != nil {
		out.YaCargada = &yaCargadaJSON{CompraID: *res.YaCargada}
	}
	for _, l := range res.Lineas {
		out.Lineas = append(out.Lineas, aLineaLeidaJSON(l))
	}
	servidor.ResponderJSON(w, http.StatusOK, out)
}

type lecturaPendienteJSON struct {
	lecturaJSON
	LecturaID int64  `json:"lectura_id"`
	LeidaEn   string `json:"leida_en"`
	VenceEn   string `json:"vence_en"`
}

// lecturaBoleta: GET /api/compras/boleta/lecturas/{id} reabre una compra a revisar dejada por el
// asistente (RF-83, HU-23): igual a /leer más lectura_id, leida_en y vence_en (24 horas).
func (m *manejador) lecturaBoleta(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		servidor.ResponderError(w, http.StatusNotFound, "boleta_no_existe", msjBoletaNoExiste)
		return
	}
	res, err := m.svc.LecturaPendiente(r.Context(), id)
	if err != nil {
		if ya, ok := errors.AsType[*servicio.ErrBoletaYaCargadaCompra](err); ok {
			servidor.ResponderJSON(w, http.StatusConflict, map[string]any{"error": map[string]any{
				"codigo": "boleta_ya_cargada", "mensaje": msjBoletaYaCargada, "compra_id": ya.CompraID}})
			return
		}
		m.responderErrorBoleta(w, err)
		return
	}
	out := lecturaPendienteJSON{
		lecturaJSON: lecturaJSON{TotalLeidoCentavos: entero(res.TotalCentavos), BoletaToken: res.Token, ProveedorID: res.ProveedorID, Descartadas: res.Descartadas,
			Lineas: make([]lineaLeidaJSON, 0, len(res.Lineas))},
		LecturaID: res.LecturaID, LeidaEn: db.Fecha(res.LeidaEn), VenceEn: db.Fecha(res.VenceEn),
	}
	if res.YaCargada != nil {
		out.YaCargada = &yaCargadaJSON{CompraID: *res.YaCargada}
	}
	for _, l := range res.Lineas {
		out.Lineas = append(out.Lineas, aLineaLeidaJSON(l))
	}
	servidor.ResponderJSON(w, http.StatusOK, out)
}

type lineaConfirmarEntrada struct {
	ProductoID      int64            `json:"producto_id"`
	Modo            string           `json:"modo"`
	Cantidad        dinero.Milesimas `json:"cantidad_milesimas"`
	CostoUnitario   dinero.Centavos  `json:"costo_unitario_centavos"`
	Packs           int64            `json:"packs"`
	UnidadesPorPack int64            `json:"unidades_por_pack"`
	CostoPack       dinero.Centavos  `json:"costo_pack_centavos"`
	Neto            *dinero.Centavos `json:"neto_centavos"`
}

type confirmarEntrada struct {
	ClaveSolicitud        string                  `json:"clave_solicitud"`
	BoletaToken           string                  `json:"boleta_token"`
	ProveedorID           int64                   `json:"proveedor_id"`
	Fecha                 string                  `json:"fecha"`
	NumeroComprobante     *string                 `json:"numero_comprobante"`
	AceptarNumeroRepetido bool                    `json:"aceptar_numero_repetido"`
	AceptarBoletaRepetida bool                    `json:"aceptar_boleta_repetida"`
	Lineas                []lineaConfirmarEntrada `json:"lineas"`
	PedidoID              *int64                  `json:"pedido_id"`
	// Pago es opcional (RF-65, RF-43): {"estado":"PAGADA"} o {"estado":"PENDIENTE","vence":"AAAA-MM-DD"}.
	Pago *pagoCompraEntrada `json:"pago"`
	// Opcionales: desglose y bonificación, como en POST /api/compras.
	IVACentavos          *dinero.Centavos `json:"iva_centavos"`
	PercepcionesCentavos *dinero.Centavos `json:"percepciones_centavos"`
	DescuentoCentavos    *dinero.Centavos `json:"descuento_centavos"`
}

type pagoCompraEntrada struct {
	Estado string `json:"estado"`
	Vence  string `json:"vence"`
}

type pagoCompraJSON struct {
	Estado string  `json:"estado"`
	Vence  *string `json:"vence"`
}

type itemCompraJSON struct {
	ProductoID      int64  `json:"producto_id"`
	Descripcion     string `json:"descripcion"`
	Cantidad        int64  `json:"cantidad_milesimas"`
	UnidadesPorPack int64  `json:"unidades_por_pack"`
	CostoUnitario   int64  `json:"costo_unitario_centavos"`
}

type compraConfirmadaJSON struct {
	ID                int64            `json:"id"`
	ProveedorID       int64            `json:"proveedor_id"`
	UsuarioID         int64            `json:"usuario_id"`
	Fecha             string           `json:"fecha"`
	NumeroComprobante *string          `json:"numero_comprobante"`
	TotalCentavos     int64            `json:"total_centavos"`
	Origen            string           `json:"origen"`
	ArchivoPath       *string          `json:"archivo_path"`
	PedidoID          *int64           `json:"pedido_id"`
	CreatedAt         string           `json:"created_at"`
	Pago              *pagoCompraJSON  `json:"pago"`
	Items             []itemCompraJSON `json:"items,omitempty"`
	AlertasCosto      []revisionJSON   `json:"alertas_costo"`
	AvisoFoto         *string          `json:"aviso_foto"`
}

// confirmarBoleta: POST /api/compras/boleta/confirmar. 201, o 200 si la clave ya se había usado.
func (m *manejador) confirmarBoleta(w http.ResponseWriter, r *http.Request) {
	var e confirmarEntrada
	if err := servidor.LeerJSON(w, r, &e); err != nil {
		servidor.ResponderError(w, http.StatusBadRequest, "datos_invalidos", msjDatosInvalidos)
		return
	}
	lineas := make([]servicio.LineaConfirmada, len(e.Lineas))
	for i, l := range e.Lineas {
		lineas[i] = servicio.LineaConfirmada{
			ProductoID: l.ProductoID, Modo: l.Modo, CantidadMilesimas: l.Cantidad, CostoUnitario: l.CostoUnitario,
			Packs: l.Packs, UnidadesPorPack: l.UnidadesPorPack, CostoPack: l.CostoPack, Neto: l.Neto,
		}
	}
	var pago *servicio.PagoCompraBoleta
	if e.Pago != nil {
		pago = &servicio.PagoCompraBoleta{Estado: e.Pago.Estado, Vence: e.Pago.Vence}
	}
	res, err := m.svc.ConfirmarBoleta(r.Context(), servicio.PedidoConfirmacion{
		ClaveSolicitud: e.ClaveSolicitud, BoletaToken: e.BoletaToken, ProveedorID: e.ProveedorID, Fecha: e.Fecha,
		NumeroComprobante: e.NumeroComprobante, AceptarNumeroRepetido: e.AceptarNumeroRepetido,
		AceptarBoletaRepetida: e.AceptarBoletaRepetida, Lineas: lineas, PedidoID: e.PedidoID, Pago: pago,
		IVACentavos: e.IVACentavos, PercepcionesCentavos: e.PercepcionesCentavos, DescuentoCentavos: e.DescuentoCentavos,
	})
	if err != nil {
		m.responderErrorBoleta(w, err)
		return
	}
	c := res.Compra
	out := compraConfirmadaJSON{
		ID: c.ID, ProveedorID: c.ProveedorID, UsuarioID: c.UsuarioID, Fecha: c.Fecha, NumeroComprobante: c.NumeroComprobante,
		TotalCentavos: int64(c.TotalCentavos), Origen: c.Origen, ArchivoPath: c.ArchivoPath, PedidoID: c.PedidoID,
		CreatedAt: c.CreatedAt.UTC().Format(formatoFechaCompras), AlertasCosto: make([]revisionJSON, 0, len(res.Alertas)),
	}
	if c.PagoEstado != "" {
		out.Pago = &pagoCompraJSON{Estado: c.PagoEstado, Vence: c.PagoVence}
	}
	for _, it := range c.Items {
		out.Items = append(out.Items, itemCompraJSON{ProductoID: it.ProductoID, Descripcion: it.Descripcion,
			Cantidad: int64(it.CantidadMilesimas), UnidadesPorPack: it.UnidadesPorPack, CostoUnitario: int64(it.CostoUnitario)})
	}
	for _, a := range res.Alertas {
		out.AlertasCosto = append(out.AlertasCosto, aRevisionJSON(a))
	}
	if res.AvisoFoto != "" {
		aviso := res.AvisoFoto
		out.AvisoFoto = &aviso
	}
	estado := http.StatusOK
	if res.Nueva {
		estado = http.StatusCreated
	}
	servidor.ResponderJSON(w, estado, out)
}

// estadoCompra es el estado HTTP de un error de la compra o del proveedor.
func estadoCompra(codigo string) int {
	switch codigo {
	case "padre_inactivo", "numero_repetido", "boleta_ya_cargada", "clave_repetida",
		"pedido_no_enviado", "pedido_cerrado", "pedido_otro_proveedor", "oferta_no_publicable":
		return http.StatusConflict
	case "no_existe":
		return http.StatusNotFound
	}
	return http.StatusBadRequest
}

func (m *manejador) responderErrorBoleta(w http.ResponseWriter, err error) {
	if usuarios.ResponderBloqueado(w, err) {
		return
	}
	if e, ok := errors.AsType[*dominio.ErrorCompra](err); ok {
		servidor.ResponderError(w, estadoCompra(e.Codigo), e.Codigo, e.Mensaje)
		return
	}
	switch {
	case errors.Is(err, dominio.ErrLLMRespuestaCortada):
		// Mismo código que una respuesta inválida: la pantalla ya ofrece cargarla a mano.
		servidor.ResponderError(w, http.StatusBadGateway, "ia_respuesta_invalida", msjBoletaCortada)
	case errors.Is(err, dominio.ErrBoletaInvalida):
		servidor.ResponderError(w, http.StatusBadRequest, "boleta_invalida", msjBoletaInvalida)
	case errors.Is(err, dominio.ErrBoletaMuyGrande):
		servidor.ResponderError(w, http.StatusRequestEntityTooLarge, "boleta_muy_grande", msjBoletaMuyGrande)
	case errors.Is(err, dominio.ErrLeyendoBoleta):
		servidor.ResponderError(w, http.StatusConflict, "leyendo_boleta", msjLeyendoBoleta)
	case errors.Is(err, dominio.ErrTopeLecturas):
		servidor.ResponderError(w, http.StatusTooManyRequests, "tope_lecturas", msjTopeLecturas)
	case errors.Is(err, dominio.ErrBoletaNoExiste):
		servidor.ResponderError(w, http.StatusNotFound, "boleta_no_existe", msjBoletaNoExiste)
	case errors.Is(err, dominio.ErrBoletaVencida):
		servidor.ResponderError(w, http.StatusGone, "boleta_vencida", msjBoletaVencida)
	case errors.Is(err, dominio.ErrBoletaRepetida):
		servidor.ResponderError(w, http.StatusConflict, "boleta_repetida", msjBoletaRepetida)
	case errors.Is(err, dominio.ErrIADesactivada):
		servidor.ResponderError(w, http.StatusConflict, "ia_desactivada", msjBoletaIAApagada)
	case errors.Is(err, dominio.ErrLLMNoDisponible):
		servidor.ResponderError(w, http.StatusServiceUnavailable, "ia_no_disponible", msjBoletaIASinNet)
	default:
		m.responderErrorSugerir(w, err)
	}
}
