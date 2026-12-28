package dominio

import "time"

// motivosDescarte son los motivos para descartar un ticket en espera (RF-02, RN-21): el código de la
// API y el texto que queda en la venta y en la auditoría.
var motivosDescarte = map[string]string{
	"no_lo_lleva": "No lo lleva",
	"error_carga": "Error de carga",
	"otro":        "Otro",
}

// MotivoDescarte traduce el código de la API al texto que se guarda.
func MotivoDescarte(codigo string) (string, error) {
	if texto, ok := motivosDescarte[codigo]; ok {
		return texto, nil
	}
	return "", DatosInvalidos("Elegí por qué se descarta el ticket.")
}

// Descartar cancela una venta Pausada sin retomarla (RF-02, 7.4). Sus ítems quedan como estaban.
func (v *Venta) Descartar(motivo string, ahora time.Time) error {
	nuevo, err := v.Estado.Aplicar(EvDescartar)
	if err != nil {
		return err
	}
	v.Estado = nuevo
	v.MotivoCancelacion = &motivo
	v.FechaHora = ahora.UTC().Truncate(time.Millisecond)
	return nil
}
