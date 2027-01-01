package servicio

import (
	"context"
	"sync"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/operador"
)

// renglonQuitado es lo necesario para deshacer el último Supr (o la última línea quitada entera) de un dispositivo.
type renglonQuitado struct {
	ventaID, itemID int64
	huella          string              // del ticket tal como quedó
	antes           []dominio.ItemVenta // las líneas que cambiaron, como estaban
	sueltos         datosTicket         // lo que se soltó si el ticket quedó vacío
}

// datosTicket es lo que acompaña a los renglones y se suelta cuando el ticket queda vacío.
type datosTicket struct {
	facturar  bool
	clienteID *int64
	nota      *string
	sena      *string
	receptor  *ReceptorPedido // el documento que quedó de un cobro cancelado
}

// guardarDatosTicket deja en el ticket EnCurso la marca de factura, el cliente, la nota, la seña y el receptor de d.
func (s *Servicio) guardarDatosTicket(ctx context.Context, tx db.Ejecutor, v *dominio.Venta, d datosTicket) error {
	if err := v.MarcarFactura(d.facturar); err != nil {
		return err
	}
	if err := v.AsignarCliente(d.clienteID); err != nil {
		return err
	}
	v.Nota, v.Sena = d.nota, d.sena
	if err := s.repo.ActualizarFacturaVenta(ctx, tx, v.ID, d.facturar); err != nil {
		return err
	}
	if err := s.repo.ActualizarClienteVenta(ctx, tx, v.ID, d.clienteID); err != nil {
		return err
	}
	if err := s.repo.ActualizarNotaVenta(ctx, tx, v.ID, d.nota); err != nil {
		return err
	}
	if err := s.repo.ActualizarSenaVenta(ctx, tx, v.ID, d.sena); err != nil {
		return err
	}
	return s.repo.GuardarReceptorVenta(ctx, tx, v.ID, true, d.receptor, nil)
}

// quitados guarda el último renglón quitado por dispositivo. Vive en memoria: es solo el «Deshacer» del
// aviso, que no sobrevive a un reinicio. La huella se comprueba contra la base, así que nada viejo se aplica.
type quitados struct {
	mu  sync.Mutex
	por map[int64]renglonQuitado
}

func (q *quitados) guardar(dispositivoID int64, r renglonQuitado) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.por == nil {
		q.por = map[int64]renglonQuitado{}
	}
	q.por[dispositivoID] = r
}

func (q *quitados) leer(dispositivoID int64) renglonQuitado {
	q.mu.Lock()
	defer q.mu.Unlock()
	return q.por[dispositivoID]
}

func (q *quitados) olvidar(dispositivoID int64) {
	q.mu.Lock()
	defer q.mu.Unlock()
	delete(q.por, dispositivoID)
}

// RestaurarItem deshace el último renglón quitado mientras el ticket siga igual que como quedó (RF-02):
// si se cargó otra cosa o hay un cobro abierto, no. Se audita sin PIN (RN-21).
func (s *Servicio) RestaurarItem(ctx context.Context, ventaID, itemID int64) (dominio.Venta, error) {
	disp, err := dispositivoDe(ctx)
	if err != nil {
		return dominio.Venta{}, err
	}
	var salida dominio.Venta
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		if _, err := s.turno.ExigirTurnoAbierto(ctx, tx); err != nil {
			return err
		}
		v, err := s.ticketEditable(ctx, tx, disp.ID)
		if err != nil {
			return err
		}
		q := s.quitados.leer(disp.ID)
		if v == nil || v.ID != ventaID || q.ventaID != ventaID || q.itemID != itemID || q.huella != v.Huella() {
			return dominio.ErrSinDeshacer
		}
		if err := v.RestaurarItems(itemID, q.antes); err != nil {
			return err
		}
		for _, it := range q.antes {
			if err := s.repo.ActualizarCantidadItem(ctx, tx, it); err != nil {
				return err
			}
		}
		ofertas, err := s.ofertasDelTicket(ctx, tx, v)
		if err != nil {
			return err
		}
		if err := s.repo.ActualizarTotalesVenta(ctx, tx, *v); err != nil {
			return err
		}
		if err := s.aplicarOfertas(ctx, tx, v, ofertas); err != nil {
			return err
		}
		usuarioID, err := s.repo.DuenoConPIN(ctx, tx)
		if err != nil {
			return err
		}
		detalle := detalleItemRestaurado{VentaID: v.ID}
		for _, it := range q.antes {
			if it.ID == itemID {
				detalle.ProductoID, detalle.Descripcion, detalle.CantidadMilesimas = it.ProductoID, it.Descripcion, it.CantidadMilesimas
			}
		}
		entID := itemID
		if _, err := s.aud.Registrar(ctx, tx, auditoria.Entrada{
			UsuarioID:     operador.ID(ctx, usuarioID),
			DispositivoID: disp.ID,
			Accion:        AccionItemRestaurado,
			Entidad:       entidadItemVenta,
			EntidadID:     &entID,
			Detalle:       detalle,
		}); err != nil {
			return err
		}
		activos := make([]dominio.ItemVenta, 0, len(v.Items))
		for _, it := range v.Items {
			if it.CantidadMilesimas > 0 || it.EnPausa {
				activos = append(activos, it)
			}
		}
		v.Items = activos
		if q.sueltos != (datosTicket{}) {
			// Vuelve lo que se soltó; lo que ya se le puso al ticket vacío queda.
			d := q.sueltos
			d.facturar = d.facturar || v.FacturarManual
			if v.ClienteID != nil {
				if d.clienteID == nil || *d.clienteID != *v.ClienteID {
					d.receptor = nil // el documento era del cliente anterior
				}
				d.clienteID = v.ClienteID
			}
			if v.Nota != nil {
				d.nota = v.Nota
			}
			if v.Sena != nil {
				d.sena = v.Sena
			}
			if err := s.guardarDatosTicket(ctx, tx, v, d); err != nil {
				return err
			}
		}
		if err := s.hidratarCliente(ctx, tx, v); err != nil {
			return err
		}
		salida = *v
		return nil
	})
	if err != nil {
		return dominio.Venta{}, err
	}
	s.quitados.olvidar(disp.ID)
	return salida, nil
}
