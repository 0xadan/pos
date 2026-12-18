package http

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	"pos/backend/internal/ofertas/dominio"
	"pos/backend/internal/ofertas/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/servidor"
)

// loteSalida es la respuesta de GET /api/ofertas/carteles (RF-16). version solo va con ?vigentes=1.
type loteSalida struct {
	Carteles  []dominio.PartesCartel `json:"carteles"`
	Total     int                    `json:"total"`
	Truncada  bool                   `json:"truncada"`
	Salteadas int                    `json:"salteadas"`
	Version   *string                `json:"version,omitempty"`
}

// partesCartel devuelve las partes del cartel de una oferta en cualquier estado (RF-16).
func (m *manejador) partesCartel(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		m.fallo(w, r, dominio.DatosInvalidos("El id no es válido."))
		return
	}
	p, err := m.svc.PartesCartel(r.Context(), id)
	if err != nil {
		m.fallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, p)
}

// cartelesLote devuelve las partes de hasta 20 ofertas (?ids=1,2,3) o de las vigentes (?vigentes=1).
func (m *manejador) cartelesLote(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	vigentes := q.Get("vigentes") == "1"
	crudo := q.Get("ids")
	if vigentes && crudo != "" {
		m.fallo(w, r, dominio.DatosInvalidos("Pedí ids o vigentes, no los dos."))
		return
	}
	var lote servicio.LoteCarteles
	var err error
	if vigentes {
		lote, err = m.svc.CartelesVigentes(r.Context())
	} else {
		var ids []int64
		if crudo != "" {
			partes := strings.Split(crudo, ",")
			if len(partes) > servicio.MaxCartelesLote {
				m.fallo(w, r, dominio.DatosInvalidos("Elegí entre 1 y 20 ofertas."))
				return
			}
			for _, p := range partes {
				id, e := strconv.ParseInt(strings.TrimSpace(p), 10, 64)
				if e != nil || id <= 0 {
					m.fallo(w, r, dominio.DatosInvalidos("Los ids de las ofertas no son válidos."))
					return
				}
				ids = append(ids, id)
			}
		}
		lote, err = m.svc.CartelesPorIDs(r.Context(), ids)
	}
	if err != nil {
		m.fallo(w, r, err)
		return
	}
	s := loteSalida{Carteles: lote.Carteles, Total: lote.Total, Truncada: lote.Truncada, Salteadas: lote.Salteadas}
	if vigentes {
		s.Version = &lote.Version
	}
	servidor.ResponderJSON(w, http.StatusOK, s)
}

// cartelSalida es un cartel de la cola (RF-16): nunca lleva la imagen.
type cartelSalida struct {
	ID               int64   `json:"id"`
	OfertaID         *int64  `json:"oferta_id"`
	ModeloCartelID   *int64  `json:"modelo_cartel_id"`
	Version          string  `json:"version"`
	Descripcion      string  `json:"descripcion"`
	Copias           int     `json:"copias"`
	AltoPx           int     `json:"alto_px"`
	Estado           string  `json:"estado"`
	PuedeHaberSalido bool    `json:"puede_haber_salido"`
	ImpresaEn        *string `json:"impresa_en"`
	CreatedAt        string  `json:"created_at"`
	Mensaje          string  `json:"mensaje,omitempty"`
}

func aCartelSalida(c servicio.Cartel) cartelSalida {
	s := cartelSalida{ID: c.ID, OfertaID: c.OfertaID, ModeloCartelID: c.ModeloCartelID, Version: c.Version, Descripcion: c.Descripcion, Copias: c.Copias,
		AltoPx: c.AltoPx, Estado: c.Estado, PuedeHaberSalido: c.PuedeHaberSalido, CreatedAt: db.Fecha(c.CreatedAt), Mensaje: c.Mensaje}
	if c.ImpresaEn != nil {
		t := db.Fecha(*c.ImpresaEn)
		s.ImpresaEn = &t
	}
	return s
}

func errImagenGrande() error {
	return dominio.NuevoError(dominio.CodigoImagenMuyGrande, "La imagen pesa demasiado.")
}

// imprimirCartel recibe el PNG crudo y lo manda a la Epson por la cola (RF-16, ADR 0068). El cuerpo se corta
// en 1 MiB: un cuerpo más grande no se lee entero.
func (m *manejador) imprimirCartel(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	copias := 1
	if v := q.Get("copias"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil {
			m.fallo(w, r, dominio.DatosInvalidos("Las copias van de 1 a 10."))
			return
		}
		copias = n
	}
	var ofertaID *int64
	if v := q.Get("oferta_id"); v != "" {
		id, err := strconv.ParseInt(v, 10, 64)
		if err != nil || id <= 0 {
			m.fallo(w, r, dominio.DatosInvalidos("El id no es válido."))
			return
		}
		ofertaID = &id
	}
	// T-DIS-14 (ADR 0078): modelo_id = modelo de cartel subido por el Dueño.
	var modeloID *int64
	if v := q.Get("modelo_id"); v != "" {
		id, err := strconv.ParseInt(v, 10, 64)
		if err != nil || id <= 0 {
			m.fallo(w, r, dominio.DatosInvalidos("El modelo no es válido."))
			return
		}
		modeloID = &id
	}
	png, err := io.ReadAll(http.MaxBytesReader(w, r.Body, servicio.MaxBytesCartel))
	if err != nil {
		if _, grande := errors.AsType[*http.MaxBytesError](err); grande {
			m.fallo(w, r, errImagenGrande())
			return
		}
		m.fallo(w, r, dominio.NuevoError(dominio.CodigoImagenInvalida, "La imagen no es un PNG válido."))
		return
	}
	res, err := m.svc.EncolarEImprimirConModelo(r.Context(), png, copias, ofertaID, modeloID, q.Get("version"))
	if err != nil {
		m.fallo(w, r, err)
		return
	}
	estado := http.StatusOK
	if res.Creado {
		estado = http.StatusCreated
	}
	servidor.ResponderJSON(w, estado, aCartelSalida(res.Cartel))
}

// listarCarteles devuelve la cola por estado (PENDIENTE por defecto), por orden de alta.
func (m *manejador) listarCarteles(w http.ResponseWriter, r *http.Request) {
	cs, err := m.svc.ListarCarteles(r.Context(), r.URL.Query().Get("estado"))
	if err != nil {
		m.fallo(w, r, err)
		return
	}
	out := make([]cartelSalida, 0, len(cs))
	for _, c := range cs {
		out = append(out, aCartelSalida(c))
	}
	servidor.ResponderJSON(w, http.StatusOK, out)
}

func idCartel(r *http.Request) (int64, error) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		return 0, dominio.NuevoError(dominio.CodigoNoExiste, "Ese cartel no existe.")
	}
	return id, nil
}

// reintentarCartel vuelve a mandar un cartel PENDIENTE (recalcula la versión).
func (m *manejador) reintentarCartel(w http.ResponseWriter, r *http.Request) {
	id, err := idCartel(r)
	if err != nil {
		m.fallo(w, r, err)
		return
	}
	c, err := m.svc.ReintentarCartel(r.Context(), id)
	if err != nil {
		m.fallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, aCartelSalida(c))
}

// descartarCartel saca un cartel PENDIENTE de la cola.
func (m *manejador) descartarCartel(w http.ResponseWriter, r *http.Request) {
	id, err := idCartel(r)
	if err != nil {
		m.fallo(w, r, err)
		return
	}
	if err := m.svc.DescartarCartel(r.Context(), id); err != nil {
		m.fallo(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

type pdfEntrada struct {
	PorHoja  int `json:"por_hoja"`
	Imagenes []struct {
		PNG      string `json:"png"`
		OfertaID *int64 `json:"oferta_id"`
		Version  string `json:"version"`
	} `json:"imagenes"`
}

// cartelesPDF arma las hojas A4 con los carteles que manda la pantalla (RF-16). Cuerpo de hasta 28 MiB.
func (m *manejador) cartelesPDF(w http.ResponseWriter, r *http.Request) {
	var e pdfEntrada
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, servicio.MaxCuerpoPDF)).Decode(&e); err != nil {
		if _, grande := errors.AsType[*http.MaxBytesError](err); grande {
			m.fallo(w, r, errImagenGrande())
			return
		}
		m.fallo(w, r, dominio.DatosInvalidos("Los datos enviados no son válidos."))
		return
	}
	var imgs []servicio.ImagenCartelPDF
	if n := len(e.Imagenes); n >= 1 && n <= servicio.MaxCartelesPDF {
		for i, im := range e.Imagenes {
			if base64.StdEncoding.DecodedLen(len(im.PNG)) > servicio.MaxBytesImagen+3 {
				m.fallo(w, r, errImagenGrande())
				return
			}
			b, err := base64.StdEncoding.DecodeString(im.PNG)
			if err != nil {
				m.fallo(w, r, dominio.NuevoError(dominio.CodigoImagenInvalida, fmt.Sprintf("El cartel %d no es un PNG válido.", i+1)))
				return
			}
			imgs = append(imgs, servicio.ImagenCartelPDF{PNG: b, OfertaID: im.OfertaID, Version: im.Version})
		}
	}
	pdf, err := m.svc.CartelesPDF(r.Context(), e.PorHoja, imgs)
	if err != nil {
		m.fallo(w, r, err)
		return
	}
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", `attachment; filename="carteles.pdf"`)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(pdf)
}
