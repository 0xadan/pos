package http

import (
	"bytes"
	"encoding/csv"
	"net/http"
	"pos/backend/internal/shared/reloj"
	"strconv"
	"time"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/shared/csvseguro"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/servidor"
)

// Informe de control (RF-76, T-PC4-05). Fechas en hora de Buenos Aires.
var zonaControl = reloj.ZonaAR()

type eventoControlSalida struct {
	ID            int64  `json:"id"`
	FechaHora     string `json:"fecha_hora"`
	Tipo          string `json:"tipo"`
	Usuario       string `json:"usuario"`
	Autorizante   string `json:"autorizante"`
	Motivo        string `json:"motivo"`
	Detalle       string `json:"detalle"`
	VentaID       *int64 `json:"venta_id"`
	MontoCentavos int64  `json:"monto_centavos"`
}

type usuarioControlSalida struct {
	Usuario            string `json:"usuario"`
	Cajones            int    `json:"cajones"`
	Anulaciones        int    `json:"anulaciones"`
	Descuentos         int    `json:"descuentos"`
	AnuladoCentavos    int64  `json:"anulado_centavos"`
	DescontadoCentavos int64  `json:"descontado_centavos"`
	Cancelados         int    `json:"cancelados"`
	CanceladoCentavos  int64  `json:"cancelado_centavos"`
}

type respuestaControl struct {
	Cajones            int                    `json:"cajones"`
	Anulaciones        int                    `json:"anulaciones"`
	Descuentos         int                    `json:"descuentos"`
	AnuladoCentavos    int64                  `json:"anulado_centavos"`
	DescontadoCentavos int64                  `json:"descontado_centavos"`
	Cancelados         int                    `json:"cancelados"`
	CanceladoCentavos  int64                  `json:"cancelado_centavos"`
	Usuarios           []usuarioControlSalida `json:"usuarios"`
	Eventos            []eventoControlSalida  `json:"eventos"`
}

func (m *manejador) informeControl(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	inf, err := m.svc.InformeControl(r.Context(), q.Get("desde"), q.Get("hasta"))
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	out := respuestaControl{
		Cajones: inf.Cajones, Anulaciones: inf.Anulaciones, Descuentos: inf.Descuentos,
		AnuladoCentavos: int64(inf.AnuladoCentavos), DescontadoCentavos: int64(inf.DescontadoCentavos),
		Cancelados: inf.Cancelados, CanceladoCentavos: int64(inf.CanceladoCentavos),
		Usuarios: []usuarioControlSalida{}, Eventos: []eventoControlSalida{},
	}
	for _, u := range inf.Usuarios {
		out.Usuarios = append(out.Usuarios, usuarioControlSalida{u.Usuario, u.Cajones, u.Anulaciones,
			u.Descuentos, int64(u.AnuladoCentavos), int64(u.DescontadoCentavos), u.Cancelados, int64(u.CanceladoCentavos)})
	}
	for _, e := range inf.Eventos {
		out.Eventos = append(out.Eventos, eventoControlSalida{e.ID, e.FechaHora.In(zonaControl).Format(time.RFC3339),
			e.Tipo, e.Usuario, e.Autorizante, e.Motivo, e.Detalle, e.VentaID, int64(e.MontoCentavos)})
	}
	servidor.ResponderJSON(w, http.StatusOK, out)
}

// informeControlCSV descarga los eventos: ";", BOM UTF-8 y CRLF (como el informe de ventas).
func (m *manejador) informeControlCSV(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	desde, hasta := q.Get("desde"), q.Get("hasta")
	inf, err := m.svc.InformeControl(r.Context(), desde, hasta)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	filas := [][]string{{"Fecha", "Tipo", "Usuario", "Autorizante", "Motivo", "Detalle", "Venta", "Importe"}}
	for _, e := range inf.Eventos {
		venta := ""
		if e.VentaID != nil {
			venta = strconv.FormatInt(*e.VentaID, 10)
		}
		filas = append(filas, []string{e.FechaHora.In(zonaControl).Format("2006-01-02 15:04:05"),
			dominio.RotuloControl(e.Tipo), csvseguro.Celda(e.Usuario), csvseguro.Celda(e.Autorizante),
			csvseguro.Celda(e.Motivo), csvseguro.Celda(e.Detalle), venta, dinero.FormatearCSV(e.MontoCentavos)})
	}
	buf := bytes.NewBufferString("\ufeff")
	escritor := csv.NewWriter(buf)
	escritor.Comma = ';'
	escritor.UseCRLF = true
	if err := escritor.WriteAll(filas); err != nil {
		m.responderFallo(w, r, err)
		return
	}
	// desde y hasta ya se validaron como fechas.
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="control-`+desde+`-a-`+hasta+`.csv"`)
	if _, err := w.Write(buf.Bytes()); err != nil {
		m.logger.Warn("pos: no se pudo enviar el CSV", "error", err)
	}
}
