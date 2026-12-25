package servicio

import (
	"context"
	"slices"
	"strings"
	"time"

	"pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/operador"
	"pos/backend/internal/shared/sesion"
)

type detalleDeudaInicial struct {
	ClienteID        int64           `json:"cliente_id"`
	MovimientoID     int64           `json:"movimiento_id"`
	AnteriorCentavos dinero.Centavos `json:"anterior_centavos"`
	NuevoCentavos    dinero.Centavos `json:"nuevo_centavos"`
	Motivo           string          `json:"motivo"`
}

// CorregirDeudaInicial agrega un AJUSTE por la diferencia entre la deuda inicial que figura y la verdadera (RF-21, RN-01,
// ADR 0120), con PIN del Dueño y auditoría. No necesita turno, no es un PAGO ni se factura. Repetir la clave devuelve la
// primera corrección sin escribir nada.
func (s *Servicio) CorregirDeudaInicial(ctx context.Context, clienteID int64, p dominio.PedidoCorreccionDeuda) (dominio.ResultadoCorreccionDeuda, error) {
	var out dominio.ResultadoCorreccionDeuda
	if clienteID <= 0 {
		return out, dominio.DatosInvalidos("Ese cliente no es válido.")
	}
	p, err := dominio.ValidarCorreccionDeuda(p)
	if err != nil {
		return out, err
	}
	disp, ok := sesion.DispositivoDe(ctx)
	if !ok {
		return out, ErrSinDispositivo
	}
	usuarioID, err := s.repo.DuenoConPIN(ctx, s.base.Lector())
	if err != nil {
		return out, err
	}
	usuarioID = operador.ID(ctx, usuarioID)
	autorizo := usuarioID
	// Con el Dueño verificado en esta pantalla no se vuelve a escribir el PIN (RN-21).
	if strings.TrimSpace(string(p.PIN)) != "" || !s.duenoVerificado(ctx) {
		if autorizo, err = s.autorizarConPIN(ctx, AccionDeudaInicialCorregida,
			"Ingresá el PIN del Dueño para corregir la deuda inicial.", usuarioID, p.PIN); err != nil {
			return out, err
		}
	}
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		// Primero la clave: la única conexión de escritura pone en fila dos envíos a la vez.
		c, saldo, repetida, err := s.repo.CorreccionDeudaPorClave(ctx, tx, p.ClaveSolicitud)
		if err != nil {
			return err
		}
		if repetida && !c.EsLaMisma(clienteID, p) {
			return dominio.ErrClaveCorreccionRepetida
		}
		if !repetida {
			c = dominio.CorreccionDeuda{CambioDeudaInicial: p.CambioDeudaInicial, ClienteID: clienteID, Motivo: p.Motivo,
				ClaveSolicitud: p.ClaveSolicitud, UsuarioID: usuarioID, AutorizadoPor: autorizo,
				CreatedAt: s.reloj.Ahora().UTC().Truncate(time.Millisecond)}
			if saldo, err = s.corregirEnTx(ctx, tx, &c, disp.ID); err != nil {
				return err
			}
		}
		cli, err := s.clienteConAntiguedad(ctx, tx, clienteID)
		if err != nil {
			return err
		}
		out = dominio.ResultadoCorreccionDeuda{Cliente: cli, Movimiento: c.Movimiento(), SaldoAnteriorCentavos: saldo,
			SaldoActualCentavos: saldo + c.Diferencia(), Repetida: repetida}
		return nil
	})
	if err != nil {
		return dominio.ResultadoCorreccionDeuda{}, err
	}
	return out, nil
}

// corregirEnTx guarda el AJUSTE, la corrección, su imputación y la auditoría. Completa c.MovimientoID y devuelve el saldo
// anterior.
func (s *Servicio) corregirEnTx(ctx context.Context, tx db.Ejecutor, c *dominio.CorreccionDeuda, dispositivoID int64) (dinero.Centavos, error) {
	cli, err := s.repo.ObtenerClientePorID(ctx, tx, c.ClienteID)
	if err != nil {
		return 0, err
	}
	if !cli.Activo {
		return 0, dominio.ErrClienteInactivo
	}
	if cli.DeudaInicialCentavos != c.AnteriorCentavos {
		return 0, dominio.ErrDeudaInicialCambio
	}
	diferencia := c.Diferencia()
	if diferencia > 0 { // con el fiado apagado solo se corrige para abajo (RF-21)
		if err := s.exigirFiado(); err != nil {
			return 0, err
		}
	}
	if c.MovimientoID, err = s.repo.InsertarMovimientoCC(ctx, tx, c.Movimiento()); err != nil {
		return 0, err
	}
	if err := s.repo.InsertarCorreccionDeuda(ctx, tx, *c); err != nil {
		return 0, err
	}
	deudas, err := s.repo.DeudasConSaldo(ctx, tx, c.ClienteID)
	if err != nil {
		return 0, err
	}
	switch {
	case diferencia < 0:
		// Baja primero la propia deuda inicial, nunca una compra; el resto queda a favor y sigue FIFO (RN-01).
		iniciales := slices.DeleteFunc(deudas, func(d dominio.DeudaCC) bool { return !d.Inicial })
		if monto := min(-diferencia, sinImputar(iniciales)); monto > 0 {
			if _, err := s.aplicarAbono(ctx, tx, iniciales, dominio.AbonoCC{MovimientoID: c.MovimientoID, MontoCentavos: monto}, c.CreatedAt); err != nil {
				return 0, err
			}
		}
	case cli.SaldoCentavos < 0:
		// El saldo a favor se consume primero, igual que con un fiado nuevo (ADR 0097).
		if _, err := s.aplicarRemanentes(ctx, tx, c.ClienteID, 0, deudas, c.CreatedAt); err != nil {
			return 0, err
		}
	}
	_, err = s.aud.Registrar(ctx, tx, auditoria.Entrada{
		UsuarioID: c.UsuarioID, AutorizadoPor: &c.AutorizadoPor, DispositivoID: dispositivoID,
		Accion: AccionDeudaInicialCorregida, Entidad: "cliente", EntidadID: &c.ClienteID,
		Detalle: detalleDeudaInicial{ClienteID: c.ClienteID, MovimientoID: c.MovimientoID, AnteriorCentavos: c.AnteriorCentavos,
			NuevoCentavos: c.NuevaCentavos, Motivo: c.Motivo},
	})
	return cli.SaldoCentavos, err
}

// deudaInicialPagada es cuánto de la deuda inicial vigente ya se pagó. Cuenta también lo que está a favor y todavía no se
// imputó, sin escribir nada.
func (s *Servicio) deudaInicialPagada(ctx context.Context, q db.Ejecutor, cli dominio.Cliente) (dinero.Centavos, error) {
	if cli.DeudaInicialCentavos == 0 {
		return 0, nil
	}
	sim, err := s.simular(ctx, q, cli.ID, 0, false)
	if err != nil {
		return 0, err
	}
	pagada := cli.DeudaInicialCentavos
	for _, d := range sim.Abiertas {
		if d.Inicial {
			pagada -= d.MontoCentavos - d.ImputadoCentavos
		}
	}
	return pagada, nil
}
