package servicio

import (
	"context"
	"errors"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

// Estados de lo que muestra el visor del cliente (RF-52).
const (
	VisorVacio         = "vacio"
	VisorEnCurso       = "en_curso"
	VisorEsperandoPago = "esperando_pago"

	avisoTicketVisor = "ticket_visor"
	avisoVentaVisor  = "venta_visor"
)

// VisorItem es una línea del ticket tal como la ve el cliente: sin ids, costos ni marcas internas.
type VisorItem struct {
	Descripcion            string           `json:"descripcion"`
	CantidadMilesimas      dinero.Milesimas `json:"cantidad_milesimas"`
	PrecioUnitarioCentavos dinero.Centavos  `json:"precio_unitario_centavos"`
	ImporteCentavos        dinero.Centavos  `json:"importe_centavos"`
}

// VisorTicket es el mensaje WS ticket_visor y la respuesta de GET /api/visor/ticket (RF-52).
// Solo lectura y sin datos del cliente ni del operador; de la cuenta de cobro, solo el alias de una transferencia.
type VisorTicket struct {
	Estado        string          `json:"estado"`
	Items         []VisorItem     `json:"items"`
	TotalCentavos dinero.Centavos `json:"total_centavos"`
	// DescuentoCentavos (≤ 0) y RecargoCentavos (≥ 0) suman las líneas AJUSTE activas (descuentos,
	// ofertas, recargos y el recargo de cuotas), sin su descripción interna, para que el visor muestre
	// «Descuento −$500» arriba del total: Σ items.importe + descuento + recargo = total.
	DescuentoCentavos dinero.Centavos `json:"descuento_centavos"`
	RecargoCentavos   dinero.Centavos `json:"recargo_centavos"`
	// CobroQR es el cobro integrado abierto: «Escaneá el QR de la caja», «Transferí … a …» o «Pasá la tarjeta».
	CobroQR *VisorQR `json:"cobro_qr"`
}

// ConVisor activa el visor del cliente: av recibe los avisos y activo dice si el flag
// visor_cliente_enabled está encendido (se lee en cada uso, así que el cambio rige sin reiniciar).
func (s *Servicio) ConVisor(av AvisadorQR, activo func() bool) *Servicio {
	s.avisadorVisor, s.visorActivo = av, activo
	return s
}

// VisorActivo dice si el visor del cliente está encendido (RNF-10).
func (s *Servicio) VisorActivo() bool { return s.visorActivo != nil && s.visorActivo() }

// VistaVisor arma lo que ve el cliente del ticket de este dispositivo (RF-52). Sin turno o
// sin ticket devuelve el estado vacío, no un error.
func (s *Servicio) VistaVisor(ctx context.Context) (VisorTicket, error) {
	vacio := VisorTicket{Estado: VisorVacio, Items: []VisorItem{}}
	v, err := s.TicketEnCurso(ctx)
	if err != nil {
		if _, ok := errors.AsType[*dominio.Error](err); ok {
			return vacio, nil
		}
		return vacio, err
	}
	if v == nil {
		return vacio, nil
	}
	out := VisorTicket{Estado: VisorEnCurso, Items: make([]VisorItem, 0, len(v.Items)), TotalCentavos: v.TotalFinalCentavos}
	if v.Estado == dominio.VentaEsperandoPago {
		out.Estado = VisorEsperandoPago
	}
	// Las líneas suprimidas (cantidad 0) no se muestran; las AJUSTE van sumadas, sin descripción
	// (pueden traer texto del cajero). SENA y ENVASE quedan como filas con su descripción.
	for _, it := range v.Items {
		if it.CantidadMilesimas <= 0 {
			continue
		}
		if it.Tipo == dominio.ItemAjuste {
			// RecalcularTotales ya sumó estas líneas con control de desborde.
			if it.ImporteCentavos < 0 {
				out.DescuentoCentavos += it.ImporteCentavos
			} else {
				out.RecargoCentavos += it.ImporteCentavos
			}
			continue
		}
		out.Items = append(out.Items, VisorItem{it.Descripcion, it.CantidadMilesimas, it.PrecioUnitarioCentavos, it.ImporteCentavos})
	}
	i, err := s.intentoActual(ctx)
	if err != nil {
		return vacio, err
	}
	if i != nil {
		q := s.cobroParaVisor(ctx, *i)
		out.CobroQR = &q
	}
	return out, nil
}

// cobroParaVisor es lo que ve el cliente del cobro abierto: el alias solo con el visor prendido y mientras se espera la
// transferencia, y nunca el nombre de la cuenta. Si el alias no se puede leer, el aviso sale igual, sin él.
func (s *Servicio) cobroParaVisor(ctx context.Context, i IntentoQR) VisorQR {
	q := s.vistaQR(i)
	out := VisorQR{VentaID: q.VentaID, Medio: q.Medio, MontoCentavos: q.MontoCentavos, Estado: q.Estado, VenceEn: q.VenceEn}
	if intentoAbierto(i) && (q.CancelacionPendiente || q.RevisarPago) {
		out.Estado = intentoCancelado // se está cancelando o ya entró un pago a revisar: el cliente no tiene que pagar
	}
	if !s.VisorActivo() || !esTransferencia(i) || !intentoAbierto(i) || out.Estado == intentoCancelado {
		return out
	}
	_ = s.base.EnLectura(ctx, func(e db.Ejecutor) (err error) {
		out.Destino, err = s.qr.DestinoTransferencia(ctx, e, i.CuentaCobroID)
		return err
	})
	return out
}

// publicarCobroVisor manda el cobro al visor. Uno pasado a mano sigue abierto por detrás, pero ya no es del ticket en
// pantalla: no se manda, para que el cliente siguiente no vea el monto del anterior.
func (s *Servicio) publicarCobroVisor(i IntentoQR) {
	if respuestaDe(i).PasadoManual || s.ventaDeUnCelular(i.VentaID) {
		return // el visor es de la caja (RF-52)
	}
	s.muVisor.Lock()
	defer s.muVisor.Unlock()
	ctx := context.Background()
	if s.VisorActivo() && intentoAbierto(i) {
		// El aviso pudo salir con una copia vieja: si ya se cobró o se canceló, no se repone.
		var cur IntentoQR
		err := s.base.EnLectura(ctx, func(e db.Ejecutor) (err error) {
			cur, _, err = s.qr.LeerIntento(ctx, e, i.ID)
			return err
		})
		if err != nil || !intentoAbierto(cur) {
			return
		}
	}
	_ = s.avisadorQR.Publicar(avisoCobroVisor, s.cobroParaVisor(ctx, i))
}

// AvisarVisor manda el ticket actual al visor por WebSocket. No hace nada con el flag apagado y
// nunca falla la operación de caja que lo llama: si la vista no se puede armar, no avisa.
func (s *Servicio) AvisarVisor(ctx context.Context) {
	if !s.VisorActivo() || s.avisadorVisor == nil || desdeCelular(ctx) {
		return
	}
	s.muVisor.Lock()
	defer s.muVisor.Unlock()
	v, err := s.VistaVisor(ctx)
	if err != nil {
		return
	}
	_ = s.avisadorVisor.Publicar(avisoTicketVisor, v)
}

// VisorVenta es el mensaje WS venta_visor: una venta cobrada con algo de efectivo (RF-52). Sin ids ni datos del cliente.
type VisorVenta struct {
	PagadoCentavos dinero.Centavos `json:"pagado_centavos"` // lo cobrado, sin lo que quedó fiado
	VueltoCentavos dinero.Centavos `json:"vuelto_centavos"`
}

// avisarVentaVisor le muestra al cliente «¡Gracias!» y su vuelto cuando pagó algo en efectivo. Como AvisarVisor, nunca
// falla el cobro: la venta ya está guardada.
func (s *Servicio) avisarVentaVisor(r ResultadoCobro) {
	if !s.VisorActivo() || s.avisadorVisor == nil {
		return
	}
	v, efectivo := VisorVenta{VueltoCentavos: r.VueltoCentavos}, false
	for _, p := range r.Pagos {
		efectivo = efectivo || p.Medio == dominio.MedioEfectivo
		if p.Medio != dominio.MedioFiado {
			v.PagadoCentavos += p.MontoCentavos
		}
	}
	if !efectivo {
		return
	}
	s.muVisor.Lock()
	defer s.muVisor.Unlock()
	_ = s.avisadorVisor.Publicar(avisoVentaVisor, v)
}

// avisarVisorVacio avisa que el ticket ya no está en pantalla (la venta se confirmó sola, por ejemplo
// al llegar el pago QR). Respeta el flag.
func (s *Servicio) avisarVisorVacio() {
	if !s.VisorActivo() || s.avisadorVisor == nil {
		return
	}
	s.muVisor.Lock()
	defer s.muVisor.Unlock()
	_ = s.avisadorVisor.Publicar(avisoTicketVisor, VisorTicket{Estado: VisorVacio, Items: []VisorItem{}})
}
