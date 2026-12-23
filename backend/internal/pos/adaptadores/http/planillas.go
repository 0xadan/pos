package http

import (
	"bytes"
	"context"
	"encoding/csv"
	"net/http"

	"pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/csvseguro"
	"pos/backend/internal/shared/dinero"
)

// responderCSV manda las filas como las demás planillas: ";", BOM UTF-8 y CRLF.
func (m *manejador) responderCSV(w http.ResponseWriter, r *http.Request, nombre string, filas [][]string) {
	buf := bytes.NewBufferString("\ufeff")
	escritor := csv.NewWriter(buf)
	escritor.Comma = ';'
	escritor.UseCRLF = true
	if err := escritor.WriteAll(filas); err != nil {
		m.responderFallo(w, r, err)
		return
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="`+nombre+`"`)
	if _, err := w.Write(buf.Bytes()); err != nil {
		m.logger.Warn("pos: no se pudo enviar el CSV", "error", err)
	}
}

// rentabilidadCSV: GET /api/informes/rentabilidad.csv?desde&hasta, un renglón por producto (RF-22).
func (m *manejador) rentabilidadCSV(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	res, err := m.svc.Rentabilidad(r.Context(), q.Get("desde"), q.Get("hasta"))
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	filas := [][]string{{"Producto", "Cantidad", "Unidad", "Vendido", "Costo", "Comisiones", "Ganancia", "Margen %", "Estimada"}}
	for _, p := range res.Productos {
		estimada := "No"
		if p.GananciaEstimada || p.ComisionEstimada {
			estimada = "Sí"
		}
		filas = append(filas, []string{csvseguro.Celda(p.Nombre), dinero.FormatearCantidadCSV(p.CantidadMilesimas), p.Unidad,
			dinero.FormatearCSV(p.MontoCentavos), dinero.FormatearCSV(p.CostoCentavos), dinero.FormatearCSV(p.ComisionCentavos),
			dinero.FormatearCSV(p.NetaCentavos), servicio.MargenNetoTexto(p.ImportesRentabilidad), estimada})
	}
	m.responderCSV(w, r, "ganancia-"+res.Desde+"-a-"+res.Hasta+".csv", filas)
}

// imprimirPeriodo atiende POST .../imprimir?desde&hasta: sin cuerpo, 204.
func (m *manejador) imprimirPeriodo(imprimir func(ctx context.Context, desde, hasta string) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if err := imprimir(r.Context(), q.Get("desde"), q.Get("hasta")); err != nil {
			m.responderFallo(w, r, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}
