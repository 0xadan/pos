package http

import (
	"bytes"
	"encoding/csv"
	"net/http"

	"pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/contabilidad/servicio"
	"pos/backend/internal/shared/csvseguro"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/reloj"
)

// mermasCSV: GET /api/mermas.csv?desde&hasta (RF-51): ";", BOM UTF-8 y CRLF como las demás planillas.
func (m *manejador) mermasCSV(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	lista, res, err := m.svc.ListarMermas(r.Context(), q.Get("desde"), q.Get("hasta"))
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	filas := [][]string{{"Fecha", "Producto", "Cantidad", "Unidad", "Tipo", "Costo unitario", "Costo", "Costo estimado", "Motivo", "Usuario"}}
	for _, x := range lista {
		c, err := x.Costo()
		if err != nil {
			m.responderFallo(w, r, err)
			return
		}
		tipo, estimado := "Uso del local", "Sí"
		if x.Tipo == dominio.TipoMermaPerdida {
			tipo = "Merma"
		}
		if x.CostoReal {
			estimado = "No"
		}
		filas = append(filas, []string{x.FechaHora.In(reloj.ZonaAR()).Format("2006-01-02 15:04"), csvseguro.Celda(x.Producto),
			dinero.FormatearCantidadCSV(x.Cantidad), servicio.UnidadMerma(x.Pesable), tipo, dinero.FormatearCSV(x.CostoUnitario),
			dinero.FormatearCSV(c), estimado, csvseguro.Celda(x.Motivo), csvseguro.Celda(x.Usuario)})
	}
	buf := bytes.NewBufferString("\ufeff")
	escritor := csv.NewWriter(buf)
	escritor.Comma = ';'
	escritor.UseCRLF = true
	if err := escritor.WriteAll(filas); err != nil {
		m.responderFallo(w, r, err)
		return
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="mermas-`+res.Desde+`-a-`+res.Hasta+`.csv"`)
	if _, err := w.Write(buf.Bytes()); err != nil {
		m.logger.Warn("contabilidad: no se pudo enviar el CSV", "error", err)
	}
}

// imprimirMermas: POST /api/mermas/imprimir?desde&hasta, sin cuerpo → 204.
func (m *manejador) imprimirMermas(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	if err := m.svc.ImprimirMermas(r.Context(), q.Get("desde"), q.Get("hasta")); err != nil {
		m.responderFallo(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
