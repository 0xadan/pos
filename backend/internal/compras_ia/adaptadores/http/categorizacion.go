package http

import (
	"errors"
	"net/http"
	"pos/backend/internal/shared/usuarios"

	"pos/backend/internal/compras_ia/dominio"
	"pos/backend/internal/compras_ia/servicio"
	"pos/backend/internal/shared/cifrado"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/operador"
	"pos/backend/internal/shared/servidor"
)

// Mensajes de la categorización (plan T-PC1-07, "API" y "Ajustes").
const (
	msjIADesactivada    = "La IA está desactivada."
	msjIASinClave       = "Falta cargar la clave de la IA."
	msjIAClaveDanada    = "Volvé a cargar la clave de la IA."
	msjIAClaveRechazada = "La IA rechazó la clave. Revisala en Configuración."
	msjIANoDisponible   = "No se pudo conectar con la IA. Probá más tarde."
	msjIARespInvalida   = "La IA contestó algo que no se entendió. Probá de nuevo."
	msjLimiteInvalido   = "El pedido no es válido: el límite va de 1 a 100."
)

type pedidoSugerirJSON struct {
	CategoriaID *int64 `json:"categoria_id"`
	DesdeID     int64  `json:"desde_id"`
	Limite      *int   `json:"limite"`
}

type categoriaActualJSON struct {
	ID      int64  `json:"id"`
	Nombre  string `json:"nombre"`
	RubroID int64  `json:"rubro_id"`
}

type sugerenciaJSON struct {
	RubroID     int64                `json:"rubro_id"`
	Rubro       string               `json:"rubro"`
	CategoriaID *int64               `json:"categoria_id"` // null = nueva
	Categoria   string               `json:"categoria"`
	Marca       string               `json:"marca"`
	ConfianzaPB dinero.PuntosBasicos `json:"confianza_pb"`
}

type filaSugerenciaJSON struct {
	ProductoID       int64               `json:"producto_id"`
	Nombre           string              `json:"nombre"`
	MarcaActual      *string             `json:"marca_actual"` // null = sin marca
	CategoriaActual  categoriaActualJSON `json:"categoria_actual"`
	Sugerencia       sugerenciaJSON      `json:"sugerencia"`
	AplicarCategoria bool                `json:"aplicar_categoria"`
	AplicarMarca     bool                `json:"aplicar_marca"`
}

type sinSugerenciaJSON struct {
	ProductoID int64  `json:"producto_id"`
	Nombre     string `json:"nombre"`
	Motivo     string `json:"motivo"`
}

type resultadoSugerirJSON struct {
	Sugerencias      []filaSugerenciaJSON `json:"sugerencias"`
	SinSugerencia    []sinSugerenciaJSON  `json:"sin_sugerencia"`
	SiguienteDesdeID *int64               `json:"siguiente_desde_id"`
}

func (m *manejador) sugerir(w http.ResponseWriter, r *http.Request) {
	if !duenoVerificado(w, r) {
		return
	}
	var p pedidoSugerirJSON
	if err := servidor.LeerJSON(w, r, &p); err != nil {
		servidor.ResponderError(w, http.StatusBadRequest, "datos_invalidos", msjDatosInvalidos)
		return
	}
	pedido := servicio.PedidoSugerencia{CategoriaID: p.CategoriaID, DesdeID: p.DesdeID}
	if p.Limite != nil {
		if *p.Limite < 1 || *p.Limite > servicio.MaxLimite {
			servidor.ResponderError(w, http.StatusBadRequest, "datos_invalidos", msjLimiteInvalido)
			return
		}
		pedido.Limite = *p.Limite
	}
	res, err := m.svc.SugerirCategorias(r.Context(), pedido)
	if err != nil {
		m.responderErrorSugerir(w, err)
		return
	}
	out := resultadoSugerirJSON{
		Sugerencias:      make([]filaSugerenciaJSON, 0, len(res.Sugerencias)),
		SinSugerencia:    make([]sinSugerenciaJSON, 0, len(res.SinSugerencia)),
		SiguienteDesdeID: res.SiguienteDesdeID,
	}
	for _, s := range res.Sugerencias {
		f := filaSugerenciaJSON{
			ProductoID: s.Producto.ID,
			Nombre:     s.Producto.Nombre,
			CategoriaActual: categoriaActualJSON{
				ID: s.Producto.CategoriaID, Nombre: s.Producto.Categoria, RubroID: s.Producto.RubroID,
			},
			Sugerencia: sugerenciaJSON{
				RubroID: s.RubroID, Rubro: s.Rubro, Categoria: s.Categoria, Marca: s.Marca, ConfianzaPB: s.ConfianzaPB,
			},
			AplicarCategoria: s.AplicarCategoria,
			AplicarMarca:     s.AplicarMarca,
		}
		if s.Producto.Marca != "" {
			marca := s.Producto.Marca
			f.MarcaActual = &marca
		}
		if s.CategoriaID != 0 {
			id := s.CategoriaID
			f.Sugerencia.CategoriaID = &id
		}
		out.Sugerencias = append(out.Sugerencias, f)
	}
	for _, s := range res.SinSugerencia {
		out.SinSugerencia = append(out.SinSugerencia, sinSugerenciaJSON{ProductoID: s.ProductoID, Nombre: s.Nombre, Motivo: s.Motivo})
	}
	servidor.ResponderJSON(w, http.StatusOK, out)
}

// responderErrorSugerir traduce los errores de sugerir; el resto va a responderError.
func (m *manejador) responderErrorSugerir(w http.ResponseWriter, err error) {
	if usuarios.ResponderBloqueado(w, err) {
		return
	}
	switch {
	case errors.Is(err, dominio.ErrSugiriendo):
		servidor.ResponderError(w, http.StatusConflict, "sugiriendo_categorias", "Ya se están pidiendo sugerencias. Esperá que termine.")
	case errors.Is(err, dominio.ErrPedidoInvalido):
		servidor.ResponderError(w, http.StatusBadRequest, "datos_invalidos", msjDatosInvalidos)
	case errors.Is(err, dominio.ErrIADesactivada):
		servidor.ResponderError(w, http.StatusConflict, "ia_desactivada", msjIADesactivada)
	case errors.Is(err, dominio.ErrSinClave):
		servidor.ResponderError(w, http.StatusConflict, "ia_sin_clave", msjIASinClave)
	case errors.Is(err, cifrado.ErrSecretoDanado):
		servidor.ResponderError(w, http.StatusConflict, "ia_sin_clave", msjIAClaveDanada)
	case errors.Is(err, dominio.ErrLLMClaveRechazada):
		servidor.ResponderError(w, http.StatusBadGateway, "ia_clave_rechazada", msjIAClaveRechazada)
	case errors.Is(err, dominio.ErrLLMNoDisponible):
		servidor.ResponderError(w, http.StatusServiceUnavailable, "ia_no_disponible", msjIANoDisponible)
	case errors.Is(err, dominio.ErrLLMRespuestaInvalida):
		servidor.ResponderError(w, http.StatusBadGateway, "ia_respuesta_invalida", msjIARespInvalida)
	default:
		m.responderError(w, err)
	}
}

type pedidoFilasJSON struct {
	Filas []struct {
		Fila   int64  `json:"fila"`
		Nombre string `json:"nombre"`
		Marca  string `json:"marca"`
	} `json:"filas"`
}

type filaSugeridaJSON struct {
	Fila        int64                `json:"fila"`
	RubroID     int64                `json:"rubro_id"`
	Rubro       string               `json:"rubro"`
	CategoriaID *int64               `json:"categoria_id"` // null = nueva
	Categoria   string               `json:"categoria"`
	Marca       string               `json:"marca"`
	ConfianzaPB dinero.PuntosBasicos `json:"confianza_pb"`
}

type filaSinSugerenciaJSON struct {
	Fila   int64  `json:"fila"`
	Motivo string `json:"motivo"`
}

type resultadoFilasJSON struct {
	Sugerencias   []filaSugeridaJSON      `json:"sugerencias"`
	SinSugerencia []filaSinSugerenciaJSON `json:"sin_sugerencia"`
}

// sugerirFilas es POST /api/ia/categorizacion/sugerir-filas: categoría sugerida para filas del importador (RF-62).
func (m *manejador) sugerirFilas(w http.ResponseWriter, r *http.Request) {
	if !duenoVerificado(w, r) {
		return
	}
	var p pedidoFilasJSON
	if err := servidor.LeerJSON(w, r, &p); err != nil {
		servidor.ResponderError(w, http.StatusBadRequest, "datos_invalidos", msjDatosInvalidos)
		return
	}
	filas := make([]servicio.FilaASugerir, 0, len(p.Filas))
	for _, f := range p.Filas {
		filas = append(filas, servicio.FilaASugerir{Fila: f.Fila, Nombre: f.Nombre, Marca: f.Marca})
	}
	res, err := m.svc.SugerirCategoriasFilas(r.Context(), filas)
	if err != nil {
		m.responderErrorSugerir(w, err)
		return
	}
	out := resultadoFilasJSON{Sugerencias: []filaSugeridaJSON{}, SinSugerencia: []filaSinSugerenciaJSON{}}
	for _, s := range res.Sugerencias {
		f := filaSugeridaJSON{
			Fila: s.Producto.ID, RubroID: s.RubroID, Rubro: s.Rubro, Categoria: s.Categoria, Marca: s.Marca,
			ConfianzaPB: s.ConfianzaPB,
		}
		if s.CategoriaID != 0 {
			id := s.CategoriaID
			f.CategoriaID = &id
		}
		out.Sugerencias = append(out.Sugerencias, f)
	}
	for _, s := range res.SinSugerencia {
		out.SinSugerencia = append(out.SinSugerencia, filaSinSugerenciaJSON{Fila: s.ProductoID, Motivo: string(s.Motivo)})
	}
	servidor.ResponderJSON(w, http.StatusOK, out)
}

// duenoVerificado corta con 403 si la pantalla tiene un operador que no es el Dueño verificado (RF-62, RN-24).
func duenoVerificado(w http.ResponseWriter, r *http.Request) bool {
	if op, ok := operador.De(r.Context()); ok && (op.Rol != operador.RolDueno || !op.DuenoVerificado) {
		servidor.ResponderError(w, http.StatusForbidden, "dueno_sin_verificar", "Entrá como Dueño con tu PIN para pedir sugerencias.")
		return false
	}
	return true
}
