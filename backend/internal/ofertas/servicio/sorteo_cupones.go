package servicio

// Cupones del sorteo: los de las ventas y devoluciones (en la transacción de pos), los gratis, la reimpresión y lo
// que lee el manejador que imprime (RF-100, RN-32, RN-21). La impresora nunca se llama desde acá: evento en el outbox.

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"pos/backend/internal/ofertas/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/registro"
)

// EventoCuponSorteoImpresionPedida lo publica quien pide un cupón; lo consume hardware. El payload solo lleva ids.
const EventoCuponSorteoImpresionPedida = "CuponSorteoImpresionPedida"

// PayloadCuponSorteo es el de CuponSorteoImpresionPedida.
type PayloadCuponSorteo struct {
	ImpresionID int64 `json:"impresion_sorteo_id"`
}

// motivoDevolucion es el motivo de la anulación de un número.
const motivoDevolucion = "DEVOLUCION"

var errCuponNoExiste = dominio.NuevoError(dominio.CodigoNoExiste, "Ese cupón no existe.")

// VentaSorteo es lo que pos avisa al confirmar una venta.
type VentaSorteo struct {
	VentaID, UsuarioID int64
	ConfirmadaEn       time.Time
	Base, Fiado        dinero.Centavos // pos/dominio.BaseSorteo y lo fiado
}

// EntregarTx da los números de una venta en la transacción de quien la confirma y devuelve el id de la impresión a
// pedir (0 = la venta no participa). No publica el evento: lo hace el repartidor, después del ticket. Llamarlo otra
// vez para la misma venta no suma nada.
func (s *Sorteos) EntregarTx(ctx context.Context, tx db.Ejecutor, v VentaSorteo) (int64, error) {
	if !s.d.Config().Prendido {
		return 0, nil
	}
	so, ok, err := s.d.Repo.ActivosEn(ctx, tx, v.ConfirmadaEn)
	if err != nil || !ok {
		return 0, err
	}
	n, tope := dominio.NumerosPorCompra(v.Base, so.Datos.MontoPorNumero, so.Datos.Tope)
	if n == 0 {
		return 0, nil
	}
	if _, ya, err := s.d.Repo.CuponDeVenta(ctx, tx, v.VentaID); err != nil || ya {
		return 0, err
	}
	return s.nuevoCupon(ctx, tx, CuponSorteo{SorteoID: so.ID, VentaID: v.VentaID, Base: v.Base, Fiado: v.Fiado,
		TopeAplicado: tope, UsuarioID: v.UsuarioID, CreadoEn: v.ConfirmadaEn}, n)
}

// nuevoCupon guarda el cupón, sus números y el pedido de impresión.
func (s *Sorteos) nuevoCupon(ctx context.Context, tx db.Ejecutor, c CuponSorteo, cantidad int) (int64, error) {
	var err error
	if c.ID, err = s.d.Repo.InsertarCupon(ctx, tx, c); err != nil {
		return 0, err
	}
	if err := s.d.Repo.InsertarNumeros(ctx, tx, c, cantidad); err != nil {
		return 0, err
	}
	return s.d.Repo.InsertarImpresion(ctx, tx, ImpresionSorteo{CuponID: c.ID, UsuarioID: c.UsuarioID,
		AutorizadoPor: c.AutorizadoPor, PedidoEn: s.ahora()})
}

// AjusteSorteo es lo que pos avisa al registrar una devolución de una venta.
type AjusteSorteo struct {
	VentaID, DevolucionID int64
	// Devuelto es todo lo devuelto de la venta hasta ahora, esta incluida, de lo que cuenta (pos/dominio.DevueltoSorteo).
	Devuelto dinero.Centavos
	// Anulada: la venta quedó anulada; se anulan todos.
	Anulada bool
}

// TieneCuponTx dice si esa venta tiene cupón, haya o no sorteo prendido.
func (s *Sorteos) TieneCuponTx(ctx context.Context, tx db.Ejecutor, ventaID int64) (bool, error) {
	_, ok, err := s.d.Repo.CuponDeVenta(ctx, tx, ventaID)
	return ok, err
}

// AnularTx anula, del último al primero, los números que la venta ya no paga, en la transacción de la devolución. No
// mira la llave ni el estado del sorteo: un número devuelto nunca puede ganar (RN-32).
func (s *Sorteos) AnularTx(ctx context.Context, tx db.Ejecutor, a AjusteSorteo) error {
	c, ok, err := s.d.Repo.CuponDeVenta(ctx, tx, a.VentaID)
	if err != nil || !ok {
		return err
	}
	so, err := s.leer(ctx, tx, c.SorteoID)
	if err != nil {
		return err
	}
	numeros, err := s.d.Repo.NumerosDeCupon(ctx, tx, c.ID)
	if err != nil {
		return err
	}
	validos := slices.DeleteFunc(numeros, func(n NumeroSorteo) bool { return n.Anulado })
	quedan := 0
	if !a.Anulada {
		quedan = dominio.QuedanTrasDevolver(len(validos), c.Base, a.Devuelto, so.Datos.MontoPorNumero, so.Datos.Tope)
	}
	for _, n := range validos[quedan:] {
		if err := s.d.Repo.AnularNumero(ctx, tx, n.ID, a.DevolucionID, motivoDevolucion, s.ahora()); err != nil {
			return err
		}
	}
	return nil
}

// CuponGratis da un número mientras el sorteo está en marcha; pasado el tope del día pide el PIN (CP-149). La misma
// clave devuelve el mismo cupón.
func (s *Sorteos) CuponGratis(ctx context.Context, sorteoID int64, clave string, pin registro.Secreto) (VistaCupon, int, error) {
	var vacio VistaCupon
	quien, err := quienDe(ctx)
	if err != nil {
		return vacio, 0, err
	}
	if clave == "" {
		return vacio, 0, dominio.DatosInvalidos("Falta la clave del pedido.")
	}
	cfg := s.d.Config()
	var previo int64
	var hoy int
	// preparar mira la clave, que el sorteo esté en marcha y cuántos van hoy.
	preparar := func(q db.Ejecutor) error {
		previo = 0
		c, ya, err := s.d.Repo.CuponDeClave(ctx, q, clave)
		if err != nil {
			return err
		}
		if hoy, err = s.gratisHoy(ctx, q, s.ahora()); err != nil {
			return err
		}
		if ya {
			if c.SorteoID != sorteoID {
				return dominio.DatosInvalidos("Ese pedido ya se usó.")
			}
			previo = c.ID
			return nil
		}
		so, err := s.leer(ctx, q, sorteoID)
		if err != nil {
			return err
		}
		sit, _, err := s.situacion(ctx, q, so)
		if err != nil {
			return err
		}
		if !cfg.Prendido || sit != dominio.SorteoEnMarcha {
			return errSorteoNoEnMarcha
		}
		return nil
	}
	responder := func(id int64) (VistaCupon, int, error) {
		v, err := s.cupon(ctx, id)
		return v, hoy, err
	}
	if err := s.lector(ctx, preparar); err != nil {
		return vacio, 0, err
	}
	if previo != 0 {
		return responder(previo)
	}
	pideTope := dominio.NuevoError(dominio.CodigoPINRequerido,
		fmt.Sprintf("Hoy ya salieron %d cupones gratis: ingresá el PIN del Dueño.", cfg.GratisPorDia))
	var aut *int64
	if hoy >= cfg.GratisPorDia {
		if aut, err = s.autorizar(ctx, AccionSorteoCuponGratis, quien, pin); err != nil {
			if esNegocio(err, dominio.CodigoPINRequerido) {
				return vacio, 0, pideTope
			}
			return vacio, 0, err
		}
	}
	var id int64
	err = s.d.Base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		if err := preparar(tx); err != nil || previo != 0 {
			id = previo
			return err
		}
		if hoy >= cfg.GratisPorDia && aut == nil {
			return pideTope
		}
		c := CuponSorteo{SorteoID: sorteoID, UsuarioID: quien.usuario, AutorizadoPor: aut, Clave: clave, CreadoEn: s.ahora()}
		imp, err := s.nuevoCupon(ctx, tx, c, 1)
		if err != nil {
			return err
		}
		nuevo, _, err := s.d.Repo.CuponDeClave(ctx, tx, clave)
		if err != nil {
			return err
		}
		id, hoy = nuevo.ID, hoy+1
		if _, err := s.d.Cola.Publicar(ctx, tx, EventoCuponSorteoImpresionPedida, PayloadCuponSorteo{imp}); err != nil {
			return err
		}
		return s.auditar(ctx, tx, quien, aut, AccionSorteoCuponGratis, sorteoID, map[string]any{"cupon_id": id})
	})
	if err != nil {
		return vacio, 0, err
	}
	s.d.Cola.Despertar()
	return responder(id)
}

// Reimprimir vuelve a pedir un cupón, marcado y solo con los números válidos; reemplaza al pedido que siga pendiente.
// Uno que ya salió en papel pide siempre el PIN del Dueño, aunque esté verificado (decisión 81). Uno sin imprimir no
// pide PIN ni se audita antes del ganador; después es solo del Dueño, con PIN.
func (s *Sorteos) Reimprimir(ctx context.Context, cuponID int64, clave string, pin registro.Secreto) (VistaCupon, error) {
	var vacio VistaCupon
	quien, err := quienDe(ctx)
	if err != nil {
		return vacio, err
	}
	if clave == "" {
		return vacio, dominio.DatosInvalidos("Falta la clave del pedido.")
	}
	var cupon CuponSorteo
	var ya, conGanador, salio bool
	preparar := func(q db.Ejecutor) error {
		var ok bool
		var err error
		if cupon, ok, err = s.d.Repo.LeerCupon(ctx, q, cuponID); err != nil {
			return err
		}
		if !ok {
			return errCuponNoExiste
		}
		rs, err := s.d.Repo.Resultados(ctx, q, cupon.SorteoID)
		if err != nil {
			return err
		}
		conGanador = len(rs) > 0
		if quien.cajero {
			marcha, err := s.enMarchaID(ctx, q)
			if err != nil {
				return err
			}
			if conGanador || marcha != cupon.SorteoID {
				return errSorteoSinPermiso
			}
		}
		i, repetida, err := s.d.Repo.ImpresionDeClave(ctx, q, clave)
		if err != nil {
			return err
		}
		if ya = repetida; repetida {
			if i.CuponID != cuponID {
				return dominio.DatosInvalidos("Ese pedido ya se usó.")
			}
			return nil
		}
		numeros, err := s.d.Repo.NumerosDeCupon(ctx, q, cuponID)
		if err != nil {
			return err
		}
		if !slices.ContainsFunc(numeros, func(n NumeroSorteo) bool { return !n.Anulado }) {
			return dominio.NuevoError(codigoNumeroAnulado, "Ese cupón no tiene números válidos.")
		}
		salio, err = s.d.Repo.YaImpreso(ctx, q, cuponID)
		return err
	}
	if err := s.lector(ctx, preparar); err != nil {
		return vacio, err
	}
	if ya {
		return s.cupon(ctx, cuponID)
	}
	var aut *int64
	switch {
	case salio:
		if strings.TrimSpace(string(pin)) == "" {
			return vacio, errSorteoPIN
		}
		dueno, err := s.d.PIN.VerificarSorteo(ctx, AccionSorteoCuponReimpreso, quien.usuario, quien.dispositivo, pin, true)
		if err != nil {
			return vacio, err
		}
		aut = &dueno
	case conGanador:
		if aut, err = s.autorizar(ctx, AccionSorteoCuponReimpreso, quien, pin); err != nil {
			return vacio, err
		}
	}
	err = s.d.Base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		if err := preparar(tx); err != nil || ya {
			return err
		}
		if (salio || conGanador) && aut == nil { // pudo salir mientras tanto
			return errSorteoPIN
		}
		imp, err := s.d.Repo.InsertarImpresion(ctx, tx, ImpresionSorteo{CuponID: cuponID, Reimpresion: true, Clave: clave,
			UsuarioID: quien.usuario, AutorizadoPor: aut, PedidoEn: s.ahora()})
		if err != nil {
			return err
		}
		if _, err := s.d.Cola.Publicar(ctx, tx, EventoCuponSorteoImpresionPedida, PayloadCuponSorteo{imp}); err != nil {
			return err
		}
		if aut == nil {
			return nil
		}
		return s.auditar(ctx, tx, quien, aut, AccionSorteoCuponReimpreso, cupon.SorteoID, map[string]any{"cupon_id": cuponID})
	})
	if err != nil {
		return vacio, err
	}
	s.d.Cola.Despertar()
	return s.cupon(ctx, cuponID)
}

// CuponImprimible son los datos del papel, leídos al imprimir.
type CuponImprimible struct {
	Sorteo, FechaSorteo, RetiraHasta string // días "AAAA-MM-DD"
	Premio                           []dominio.PremioSorteo
	Numeros                          []int
	NumeroTicket                     int64 // 0 = cupón gratis
	Creado                           time.Time
	Enlace                           string
	Reimpresion                      bool
}

// DatosImpresion dice si ese pedido sale y con qué. imprimir=false cierra el evento sin papel: ya salió, hay un pedido
// más nuevo del mismo cupón, no quedan números válidos o ya hay ganador (salvo una reimpresión pedida después).
func (s *Sorteos) DatosImpresion(ctx context.Context, impresionID int64) (c CuponImprimible, imprimir bool, err error) {
	var cupon CuponSorteo
	var so Sorteo
	err = s.lector(ctx, func(q db.Ejecutor) error {
		i, ok, err := s.d.Repo.LeerImpresion(ctx, q, impresionID)
		if err != nil || !ok || !i.ImpresoEn.IsZero() {
			return err
		}
		ultima, _, err := s.d.Repo.UltimaImpresion(ctx, q, i.CuponID)
		if err != nil || ultima.ID != i.ID {
			return err
		}
		if cupon, ok, err = s.d.Repo.LeerCupon(ctx, q, i.CuponID); err != nil || !ok {
			return err
		}
		numeros, err := s.d.Repo.NumerosDeCupon(ctx, q, cupon.ID)
		if err != nil {
			return err
		}
		for _, n := range numeros {
			if !n.Anulado {
				c.Numeros = append(c.Numeros, n.Numero)
			}
		}
		rs, err := s.d.Repo.Resultados(ctx, q, cupon.SorteoID)
		if err != nil {
			return err
		}
		if len(c.Numeros) == 0 || (len(rs) > 0 && (!i.Reimpresion || i.PedidoEn.Before(rs[0].ElegidoEn))) {
			return nil
		}
		if so, err = s.leer(ctx, q, cupon.SorteoID); err != nil {
			return err
		}
		c.Reimpresion, imprimir = i.Reimpresion, true
		c.RetiraHasta = retiraHasta(so, vigente(rs))
		return nil
	})
	if err != nil || !imprimir {
		return CuponImprimible{}, false, err
	}
	if c.Premio, err = s.premioConNombres(ctx, so.ID); err != nil {
		return CuponImprimible{}, false, err
	}
	if cupon.VentaID != 0 {
		ventas, err := s.d.Ventas.VentasDeCupones(ctx, []int64{cupon.VentaID})
		if err != nil {
			return CuponImprimible{}, false, err
		}
		c.NumeroTicket = ventas[cupon.VentaID].NumeroTicket
	}
	c.Sorteo, c.FechaSorteo, c.Enlace, c.Creado = so.Datos.Nombre, so.Datos.FechaSorteo, so.Datos.Enlace, cupon.CreadoEn
	return c, true, nil
}

// MarcarImpresoTx anota que el papel salió, en la transacción que cierra el evento. Repetirlo no hace nada.
func (s *Sorteos) MarcarImpresoTx(ctx context.Context, tx db.Ejecutor, impresionID int64) error {
	return s.d.Repo.MarcarImpresa(ctx, tx, impresionID, s.ahora())
}
