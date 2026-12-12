package dominio

// Decision es lo que hay que hacer con un comprobante tras consultar a ARCA (RN-10).
type Decision int

const (
	Adoptar     Decision = iota + 1 // ARCA ya lo tiene igual: se adopta su CAE
	Reenviar                        // ARCA no lo tiene y el siguiente es este número: se reenvía el mismo
	Incierto                        // no se puede saber: no se reenvía ni se libera el número
	Conflicto                       // ARCA tiene ese número con otro contenido: no se adopta
	RechazoReal                     // rechazo firme: se libera el número
)

// Errores de incidente de emisión: código fijo, mensaje sin texto de ARCA.
var (
	ErrSerieOcupada = &Error{"SERIE_OCUPADA", "Esa numeración ya tiene una factura en curso."}
	ErrConflictoCAE = &Error{"CONFLICTO_CAE", "ARCA tiene esa factura con otros datos. Hay que revisarla."}
	ErrPVCambiado   = &Error{"PV_CAMBIADO", "El punto de venta cambió. Hay que revisar la factura."}
)

// MismoContenido dice si lo que tiene ARCA es este comprobante: tipo, monto, documento y fecha (Buenos Aires).
func MismoContenido(c Comprobante, a ComprobanteARCA) bool {
	if !(a.CbteTipo == c.TipoCbte && a.ImpTotalCentavos == c.MontoCentavos &&
		a.DocTipo == c.DocTipo && a.DocNro == c.DocNro && a.CbteFch == FechaCbte(c.FechaCbte)) {
		return false
	}
	// Nota de Crédito: si ARCA devuelve el asociado, tiene que ser el mismo (el CUIT se compara solo si viene informado).
	if c.TipoCbte == cbteNotaCreditoC && c.Asociado != nil && len(a.Asociados) > 0 {
		for _, x := range a.Asociados {
			if x.Tipo == c.Asociado.Tipo && x.PtoVta == c.Asociado.PtoVta && x.Nro == c.Asociado.Nro && (x.Cuit == "" || x.Cuit == c.Asociado.Cuit) {
				return true
			}
		}
		return false
	}
	return true
}

// DecidirTrasConsulta resuelve un comprobante con número guardado y respuesta perdida.
func DecidirTrasConsulta(c Comprobante, a ComprobanteARCA, existe bool, ultimo int64) Decision {
	if existe {
		if MismoContenido(c, a) {
			return Adoptar
		}
		return Conflicto
	}
	if ultimo == c.Numero-1 {
		return Reenviar
	}
	return Incierto
}

// DecidirTrasRechazo resuelve un rechazo: sin envío previo es firme; con envío previo
// se consulta antes de liberar el número (v2.1 punto 3). Hay envío previo si Intentos>0 o si el
// número ya estaba guardado al entrar a Emitir (el proceso pudo caer durante SolicitarCAE).
func DecidirTrasRechazo(c Comprobante, numeroPrevio bool, a ComprobanteARCA, existe bool, ultimo int64) Decision {
	if c.Intentos == 0 && !numeroPrevio {
		return RechazoReal
	}
	if existe {
		if MismoContenido(c, a) {
			return Adoptar
		}
		return Conflicto
	}
	if ultimo == c.Numero-1 {
		return RechazoReal
	}
	return Incierto
}

// ErrComprobanteNoExiste: el id pedido no está en la base.
var ErrComprobanteNoExiste = &Error{"no_existe", "Ese comprobante no existe."}
