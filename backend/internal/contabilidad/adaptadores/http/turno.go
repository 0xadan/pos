package http

import (
	"net/http"

	"pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/registro"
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
	// RF-91: las notas pendientes viajan con la apertura para el aviso que no bloquea. Si no se pueden
	// leer, el turno ya está abierto: se abre igual, sin aviso, y se anota en el registro.
	notas, err := m.svc.ListarNotas(r.Context(), dominio.NotasPendientes)
	if err != nil {
		m.logger.Error("contabilidad: notas pendientes al abrir el turno", "error", err)
		notas = nil
	}
	servidor.ResponderJSON(w, http.StatusCreated, struct {
		respuestaTurno
		NotasPendientes []notaSalida `json:"notas_pendientes"`
	}{salidaTurno(&t), salidaNotas(notas)})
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

// efectivoEnCajon es «Efectivo en el cajón ahora»: solo con el PIN del Dueño o el Dueño verificado.
func (m *manejador) efectivoEnCajon(w http.ResponseWriter, r *http.Request) {
	var e struct {
		PIN string `json:"pin"`
	}
	if err := servidor.LeerJSON(w, r, &e); err != nil {
		m.responderFallo(w, r, errCuerpoMovimiento)
		return
	}
	esp, err := m.svc.VerEfectivoEnCajon(r.Context(), registro.Secreto(e.PIN))
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, struct {
		TurnoID                  int64 `json:"turno_id"`
		EsperadoEfectivoCentavos int64 `json:"esperado_efectivo_centavos"`
	}{esp.TurnoID, int64(esp.EsperadoEfectivoCentavos)})
}

type efectivoEsperadoSalida struct {
	TurnoID                      int64 `json:"turno_id"`
	FondoFijoCentavos            int64 `json:"fondo_fijo_centavos"`
	PagosEfectivoVentasCentavos  int64 `json:"pagos_efectivo_ventas_centavos"`
	CobrosCCEfectivoCentavos     int64 `json:"cobros_cc_efectivo_centavos"`
	DevolucionesEfectivoCentavos int64 `json:"devoluciones_efectivo_centavos"`
	EsperadoEfectivoCentavos     int64 `json:"esperado_efectivo_centavos"`
}

func (m *manejador) efectivoEsperado(w http.ResponseWriter, r *http.Request) {
	esp, err := m.svc.EfectivoEsperadoTurnoAbierto(r.Context())
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, efectivoEsperadoSalida{
		TurnoID:                      esp.TurnoID,
		FondoFijoCentavos:            int64(esp.FondoFijoCentavos),
		PagosEfectivoVentasCentavos:  int64(esp.PagosEfectivoVentasCentavos),
		CobrosCCEfectivoCentavos:     int64(esp.CobrosCCEfectivoCentavos),
		DevolucionesEfectivoCentavos: int64(esp.DevolucionesEfectivoCentavos),
		EsperadoEfectivoCentavos:     int64(esp.EsperadoEfectivoCentavos),
	})
}
