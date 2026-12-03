package http

import (
	"net/http"

	"pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/servidor"
)

type refSalida struct {
	ID     int64  `json:"id"`
	Nombre string `json:"nombre"`
}

type turnoSalida struct {
	ID                int64           `json:"id"`
	Estado            string          `json:"estado"`
	FondoFijoCentavos dinero.Centavos `json:"fondo_fijo_centavos"`
	Apertura          string          `json:"apertura"`
	Usuario           refSalida       `json:"usuario"`
	Dispositivo       refSalida       `json:"dispositivo"`
}

// respuestaTurno es {"turno": …} o {"turno": null}.
type respuestaTurno struct {
	Turno *turnoSalida `json:"turno"`
}

func salidaTurno(t *dominio.Turno) respuestaTurno {
	if t == nil {
		return respuestaTurno{}
	}
	return respuestaTurno{&turnoSalida{
		ID:                t.ID,
		Estado:            string(t.Estado),
		FondoFijoCentavos: t.FondoFijoCentavos,
		Apertura:          db.Fecha(t.Apertura),
		Usuario:           refSalida{t.UsuarioID, t.UsuarioNombre},
		Dispositivo:       refSalida{t.DispositivoID, t.DispositivoNombre},
	}}
}

// aperturaEntrada es el cuerpo del POST: el campo es obligatorio (nil = falta o null).
type aperturaEntrada struct {
	FondoFijoCentavos *int64 `json:"fondo_fijo_centavos"`
}

func (m *manejador) verTurno(w http.ResponseWriter, r *http.Request) {
	t, err := m.svc.TurnoAbierto(r.Context())
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, salidaTurno(t))
}

// abrirTurno: todo cuerpo que no sea {"fondo_fijo_centavos": entero} da 400
// con el mensaje del fondo; nunca abre con $0 por un campo faltante (C4).
func (m *manejador) abrirTurno(w http.ResponseWriter, r *http.Request) {
	var e aperturaEntrada
	if err := servidor.LeerJSON(w, r, &e); err != nil || e.FondoFijoCentavos == nil {
		m.responderFallo(w, r, dominio.ErrFondoInvalido)
		return
	}
	t, err := m.svc.AbrirTurno(r.Context(), dinero.Centavos(*e.FondoFijoCentavos))
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusCreated, salidaTurno(&t))
}

type productoMasUsadoSalida struct {
	Posicion       int     `json:"posicion"`
	ProductoID     int64   `json:"producto_id"`
	Nombre         string  `json:"nombre"`
	Tipo           string  `json:"tipo"`
	CodigoGenerico *string `json:"codigo_generico"`
	PLU            *int64  `json:"plu"`
	Activo         bool    `json:"activo"`
}

type masUsadosSalida struct {
	TurnoID   int64                    `json:"turno_id"`
	Productos []productoMasUsadoSalida `json:"productos"`
}

func (m *manejador) masUsados(w http.ResponseWriter, r *http.Request) {
	l, err := m.svc.MasUsados(r.Context())
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	out := masUsadosSalida{TurnoID: l.TurnoID, Productos: make([]productoMasUsadoSalida, 0, len(l.Productos))}
	for _, p := range l.Productos {
		out.Productos = append(out.Productos, productoMasUsadoSalida{
			Posicion: p.Posicion, ProductoID: p.ProductoID, Nombre: p.Nombre, Tipo: string(p.Tipo),
			CodigoGenerico: p.CodigoGenerico, PLU: p.PLU, Activo: p.Activo,
		})
	}
	servidor.ResponderJSON(w, http.StatusOK, out)
}
