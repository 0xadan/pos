package servicio

import "pos/backend/internal/fiscal/dominio"

// CertificadosActivos deja solo los CUIT activos con certificado cargado (RF-75).
func CertificadosActivos(cuits []dominio.CuitFiscal) []dominio.CuitFiscal {
	out := []dominio.CuitFiscal{}
	for _, c := range cuits {
		if c.Activo && !c.CertVence.IsZero() {
			out = append(out, c)
		}
	}
	return out
}

// ContarAlertasCAE cuenta los comprobantes con alerta, rechazados incluidos (el diagnóstico de la pantalla).
func ContarAlertasCAE(cs []PendienteComprobante) int {
	n := 0
	for _, c := range cs {
		if c.Alerta {
			n++
		}
	}
	return n
}

// ContarTrabadasCAE cuenta los comprobantes sin CAE que esperan al Dueño: detenidos, con la serie trabada, vencidos o
// con más de 24 h (RN-19). Los rechazados no entran: tienen su propio aviso.
func ContarTrabadasCAE(cs []PendienteComprobante) int {
	n := 0
	for _, c := range cs {
		if c.Alerta && c.Motivo != "RECHAZADO" {
			n++
		}
	}
	return n
}
