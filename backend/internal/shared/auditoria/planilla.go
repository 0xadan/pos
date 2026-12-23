package auditoria

import (
	"bytes"
	"context"
	"encoding/csv"
	"strconv"

	"pos/backend/internal/shared/csvseguro"
)

// planilla arma el CSV de todas las entradas del filtro, de la más nueva a la más vieja (";", BOM UTF-8 y CRLF).
func (s *Servicio) planilla(ctx context.Context, f FiltroConsulta) ([]byte, error) {
	buf := bytes.NewBufferString("\ufeff")
	escritor := csv.NewWriter(buf)
	escritor.Comma = ';'
	escritor.UseCRLF = true
	if err := escritor.Write([]string{"Fecha", "Acción", "Usuario", "Autorizó", "Dónde", "Sobre", "Número", "Resumen", "Detalle"}); err != nil {
		return nil, err
	}
	for {
		p, err := s.Consultar(ctx, f)
		if err != nil {
			return nil, err
		}
		if err := s.Resumir(ctx, p.Entradas); err != nil {
			return nil, err
		}
		for _, e := range p.Entradas {
			autorizo, numero := "", ""
			if e.Autorizante != nil {
				autorizo = e.Autorizante.Nombre
			}
			if e.EntidadID != nil {
				numero = strconv.FormatInt(*e.EntidadID, 10)
			}
			if err := escritor.Write([]string{e.FechaHora.In(zonaAR).Format("2006-01-02 15:04:05"), e.Accion, csvseguro.Celda(e.Usuario.Nombre),
				csvseguro.Celda(autorizo), csvseguro.Celda(e.Dispositivo.Nombre), e.Entidad, numero, csvseguro.Celda(e.Resumen), csvseguro.Celda(string(e.Detalle))}); err != nil {
				return nil, err
			}
		}
		if p.SiguienteAntesDe == nil {
			break
		}
		f.AntesDe = *p.SiguienteAntesDe
	}
	escritor.Flush()
	return buf.Bytes(), escritor.Error()
}
