package http

import (
	"context"
	"net/http"
	"strconv"

	"pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/contabilidad/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/servidor"
)

// «Esperar transferencia» en el cobro de cuenta (T-NUE-45).

type candidataSalida struct {
	ID            int64  `json:"id"`
	MontoCentavos int64  `json:"monto_centavos"`
	Creado        string `json:"creado"`
	E2EFin        string `json:"e2e_fin"`
}

type esperaSalida struct {
	ID            int64             `json:"id"`
	Estado        string            `json:"estado"`
	CuentaCobroID int64             `json:"cuenta_cobro_id"`
	MontoCentavos int64             `json:"monto_centavos"`
	Desde         string            `json:"desde"`
	VenceEn       string            `json:"vence_en"`
	Buscando      bool              `json:"buscando"`
	Aviso         string            `json:"aviso,omitempty"`
	PagoID        *int64            `json:"pago_id,omitempty"`
	Candidatas    []candidataSalida `json:"candidatas"`
}

func salidaEspera(v servicio.VistaEspera) esperaSalida {
	o := esperaSalida{ID: v.ID, Estado: v.Estado, CuentaCobroID: v.CuentaCobroID, MontoCentavos: int64(v.MontoCentavos),
		Desde: db.Fecha(v.Desde), VenceEn: db.Fecha(v.VenceEn), Buscando: v.Buscando, Aviso: v.Aviso, PagoID: v.PagoID,
		Candidatas: []candidataSalida{}}
	for _, c := range v.Candidatas {
		o.Candidatas = append(o.Candidatas, candidataSalida{ID: c.ID, MontoCentavos: int64(c.MontoCentavos), Creado: db.Fecha(c.Creado), E2EFin: c.E2EFin})
	}
	return o
}

// esperaCuentaSalida es una espera sin confirmar en la caja y en la vista previa del Cierre Z.
type esperaCuentaSalida struct {
	EsperaID      int64  `json:"espera_id"`
	ClienteID     int64  `json:"cliente_id"`
	ClienteNombre string `json:"cliente_nombre"`
	MontoCentavos int64  `json:"monto_centavos"`
	Llego         bool   `json:"llego"`
}

func salidaEsperasCuenta(l []dominio.EsperaDeCuenta) []esperaCuentaSalida {
	out := make([]esperaCuentaSalida, 0, len(l))
	for _, e := range l {
		out = append(out, esperaCuentaSalida{EsperaID: e.EsperaID, ClienteID: e.ClienteID, ClienteNombre: e.ClienteNombre,
			MontoCentavos: int64(e.MontoCentavos), Llego: e.Llego})
	}
	return out
}

// listarEsperas es GET /api/clientes/transferencias.
func (m *manejador) listarEsperas(w http.ResponseWriter, r *http.Request) {
	l, err := m.svc.EsperasCuenta(r.Context())
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{"esperas": salidaEsperasCuenta(l)})
}

func (m *manejador) iniciarEspera(w http.ResponseWriter, r *http.Request) {
	id, err := parsearIDCliente(r)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	var e cobroCCEntrada
	if err := servidor.LeerJSON(w, r, &e); err != nil || e.MontoCentavos == nil {
		m.responderFallo(w, r, dominio.DatosInvalidos("Los datos del cobro no son válidos."))
		return
	}
	var rec *dominio.ReceptorCC
	if e.Receptor != nil {
		rec = &dominio.ReceptorCC{DocTipo: e.Receptor.DocTipo, DocNro: e.Receptor.DocNro, CondicionIVA: e.Receptor.CondicionIVA}
	}
	v, repetida, err := m.svc.IniciarEsperaCC(r.Context(), id, dominio.PedidoCobroCC{
		MontoCentavos: dinero.Centavos(*e.MontoCentavos), CuentaCobroID: e.CuentaCobroID, Nota: e.Nota, Receptor: rec,
		AFavor: e.AFavor, Imprimir: e.Imprimir, ClaveSolicitud: e.ClaveSolicitud,
	})
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	estado := http.StatusCreated
	if repetida {
		estado = http.StatusOK
	}
	servidor.ResponderJSON(w, estado, map[string]any{"espera": salidaEspera(v)})
}

func (m *manejador) verEspera(w http.ResponseWriter, r *http.Request) {
	id, err := parsearIDCliente(r)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	v, hay, err := m.svc.EsperaDelCliente(r.Context(), id)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	var out *esperaSalida
	if hay {
		s := salidaEspera(v)
		out = &s
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{"espera": out})
}

func parsearEspera(r *http.Request) (cliente, espera int64, err error) {
	if cliente, err = parsearIDCliente(r); err != nil {
		return 0, 0, err
	}
	espera, err = strconv.ParseInt(r.PathValue("eid"), 10, 64)
	if err != nil || espera <= 0 {
		return 0, 0, dominio.ErrEsperaNoExiste
	}
	return cliente, espera, nil
}

func (m *manejador) confirmarEspera(w http.ResponseWriter, r *http.Request) {
	cliente, espera, err := parsearEspera(r)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	var e struct {
		PagoMPID             int64            `json:"pago_mp_id"`
		TransferenciasVistas []string         `json:"transferencias_vistas"`
		PIN                  registro.Secreto `json:"pin"`
	}
	if err := servidor.LeerJSON(w, r, &e); err != nil || e.PagoMPID <= 0 {
		m.responderFallo(w, r, dominio.DatosInvalidos("Elegí una transferencia."))
		return
	}
	res, err := m.svc.ConfirmarEsperaCC(r.Context(), cliente, espera,
		dominio.PedidoConfirmarEspera{PagoMP: e.PagoMPID, TransferenciasVistas: e.TransferenciasVistas, PIN: e.PIN})
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	estado := http.StatusCreated
	if res.Repetido {
		estado = http.StatusOK
	}
	out := salidaCobroCC(res)
	sinDatosPersonales(r, &out.Cliente)
	servidor.ResponderJSON(w, estado, out)
}

func (m *manejador) cancelarEspera(w http.ResponseWriter, r *http.Request) {
	m.accionEspera(w, r, m.svc.CancelarEsperaCC)
}

func (m *manejador) revisarEspera(w http.ResponseWriter, r *http.Request) {
	m.accionEspera(w, r, m.svc.RevisarEsperaCC)
}

func (m *manejador) accionEspera(w http.ResponseWriter, r *http.Request,
	accion func(context.Context, int64, int64) (servicio.VistaEspera, error)) {
	cliente, espera, err := parsearEspera(r)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	v, err := accion(r.Context(), cliente, espera)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{"espera": salidaEspera(v)})
}
