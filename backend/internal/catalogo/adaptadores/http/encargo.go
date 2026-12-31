package http

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strconv"
	"time"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/catalogo/servicio"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/servidor"
)

// Compra encargada (T-AND2-03, RF-78, RF-94, RN-27). El Dueño la manda y la mira; quien compra baja las suyas. Lo que
// responde entra por POST /api/celular/anotaciones.

// plazoFotoCelular es cuánto puede tardar en llegar una foto por la conexión del celular.
const plazoFotoCelular = 75 * time.Second

// rutasEncargo son las del Dueño, en la PC y en su celular; las de quien compra están en rutasBorradores.
func (m *manejador) rutasEncargo(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/pedidos/encargo/opciones", m.opcionesEncargo)
	mux.HandleFunc("POST /api/pedidos/{id}/encargar", m.encargarPedido)
	mux.HandleFunc("GET /api/pedidos/{id}/encargo", m.verEncargo)
	mux.HandleFunc("GET /api/pedidos/{id}/encargo/fotos/{foto}", m.fotoEncargo)
}

type datosEncargoJSON struct {
	CompradorID    int64 `json:"comprador_id"`
	Tope           int64 `json:"tope_centavos"`
	Efectivo       int64 `json:"efectivo_centavos"`
	ConsultarDesde int64 `json:"consultar_desde_pb"`
	IncluyeCostos  bool  `json:"incluye_costos"`
}

// opcionesEncargo: GET /api/pedidos/encargo/opciones, quién puede comprar y lo elegido la última vez.
func (m *manejador) opcionesEncargo(w http.ResponseWriter, r *http.Request) {
	cs, ultimo, err := m.svc.OpcionesEncargo(r.Context())
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	compradores := make([]map[string]any, 0, len(cs))
	for _, c := range cs {
		compradores = append(compradores, map[string]any{"id": c.ID, "nombre": c.Nombre, "rol": c.Rol})
	}
	var u *datosEncargoJSON
	if ultimo != nil {
		u = &datosEncargoJSON{ultimo.CompradorID, int64(ultimo.Tope), int64(ultimo.Efectivo), int64(ultimo.ConsultarDesde), ultimo.ConCostos}
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{"compradores": compradores, "ultimo": u,
		"consultar_desde_pb": int64(dominio.ConsultarDesdePorDefecto)})
}

type respuestaCompraJSON struct {
	Resultado        string  `json:"resultado"`
	Cantidad         int64   `json:"cantidad_milesimas"`
	UnidadesPorBulto int64   `json:"unidades_por_bulto"`
	PrecioBulto      *int64  `json:"precio_bulto_centavos"`
	ReemplazoID      *int64  `json:"reemplazo_producto_id"`
	ReemplazoNombre  *string `json:"reemplazo_nombre"`
	AnotadaEn        string  `json:"anotada_en"`
}

type renglonEncargoJSON struct {
	ID               int64                `json:"id"`
	ProductoID       int64                `json:"producto_id"`
	Descripcion      string               `json:"descripcion"`
	Tipo             string               `json:"tipo"`
	Rubro            string               `json:"rubro_nombre"`
	Motivo           *string              `json:"motivo"`
	Cantidad         int64                `json:"cantidad_milesimas"`
	UnidadesPorBulto int64                `json:"unidades_por_bulto"`
	Piezas           *int64               `json:"piezas"`
	UltimoCosto      *int64               `json:"ultimo_costo_centavos"`
	Respuesta        *respuestaCompraJSON `json:"respuesta"`
}

type encargoJSON struct {
	PedidoID        int64                `json:"pedido_id"`
	ProveedorNombre string               `json:"proveedor_nombre"`
	CompradorID     int64                `json:"comprador_id"`
	CompradorNombre string               `json:"comprador_nombre"`
	MandadoPor      string               `json:"mandado_por"`
	MandadoEn       string               `json:"mandado_en"`
	IncluyeCostos   bool                 `json:"incluye_costos"`
	Tope            int64                `json:"tope_centavos"`
	Efectivo        int64                `json:"efectivo_centavos"`
	ConsultarDesde  int64                `json:"consultar_desde_pb"`
	Renglones       []renglonEncargoJSON `json:"renglones"`
	FotosSubidas    int                  `json:"fotos_subidas"`
}

func salidaEncargo(e dominio.Encargo) encargoJSON {
	out := encargoJSON{PedidoID: e.PedidoID, ProveedorNombre: e.ProveedorNombre, CompradorID: e.CompradorID, CompradorNombre: e.CompradorNombre,
		MandadoPor: e.MandadoPor, MandadoEn: fecha(e.CreatedAt), IncluyeCostos: e.ConCostos, Tope: int64(e.Tope), Efectivo: int64(e.Efectivo),
		ConsultarDesde: int64(e.ConsultarDesde), FotosSubidas: len(e.Fotos), Renglones: make([]renglonEncargoJSON, 0, len(e.Renglones))}
	for _, x := range e.Renglones {
		j := renglonEncargoJSON{ID: x.ID, ProductoID: x.ProductoID, Descripcion: x.Descripcion, Tipo: string(x.Tipo), Rubro: x.RubroNombre,
			Motivo: motivoSalida(x.Motivo), Cantidad: int64(x.Cantidad), UnidadesPorBulto: dominio.UnidadesPorBulto(x.Tipo, x.Cantidad, x.UnidadesPorPack),
			Piezas: x.Piezas, UltimoCosto: entero(x.UltimoCosto)}
		if y := x.Respuesta; y != nil {
			j.Respuesta = &respuestaCompraJSON{Resultado: string(y.Resultado), Cantidad: int64(y.Cantidad), UnidadesPorBulto: y.UnidadesPorBulto, AnotadaEn: fecha(y.AnotadaEn)}
			if y.PrecioBulto > 0 {
				p := int64(y.PrecioBulto)
				j.Respuesta.PrecioBulto = &p
			}
			if y.ReemplazoID > 0 {
				j.Respuesta.ReemplazoID, j.Respuesta.ReemplazoNombre = &y.ReemplazoID, &y.ReemplazoNombre
			}
		}
		out.Renglones = append(out.Renglones, j)
	}
	return out
}

func motivoSalida(m dominio.MotivoPedido) *string {
	if m == "" {
		return nil
	}
	s := string(m)
	return &s
}

// salidaEncargoDueno suma la rendición y las fotos.
func (m *manejador) salidaEncargoDueno(w http.ResponseWriter, r *http.Request, estado int, e dominio.Encargo) {
	gastado, err := e.Gastado()
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	type fotoJSON struct {
		ID        int64  `json:"id"`
		CreatedAt string `json:"created_at"`
	}
	fotos := make([]fotoJSON, 0, len(e.Fotos))
	for _, f := range e.Fotos {
		fotos = append(fotos, fotoJSON{f.ID, fecha(f.CreatedAt)})
	}
	var cierre map[string]any
	if e.Cierre != nil {
		cierre = map[string]any{"terminada_en": fecha(e.Cierre.AnotadaEn), "gastado_informado_centavos": int64(e.Cierre.Gastado)}
	}
	servidor.ResponderJSON(w, estado, struct {
		encargoJSON
		Estado      string         `json:"estado"`
		Respondidos int            `json:"respondidos"`
		Gastado     int64          `json:"gastado_centavos"`
		Vuelto      int64          `json:"vuelto_centavos"` // negativo: puso plata de más
		Cierre      map[string]any `json:"cierre"`
		Fotos       []fotoJSON     `json:"fotos"`
	}{salidaEncargo(e), string(e.Estado), e.Respondidos(), int64(gastado), int64(e.Efectivo - gastado), cierre, fotos})
}

// encargarPedido: POST /api/pedidos/{id}/encargar; 201, o 200 si esa clave ya lo había mandado.
func (m *manejador) encargarPedido(w http.ResponseWriter, r *http.Request) {
	id, ok := idDe(w, r)
	if !ok {
		return
	}
	var e struct {
		datosEncargoJSON
		Clave string `json:"clave_solicitud"`
	}
	if err := servidor.LeerJSON(w, r, &e); err != nil {
		invalido(w, "Los datos enviados no son válidos.")
		return
	}
	enc, nuevo, err := m.svc.EncargarPedido(r.Context(), id, dominio.DatosEncargo{CompradorID: e.CompradorID, Tope: dinero.Centavos(e.Tope),
		Efectivo: dinero.Centavos(e.Efectivo), ConsultarDesde: dinero.PuntosBasicos(e.ConsultarDesde), ConCostos: e.IncluyeCostos}, e.Clave)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	estado := http.StatusOK
	if nuevo {
		estado = http.StatusCreated
	}
	m.salidaEncargoDueno(w, r, estado, enc)
}

// verEncargo: GET /api/pedidos/{id}/encargo.
func (m *manejador) verEncargo(w http.ResponseWriter, r *http.Request) {
	id, ok := idDe(w, r)
	if !ok {
		return
	}
	e, err := m.svc.Encargo(r.Context(), id)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	m.salidaEncargoDueno(w, r, http.StatusOK, e)
}

// fotoEncargo: GET /api/pedidos/{id}/encargo/fotos/{foto}, la imagen tal como la sacó.
func (m *manejador) fotoEncargo(w http.ResponseWriter, r *http.Request) {
	id, ok := idDe(w, r)
	if !ok {
		return
	}
	foto, ok := fotoDe(w, r)
	if !ok {
		return
	}
	f, b, err := m.svc.FotoCompra(r.Context(), id, foto)
	m.responderFoto(w, r, f, b, err)
}

// fotoDe lee el {foto} de la ruta.
func fotoDe(w http.ResponseWriter, r *http.Request) (int64, bool) {
	foto, err := strconv.ParseInt(r.PathValue("foto"), 10, 64)
	if err != nil || foto <= 0 {
		invalido(w, "Ese número no es válido.")
		return 0, false
	}
	return foto, true
}

func (m *manejador) responderFoto(w http.ResponseWriter, r *http.Request, f dominio.FotoEncargo, b []byte, err error) {
	if errors.Is(err, servicio.ErrSinFoto) {
		servidor.ResponderError(w, http.StatusNotFound, "sin_foto", "La foto no está en esta PC.")
		return
	}
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	tipo := "image/jpeg"
	if f.Extension == "png" {
		tipo = "image/png"
	}
	w.Header().Set("Content-Type", tipo)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "private, no-store")
	_, _ = w.Write(b)
}

// misCompras: GET /api/celular/copia/compras, lo que le mandaron a quien opera (CP-107). La app la baja sola.
func (m *manejador) misCompras(w http.ResponseWriter, r *http.Request) {
	es, err := m.svc.MisCompras(r.Context())
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	out := make([]encargoJSON, 0, len(es))
	for _, e := range es {
		out = append(out, salidaEncargo(e))
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{"compras": out})
}

// subirFotoCompra: POST /api/celular/compras/{id}/fotos con la foto cruda; 201, o 200 si esa foto ya estaba.
func (m *manejador) subirFotoCompra(w http.ResponseWriter, r *http.Request) {
	m.recibirFoto(w, r, m.svc.GuardarFotoCompra)
}

// recibirFoto lee la foto cruda de un pedido y la guarda.
func (m *manejador) recibirFoto(w http.ResponseWriter, r *http.Request, guardar func(context.Context, int64, []byte) (bool, error)) {
	id, ok := idDe(w, r)
	if !ok {
		return
	}
	// Sube por la conexión del celular: los 15 s de cualquier pedido no alcanzan.
	_ = http.NewResponseController(w).SetReadDeadline(time.Now().Add(plazoFotoCelular))
	b, err := io.ReadAll(http.MaxBytesReader(w, r.Body, servicio.MaxFotoEncargo))
	if err != nil {
		if _, grande := errors.AsType[*http.MaxBytesError](err); grande {
			servidor.ResponderError(w, http.StatusRequestEntityTooLarge, dominio.CodigoArchivoMuyGrande, "La foto es muy grande. Sacala de nuevo.")
			return
		}
		invalido(w, dominio.ErrFotoInvalida.Mensaje)
		return
	}
	nueva, err := guardar(r.Context(), id, b)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	estado := http.StatusOK
	if nueva {
		estado = http.StatusCreated
	}
	servidor.ResponderJSON(w, estado, map[string]any{"guardada": true})
}
