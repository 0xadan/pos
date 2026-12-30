package servicio

import (
	"context"
	"errors"
	"pos/backend/internal/shared/operador"
	"time"

	"pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/sesion"
)

// limiteCierres es cuántos Z lista F6 si no se pide otro número (supuesto 6).
const (
	limiteCierres    = 10
	limiteCierresMax = 100
)

type detalleCierreX struct {
	TurnoID int64  `json:"turno_id"`
	Hasta   string `json:"hasta"`
	Impreso bool   `json:"impreso"`
}

type detalleCierreZ struct {
	TurnoID                  int64           `json:"turno_id"`
	EsperadoEfectivoCentavos dinero.Centavos `json:"esperado_efectivo_centavos"`
	ContadoEfectivoCentavos  dinero.Centavos `json:"contado_efectivo_centavos"`
	DiferenciaCentavos       dinero.Centavos `json:"diferencia_centavos"`
	Pausadas                 int             `json:"pausadas"`
	EnEsperaCancelados       int             `json:"en_espera_cancelados"`
	// Cobros recibidos: a cuáles se les pidió factura y cuáles quedaron a revisar (ADR 0114).
	CobrosAFacturar []int64 `json:"cobros_a_facturar,omitempty"`
	CobrosARevisar  []int64 `json:"cobros_a_revisar,omitempty"`
}

type detalleArqueo struct {
	EsperadoEfectivoCentavos dinero.Centavos         `json:"esperado_efectivo_centavos"`
	ContadoEfectivoCentavos  dinero.Centavos         `json:"contado_efectivo_centavos"`
	DiferenciaCentavos       dinero.Centavos         `json:"diferencia_centavos"`
	Conteo                   []dominio.RenglonConteo `json:"conteo,omitempty"`
}

type detalleReimpresion struct {
	TurnoID int64 `json:"turno_id"`
}

func validarContado(c dinero.Centavos) error {
	if c < 0 || c > dinero.MaxImporteCentavos {
		return dominio.ErrContadoInvalido
	}
	return nil
}

// CierreX devuelve el resumen del turno abierto hasta "hasta" (nil = ahora),
// sin esperado ni diferencia (supuesto 1). Lo audita como CIERRE_X y, si
// imprimir, publica el impreso con ese mismo corte (supuesto 14).
func (s *Servicio) CierreX(ctx context.Context, imprimir bool, hasta *time.Time) (dominio.ResumenTurno, error) {
	disp, ok := sesion.DispositivoDe(ctx)
	if !ok {
		return dominio.ResumenTurno{}, ErrSinDispositivo
	}
	if imprimir && s.pub == nil {
		return dominio.ResumenTurno{}, errSinOutbox
	}
	var out dominio.ResumenTurno
	err := s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		turnoID, err := s.ExigirTurnoAbierto(ctx, tx)
		if err != nil {
			return err
		}
		usuario, err := s.repo.DuenoConPIN(ctx, tx)
		if err != nil {
			return err
		}
		usuario = operador.ID(ctx, usuario)
		ahora := s.ahoraMs()
		corte := ahora
		if hasta != nil {
			corte = hasta.UTC().Truncate(time.Millisecond)
		}
		// El X de ahora suma todo lo del turno. El que se pide «hasta» una hora sí corta ahí.
		if hasta == nil {
			out, err = s.resumenEntero(ctx, tx, turnoID, ahora)
			// El papel se arma después, cortando por hora para no sumar lo que entre mientras tanto: el corte va hasta
			// lo último anotado, que con la hora de la PC atrasada es más tarde que ahora (B-008).
			if err == nil && imprimir {
				var ultimo time.Time
				if ultimo, err = s.repo.UltimoRegistroTurno(ctx, tx, turnoID); err == nil && ultimo.After(corte) {
					corte = ultimo.UTC().Truncate(time.Millisecond)
				}
			}
		} else {
			out, err = s.repo.ResumenTurno(ctx, tx, turnoID, corte)
		}
		if err != nil {
			return err
		}
		s.sinLotes(&out)
		if _, err := s.aud.Registrar(ctx, tx, auditoria.Entrada{
			UsuarioID: usuario, DispositivoID: disp.ID, Accion: AccionCierreX,
			Entidad: entidadTurno, EntidadID: &turnoID,
			Detalle: detalleCierreX{TurnoID: turnoID, Hasta: db.Fecha(corte), Impreso: imprimir},
		}); err != nil {
			return err
		}
		if !imprimir {
			return nil
		}
		_, err = s.pub.Publicar(ctx, tx, EventoCajaImpresionPedida, payloadCaja{
			Tipo: ImpresionCierreX, TurnoID: turnoID, Hasta: &corte,
			DispositivoID: disp.ID, VenceEn: ahora.Add(VentanaImpresion),
		})
		return err
	})
	if err != nil {
		return dominio.ResumenTurno{}, err
	}
	if imprimir {
		s.pub.Despertar()
	}
	return out, nil
}

// sinCorte es un tope que ninguna fecha válida supera.
var sinCorte = time.Date(9999, 12, 31, 23, 59, 59, 999_000_000, time.UTC)

// resumenEntero arma el resumen con todo lo del turno, sin cortar por hora, y le pone hasta como su hora. Un turno
// junta lo suyo por turno_id: cortar además por «hasta ahora» dejaba afuera lo anotado con una hora posterior cuando
// la hora de la PC retrocede, y el Z cerraba con ese faltante de registros como si fuera un sobrante.
func (s *Servicio) resumenEntero(ctx context.Context, q db.Ejecutor, turnoID int64, hasta time.Time) (dominio.ResumenTurno, error) {
	r, err := s.repo.ResumenTurno(ctx, q, turnoID, sinCorte)
	if err != nil {
		return dominio.ResumenTurno{}, err
	}
	r.Hasta = hasta.UTC()
	return r, nil
}

// TicketsCelular son las ventas de un celular que hoy traban el cierre; solo lee.
func (s *Servicio) TicketsCelular(ctx context.Context) ([]dominio.TicketAbierto, error) {
	var out []dominio.TicketAbierto
	err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		tickets, err := s.repo.TicketsEnCurso(ctx, q)
		for _, t := range tickets {
			if t.EsCelular {
				out = append(out, t)
			}
		}
		return err
	})
	return out, err
}

// PreviaZ es F2 y el paso 1 del Z: con el efectivo contado devuelve el resumen, el esperado (RN-22) y la diferencia.
// No guarda ni publica, pero el arqueo es ciego: cada vez que muestra el esperado queda auditado (RF-20, RN-21).
func (s *Servicio) PreviaZ(ctx context.Context, contado dinero.Centavos) (dominio.PreviaCierre, error) {
	disp, ok := sesion.DispositivoDe(ctx)
	if !ok {
		return dominio.PreviaCierre{}, ErrSinDispositivo
	}
	out, err := s.previa(ctx, contado)
	if err != nil {
		return dominio.PreviaCierre{}, err
	}
	err = s.auditarArqueo(ctx, disp.ID, AccionEfectivoEsperadoVisto, out, nil)
	if err != nil {
		return dominio.PreviaCierre{}, err
	}
	return out, nil
}

func (s *Servicio) previa(ctx context.Context, contado dinero.Centavos) (dominio.PreviaCierre, error) {
	if err := validarContado(contado); err != nil {
		return dominio.PreviaCierre{}, err
	}
	var out dominio.PreviaCierre
	var horaPosterior *dominio.Aviso
	err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		turnoID, err := s.ExigirTurnoAbierto(ctx, q)
		if err != nil {
			return err
		}
		r, err := s.resumenEntero(ctx, q, turnoID, s.ahoraMs())
		if err != nil {
			return err
		}
		s.sinLotes(&r)
		esp := r.EsperadoCentavos()
		out = dominio.PreviaCierre{Resumen: r, EsperadoCentavos: esp, ContadoCentavos: contado,
			DiferenciaCentavos: dominio.Diferencia(contado, esp)}
		if out.TicketsEnEspera, err = s.repo.ContarPausadas(ctx, q); err != nil {
			return err
		}
		if out.EsperasCuenta, err = s.esperasCuenta(ctx, q); err != nil {
			return err
		}
		horaPosterior, err = s.avisoHoraPosterior(ctx, q, turnoID)
		return err
	})
	if err != nil {
		return dominio.PreviaCierre{}, err
	}
	out.Avisos = s.avisosSinFallar(ctx)
	// La hora de la PC retrocedió: el cierre cuenta todo igual, pero se avisa (D7).
	if horaPosterior != nil {
		out.Avisos = append(out.Avisos, *horaPosterior)
	}
	return out, nil
}

// DeclararArqueo es PreviaZ dejando anotado lo contado (RF-20): el turno sigue abierto.
func (s *Servicio) DeclararArqueo(ctx context.Context, contado dinero.Centavos, detalle []dominio.RenglonConteo) (dominio.PreviaCierre, error) {
	disp, ok := sesion.DispositivoDe(ctx)
	if !ok {
		return dominio.PreviaCierre{}, ErrSinDispositivo
	}
	if err := dominio.ValidarConteo(detalle, contado); err != nil {
		return dominio.PreviaCierre{}, err
	}
	out, err := s.previa(ctx, contado)
	if err != nil {
		return dominio.PreviaCierre{}, err
	}
	if err := s.auditarArqueo(ctx, disp.ID, AccionArqueoDeclarado, out, detalle); err != nil {
		return dominio.PreviaCierre{}, err
	}
	return out, nil
}

// auditarArqueo deja asentado quién vio el esperado y con cuánto contado.
func (s *Servicio) auditarArqueo(ctx context.Context, dispositivoID int64, accion string, p dominio.PreviaCierre, detalle []dominio.RenglonConteo) error {
	return s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		usuario, err := s.repo.DuenoConPIN(ctx, tx)
		if err != nil {
			return err
		}
		turnoID := p.Resumen.TurnoID
		_, err = s.aud.Registrar(ctx, tx, auditoria.Entrada{
			UsuarioID: operador.ID(ctx, usuario), DispositivoID: dispositivoID, Accion: accion,
			Entidad: entidadTurno, EntidadID: &turnoID,
			Detalle: detalleArqueo{
				EsperadoEfectivoCentavos: p.EsperadoCentavos, ContadoEfectivoCentavos: p.ContadoCentavos,
				DiferenciaCentavos: p.DiferenciaCentavos, Conteo: detalle,
			},
		})
		return err
	})
}

// CerrarZ cierra el turno con el efectivo contado (RF-20) sin declaraciones de lote.
func (s *Servicio) CerrarZ(ctx context.Context, contado, esperadoVisto dinero.Centavos) (dominio.ResultadoCierreZ, error) {
	return s.CerrarZConLotes(ctx, contado, esperadoVisto, nil)
}

// CerrarZConLotes cierra el turno con el efectivo contado y las declaraciones de
// lotes de tarjeta (RF-20, RN-22). En una sola transacción: turno abierto → sin
// ticket en curso con ítems ni cobro abierto → resumen y esperado → el esperado
// tiene que ser el que vio el cajero (ADR 0019; si cambió, ErrEsperadoCambio) →
// concilia lotes (no bloqueante, antes de cerrar) → CERRADO con esperado, contado y
// diferencia → auditoría CIERRE_Z → impreso del Z.
func (s *Servicio) CerrarZConLotes(ctx context.Context, contado, esperadoVisto dinero.Centavos, declaraciones []dominio.DeclaracionLote) (dominio.ResultadoCierreZ, error) {
	return s.CerrarZConLotesFrase(ctx, contado, esperadoVisto, declaraciones, "")
}

// CerrarZConLotesFrase completa el Z y crea el backup local después del commit.
func (s *Servicio) CerrarZConLotesFrase(ctx context.Context, contado, esperadoVisto dinero.Centavos, declaraciones []dominio.DeclaracionLote, frase registro.Secreto) (dominio.ResultadoCierreZ, error) {
	return s.CerrarZConConteo(ctx, contado, esperadoVisto, declaraciones, nil, frase)
}

// CerrarZConConteo es CerrarZConLotesFrase guardando además el conteo billete por billete, que tiene que
// sumar lo contado.
func (s *Servicio) CerrarZConConteo(ctx context.Context, contado, esperadoVisto dinero.Centavos, declaraciones []dominio.DeclaracionLote, conteo []dominio.RenglonConteo, frase registro.Secreto) (dominio.ResultadoCierreZ, error) {
	return s.CerrarZConNota(ctx, contado, esperadoVisto, declaraciones, conteo, "", frase)
}

// CerrarZConNota es CerrarZConConteo guardando además la nota del cierre.
func (s *Servicio) CerrarZConNota(ctx context.Context, contado, esperadoVisto dinero.Centavos, declaraciones []dominio.DeclaracionLote, conteo []dominio.RenglonConteo, nota string, frase registro.Secreto) (dominio.ResultadoCierreZ, error) {
	return s.CerrarZViendo(ctx, contado, esperadoVisto, declaraciones, conteo, nota, frase, nil)
}

// CerrarZViendo es CerrarZConNota limitando las facturas de cobros recibidos a los que se mostraron antes de confirmar
// (nil: todos los limpios; ADR 0114).
func (s *Servicio) CerrarZViendo(ctx context.Context, contado, esperadoVisto dinero.Centavos, declaraciones []dominio.DeclaracionLote, conteo []dominio.RenglonConteo, nota string, frase registro.Secreto, cobrosVistos []int64) (dominio.ResultadoCierreZ, error) {
	nota, err := dominio.NotaCierre(nota)
	if err != nil {
		return dominio.ResultadoCierreZ{}, err
	}
	if err := validarContado(contado); err != nil {
		return dominio.ResultadoCierreZ{}, err
	}
	if err := dominio.ValidarConteo(conteo, contado); err != nil {
		return dominio.ResultadoCierreZ{}, err
	}
	disp, ok := sesion.DispositivoDe(ctx)
	if !ok {
		return dominio.ResultadoCierreZ{}, ErrSinDispositivo
	}
	if s.pub == nil {
		return dominio.ResultadoCierreZ{}, errSinOutbox
	}
	var out dominio.ResultadoCierreZ
	var rechazo *dominio.PreviaCierre // el esperado que deja ver un rechazo por «la caja cambió»
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		turnoID, err := s.ExigirTurnoAbierto(ctx, tx)
		if err != nil {
			return err
		}
		parciales, err := s.repo.ContarParcialesCierre(ctx, tx)
		if err != nil {
			return err
		}
		if parciales > 0 {
			return dominio.ErrCobroParcialCierre
		}
		bloqueos, err := s.repo.ContarBloqueosCierre(ctx, tx)
		if err != nil {
			return err
		}
		if bloqueos > 0 {
			tickets, err := s.repo.TicketsEnCurso(ctx, tx)
			if err != nil {
				return err
			}
			return &dominio.TicketEnCurso{Tickets: tickets}
		}
		if i, hay, err := s.repo.IntentoCCEsperando(ctx, tx, 0); err != nil {
			return err
		} else if hay {
			cli, err := s.repo.ObtenerClientePorID(ctx, tx, i.ClienteID)
			if err != nil {
				return err
			}
			return dominio.CobroCuentaEnCurso(cli.Nombre)
		}
		usuario, err := s.repo.DuenoConPIN(ctx, tx)
		if err != nil {
			return err
		}
		usuario = operador.ID(ctx, usuario)
		cierre := s.ahoraMs()
		r, err := s.resumenEntero(ctx, tx, turnoID, cierre)
		if err != nil {
			return err
		}
		// Apagado mientras la pantalla del cierre estaba abierta: lo anotado por lote no traba el cierre.
		if !s.controlaLotes() {
			s.sinLotes(&r)
			declaraciones = nil
		}
		esp := r.EsperadoCentavos()
		if esp != esperadoVisto {
			rechazo = &dominio.PreviaCierre{Resumen: r, EsperadoCentavos: esp, ContadoCentavos: contado,
				DiferenciaCentavos: dominio.Diferencia(contado, esp)}
			return &dominio.EsperadoCambio{CambioCentavos: esp - esperadoVisto}
		}
		conc, err := dominio.ConciliarLotes(r.LotesTarjeta, declaraciones)
		if err != nil {
			return err
		}
		if len(conc.Lotes) > 0 {
			if err := s.repo.InsertarConciliacionesLote(ctx, tx, turnoID, usuario, conc.Lotes, cierre); err != nil {
				return err
			}
		}
		dif := dominio.Diferencia(contado, esp)
		if err := s.repo.CerrarTurno(ctx, tx, turnoID, esp, contado, dif, cierre, nota); err != nil {
			return err
		}
		if len(conteo) > 0 {
			if err := s.repo.InsertarConteo(ctx, tx, turnoID, conteo, cierre); err != nil {
				return err
			}
		}
		var cobros dominio.FacturasCobros
		if s.facturasCobros != nil {
			if cobros, err = s.facturasCobros(ctx, tx, cobrosVistos); err != nil {
				return err
			}
		}
		cancelados := 0
		if s.cancelarEspera != nil {
			if cancelados, err = s.cancelarEspera(ctx, tx, usuario); err != nil {
				return err
			}
		}
		pausadas, err := s.repo.ContarPausadas(ctx, tx)
		if err != nil {
			return err
		}
		if _, err := s.aud.Registrar(ctx, tx, auditoria.Entrada{
			UsuarioID: usuario, DispositivoID: disp.ID, Accion: AccionCierreZ,
			Entidad: entidadTurno, EntidadID: &turnoID,
			Detalle: detalleCierreZ{TurnoID: turnoID, EsperadoEfectivoCentavos: esp,
				ContadoEfectivoCentavos: contado, DiferenciaCentavos: dif, Pausadas: pausadas, EnEsperaCancelados: cancelados,
				CobrosAFacturar: cobros.Pedidas, CobrosARevisar: cobros.Retenidas},
		}); err != nil {
			return err
		}
		if _, err := s.pub.Publicar(ctx, tx, EventoCajaImpresionPedida, payloadCaja{
			Tipo: ImpresionCierreZ, TurnoID: turnoID, DispositivoID: disp.ID,
			VenceEn: cierre.Add(VentanaImpresion),
		}); err != nil {
			return err
		}
		out = dominio.ResultadoCierreZ{
			Resumen:             r,
			EsperadoCentavos:    esp,
			ContadoCentavos:     contado,
			DiferenciaCentavos:  dif,
			Cierre:              cierre,
			TicketsEnEspera:     pausadas,
			TicketsCancelados:   cancelados,
			FacturasCobros:      len(cobros.Pedidas),
			MontoFacturasCobros: cobros.MontoCentavos,
			CobrosARevisar:      len(cobros.Retenidas),
			Nota:                nota,
			ConciliacionesLote:  conc.Lotes,
			LotesPendientes:     conc.LotesPendientes,
			LotesConDiferencia:  conc.LotesConDiferencia,
		}
		return nil
	})
	if err != nil {
		// El rechazo dice cuánto cambió el esperado: es mostrarlo. El arqueo es ciego (RF-20, RN-21), así que queda
		// auditado igual que la vista previa; si no se puede auditar, tampoco se dice (auditoría 2026-12-26, B-036).
		if rechazo != nil {
			if errAud := s.auditarArqueo(ctx, disp.ID, AccionEfectivoEsperadoVisto, *rechazo, nil); errAud != nil {
				return dominio.ResultadoCierreZ{}, errAud
			}
		}
		return dominio.ResultadoCierreZ{}, err
	}
	// Los avisos se calculan antes del backup de este Z: el de backup habla del Z anterior (RF-75).
	out.Avisos = s.avisosSinFallar(ctx)
	if s.crearBackup != nil {
		out.FraseIgnorada, _ = s.crearBackup(ctx, out.Resumen.TurnoID, frase)
	}
	out.Backup = s.backupDelTurno(context.WithoutCancel(ctx), out.Resumen.TurnoID)
	s.pub.Despertar()
	return out, nil
}

// soloSuyos es el usuario cuyos cierres puede ver quien opera: el Cajero, los que abrió o cerró él; 0 = todos (RN-21).
func soloSuyos(ctx context.Context) int64 {
	if op, ok := operador.De(ctx); ok && op.Rol == operador.RolCajero {
		return op.UsuarioID
	}
	return 0
}

// esDe dice si el cierre es de ese usuario (0 = de cualquiera).
func esDe(c dominio.CierreTurno, usuario int64) bool {
	return usuario == 0 || c.AbrioID == usuario || c.CerroID == usuario
}

// UltimoCierre es lo que se muestra al abrir un turno: cuándo cerró el anterior y cuánto quedó en el cajón.
type UltimoCierre struct {
	dominio.CierreTurno
	VeDiferencia bool // false: el Cajero mira el cierre de otro
}

// UltimoCierre devuelve el último Z, sea de quien sea; nil si no hubo ninguno.
func (s *Servicio) UltimoCierre(ctx context.Context) (*UltimoCierre, error) {
	l, err := s.repo.ListarCerrados(ctx, s.base.Lector(), 1, 0)
	if err != nil || len(l) == 0 {
		return nil, err
	}
	return &UltimoCierre{CierreTurno: l[0], VeDiferencia: esDe(l[0], soloSuyos(ctx))}, nil
}

// ListarCierres devuelve los últimos Z, el más reciente primero (F6). El Cajero recibe solo los suyos.
func (s *Servicio) ListarCierres(ctx context.Context, limite int) ([]dominio.CierreTurno, error) {
	if limite <= 0 {
		limite = limiteCierres
	}
	limite = min(limite, limiteCierresMax)
	return s.repo.ListarCerrados(ctx, s.base.Lector(), limite, soloSuyos(ctx))
}

// ReimprimirCierre vuelve a imprimir un Z con "REIMPRESIÓN" (F6). Anda sin
// turno abierto; audita CIERRE_REIMPRESO. Abierto, inexistente o de otro (con un Cajero): ErrCierreNoExiste.
func (s *Servicio) ReimprimirCierre(ctx context.Context, turnoID int64) error {
	disp, ok := sesion.DispositivoDe(ctx)
	if !ok {
		return ErrSinDispositivo
	}
	if s.pub == nil {
		return errSinOutbox
	}
	err := s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		c, err := s.repo.ObtenerCierre(ctx, tx, turnoID)
		if err != nil {
			return err
		}
		if !esDe(c, soloSuyos(ctx)) {
			return dominio.ErrCierreNoExiste
		}
		usuario, err := s.repo.DuenoConPIN(ctx, tx)
		if err != nil {
			return err
		}
		usuario = operador.ID(ctx, usuario)
		if _, err := s.aud.Registrar(ctx, tx, auditoria.Entrada{
			UsuarioID: usuario, DispositivoID: disp.ID, Accion: AccionCierreReimpreso,
			Entidad: entidadTurno, EntidadID: &turnoID, Detalle: detalleReimpresion{TurnoID: turnoID},
		}); err != nil {
			return err
		}
		_, err = s.pub.Publicar(ctx, tx, EventoCajaImpresionPedida, payloadCaja{
			Tipo: ImpresionCierreZ, TurnoID: turnoID, Reimpresion: true, DispositivoID: disp.ID,
			VenceEn: s.ahoraMs().Add(VentanaImpresion),
		})
		return err
	})
	if err != nil {
		return err
	}
	s.pub.Despertar()
	return nil
}

// ImpresionCierre junta lo que hace falta para imprimir un X o un Z. En un
// turno cerrado: todo lo del turno (si hasta es nil), importes congelados y
// tickets en espera del momento del cierre. En el abierto: todo lo del turno o, con hasta, lo anotado hasta esa hora.
func (s *Servicio) ImpresionCierre(ctx context.Context, turnoID int64, hasta *time.Time) (dominio.ImpresionCierre, error) {
	var out dominio.ImpresionCierre
	err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		c, err := s.repo.ObtenerCierre(ctx, q, turnoID)
		var cerrado *dominio.CierreTurno
		switch {
		case err == nil:
			cerrado = &c
		case !errors.Is(err, dominio.ErrCierreNoExiste):
			return err
		}
		corte := s.ahoraMs()
		if cerrado != nil {
			corte = cerrado.Cierre
		}
		if hasta != nil {
			corte = hasta.UTC().Truncate(time.Millisecond)
		}
		var r dominio.ResumenTurno
		if hasta == nil {
			r, err = s.resumenEntero(ctx, q, turnoID, corte)
		} else {
			r, err = s.repo.ResumenTurno(ctx, q, turnoID, corte)
		}
		if err != nil {
			return err
		}
		if cerrado == nil {
			s.sinLotes(&r)
		}
		out = dominio.ImpresionCierre{Resumen: r, Cierre: cerrado}
		if cerrado != nil {
			if out.TicketsEnEspera, out.TicketsCancelados, err = s.repo.PausadasAlCerrar(ctx, q, turnoID); err != nil {
				return err
			}
			if out.ConciliacionesLote, err = s.repo.ListarConciliacionesLote(ctx, q, turnoID); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return dominio.ImpresionCierre{}, err
	}
	return out, nil
}
