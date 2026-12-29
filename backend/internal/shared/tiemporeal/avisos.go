package tiemporeal

import "slices"

// Qué aviso recibe quién (T-AND1-01). La caja y el visor reciben todo. Un celular, solo lo listado en avisosCelular, con
// el rol que tenga quien lo opera al momento del aviso: un tipo sin decidir sale solo a la caja.

// tipoCelular es dispositivo.tipo de un celular.
const tipoCelular = "PWA"

// AvisosSoloCaja son los avisos publicados que van solo a la caja (y al visor). Todo aviso nuevo va acá o en
// avisosCelular: lo controla el generador de documentación (make lint). El filtro no lo consulta.
var AvisosSoloCaja = map[string]bool{
	"cobro_cc_cambio":         true,
	"cobro_point_cuotas":      true,
	"cobro_qr":                true,
	"cobro_qr_pagado":         true,
	"cobro_qr_sin_venta":      true,
	"cobro_visor":             true,
	"cobros_recibidos_estado": true,
	"cobros_recibidos_nuevos": true,
	"configuracion_cambiada":  true,
	"dispositivos_cambio":     true,
	"esperas_cuenta_cambio":   true,
	"impresora":               true,
	"ticket_visor":            true,
	"venta_visor":             true,
}

// avisosCelular son los avisos publicados que recibe un celular, con los roles que los ven. Todavía ninguno: el saludo
// lo manda /ws directo.
var avisosCelular = map[string][]string{}

// Conexion describe una conexión de WebSocket.
type Conexion struct {
	Dispositivo int64
	Tipo        string // dispositivo.tipo
	// Rol dice quién opera el celular ahora ("" o nil: nadie). Solo se mira en los celulares, en cada aviso, con el
	// difusor tomado: tiene que ser rápido y no llamarlo.
	Rol func() string
}

// recibe dice si a la conexión le corresponde el aviso.
func (c *conexion) recibe(aviso string) bool {
	if c.tipo != tipoCelular {
		return true
	}
	roles := avisosCelular[aviso]
	return len(roles) > 0 && c.rol != nil && slices.Contains(roles, c.rol())
}
