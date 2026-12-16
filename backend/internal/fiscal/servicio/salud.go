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

// ContarAlertasCAE cuenta los comprobantes con alerta (sin CAE hace 24 h o más).
func ContarAlertasCAE(cs []PendienteComprobante) int {
	n := 0
	for _, c := range cs {
		if c.Alerta {
			n++
		}
	}
	return n
}
