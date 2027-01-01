package servicio

import (
	"context"
	"errors"
	"maps"
	"pos/backend/internal/shared/operador"
	"strings"
	"unicode/utf8"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/registro"
)

const entidadDevolucion = "devolucion"

// DevolverVentaPedido es la entrada para registrar una devolución parcial o total de una venta (RF-33).
type DevolverVentaPedido struct {
	VentaID int64
	Motivo  string
	Total   bool
	Items   []dominio.ItemDevolucionSolicitado
	Tramos  []dominio.TramoDevolucion
	PIN     registro.Secreto
	// ClaveSolicitud identifica el envío (ADR 0084): repetirla devuelve la primera devolución. nil = sin protección.
	ClaveSolicitud *string
}

// AvisoFacturacionConError acompaña a una devolución que sale sin nota de crédito porque la factura de la venta quedó con
// error (RF-38, E1).
const AvisoFacturacionConError = "La factura de esta venta quedó con error: la devolución sale sin nota de crédito. Avisá al Dueño."

// DevolverSenaEnvasePedido es la entrada para devolver una seña o envase sin ticket (RF-35, ADR 0020).
type DevolverSenaEnvasePedido struct {
	Tipo          dominio.TipoItem
	MontoCentavos dinero.Centavos
	Motivo        string
	PIN           registro.Secreto
	// ClaveSolicitud: igual que en DevolverVentaPedido.
	ClaveSolicitud *string
}

// ResultadoDevolucion devuelve la devolución registrada, la venta actualizada (nil si sin ticket)
// y si corresponde abrir el cajón.
type ResultadoDevolucion struct {
	Devolucion Devolucion
	Venta      *dominio.Venta
	AbrirCajon bool
	// NotasCredito son las NC reservadas (PendienteCAE) por la devolución; Aviso, el motivo de que salga sin NC cuando el
	// evento de facturación quedó en ERROR (RF-38).
	NotasCredito []NotaCreditoCreada
	Aviso        string
	// Repetida: el envío ya se había registrado; no se escribió nada y no se abre el cajón.
	Repetida bool
}

// NotaCreditoCreada es una NC reservada (PendienteCAE) por una devolución.
type NotaCreditoCreada struct {
	ID            int64
	ComprobanteID int64 // la factura que anula
	MontoCentavos dinero.Centavos
	Estado        string
}

// DetalleVentaResultado reúne la venta con sus pagos, devoluciones, remanentes e ítems prorrateados.
type DetalleVentaResultado struct {
	Venta             dominio.Venta
	Pagos             []PagoRegistrado
	Devoluciones      []Devolucion
	RemanenteCentavos dinero.Centavos
	MediosRemanentes  map[dominio.MedioPago]dinero.Centavos
	ItemsDevolvibles  []dominio.ItemProrrateado
}

type detalleDevolucionRegistrada struct {
	DevolucionID  int64                     `json:"devolucion_id"`
	VentaID       *int64                    `json:"venta_id,omitempty"`
	Tipo          string                    `json:"tipo"`
	Total         bool                      `json:"total"`
	MontoCentavos dinero.Centavos           `json:"monto_centavos"`
	Motivo        string                    `json:"motivo"`
	Tramos        []dominio.TramoDevolucion `json:"tramos"`
	// NotasCredito: sin el documento del cliente (RF-38, decisión 7). FacturacionConError: la devolución salió sin NC.
	NotasCredito        []detalleNotaCredito `json:"notas_credito"`
	FacturacionConError bool                 `json:"facturacion_con_error,omitempty"`
	PorPermiso          bool                 `json:"por_permiso,omitempty"` // sin PIN, por el permiso del cajero
}

type detalleNotaCredito struct {
	ComprobanteID int64           `json:"comprobante_id"`
	NotaCreditoID int64           `json:"nota_credito_id"`
	MontoCentavos dinero.Centavos `json:"monto_centavos"`
}

// pedidoNotaCredito arma el pedido a fiscal. Es Total (una NC por factura, por su saldo) si la devolución es total o si
// deja la venta sin remanente y el cajero no eligió factura ni marcó «sin nota de crédito» en ningún tramo: si eligió,
// se respeta su elección también en la última devolución.
func pedidoNotaCredito(ventaID int64, req dominio.PedidoDevolucion, res dominio.ResumenDevolucion, disp map[dominio.MedioPago]dinero.Centavos) PedidoNotaCredito {
	total := req.Total
	if !total && res.NuevoEstado == dominio.VentaAnulada {
		total = true
		for _, t := range req.Tramos {
			if t.ComprobanteID != 0 || t.SinNotaCredito {
				total = false
			}
		}
	}
	return PedidoNotaCredito{VentaID: ventaID, Total: total, Tramos: res.Tramos, Disponible: disp}
}

func sumarYaDevuelto(devs []Devolucion) dinero.Centavos {
	var suma dinero.Centavos
	for _, d := range devs {
		suma += d.MontoCentavos
	}
	return suma
}

// excedePermiso dice si una devolución pasa lo que abre el permiso de un cajero: no puede anular la venta ni dejar
// devuelto, sumando lo anterior, más de la mitad de su total (en centavos).
func excedePermiso(v *dominio.Venta, nuevo dominio.EstadoVenta, devuelto dinero.Centavos) bool {
	return nuevo == dominio.VentaAnulada || devuelto > v.TotalFinalCentavos-devuelto
}

// medidaPermiso es lo que esta devolución cuenta contra esa mitad: lo pagado por lo que se trae, aunque al perderse el
// descuento por monto salga menos plata (RN-18, RN-21).
func medidaPermiso(r dominio.ResumenDevolucion) dinero.Centavos {
	return max(r.MontoCentavos, r.PagadoCentavos)
}

// devolucionRepetida busca la devolución que ya se registró con esa clave: nil si no hay y ErrClaveDevolucionRepetida si
// la hay con otros datos (ADR 0084). Dentro de la transacción de escritura, dos envíos a la vez quedan en fila.
func (s *Servicio) devolucionRepetida(ctx context.Context, q db.Ejecutor, clave *string, repite func(DevolucionGuardada) bool) (*Devolucion, error) {
	if clave == nil {
		return nil, nil
	}
	g, err := s.repo.DevolucionPorClave(ctx, q, *clave)
	if err != nil || g == nil {
		return nil, err
	}
	if !repite(*g) {
		return nil, dominio.ErrClaveDevolucionRepetida
	}
	return &g.Devolucion, nil
}

// repite dice si el pedido es el mismo que registró g: venta, motivo, total o parcial, ítems y, si los eligió, los medios.
// La factura elegida para la Nota de Crédito no se compara.
func (p DevolverVentaPedido) repite(g DevolucionGuardada) bool {
	if g.VentaID == nil || *g.VentaID != p.VentaID || g.Total != p.Total || g.Motivo != strings.TrimSpace(p.Motivo) {
		return false
	}
	if !p.Total {
		items := map[int64]dinero.Milesimas{}
		for _, it := range p.Items {
			items[it.ItemID] += it.CantidadMilesimas
		}
		if !maps.Equal(items, g.Items) {
			return false
		}
	}
	if len(p.Tramos) == 0 {
		return true
	}
	medios := map[dominio.MedioPago]dinero.Centavos{}
	for _, t := range p.Tramos {
		medios[t.Medio] += t.MontoCentavos
	}
	return maps.Equal(medios, g.Medios)
}

// RegistrarDevolucion registra una devolución parcial o total de una venta confirmada
// o parcialmente devuelta, validando PIN del Dueño fuera de tx, actualizando
// item_venta.devuelto_milesimas antes que venta.estado (triggers 0006), imputando
// PAGO negativo al turno abierto actual o MOVIMIENTO_CC AJUSTE en fiado, publicando
// CajonAperturaPedida (60 s) si sale efectivo y auditando DEVOLUCION_REGISTRADA (RF-33, RN-08, RN-21, RN-22, HU-17, CP-41).
func (s *Servicio) RegistrarDevolucion(ctx context.Context, p DevolverVentaPedido) (ResultadoDevolucion, error) {
	disp, err := dispositivoDe(ctx)
	if err != nil {
		return ResultadoDevolucion{}, err
	}
	if p.VentaID <= 0 {
		return ResultadoDevolucion{}, dominio.DatosInvalidos("Esa venta no es válida.")
	}
	if s.devoluciones == nil {
		return ResultadoDevolucion{}, errors.New("pos: registrador de devoluciones sin configurar")
	}
	if s.outbox == nil {
		return ResultadoDevolucion{}, errors.New("pos: publicador de outbox sin configurar")
	}

	if err := dominio.ValidarClaveSolicitud(p.ClaveSolicitud); err != nil {
		return ResultadoDevolucion{}, err
	}

	reqDom := dominio.PedidoDevolucion{
		Motivo: p.Motivo,
		Total:  p.Total,
		Items:  p.Items,
		Tramos: p.Tramos,
	}

	var (
		preEstado     dominio.EstadoVenta
		preYaDevuelto dinero.Centavos
		operadorID    int64
		exigePIN      bool // lo que el permiso no abre: anular la venta o pasar la mitad de su total
	)
	err = s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		v, err := s.repo.LeerVentaPorID(ctx, q, p.VentaID)
		if err != nil {
			return err
		}
		if v == nil {
			return dominio.ErrNoExiste
		}
		operadorID = operador.ID(ctx, v.UsuarioID)
		if previa, err := s.devolucionRepetida(ctx, q, p.ClaveSolicitud, p.repite); err != nil || previa != nil {
			exigePIN = v.Estado == dominio.VentaAnulada
			return err // repetida: se autoriza igual y la devuelve la transacción
		}
		devs, err := s.repo.ListarDevolucionesDeVenta(ctx, q, p.VentaID)
		if err != nil {
			return err
		}
		yaDevuelto := sumarYaDevuelto(devs)
		dispMedios, err := s.devoluciones.DisponiblePorMedioDeVenta(ctx, q, p.VentaID)
		if err != nil {
			return err
		}
		resPre, err := dominio.ValidarDevolucion(v, yaDevuelto, dispMedios, reqDom)
		if err != nil {
			return err
		}
		if err := s.controlarDevolucionConOferta(ctx, q, v, resPre); err != nil {
			return err
		}
		if s.notas != nil { // bloqueos y reparto de la NC antes de pedir el PIN
			if err := s.notas.Planificar(ctx, q, pedidoNotaCredito(p.VentaID, reqDom, resPre, dispMedios)); err != nil {
				return err
			}
		}
		requiereTurno := false
		for _, tr := range resPre.Tramos {
			if tr.Medio != dominio.MedioFiado {
				requiereTurno = true
				break
			}
		}
		if requiereTurno {
			if _, err := s.turno.ExigirTurnoAbierto(ctx, q); err != nil {
				return err
			}
		}
		preEstado = v.Estado
		preYaDevuelto = yaDevuelto
		exigePIN = excedePermiso(v, resPre.NuevoEstado, yaDevuelto+medidaPermiso(resPre))
		return nil
	})
	if err != nil {
		return ResultadoDevolucion{}, err
	}

	faltaPIN := dominio.PINRequerido("Ingresá el PIN del Dueño para registrar la devolución.")
	var aut autorizacionRN21
	if exigePIN {
		var id int64
		id, err = s.autorizarDueno(ctx, AccionDevolucionRegistrada, operadorID, disp.ID, p.PIN,
			dominio.PINRequerido("Con esto se devuelve más de la mitad de la venta: ingresá el PIN del Dueño."))
		aut = autorizacionRN21{dueno: &id}
	} else {
		aut, err = s.autorizarConPermiso(ctx, PermisoDevoluciones, AccionDevolucionRegistrada, operadorID, disp.ID, p.PIN, faltaPIN)
	}
	if err != nil {
		return ResultadoDevolucion{}, err
	}
	autorizadoPor := aut.dueno

	var (
		salida     ResultadoDevolucion
		abrirCajon bool
		reserva    ReservaNotaCredito
	)
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		v, err := s.repo.LeerVentaPorID(ctx, tx, p.VentaID)
		if err != nil {
			return err
		}
		if v == nil {
			return dominio.ErrNoExiste
		}
		if previa, err := s.devolucionRepetida(ctx, tx, p.ClaveSolicitud, p.repite); err != nil {
			return err
		} else if previa != nil {
			salida = ResultadoDevolucion{Devolucion: *previa, Venta: v, Repetida: true}
			return s.hidratarCliente(ctx, tx, v)
		}
		if err := s.revalidarPermiso(ctx, tx, aut, PermisoDevoluciones, faltaPIN); err != nil {
			return err
		}
		devs, err := s.repo.ListarDevolucionesDeVenta(ctx, tx, p.VentaID)
		if err != nil {
			return err
		}
		yaDevuelto := sumarYaDevuelto(devs)
		if v.Estado != preEstado || yaDevuelto != preYaDevuelto {
			return dominio.ErrTicketModificado
		}
		dispMedios, err := s.devoluciones.DisponiblePorMedioDeVenta(ctx, tx, p.VentaID)
		if err != nil {
			return err
		}
		res, err := dominio.ValidarDevolucion(v, yaDevuelto, dispMedios, reqDom)
		if err != nil {
			return err
		}
		if aut.porPermiso && excedePermiso(v, res.NuevoEstado, yaDevuelto+medidaPermiso(res)) {
			return faltaPIN
		}

		// Orden obligatorio por trigger item_venta_solo_curso (0006):
		// actualizar devuelto_milesimas ANTES de pasar venta.estado a Anulada.
		for _, it := range res.Items {
			if err := s.repo.ActualizarDevueltoItem(ctx, tx, v.ID, it.ItemID, it.NuevoDevueltoMilesimas); err != nil {
				return err
			}
		}

		estadoAnterior := v.Estado
		v.Estado = res.NuevoEstado
		if err := s.repo.ActualizarEstadoVenta(ctx, tx, *v, estadoAnterior); err != nil {
			return err
		}

		ahora := s.ahora()
		ventaID := v.ID
		dev := Devolucion{
			VentaID:       &ventaID,
			Tipo:          DevolucionVenta,
			UsuarioID:     operador.ID(ctx, v.UsuarioID),
			AutorizadoPor: autorizadoPor,
			Motivo:        res.Motivo,
			Total:         res.Total,
			MontoCentavos: res.MontoCentavos,
			FechaHora:     ahora,
			CreatedAt:     ahora,

			ClaveSolicitud: p.ClaveSolicitud,
		}
		devID, err := s.repo.InsertarDevolucion(ctx, tx, dev)
		if err != nil {
			return err
		}
		dev.ID = devID
		if err := s.repo.InsertarDevolucionItems(ctx, tx, devID, res.Items, ahora); err != nil {
			return err
		}
		if err := s.reponerStock(ctx, tx, devID, v, res.Items); err != nil {
			return err
		}
		if err := s.anularNumeros(ctx, tx, v, devID); err != nil {
			return err
		}

		if err := s.devoluciones.RegistrarDevolucion(ctx, tx, RegistroDevolucion{
			DevolucionID:  devID,
			VentaID:       &ventaID,
			UsuarioID:     operador.ID(ctx, v.UsuarioID),
			ClienteID:     v.ClienteID,
			AutorizadoPor: autorizadoPor,
			Motivo:        res.Motivo,
			Tramos:        res.Tramos,
		}); err != nil {
			return err
		}

		if s.notas != nil { // repite los bloqueos y reserva el saldo en la misma transacción (RF-38, V3)
			if reserva, err = s.notas.Reservar(ctx, tx, devID, pedidoNotaCredito(v.ID, reqDom, res, dispMedios)); err != nil {
				return err
			}
		}

		if res.IncluyeEfectivo {
			abrirCajon = true
			if _, err := s.outbox.Publicar(ctx, tx, EventoCajonAperturaPedida, payloadCajon{
				VentaID:       v.ID,
				DevolucionID:  devID,
				NumeroTicket:  v.NumeroTicket,
				DispositivoID: disp.ID,
				VenceEn:       ahora.Add(VentanaCajon),
			}); err != nil {
				return err
			}
		}

		detNC := make([]detalleNotaCredito, 0, len(reserva.Notas))
		for _, n := range reserva.Notas {
			detNC = append(detNC, detalleNotaCredito{ComprobanteID: n.ComprobanteID, NotaCreditoID: n.ID, MontoCentavos: n.MontoCentavos})
		}
		entID := devID
		if _, err := s.aud.Registrar(ctx, tx, auditoria.Entrada{
			UsuarioID:     operador.ID(ctx, v.UsuarioID),
			AutorizadoPor: autorizadoPor,
			DispositivoID: disp.ID,
			Accion:        AccionDevolucionRegistrada,
			Entidad:       entidadDevolucion,
			EntidadID:     &entID,
			Detalle: detalleDevolucionRegistrada{
				DevolucionID:        devID,
				VentaID:             &ventaID,
				Tipo:                string(DevolucionVenta),
				Total:               res.Total,
				MontoCentavos:       res.MontoCentavos,
				Motivo:              res.Motivo,
				Tramos:              res.Tramos,
				NotasCredito:        detNC,
				FacturacionConError: reserva.FacturacionConError,
				PorPermiso:          aut.porPermiso,
			},
		}); err != nil {
			return err
		}

		vActualizada, err := s.repo.LeerVentaPorID(ctx, tx, v.ID)
		if err != nil {
			return err
		}
		if err := s.hidratarCliente(ctx, tx, vActualizada); err != nil {
			return err
		}
		salida = ResultadoDevolucion{
			Devolucion:   dev,
			Venta:        vActualizada,
			AbrirCajon:   res.IncluyeEfectivo,
			NotasCredito: reserva.Notas,
		}
		if reserva.FacturacionConError {
			salida.Aviso = AvisoFacturacionConError
		}
		return nil
	})
	if err != nil {
		return ResultadoDevolucion{}, err
	}
	if abrirCajon || len(salida.NotasCredito) > 0 {
		s.outbox.Despertar()
	}
	return salida, nil
}

// DevolverSenaEnvaseSinTicket devuelve efectivo por una seña o envase sin
// ticket asociado (RF-35, RN-21, RN-22, ADR 0020): exige turno abierto y PIN,
// registra DEVOLUCION sin venta_id y PAGO negativo EFECTIVO en el turno actual.
func (s *Servicio) DevolverSenaEnvaseSinTicket(ctx context.Context, p DevolverSenaEnvasePedido) (ResultadoDevolucion, error) {
	disp, err := dispositivoDe(ctx)
	if err != nil {
		return ResultadoDevolucion{}, err
	}
	if s.devoluciones == nil {
		return ResultadoDevolucion{}, errors.New("pos: registrador de devoluciones sin configurar")
	}
	if s.outbox == nil {
		return ResultadoDevolucion{}, errors.New("pos: publicador de outbox sin configurar")
	}

	var tipoDev TipoDevolucion
	switch p.Tipo {
	case dominio.ItemSena:
		tipoDev = DevolucionSena
	case dominio.ItemEnvase:
		tipoDev = DevolucionEnvase
	default:
		return ResultadoDevolucion{}, dominio.DatosInvalidos("El tipo tiene que ser seña o envase.")
	}
	if p.MontoCentavos <= 0 || p.MontoCentavos > dinero.MaxImporteCentavos {
		return ResultadoDevolucion{}, dominio.DatosInvalidos("El monto tiene que ser mayor a $0 y hasta $100.000.000.")
	}
	motivo := strings.TrimSpace(p.Motivo)
	if n := utf8.RuneCountInString(motivo); n == 0 || n > 500 {
		return ResultadoDevolucion{}, dominio.DatosInvalidos("Ingresá un motivo de hasta 500 caracteres para registrar la devolución.")
	}

	if err := dominio.ValidarClaveSolicitud(p.ClaveSolicitud); err != nil {
		return ResultadoDevolucion{}, err
	}
	repite := func(g DevolucionGuardada) bool {
		return g.Tipo == tipoDev && g.MontoCentavos == p.MontoCentavos && g.Motivo == motivo
	}

	var operadorID int64
	if err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		previa, err := s.devolucionRepetida(ctx, q, p.ClaveSolicitud, repite)
		if err != nil {
			return err
		}
		if previa == nil {
			if _, err := s.turno.ExigirTurnoAbierto(ctx, q); err != nil {
				return err
			}
		}
		operadorID, err = s.repo.DuenoConPIN(ctx, q)
		return err
	}); err != nil {
		return ResultadoDevolucion{}, err
	}
	operadorID = operador.ID(ctx, operadorID)

	faltaPIN := dominio.PINRequerido("Ingresá el PIN del Dueño para devolver la seña o el envase.")
	duenoID, err := s.autorizarDueno(ctx, AccionDevolucionRegistrada, operadorID, disp.ID, p.PIN, faltaPIN)
	if err != nil {
		return ResultadoDevolucion{}, err
	}
	autorizadoPor := &duenoID

	tramos := []dominio.TramoDevolucion{{Medio: dominio.MedioEfectivo, MontoCentavos: p.MontoCentavos}}
	var salida ResultadoDevolucion
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		if previa, err := s.devolucionRepetida(ctx, tx, p.ClaveSolicitud, repite); err != nil {
			return err
		} else if previa != nil {
			salida = ResultadoDevolucion{Devolucion: *previa, Repetida: true}
			return nil
		}
		if _, err := s.turno.ExigirTurnoAbierto(ctx, tx); err != nil {
			return err
		}
		ahora := s.ahora()
		dev := Devolucion{
			VentaID:       nil,
			Tipo:          tipoDev,
			UsuarioID:     operadorID,
			AutorizadoPor: autorizadoPor,
			Motivo:        motivo,
			Total:         true,
			MontoCentavos: p.MontoCentavos,
			FechaHora:     ahora,
			CreatedAt:     ahora,

			ClaveSolicitud: p.ClaveSolicitud,
		}
		devID, err := s.repo.InsertarDevolucion(ctx, tx, dev)
		if err != nil {
			return err
		}
		dev.ID = devID

		if err := s.devoluciones.RegistrarDevolucion(ctx, tx, RegistroDevolucion{
			DevolucionID:  devID,
			VentaID:       nil,
			UsuarioID:     operadorID,
			AutorizadoPor: autorizadoPor,
			Motivo:        motivo,
			Tramos:        tramos,
		}); err != nil {
			return err
		}

		if _, err := s.outbox.Publicar(ctx, tx, EventoCajonAperturaPedida, payloadCajon{
			DevolucionID:  devID,
			DispositivoID: disp.ID,
			VenceEn:       ahora.Add(VentanaCajon),
		}); err != nil {
			return err
		}

		entID := devID
		if _, err := s.aud.Registrar(ctx, tx, auditoria.Entrada{
			UsuarioID:     operadorID,
			AutorizadoPor: autorizadoPor,
			DispositivoID: disp.ID,
			Accion:        AccionDevolucionRegistrada,
			Entidad:       entidadDevolucion,
			EntidadID:     &entID,
			Detalle: detalleDevolucionRegistrada{
				DevolucionID:  devID,
				Tipo:          string(tipoDev),
				Total:         true,
				MontoCentavos: p.MontoCentavos,
				Motivo:        motivo,
				Tramos:        tramos,
			},
		}); err != nil {
			return err
		}

		salida = ResultadoDevolucion{
			Devolucion: dev,
			Venta:      nil,
			AbrirCajon: true,
		}
		return nil
	})
	if err != nil {
		return ResultadoDevolucion{}, err
	}
	if !salida.Repetida {
		s.outbox.Despertar()
	}
	return salida, nil
}

// ListarVentas devuelve las últimas ventas confirmadas/devueltas/anuladas
// para el historial de caja (Alt+T).
func (s *Servicio) ListarVentas(ctx context.Context, numeroTicket *int64, limite int) ([]VentaResumen, error) {
	return s.ListarVentasDelPeriodo(ctx, "", "", FiltroVentas{NumeroTicket: numeroTicket, Limite: limite})
}

// ListarVentasDelPeriodo es ListarVentas acotado a días locales "AAAA-MM-DD",
// ambos incluidos y opcionales (RF-47), y a los demás filtros de f (total exacto, medio y cliente).
// Cada venta trae sus medios y su facturación resumida.
func (s *Servicio) ListarVentasDelPeriodo(ctx context.Context, desde, hasta string, f FiltroVentas) ([]VentaResumen, error) {
	if _, err := dispositivoDe(ctx); err != nil {
		return nil, err
	}
	if f.NumeroTicket != nil && *f.NumeroTicket <= 0 {
		return nil, dominio.DatosInvalidos("El número de ticket tiene que ser mayor a 0.")
	}
	if f.TotalCentavos != nil && *f.TotalCentavos <= 0 {
		return nil, dominio.DatosInvalidos("El importe tiene que ser mayor a 0.")
	}
	switch f.Medio {
	case "", dominio.MedioEfectivo, dominio.MedioTransferencia, dominio.MedioQR, dominio.MedioTarjeta, dominio.MedioFiado:
	default:
		return nil, dominio.DatosInvalidos("Ese medio de pago no existe.")
	}
	if f.ClienteID != nil && *f.ClienteID <= 0 {
		return nil, dominio.DatosInvalidos("Ese cliente no es válido.")
	}
	ini, fin, err := rangoDias(desde, hasta)
	if err != nil {
		return nil, err
	}
	f.Desde, f.Hasta = ini, fin
	if f.Limite <= 0 {
		f.Limite = 50
	}
	f.Limite = min(f.Limite, 200)
	var salida []VentaResumen
	err = s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		var err error
		salida, err = s.repo.ListarVentasEntre(ctx, q, f)
		return err
	})
	if err != nil {
		return nil, err
	}
	for i := range salida {
		salida[i].Medios = dominio.OrdenarMedios(salida[i].Medios)
		salida[i].Factura = dominio.ResumirFactura(salida[i].Fiscal)
	}
	return salida, nil
}

// DetalleVenta devuelve una venta con sus pagos, devoluciones, remanentes por
// medio y líneas prorrateadas listas para devolver (Alt+T).
func (s *Servicio) DetalleVenta(ctx context.Context, ventaID int64) (DetalleVentaResultado, error) {
	if _, err := dispositivoDe(ctx); err != nil {
		return DetalleVentaResultado{}, err
	}
	if ventaID <= 0 {
		return DetalleVentaResultado{}, dominio.DatosInvalidos("Esa venta no es válida.")
	}
	if s.devoluciones == nil {
		return DetalleVentaResultado{}, errors.New("pos: registrador de devoluciones sin configurar")
	}

	var out DetalleVentaResultado
	err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		v, err := s.repo.LeerVentaPorID(ctx, q, ventaID)
		if err != nil {
			return err
		}
		if v == nil {
			return dominio.ErrNoExiste
		}
		if err := s.hidratarCliente(ctx, q, v); err != nil {
			return err
		}
		pagos, err := s.devoluciones.ListarPagosDeVenta(ctx, q, ventaID)
		if err != nil {
			return err
		}
		devs, err := s.repo.ListarDevolucionesDeVenta(ctx, q, ventaID)
		if err != nil {
			return err
		}
		mediosRem, err := s.devoluciones.DisponiblePorMedioDeVenta(ctx, q, ventaID)
		if err != nil {
			return err
		}
		itemsDev, err := dominio.ProrratearItemsVenta(v)
		if err != nil {
			return err
		}
		remanente := v.TotalFinalCentavos - sumarYaDevuelto(devs)
		if remanente < 0 {
			remanente = 0
		}
		out = DetalleVentaResultado{
			Venta:             *v,
			Pagos:             pagos,
			Devoluciones:      devs,
			RemanenteCentavos: remanente,
			MediosRemanentes:  mediosRem,
			ItemsDevolvibles:  itemsDev,
		}
		return nil
	})
	if err != nil {
		return DetalleVentaResultado{}, err
	}
	return out, nil
}
