package http

import (
	"bytes"
	"encoding/csv"
	"net/http"
	"strconv"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/shared/csvseguro"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/servidor"
)

type filaDiaSalida struct {
	Fecha                string `json:"fecha"`
	Tickets              int    `json:"tickets"`
	VentasCentavos       int64  `json:"ventas_centavos"`
	DevolucionesCentavos int64  `json:"devoluciones_centavos"`
	NetoCentavos         int64  `json:"neto_centavos"`
}

type filaMedioSalida struct {
	Medio         string `json:"medio"`
	MontoCentavos int64  `json:"monto_centavos"`
	Cobros        int    `json:"cobros"`
}

type filaProductoSalida struct {
	ProductoID        *int64 `json:"producto_id"`
	Nombre            string `json:"nombre"`
	CantidadMilesimas int64  `json:"cantidad_milesimas"`
	Unidad            string `json:"unidad"`
	MontoCentavos     int64  `json:"monto_centavos"`
}

type filaRubroSalida struct {
	RubroID       *int64 `json:"rubro_id"`
	Nombre        string `json:"nombre"`
	MontoCentavos int64  `json:"monto_centavos"`
}

type respuestaInforme struct {
	Tickets              int                  `json:"tickets"`
	VentasCentavos       int64                `json:"ventas_centavos"`
	DevolucionesCentavos int64                `json:"devoluciones_centavos"`
	NetoCentavos         int64                `json:"neto_centavos"`
	TicketPromedio       int64                `json:"ticket_promedio_centavos"`
	TicketPromedioPesos  int64                `json:"ticket_promedio_pesos"`
	Dias                 []filaDiaSalida      `json:"dias"`
	Medios               []filaMedioSalida    `json:"medios"`
	Productos            []filaProductoSalida `json:"productos"`
	Rubros               []filaRubroSalida    `json:"rubros"`
}

func (m *manejador) informeVentas(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	inf, err := m.svc.InformeVentas(r.Context(), q.Get("desde"), q.Get("hasta"))
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	out := respuestaInforme{
		Tickets:              inf.Tickets,
		VentasCentavos:       int64(inf.VentasCentavos),
		DevolucionesCentavos: int64(inf.DevolucionesCentavos),
		NetoCentavos:         int64(inf.NetoCentavos),
		TicketPromedio:       int64(inf.TicketPromedioCentavos),
		TicketPromedioPesos:  inf.TicketPromedioPesos,
		Dias:                 []filaDiaSalida{},
		Medios:               []filaMedioSalida{},
		Productos:            []filaProductoSalida{},
		Rubros:               []filaRubroSalida{},
	}
	for _, f := range inf.Dias {
		out.Dias = append(out.Dias, filaDiaSalida{f.Fecha, f.Tickets,
			int64(f.VentasCentavos), int64(f.DevolucionesCentavos), int64(f.NetoCentavos)})
	}
	for _, f := range inf.Medios {
		out.Medios = append(out.Medios, filaMedioSalida{string(f.Medio), int64(f.MontoCentavos), f.Cobros})
	}
	for _, f := range inf.Productos {
		out.Productos = append(out.Productos, filaProductoSalida{f.ProductoID, f.Nombre,
			int64(f.CantidadMilesimas), f.Unidad, int64(f.MontoCentavos)})
	}
	for _, f := range inf.Rubros {
		out.Rubros = append(out.Rubros, filaRubroSalida{f.RubroID, f.Nombre, int64(f.MontoCentavos)})
	}
	servidor.ResponderJSON(w, http.StatusOK, out)
}

type horaPicoSalida struct {
	HoraDesde    int   `json:"hora_desde"`
	HoraHasta    int   `json:"hora_hasta"`
	PorcentajePB int64 `json:"porcentaje_pb"`
}

// horaPicoVentas es GET /api/informes/ventas/hora-pico?desde&hasta (RF-64): null sin ventas.
func (m *manejador) horaPicoVentas(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	inf, err := m.svc.InformeVentas(r.Context(), q.Get("desde"), q.Get("hasta"))
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	var out *horaPicoSalida
	if h := inf.HoraPico; h != nil {
		out = &horaPicoSalida{h.HoraDesde, h.HoraHasta, int64(h.PorcentajePB)}
	}
	servidor.ResponderJSON(w, http.StatusOK, out)
}

// filasCSV arma una vista con las mismas filas y orden que el JSON.
func filasCSV(inf dominio.Informe, vista string) [][]string {
	var filas [][]string
	switch vista {
	case "dia":
		filas = append(filas, []string{"Fecha", "Tickets", "Ventas", "Devoluciones", "Neto"})
		for _, f := range inf.Dias {
			filas = append(filas, []string{f.Fecha, strconv.Itoa(f.Tickets), dinero.FormatearCSV(f.VentasCentavos),
				dinero.FormatearCSV(f.DevolucionesCentavos), dinero.FormatearCSV(f.NetoCentavos)})
		}
	case "medio":
		filas = append(filas, []string{"Medio", "Importe"})
		for _, f := range inf.Medios {
			filas = append(filas, []string{dominio.RotuloMedioInforme(f.Medio), dinero.FormatearCSV(f.MontoCentavos)})
		}
	case "producto":
		filas = append(filas, []string{"Producto", "Cantidad", "Unidad", "Importe"})
		for _, f := range inf.Productos {
			filas = append(filas, []string{csvseguro.Celda(f.Nombre), dinero.FormatearCantidadCSV(f.CantidadMilesimas),
				f.Unidad, dinero.FormatearCSV(f.MontoCentavos)})
		}
	case "rubro":
		filas = append(filas, []string{"Rubro", "Importe"})
		for _, f := range inf.Rubros {
			filas = append(filas, []string{csvseguro.Celda(f.Nombre), dinero.FormatearCSV(f.MontoCentavos)})
		}
	}
	return filas
}

// informeVentasCSV descarga una vista del informe: ";" y BOM UTF-8 (RF-64).
func (m *manejador) informeVentasCSV(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	vista, desde, hasta := q.Get("vista"), q.Get("desde"), q.Get("hasta")
	switch vista {
	case "dia", "medio", "producto", "rubro":
	default:
		m.responderFallo(w, r, dominio.DatosInvalidos("Esa vista del informe no existe."))
		return
	}
	inf, err := m.svc.InformeVentas(r.Context(), desde, hasta)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	buf := bytes.NewBufferString("\ufeff")
	escritor := csv.NewWriter(buf)
	escritor.Comma = ';'
	escritor.UseCRLF = true
	if err := escritor.WriteAll(filasCSV(inf, vista)); err != nil {
		m.responderFallo(w, r, err)
		return
	}
	// desde y hasta ya se validaron como fechas.
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="ventas-`+vista+`-`+desde+`-a-`+hasta+`.csv"`)
	if _, err := w.Write(buf.Bytes()); err != nil {
		m.logger.Warn("pos: no se pudo enviar el CSV", "error", err)
	}
}

// imprimirInformeVentas imprime una vista del informe del período (T-DIS-04).
// Cuerpo {"desde","hasta","vista"}; responde {"impreso":true}.
func (m *manejador) imprimirInformeVentas(w http.ResponseWriter, r *http.Request) {
	var e struct {
		Desde string `json:"desde"`
		Hasta string `json:"hasta"`
		Vista string `json:"vista"`
	}
	if err := servidor.LeerJSON(w, r, &e); err != nil {
		m.responderFallo(w, r, dominio.DatosInvalidos("Pedido inválido."))
		return
	}
	if err := m.svc.ImprimirInformeVentas(r.Context(), e.Desde, e.Hasta, e.Vista); err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]bool{"impreso": true})
}
