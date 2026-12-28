// RF-14 RF-60 RN-08 RN-18 CP-26 CP-59 @PC-5 HU-11 T-PC5-01 (tanda 2b): aplicación de ofertas en el ticket, Supr,
// vigencia y devolución con ajuste de oferta. SQLite temporal, reloj falso, ofertas y catálogo reales; el fiscal
// de la devolución es el arnés de nota_credito_entorno_test.go (WSFE falso). Nunca ARCA real.
//
// API de producción que dev-backend tiene que crear (nombres definidos por qa-pruebas; ajustar acá solo con aviso):
//
//	pos/servicio (ofertas.go):
//	  type Ofertas interface {   // puerto; nil = sin ofertas (el ticket se comporta como antes)
//	    // Aplicables: las ofertas ACTIVA vigentes ahora (reloj del servicio de ofertas) ∪ las de presentes (ids de
//	    // item_venta.oferta_id del ticket, aunque estén FINALIZADA o vencidas: lo puesto se mantiene, hueco 12),
//	    // como []dominio.OfertaTicket con los precios normales de hoy. q = la transacción del ticket.
//	    Aplicables(ctx context.Context, q db.Ejecutor, presentes []int64) ([]dominio.OfertaTicket, error)
//	    // Oferta devuelve una oferta (cualquier estado) por id: la devolución la lee tal como era al vender (AD-2).
//	    Oferta(ctx context.Context, q db.Ejecutor, id int64) (dominio.OfertaTicket, bool, error)
//	    MarcarAviso(ctx context.Context, ventaID, ofertaID int64, aceptado bool) (AvisoOferta, error)
//	    AvisoDe(ctx context.Context, q db.Ejecutor, ventaID, ofertaID int64) (AvisoOferta, bool, error)
//	  }
//	  func (s *Servicio) ConOfertas(o Ofertas) *Servicio
//	  Se aplica (dominio.Venta.AplicarOfertas + ProductoTicket.ConOferta) en escanear, pesable, por id, sumar y supr,
//	  dentro de la misma transacción. Supr de un AJUSTE con oferta_id → *dominio.Error datos_invalidos con
//	  dominio.MsgAjusteOfertaSupr (la prueba de dominio ya lo cubre; acá se ve por el servicio).
//	  Devolución: *dominio.Error código "oferta_incompleta" (409) con el mensaje del plan:
//	  «Ese producto entró en la oferta "<título>": devolvé todo lo de esa oferta junto y volvé a cobrar lo que el cliente se queda.»
//	pos/adaptadores/ofertas (nuevo paquete): Nuevo(*ofertas/servicio.Servicio) servicio.Ofertas (arma las
//	  OfertaTicket con VigentesParaCaja / Oferta del servicio de ofertas).
package servicio_test

import (
	"context"
	"errors"
	"testing"
	"time"

	catdominio "pos/backend/internal/catalogo/dominio"
	ofcatalogo "pos/backend/internal/ofertas/adaptadores/catalogo"
	ofsqlite "pos/backend/internal/ofertas/adaptadores/sqlite"
	ofusuarios "pos/backend/internal/ofertas/adaptadores/usuarios"
	ofdominio "pos/backend/internal/ofertas/dominio"
	ofservicio "pos/backend/internal/ofertas/servicio"
	posofertas "pos/backend/internal/pos/adaptadores/ofertas"
	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/operador"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/sesion"
)

// cablearOfertas arma el servicio de ofertas sobre el entorno y se lo pone al servicio de pos.
func cablearOfertas(t *testing.T, e *entornoCobro, pos *servicio.Servicio) *ofservicio.Servicio {
	t.Helper()
	svc := ofservicio.Nuevo(e.base, ofsqlite.NuevoRepositorio(e.base), ofcatalogo.Nuevo(e.cat), e.reloj, e.aud,
		ofusuarios.Nuevo(e.usu), 1500)
	pos.ConOfertas(posofertas.Nuevo(svc))
	return svc
}

// ctxDueno es el contexto del Dueño operando la Caja PC (alta de ofertas).
func ctxDueno(e *entornoCobro) context.Context {
	op := operador.Operador{UsuarioID: e.dueno, Rol: "DUENO", DispositivoID: cajaPC.ID, DuenoVerificado: true}
	return sesion.ConDispositivo(operador.Con(e.t.Context(), op), cajaPC)
}

func vigenteOf(p ofservicio.PedidoOferta) ofservicio.PedidoOferta {
	p.VigenciaDesde, p.VigenciaHasta = fechaRef.Add(-24*time.Hour), fechaRef.Add(10*24*time.Hour)
	return p
}

func unItem(prod int64, rol ofdominio.Rol) ofservicio.ItemPedido {
	return ofservicio.ItemPedido{ProductoID: prod, CantidadMilesimas: 1000, Rol: rol}
}

// yogures2x3500: 2 x $3.500 con el yogur de $1.900 (CP-26).
func yogures2x3500(prod int64) ofservicio.PedidoOferta {
	return vigenteOf(ofservicio.PedidoOferta{Titulo: "2 Yogures a $3.500", Tipo: ofdominio.TipoCantidad, CantidadMinima: 2,
		PrecioCentavos: 350_000, Items: []ofservicio.ItemPedido{unItem(prod, ofdominio.RolItem)}})
}

// hamburguesaMasPan: cruzada, la hamburguesa dispara y el pan lleva $400 menos.
func hamburguesaMasPan(hamb, pan int64) ofservicio.PedidoOferta {
	return vigenteOf(ofservicio.PedidoOferta{Titulo: "Hamburguesa + pan", Tipo: ofdominio.TipoCruzada, DescuentoCentavos: 40_000,
		Items: []ofservicio.ItemPedido{unItem(hamb, ofdominio.RolDisparador), unItem(pan, ofdominio.RolComplemento)}})
}

type resumenTicket struct {
	total   int64
	activos []dominio.ItemVenta
}

// ticket lee el ticket en curso: total y líneas activas (cantidad > 0).
func ticketEnCurso(t *testing.T, e *entornoCobro) resumenTicket {
	t.Helper()
	v, err := e.pos.TicketEnCurso(conCaja(t))
	if err != nil || v == nil {
		t.Fatalf("TicketEnCurso = %v, %v", v, err)
	}
	r := resumenTicket{total: int64(v.TotalFinalCentavos)}
	for _, it := range v.Items {
		if it.CantidadMilesimas > 0 {
			r.activos = append(r.activos, it)
		}
	}
	return r
}

func (r resumenTicket) ajustesDeOferta() (n int, suma int64) {
	for _, it := range r.activos {
		if it.Tipo == dominio.ItemAjuste && it.OfertaID != nil {
			n++
			suma += int64(it.ImporteCentavos)
		}
	}
	return n, suma
}

func (r resumenTicket) lineasConOferta() int {
	n := 0
	for _, it := range r.activos {
		if it.Tipo != dominio.ItemAjuste && it.OfertaID != nil {
			n++
		}
	}
	return n
}

func quiereError(t *testing.T, err error, codigo, mensaje string) {
	t.Helper()
	var de *dominio.Error
	if !errors.As(err, &de) || de.Codigo != codigo || (mensaje != "" && de.Mensaje != mensaje) {
		t.Fatalf("err = %v; quiero %s / %q", err, codigo, mensaje)
	}
}

// quiereErrorOferta es quiereError para los errores del módulo ofertas.
func quiereErrorOferta(t *testing.T, err error, codigo, mensaje string) {
	t.Helper()
	var de *ofdominio.Error
	if !errors.As(err, &de) || de.Codigo != codigo || (mensaje != "" && de.Mensaje != mensaje) {
		t.Fatalf("err = %v; quiero %s / %q", err, codigo, mensaje)
	}
}

// CP-59 RN-18 @PC-5 HU-11: quitar el disparador quita el descuento y el total vuelve al normal; el ajuste de
// oferta no se suprime a mano.
func TestCP59_SuprDisparadorQuitaElAjusteDeOferta(t *testing.T) {
	e := nuevoEntornoCobro(t)
	hamb := e.prepararProducto("Hamburguesa", 170_000, "7795000000011")
	pan := e.prepararProducto("Pan", 102_000, "7795000000028")
	ofs := cablearOfertas(t, e, e.pos)
	if _, err := ofs.Crear(ctxDueno(e), hamburguesaMasPan(hamb.ID, pan.ID)); err != nil {
		t.Fatalf("Crear cruzada: %v", err)
	}

	e.escanear("7795000000011", 1)
	e.escanear("7795000000028", 1)
	r := ticketEnCurso(t, e)
	n, suma := r.ajustesDeOferta()
	if r.total != 232_000 || n != 1 || suma != -40_000 { // $1.700 + $1.020 - $400
		t.Fatalf("ticket = total %d, ajustes de oferta %d por %d; quiero $2.320, uno por -$400", r.total, n, suma)
	}
	var ajusteID, hambID int64
	for _, it := range r.activos {
		switch {
		case it.Tipo == dominio.ItemAjuste:
			ajusteID = it.ID
			if it.ItemAjustadoID == nil || it.OfertaID == nil {
				t.Fatalf("ajuste %+v: quiero item_ajustado_id (el pan) y oferta_id", it)
			}
		case it.Descripcion == "Hamburguesa":
			hambID = it.ID
		}
	}

	// El ajuste de oferta no se suprime a mano.
	_, err := e.pos.SuprimirItem(conCaja(t), ajusteID)
	quiereError(t, err, dominio.CodigoDatosInvalidos, dominio.MsgAjusteOfertaSupr)
	if got := ticketEnCurso(t, e).total; got != 232_000 {
		t.Fatalf("total tras Supr rechazado = %d; quiero 232000 (sin cambios)", got)
	}

	// Supr del disparador: el descuento se va solo y el total es el normal del pan.
	if _, err := e.pos.SuprimirItem(conCaja(t), hambID); err != nil {
		t.Fatalf("Supr hamburguesa: %v", err)
	}
	r = ticketEnCurso(t, e)
	if n, _ := r.ajustesDeOferta(); r.total != 102_000 || n != 0 {
		t.Fatalf("ticket sin disparador = total %d, ajustes %d; quiero $1.020 y 0", r.total, n)
	}
	if n := e.contar(`SELECT count(*) FROM item_venta WHERE tipo = 'AJUSTE' AND oferta_id IS NOT NULL AND cantidad_milesimas = 0`); n != 1 {
		t.Errorf("ajuste anulado (cantidad 0, sin DELETE) = %d; quiero 1", n)
	}

	// Volver a escanear el disparador devuelve el descuento.
	e.escanear("7795000000011", 1)
	if r = ticketEnCurso(t, e); r.total != 232_000 {
		t.Fatalf("total con el disparador de nuevo = %d; quiero 232000", r.total)
	}
}

// CP-26 huecos 1 y 12 @PC-5: borrador no aplica; vencida no aplica pero lo ya puesto queda; finalizar corta de
// raíz las ventas nuevas y respeta lo puesto.
func TestOfertas_VigenciaYEstados(t *testing.T) {
	const codYogur, codPan = "7795000000042", "7795000000059"
	arma := func(t *testing.T, ped func(prod int64) ofservicio.PedidoOferta) (*entornoCobro, *ofservicio.Servicio, ofservicio.Oferta) {
		e := nuevoEntornoCobro(t)
		yogur := e.prepararProducto("Yogur", 190_000, codYogur)
		e.prepararProducto("Pan lactal", 102_000, codPan)
		ofs := cablearOfertas(t, e, e.pos)
		o, err := ofs.Crear(ctxDueno(e), ped(yogur.ID))
		if err != nil {
			t.Fatalf("Crear: %v", err)
		}
		return e, ofs, o
	}
	dosYogures := func(e *entornoCobro) resumenTicket {
		e.escanear(codYogur, 1)
		e.escanear(codYogur, 1)
		return ticketEnCurso(t, e)
	}
	cancelar := func(e *entornoCobro) {
		if _, err := e.pos.CancelarTicket(conCaja(t), "prueba"); err != nil {
			t.Fatalf("CancelarTicket: %v", err)
		}
	}

	t.Run("borrador no aplica; activada, sí", func(t *testing.T) {
		e, ofs, o := arma(t, func(p int64) ofservicio.PedidoOferta {
			ped := yogures2x3500(p)
			ped.Estado = ofservicio.EstadoBorrador
			return ped
		})
		r := dosYogures(e)
		if n, _ := r.ajustesDeOferta(); r.total != 380_000 || n != 0 || r.lineasConOferta() != 0 {
			t.Fatalf("con la oferta en borrador: total %d, ajustes %d; quiero $3.800 y sin oferta", r.total, n)
		}
		cancelar(e)
		if _, err := ofs.Activar(ctxDueno(e), o.ID, ofservicio.Forzado{}); err != nil {
			t.Fatalf("Activar: %v", err)
		}
		r = dosYogures(e)
		if n, suma := r.ajustesDeOferta(); r.total != 350_000 || n != 1 || suma != -30_000 || r.lineasConOferta() == 0 {
			t.Fatalf("con la oferta activa: total %d, ajustes %d por %d; quiero $3.500 con oferta_id en la línea", r.total, n, suma)
		}
	})

	t.Run("vencida no aplica pero lo puesto queda", func(t *testing.T) {
		e, _, _ := arma(t, func(p int64) ofservicio.PedidoOferta {
			ped := yogures2x3500(p)
			ped.VigenciaHasta = fechaRef.Add(time.Hour)
			return ped
		})
		if r := dosYogures(e); r.total != 350_000 {
			t.Fatalf("antes de vencer: total %d; quiero 350000", r.total)
		}
		e.reloj.Avanzar(2 * time.Hour)
		e.escanear(codYogur, 1) // tercer yogur ya vencida: a precio normal
		r := ticketEnCurso(t, e)
		if n, suma := r.ajustesDeOferta(); r.total != 540_000 || n != 1 || suma != -30_000 { // $3.500 + $1.900
			t.Fatalf("tras vencer: total %d, ajustes %d por %d; quiero $5.400 con el descuento de lo puesto", r.total, n, suma)
		}
		cancelar(e)
		if r := dosYogures(e); r.total != 380_000 || r.lineasConOferta() != 0 {
			t.Fatalf("ticket nuevo vencida: total %d; quiero $3.800 sin oferta", r.total)
		}
	})

	t.Run("finalizar: lo puesto queda, lo nuevo va a precio normal", func(t *testing.T) {
		e, ofs, o := arma(t, yogures2x3500)
		if r := dosYogures(e); r.total != 350_000 {
			t.Fatalf("total %d; quiero 350000", r.total)
		}
		if f, err := ofs.Finalizar(ctxDueno(e), o.ID); err != nil || f.Estado != ofservicio.EstadoFinalizada {
			t.Fatalf("Finalizar = %+v, %v", f, err)
		}
		e.escanear(codPan, 1) // otro cambio del ticket: lo puesto se mantiene
		r := ticketEnCurso(t, e)
		if n, suma := r.ajustesDeOferta(); r.total != 452_000 || n != 1 || suma != -30_000 {
			t.Fatalf("tras finalizar: total %d, ajustes %d por %d; quiero $4.520 con el descuento puesto", r.total, n, suma)
		}
		cancelar(e)
		if r := dosYogures(e); r.total != 380_000 || r.lineasConOferta() != 0 {
			t.Fatalf("ticket nuevo tras finalizar: total %d; quiero $3.800 sin oferta", r.total)
		}
	})
}

// linea devuelve el id de la línea de producto (no ajuste) de la venta cuya descripción empieza con nombre.
func (e *entornoNC) linea(ventaID int64, nombre string) int64 {
	e.t.Helper()
	var id int64
	if err := e.base.Lector().QueryRowContext(e.t.Context(), `SELECT id FROM item_venta WHERE venta_id = ? AND tipo <> 'AJUSTE'
		AND cantidad_milesimas > 0 AND descripcion LIKE ? || '%' ORDER BY id LIMIT 1`, ventaID, nombre).Scan(&id); err != nil {
		e.t.Fatalf("línea %q de la venta %d: %v", nombre, ventaID, err)
	}
	return id
}

func (e *entornoNC) producto(nombre string, precio int64, cod string) catdominio.Producto {
	p := e.prepararProducto(nombre, precio, cod)
	e.prods[nombre] = cod
	return p
}

func devolverLinea(venta, linea, milesimas int64) servicio.DevolverVentaPedido {
	return servicio.DevolverVentaPedido{VentaID: venta, Items: []dominio.ItemDevolucionSolicitado{{ItemID: linea, CantidadMilesimas: dinero.Milesimas(milesimas)}}}
}

func msgIncompleta(titulo string) string {
	return `Ese producto entró en la oferta "` + titulo + `": devolvé todo lo de esa oferta junto y volvé a cobrar lo que el cliente se queda.`
}

// AD-2 AD-5 RN-18 RN-08 ADR 0044 @PC-5: devolución con ajuste de oferta, PRECIO parcial y oferta con ventas.
func TestDevolucion_ConAjusteDeOferta(t *testing.T) {
	yogur := itemNC{"Yogur", 190_000}

	t.Run("CANTIDAD: devolver 1 de 2 → oferta_incompleta; devolver los 2 → $3.500 exactos y NC $3.500", func(t *testing.T) {
		e := nuevoEntornoNC(t, true)
		p := e.producto("Yogur", 190_000, "7795100000011")
		ofs := cablearOfertas(t, e.entornoCobro, e.pos)
		if _, err := ofs.Crear(ctxDueno(e.entornoCobro), yogures2x3500(p.ID)); err != nil {
			t.Fatal(err)
		}
		v := e.vender([]itemNC{yogur, yogur}, e.transf(350_000))
		e.drenar()
		f := e.facturas(v.ID)[0]
		if f.Monto != 350_000 {
			t.Fatalf("factura = %d; quiero 350000 (lo cobrado con la oferta)", f.Monto)
		}
		l := e.linea(v.ID, "Yogur")
		e.debeFallar(devolverLinea(v.ID, l, 1000), "oferta_incompleta", msgIncompleta("2 Yogures a $3.500"))

		res := e.debeDevolver(devolverLinea(v.ID, l, 2000))
		if res.Devolucion.MontoCentavos != 350_000 || res.Venta == nil || res.Venta.Estado != dominio.VentaAnulada {
			t.Fatalf("devolución = %+v; quiero $3.500 exactos y venta Anulada", res)
		}
		if len(res.NotasCredito) != 1 || res.NotasCredito[0].MontoCentavos != 350_000 || res.NotasCredito[0].ComprobanteID != f.ID {
			t.Fatalf("NotasCredito = %+v; quiero una de $3.500 contra la factura", res.NotasCredito)
		}
		e.drenar()
		if got := e.sumaNCConCAE(f.ID); got != 350_000 || e.estadoCbte(f.ID) != "AnuladaConNC" {
			t.Errorf("NC con CAE = %d, factura %s; quiero 350000 y AnuladaConNC", got, e.estadoCbte(f.ID))
		}
	})

	t.Run("CRUZADA: ni el pan ni la hamburguesa solos; la devolución total sí", func(t *testing.T) {
		e := nuevoEntornoNC(t, true)
		h := e.producto("Hamburguesa", 170_000, "7795100000028")
		p := e.producto("Pan", 102_000, "7795100000035")
		ofs := cablearOfertas(t, e.entornoCobro, e.pos)
		if _, err := ofs.Crear(ctxDueno(e.entornoCobro), hamburguesaMasPan(h.ID, p.ID)); err != nil {
			t.Fatal(err)
		}
		v := e.vender([]itemNC{{"Hamburguesa", 170_000}, {"Pan", 102_000}}, e.transf(232_000))
		e.drenar()
		msg := msgIncompleta("Hamburguesa + pan")
		e.debeFallar(devolverLinea(v.ID, e.linea(v.ID, "Pan"), 1000), "oferta_incompleta", msg)
		e.debeFallar(devolverLinea(v.ID, e.linea(v.ID, "Hamburguesa"), 1000), "oferta_incompleta", msg)

		res := e.debeDevolver(servicio.DevolverVentaPedido{VentaID: v.ID, Total: true})
		if res.Devolucion.MontoCentavos != 232_000 || len(res.NotasCredito) != 1 || res.NotasCredito[0].MontoCentavos != 232_000 {
			t.Fatalf("devolución total = %+v; quiero $2.320 y una NC de $2.320", res)
		}
	})

	t.Run("PRECIO: la devolución parcial sigue como siempre", func(t *testing.T) {
		e := nuevoEntornoNC(t, true)
		p := e.producto("Yogur frutilla", 190_000, "7795100000042")
		ofs := cablearOfertas(t, e.entornoCobro, e.pos)
		ped := vigenteOf(ofservicio.PedidoOferta{Titulo: "Yogur frutilla $1.500", Tipo: ofdominio.TipoPrecio, PrecioCentavos: 150_000,
			Items: []ofservicio.ItemPedido{unItem(p.ID, ofdominio.RolItem)}})
		if _, err := ofs.Crear(ctxDueno(e.entornoCobro), ped); err != nil {
			t.Fatal(err)
		}
		v := e.vender([]itemNC{{"Yogur frutilla", 190_000}, {"Yogur frutilla", 190_000}}, e.transf(300_000))
		e.drenar()
		res := e.debeDevolver(devolverLinea(v.ID, e.linea(v.ID, "Yogur frutilla"), 1000))
		if res.Devolucion.MontoCentavos != 150_000 || len(res.NotasCredito) != 1 || res.NotasCredito[0].MontoCentavos != 150_000 ||
			res.Venta == nil || res.Venta.Estado != dominio.VentaDevueltaParcial {
			t.Fatalf("devolución parcial = %+v; quiero $1.500 (precio de la oferta), una NC de $1.500 y DevueltaParcial", res)
		}
	})

	t.Run("PUT de una oferta con ventas: solo título y acortar la vigencia", func(t *testing.T) {
		e := nuevoEntornoNC(t, true)
		p := e.producto("Yogur", 190_000, "7795100000059")
		ofs := cablearOfertas(t, e.entornoCobro, e.pos)
		ped := yogures2x3500(p.ID)
		o, err := ofs.Crear(ctxDueno(e.entornoCobro), ped)
		if err != nil {
			t.Fatal(err)
		}
		e.vender([]itemNC{yogur, yogur}, e.transf(350_000))
		const msg = "Esa oferta ya tuvo ventas: terminala y creá una nueva."

		cambio := ped
		cambio.PrecioCentavos = 340_000
		_, err = ofs.Modificar(ctxDueno(e.entornoCobro), o.ID, cambio)
		quiereErrorOferta(t, err, "oferta_con_ventas", msg)
		cambio = ped
		cambio.CantidadMinima = 3
		_, err = ofs.Modificar(ctxDueno(e.entornoCobro), o.ID, cambio)
		quiereErrorOferta(t, err, "oferta_con_ventas", msg)
		cambio = ped
		cambio.VigenciaHasta = ped.VigenciaHasta.Add(24 * time.Hour) // alargar tampoco
		_, err = ofs.Modificar(ctxDueno(e.entornoCobro), o.ID, cambio)
		quiereErrorOferta(t, err, "oferta_con_ventas", msg)

		cambio = ped
		cambio.Titulo = "2 Yogures (promo de diciembre)"
		cambio.VigenciaHasta = fechaRef.Add(5 * 24 * time.Hour) // acortar, no antes de ahora
		g, err := ofs.Modificar(ctxDueno(e.entornoCobro), o.ID, cambio)
		if err != nil || g.Titulo != cambio.Titulo || !g.VigenciaHasta.Equal(cambio.VigenciaHasta) || g.PrecioCentavos != 350_000 {
			t.Fatalf("Modificar título y vigencia = %+v, %v; quiero ok con el precio intacto", g, err)
		}
	})
}

// RF-14 (T-NUE-33): dos ofertas sobre el yogur; la caja aplica la que más conviene y devolver a medias se frena.
func TestOfertasQueSePisan_EnLaCaja(t *testing.T) {
	e := nuevoEntornoCobro(t)
	y := e.prepararProducto("Yogur", 190_000, "7790387000040")
	svc := cablearOfertas(t, e, e.pos)
	if _, err := svc.Crear(ctxDueno(e), yogures2x3500(y.ID)); err != nil { // ahorra $300 cada dos
		t.Fatal(err)
	}
	precio := vigenteOf(ofservicio.PedidoOferta{Titulo: "Yogur a $1.800", Tipo: ofdominio.TipoPrecio, PrecioCentavos: 180_000,
		Items: []ofservicio.ItemPedido{unItem(y.ID, ofdominio.RolItem)}})
	if _, err := svc.Crear(ctxDueno(e), precio); err != nil {
		t.Fatal(err)
	}
	if v := e.escanear("7790387000040", 1); v.TotalFinalCentavos != 180_000 {
		t.Fatalf("una unidad: %d; quiero 180.000", v.TotalFinalCentavos)
	}
	if v := e.escanear("7790387000040", 1); v.TotalFinalCentavos != 350_000 {
		t.Fatalf("dos: %d; quiero 350.000 (2 x)", v.TotalFinalCentavos)
	}
	if v := e.escanear("7790387000040", 1); v.TotalFinalCentavos != 530_000 {
		t.Fatalf("tres: %d; quiero 530.000 (2 x más una a $1.800)", v.TotalFinalCentavos)
	}
	venta := e.cobrar(dominio.TramoCobro{Medio: dominio.MedioEfectivo, MontoCentavos: 530_000, EfectivoRecibidoCentavos: cent(530_000)}).Venta
	var linea int64
	for _, it := range venta.Items {
		if it.Tipo == dominio.ItemProducto && it.CantidadMilesimas > 0 {
			linea = it.ID
			break
		}
	}
	_, err := e.pos.RegistrarDevolucion(conCaja(t), servicio.DevolverVentaPedido{VentaID: venta.ID, Motivo: "Vencido",
		Items: []dominio.ItemDevolucionSolicitado{{ItemID: linea, CantidadMilesimas: 1000}}, PIN: registro.Secreto(pinDuenoPrueba)})
	var de *dominio.Error
	if !errors.As(err, &de) || de.Codigo != dominio.CodigoOfertaIncompleta {
		t.Fatalf("devolución a medias: %v; quiero oferta_incompleta", err)
	}
}
