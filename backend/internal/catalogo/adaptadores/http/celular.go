package http

import (
	"errors"
	"log/slog"
	"net/http"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/catalogo/servicio"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/operador"
	"pos/backend/internal/shared/servidor"
	"pos/backend/internal/shared/sesion"
)

// RutasCelular son las rutas propias del celular (T-AND1-02): las registra solo su entrada, la caja no las tiene.
func RutasCelular(svc *servicio.Servicio, logger *slog.Logger) func(*http.ServeMux) {
	if logger == nil {
		logger = slog.Default()
	}
	m := &manejador{svc: svc, logger: logger}
	return func(mux *http.ServeMux) {
		mux.HandleFunc("POST /api/celular/productos", m.altaCelular)
		mux.HandleFunc("POST /api/celular/productos/{id}/precio", m.precioCelular)
		mux.HandleFunc("POST /api/celular/productos/{id}/precio-subido", m.precioSubido)
		mux.HandleFunc("GET /api/celular/copia/catalogo", m.copiaCatalogo)
		mux.HandleFunc("GET /api/celular/control-gondola", m.paraControlar)
		m.rutasBorradores(mux)
	}
}

// precioSubido calcula un botón «+5 %»; no guarda nada.
func (m *manejador) precioSubido(w http.ResponseWriter, r *http.Request) {
	id, ok := idDe(w, r)
	if !ok {
		return
	}
	var e struct {
		Porcentaje int64 `json:"porcentaje_pb"`
		Desde      int64 `json:"precio_desde_centavos"`
	}
	if err := servidor.LeerJSON(w, r, &e); err != nil {
		invalido(w, "Los datos enviados no son válidos.")
		return
	}
	v, err := m.svc.PrecioSubido(r.Context(), id, dinero.PuntosBasicos(e.Porcentaje), dinero.Centavos(e.Desde))
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]int64{"precio_centavos": int64(v)})
}

// duenoEnCelular dice si el pedido lo hace el Dueño desde un celular.
func duenoEnCelular(r *http.Request) bool {
	d, hay := sesion.DispositivoDe(r.Context())
	op, conOperador := operador.De(r.Context())
	return hay && d.Tipo == sesion.TipoPWA && conOperador && op.Rol == operador.RolDueno
}

type precioCelularEntrada struct {
	Precio         *int64 `json:"precio_centavos"`
	Visto          *int64 `json:"precio_visto_centavos"`
	Clave          string `json:"clave_solicitud"`
	ConfirmarGrupo bool   `json:"confirmar_grupo"`
}

type precioCelularSalida struct {
	Producto            productoSalida `json:"producto"`
	PrecioAntesCentavos int64          `json:"precio_antes_centavos"`
	ProductosCambiados  int            `json:"productos_cambiados"`
	EtiquetaID          *int64         `json:"etiqueta_id"`
	EtiquetaIDs         []int64        `json:"etiqueta_ids"`
}

// precioCambioSalida es el 409 precio_cambio: los datos van dentro de «error».
type precioCambioSalida struct {
	Codigo               string `json:"codigo"`
	Mensaje              string `json:"mensaje"`
	PrecioActualCentavos int64  `json:"precio_actual_centavos"`
	Usuario              string `json:"usuario"`
	CambiadoEn           string `json:"cambiado_en"`
}

func (m *manejador) precioCelular(w http.ResponseWriter, r *http.Request) {
	id, ok := idDe(w, r)
	if !ok {
		return
	}
	var e precioCelularEntrada
	if err := servidor.LeerJSON(w, r, &e); err != nil || e.Precio == nil || e.Visto == nil {
		invalido(w, "Los datos enviados no son válidos.")
		return
	}
	res, err := m.svc.CambiarPrecioDesdeCelular(r.Context(), servicio.PrecioCelular{ProductoID: id,
		Precio: dinero.Centavos(*e.Precio), Visto: dinero.Centavos(*e.Visto), Clave: e.Clave, ConfirmarGrupo: e.ConfirmarGrupo})
	if cambio, ok := errors.AsType[*dominio.PrecioCambio](err); ok {
		servidor.ResponderJSON(w, http.StatusConflict, map[string]precioCambioSalida{"error": {dominio.CodigoPrecioCambio,
			cambio.Mensaje(), int64(cambio.Actual), cambio.Usuario, fecha(cambio.CambiadoEn)}})
		return
	}
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, precioCelularSalida{salidaProducto(res.Producto), int64(res.PrecioAntes),
		res.ProductosCambiados, res.EtiquetaID, res.EtiquetaIDs})
}

type altaCelularEntrada struct {
	Codigo      *string `json:"codigo"`
	Nombre      string  `json:"nombre"`
	Precio      int64   `json:"precio_centavos"`
	CategoriaID int64   `json:"categoria_id"`
	Marca       *string `json:"marca"`
	Costo       *int64  `json:"costo_centavos"`
	CostoIVAPB  *int64  `json:"costo_iva_pb"`
	CostoOtros  *int64  `json:"costo_otros_impuestos_pb"`
	VenceEl     *string `json:"vence_el"`
	Clave       string  `json:"clave_solicitud"`
}

type altaCelularSalida struct {
	Producto   productoSalida `json:"producto"`
	EtiquetaID *int64         `json:"etiqueta_id"`
}

// altaCelular da 201 al crear y 200 si la clave ya se había usado.
func (m *manejador) altaCelular(w http.ResponseWriter, r *http.Request) {
	var e altaCelularEntrada
	if err := servidor.LeerJSON(w, r, &e); err != nil {
		invalido(w, "Los datos enviados no son válidos.")
		return
	}
	a := servicio.AltaCelular{Nombre: e.Nombre, Marca: e.Marca, CategoriaID: e.CategoriaID,
		Precio: dinero.Centavos(e.Precio), VenceEl: e.VenceEl, Clave: e.Clave}
	if e.Costo != nil {
		a.Costo = dinero.Centavos(*e.Costo)
	}
	if e.CostoIVAPB != nil {
		a.IVAPB = dinero.PuntosBasicos(*e.CostoIVAPB)
	}
	if e.CostoOtros != nil {
		a.OtrosPB = dinero.PuntosBasicos(*e.CostoOtros)
	}
	if e.Codigo != nil {
		a.Codigo = *e.Codigo
	}
	res, err := m.svc.AltaDesdeCelular(r.Context(), a)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	estado := http.StatusCreated
	if res.Repetida {
		estado = http.StatusOK
	}
	servidor.ResponderJSON(w, estado, altaCelularSalida{salidaProducto(res.Producto), res.EtiquetaID})
}

func esCajeroDeCelular(r *http.Request) bool {
	d, hay := sesion.DispositivoDe(r.Context())
	op, conOperador := operador.De(r.Context())
	return hay && d.Tipo == sesion.TipoPWA && conOperador && op.Rol == operador.RolCajero
}
