// RF-14 RF-30 RF-63 RN-06 RN-18 CP-88 CP-89 (la parte de la caja) @PC-5 HU-11, propuesta 0130 (T-NUE-135): ofertas por
// kilo en los tres caminos (recuadro, PLU escrito y etiqueta de la balanza). SQLite temporal, reloj falso.
package servicio_test

import (
	"testing"
	"time"

	catdominio "pos/backend/internal/catalogo/dominio"
	ofdominio "pos/backend/internal/ofertas/dominio"
	ofservicio "pos/backend/internal/ofertas/servicio"
	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/registro"
)

const (
	etiquetaTomate1600 = "2000300016006" // PLU 300, valor 1600: $1.600 o 1,600 kg según el formato
	codPanKilo         = "7795000000059"
)

type entornoKilo struct {
	*entornoCobro
	ofs    *ofservicio.Servicio
	tomate int64
}

// nuevoEntornoKilo: tomate PLU 300 a $2.000/kg con costo $1.000/kg (CP-88), turno abierto y etiquetas con importe.
func nuevoEntornoKilo(t *testing.T) *entornoKilo {
	t.Helper()
	e := &entornoKilo{entornoCobro: nuevoEntornoCobro(t)}
	var cat int64
	if err := e.base.Lector().QueryRowContext(t.Context(), `SELECT c.id FROM categoria c JOIN rubro r ON r.id = c.rubro_id
		WHERE r.nombre = 'Verdulería' ORDER BY c.id LIMIT 1`).Scan(&cat); err != nil {
		t.Fatal(err)
	}
	p, err := e.cat.CrearProducto(conCaja(t), catdominio.DatosProducto{Nombre: "Tomate", CategoriaID: cat, Tipo: catdominio.TipoPesable,
		PLU: ptr(int64(300)), CostoCentavos: 100_000, PrecioKgCentavos: cent(200_000)})
	if err != nil {
		t.Fatal(err)
	}
	e.tomate = p.ID
	e.ofs = cablearOfertas(t, e.entornoCobro, e.pos)
	e.pos.FijarFormatoBalanza(formatoImporte())
	return e
}

// kiloA es la oferta de precio del tomate, vigente desde ayer.
func (e *entornoKilo) kiloA(precio dinero.Centavos) ofservicio.PedidoOferta {
	return vigenteOf(ofservicio.PedidoOferta{Titulo: "Tomate a " + dinero.FormatearPantalla(precio), Tipo: ofdominio.TipoPrecio,
		PrecioCentavos: precio, Items: []ofservicio.ItemPedido{unItem(e.tomate, ofdominio.RolItem)}})
}

func (e *entornoKilo) crear(p ofservicio.PedidoOferta) ofservicio.Oferta {
	e.t.Helper()
	o, err := e.ofs.Crear(ctxDueno(e.entornoCobro), p)
	if err != nil {
		e.t.Fatalf("Crear(%s): %v", p.Titulo, err)
	}
	return o
}

// ultima es la última línea que no es AJUSTE, con el descuento de ofertas que lleva encima.
func (e *entornoKilo) ultima(v dominio.Venta, err error) (l dominio.ItemVenta, descuento dinero.Centavos) {
	e.t.Helper()
	if err != nil {
		e.t.Fatal(err)
	}
	for _, it := range v.Items {
		if it.Tipo != dominio.ItemAjuste && it.CantidadMilesimas > 0 {
			l = it
		}
	}
	for _, it := range v.Items {
		if it.Tipo == dominio.ItemAjuste && it.CantidadMilesimas > 0 && it.ItemAjustadoID != nil && *it.ItemAjustadoID == l.ID {
			descuento += it.ImporteCentavos
		}
	}
	return l, descuento
}

func (e *entornoKilo) gramos(g int64) (dominio.ItemVenta, dinero.Centavos) {
	e.t.Helper()
	return e.ultima(e.pos.AgregarPesable(conCaja(e.t), servicio.AgregarPesablePedido{ProductoID: e.tomate, GramosMilesimas: ptr(dinero.Milesimas(g))}))
}

func (e *entornoKilo) importe(c int64) (dominio.ItemVenta, dinero.Centavos) {
	e.t.Helper()
	return e.ultima(e.pos.AgregarPesable(conCaja(e.t), servicio.AgregarPesablePedido{ProductoID: e.tomate, ImporteCentavos: cent(c)}))
}

func (e *entornoKilo) etiqueta() (dominio.ItemVenta, dinero.Centavos) {
	e.t.Helper()
	return e.ultima(e.pos.EscanearCodigo(conCaja(e.t), lector(etiquetaTomate1600)))
}

func quiereLinea(t *testing.T, caso string, l dominio.ItemVenta, gramos, precioKg, importe int64, oferta *int64) {
	t.Helper()
	if int64(l.CantidadMilesimas) != gramos || int64(l.PrecioUnitarioCentavos) != precioKg || int64(l.ImporteCentavos) != importe {
		t.Errorf("%s: %d g a %d = %d; quiero %d g a %d = %d", caso, l.CantidadMilesimas, l.PrecioUnitarioCentavos, l.ImporteCentavos, gramos, precioKg, importe)
	}
	if (l.OfertaID == nil) != (oferta == nil) || (oferta != nil && *l.OfertaID != *oferta) {
		t.Errorf("%s: oferta de la línea = %v; quiero %v", caso, l.OfertaID, oferta)
	}
}

// CP-88 HU-11 «Oferta por kilo pesada en la caja»: 800 g = $1.200 y $1.500 = 1 kg, por el recuadro y por PLU; al
// terminar la vigencia vuelve al precio normal y lo ya cargado conserva el suyo (RN-18).
func TestCP88_OfertaPorKiloEnLaCaja(t *testing.T) {
	e := nuevoEntornoKilo(t)
	ped := e.kiloA(150_000)
	ped.VigenciaHasta = fechaRef.Add(time.Hour)
	o := e.crear(ped)

	l, d := e.gramos(800)
	quiereLinea(t, "recuadro 800 g", l, 800, 150_000, 120_000, &o.ID)
	l2, d2 := e.importe(150_000)
	quiereLinea(t, "recuadro $1.500", l2, 1000, 150_000, 150_000, &o.ID)
	g := dinero.Milesimas(800)
	l3, d3 := e.ultima(e.pos.EscanearCodigo(conCaja(t), servicio.EscanearPedido{Codigo: "300", Origen: dominio.OrigenTeclado, Multiplicador: 1, GramosMilesimas: &g}))
	quiereLinea(t, "PLU 800 g", l3, 800, 150_000, 120_000, &o.ID)
	if d != 0 || d2 != 0 || d3 != 0 {
		t.Errorf("una oferta sola va en el precio, sin AJUSTE: %d %d %d", d, d2, d3)
	}

	e.reloj.Avanzar(2 * time.Hour)
	l, _ = e.gramos(800)
	quiereLinea(t, "vencida", l, 800, 200_000, 160_000, nil)
	if r := ticketEnCurso(t, e.entornoCobro); r.total != 120_000+150_000+120_000+160_000 {
		t.Errorf("total = %d; lo ya cargado conserva su precio", r.total)
	}
}

// CP-89 HU-11 «Etiqueta de balanza durante una oferta por kilo»: con importe se cobra lo impreso, antes, durante y
// después; con peso, al precio que rige.
func TestCP89_EtiquetaDuranteOfertaPorKilo(t *testing.T) {
	e := nuevoEntornoKilo(t)
	ped := e.kiloA(150_000)
	ped.VigenciaDesde, ped.VigenciaHasta = fechaRef.Add(time.Hour), fechaRef.Add(3*time.Hour)
	o := e.crear(ped)
	total := int64(0)
	for _, c := range []struct {
		caso     string
		gramos   int64
		precioKg int64
		oferta   *int64
	}{{"antes", 800, 200_000, nil}, {"durante", 1067, 150_000, &o.ID}, {"después", 800, 200_000, nil}} {
		l, d := e.etiqueta()
		quiereLinea(t, "importe "+c.caso, l, c.gramos, c.precioKg, 160_000, c.oferta)
		total += 160_000
		if r := ticketEnCurso(t, e.entornoCobro); d != 0 || r.total != total {
			t.Errorf("importe %s: descuento %d, total %d; quiero 0 y %d", c.caso, d, r.total, total)
		}
		e.reloj.Avanzar(2 * time.Hour)
	}
	e.pos.FijarFormatoBalanza(formatoPeso())
	l, _ := e.etiqueta()
	quiereLinea(t, "peso, vencida", l, 1600, 200_000, 320_000, nil)
	e.crear(func() ofservicio.PedidoOferta {
		p := e.kiloA(150_000)
		p.VigenciaHasta = fechaRef.Add(240 * time.Hour)
		return p
	}())
	l, _ = e.etiqueta()
	if l.PrecioUnitarioCentavos != 150_000 || l.ImporteCentavos != 240_000 {
		t.Errorf("peso, vigente: %d a %d; quiero 240000 a 150000", l.ImporteCentavos, l.PrecioUnitarioCentavos)
	}
}

// RN-18: con dos ofertas por kilo rige la de menor precio. Por gramos el descuento va en AJUSTE; por importe la línea
// toma la más barata y no suma otra. Vencidas con el ticket en espera, lo cargado queda igual y lo nuevo no las toma.
func TestOfertasPorKiloQueSePisan_EnLaCaja(t *testing.T) {
	e := nuevoEntornoKilo(t)
	cara, barata := e.kiloA(170_000), e.kiloA(150_000)
	cara.VigenciaHasta, barata.VigenciaHasta = fechaRef.Add(time.Hour), fechaRef.Add(time.Hour)
	cara.VigenciaDesde = fechaRef.Add(-time.Hour) // la más reciente no es la que conviene
	e.crear(cara)
	b := e.crear(barata)

	l, d := e.gramos(800)
	quiereLinea(t, "gramos", l, 800, 200_000, 160_000, nil)
	if d != -40_000 {
		t.Errorf("descuento por gramos = %d; quiero -40000", d)
	}
	l, d = e.importe(150_000)
	quiereLinea(t, "importe", l, 1000, 150_000, 150_000, &b.ID)
	if d != 0 {
		t.Errorf("la línea por importe sumó otro descuento: %d", d)
	}
	l, d = e.etiqueta()
	quiereLinea(t, "etiqueta", l, 1067, 150_000, 160_000, &b.ID)
	if d != 0 {
		t.Errorf("la etiqueta sumó otro descuento: %d", d)
	}
	const cargado = 120_000 + 150_000 + 160_000
	if _, err := e.pos.PausarTicketEnCurso(conCaja(t)); err != nil {
		t.Fatal(err)
	}
	e.reloj.Avanzar(2 * time.Hour)
	var id int64
	if err := e.base.Lector().QueryRowContext(t.Context(), "SELECT id FROM venta WHERE estado = 'Pausada'").Scan(&id); err != nil {
		t.Fatal(err)
	}
	if _, err := e.pos.RetomarTicketEnEspera(conCaja(t), id); err != nil {
		t.Fatal(err)
	}
	if r := ticketEnCurso(t, e.entornoCobro); r.total != cargado {
		t.Errorf("retomado = %d; quiero %d", r.total, cargado)
	}
	if l, d = e.etiqueta(); l.ImporteCentavos != 160_000 || d != 0 {
		t.Errorf("etiqueta después de vencer: %d con %d", l.ImporteCentavos, d)
	}
	if l, d = e.gramos(800); l.ImporteCentavos != 160_000 || d != 0 {
		t.Errorf("800 g después de vencer: %d con %d; quiero el precio normal", l.ImporteCentavos, d)
	}
	if r := ticketEnCurso(t, e.entornoCobro); r.total != cargado+160_000+160_000 {
		t.Errorf("total = %d; quiero %d", r.total, cargado+320_000)
	}
}

// RN-18 AD-2 (ADR 0125): el descuento por kilo es por gramo, así que cada pesada se devuelve sola, entera o en parte, por
// lo que se pagó: con una oferta (va en el precio) y con dos que se pisan (va en AJUSTE).
func TestDevolucion_ConOfertaPorKilo(t *testing.T) {
	for _, c := range []struct {
		caso    string
		ofertas []dinero.Centavos
	}{{"una oferta", []dinero.Centavos{150_000}}, {"dos que se pisan", []dinero.Centavos{170_000, 150_000}}} {
		t.Run(c.caso, func(t *testing.T) {
			e := nuevoEntornoKilo(t)
			for _, p := range c.ofertas {
				e.crear(e.kiloA(p))
			}
			pesada, _ := e.gramos(800) // $1.200
			otra, _ := e.gramos(400)   // $600
			bolsa, _ := e.importe(150_000)
			const total = 120_000 + 60_000 + 150_000
			venta := e.cobrar(dominio.TramoCobro{Medio: dominio.MedioEfectivo, MontoCentavos: total, EfectivoRecibidoCentavos: cent(total)}).Venta
			for _, d := range []struct {
				caso                  string
				linea, gramos, quiere int64
			}{{"la cargada por importe", bolsa.ID, 1000, 150_000}, {"una de dos pesadas", otra.ID, 400, 60_000}, {"la mitad de una pesada", pesada.ID, 400, 60_000}} {
				res, err := e.pos.RegistrarDevolucion(conCaja(t), servicio.DevolverVentaPedido{VentaID: venta.ID, Motivo: "Vencido",
					Items: []dominio.ItemDevolucionSolicitado{{ItemID: d.linea, CantidadMilesimas: dinero.Milesimas(d.gramos)}}, PIN: registro.Secreto(pinDuenoPrueba)})
				if err != nil {
					t.Errorf("%s: %v", d.caso, err)
				} else if int64(res.Devolucion.MontoCentavos) != d.quiere {
					t.Errorf("%s: devolvió %d; quiero %d", d.caso, res.Devolucion.MontoCentavos, d.quiere)
				}
			}
		})
	}
}

// RN-06: una etiqueta ya cargada no recibe descuento aunque después empiecen dos ofertas por kilo.
func TestEtiquetaCargadaAntesDeDosOfertasPorKilo(t *testing.T) {
	e := nuevoEntornoKilo(t)
	for _, precio := range []dinero.Centavos{170_000, 150_000} {
		p := e.kiloA(precio)
		p.VigenciaDesde = fechaRef.Add(time.Hour)
		e.crear(p)
	}
	e.prepararProducto("Pan", 100_000, codPanKilo)
	e.etiqueta()
	e.reloj.Avanzar(2 * time.Hour)
	e.escanear(codPanKilo, 1)
	if r := ticketEnCurso(t, e.entornoCobro); r.total != 260_000 {
		t.Errorf("total = %d; quiero 260000: la etiqueta vale lo impreso", r.total)
	}
}

// RN-18: por kilo y venta cruzada comparten el tomate; cada gramo entra en una sola y va la que más conviene.
func TestOfertaPorKiloYCruzadaSePisan(t *testing.T) {
	e := nuevoEntornoKilo(t)
	pan := e.prepararProducto("Pan", 100_000, codPanKilo)
	e.crear(e.kiloA(150_000))
	e.crear(vigenteOf(ofservicio.PedidoOferta{Titulo: "Pan con tomate", Tipo: ofdominio.TipoCruzada, DescuentoCentavos: 70_000,
		Items: []ofservicio.ItemPedido{unItem(pan.ID, ofdominio.RolDisparador), unItem(e.tomate, ofdominio.RolComplemento)}}))
	if _, d := e.gramos(1000); d != -50_000 {
		t.Errorf("solo tomate: %d; quiero -50000 (oferta por kilo)", d)
	}
	e.escanear(codPanKilo, 1)
	if r := ticketEnCurso(t, e.entornoCobro); r.total != 230_000 {
		t.Errorf("con pan = %d; quiero 230000: -$700 de la cruzada, sin sumar los $500", r.total)
	}
}

// RF-30 RN-06: el consultor deriva los gramos (o el importe) de una etiqueta con el precio que rige.
func TestConsultorEtiqueta_ConOfertaPorKilo(t *testing.T) {
	e := nuevoEntornoKilo(t)
	e.crear(e.kiloA(150_000))
	p, err := e.pos.ConsultarPrecio(conCaja(t), etiquetaTomate1600, dominio.OrigenLector)
	if err != nil {
		t.Fatal(err)
	}
	if p.GramosEtiquetaMilesimas == nil || *p.GramosEtiquetaMilesimas != 1067 || *p.ImporteEtiquetaCentavos != 160_000 ||
		*p.PrecioKgCentavos != 200_000 || p.EnOferta == nil || p.EnOferta.PrecioCentavos != 150_000 {
		t.Errorf("con importe: %+v", p)
	}
	e.pos.FijarFormatoBalanza(formatoPeso())
	if p, err = e.pos.ConsultarPrecio(conCaja(t), etiquetaTomate1600, dominio.OrigenLector); err != nil || *p.ImporteEtiquetaCentavos != 240_000 {
		t.Errorf("con peso: %+v, %v", p, err)
	}
}
