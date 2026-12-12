// RF-54 RN-04 RN-09 RN-11 RN-16 CP-08 CP-28 @PC-3 HU-08 (T-PC3-05, tanda 2a): validaciones al abrir el cobro.
// SQLite temporal, outbox real, reloj falso y Mercado Pago falso; ARCA no interviene.
//
// Contrato fijado (stubs en servicio/stubs_t_pc3_05_2a.go y campos nuevos en los cuatro pedidos de cobro):
//
//	servicio.ReceptorPedido{DocTipo int; DocNro string; CondicionIVA int}
//	CobrarPedido / PedidoCobroQR / PedidoCobroPoint / PedidoCobroTransferencia suman Receptor *ReceptorPedido y ConfirmoRubro bool
//	(*Servicio).ConTopeReceptor(tope func() dinero.Centavos, exige func(monto, tope dinero.Centavos) bool) *Servicio // RN-09 en vivo; 0 = sin tope (regla inyectada: corrección H3)
//	El puerto CuitsFacturables suma RubrosHabilitados(ctx, q, cuit) ([]int64, error) (vacío = todos los rubros) y
//	CondicionesIVA(ctx, q) ([]int, error) (vacío = respaldo {1,4,5,6}); el fake de esta prueba ya los implementa.
//	Códigos de error (dominio.Error): rubro_no_habilitado, falta_receptor, receptor_fijado.
//	venta.receptor_doc_tipo/_doc_nro/_condicion_iva/_tope_centavos (migración 0021); VentaConfirmada suma tope_centavos.
package servicio_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	catdominio "pos/backend/internal/catalogo/dominio"
	fiscaldominio "pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

const (
	topeRN09   = 1_000_000_000 // $10.000.000
	codApert   = "7790009990001"
	prefijoDNI = "30123456"
)

// fiscalApertura es el puerto de fiscal falso: CUIT A y sus rubros habilitados y condiciones, sin tocar ARCA.
type fiscalApertura struct {
	mu     sync.Mutex
	rubros map[string][]int64
	conds  []int
}

func (f *fiscalApertura) CuitsParaFacturar(context.Context, db.Ejecutor) ([]servicio.CuitFacturable, error) {
	return []servicio.CuitFacturable{{CUIT: cuitPruebaA, RazonSocial: "Almacén"}}, nil
}

func (f *fiscalApertura) RubrosHabilitados(_ context.Context, _ db.Ejecutor, cuit string) ([]int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.rubros[cuit], nil
}

func (f *fiscalApertura) CondicionesIVA(context.Context, db.Ejecutor) ([]int, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.conds, nil
}

func (f *fiscalApertura) fijarRubros(r ...int64) {
	f.mu.Lock()
	f.rubros = map[string][]int64{cuitPruebaA: r}
	f.mu.Unlock()
}

func (f *fiscalApertura) fijarConds(c ...int) { f.mu.Lock(); f.conds = c; f.mu.Unlock() }

func cablear(e *entornoCobro) (*fiscalApertura, *atomic.Int64) {
	f, tope := &fiscalApertura{}, &atomic.Int64{}
	tope.Store(topeRN09)
	e.pos.ConFacturacion(f, "digitales")
	e.pos.ConTopeReceptor(func() dinero.Centavos { return dinero.Centavos(tope.Load()) }, fiscaldominio.ExigeIdentificacion)
	return f, tope
}

func dni() *servicio.ReceptorPedido {
	return &servicio.ReceptorPedido{DocTipo: 96, DocNro: prefijoDNI, CondicionIVA: 5}
}

func otroDNI() *servicio.ReceptorPedido {
	return &servicio.ReceptorPedido{DocTipo: 96, DocNro: "27999888", CondicionIVA: 5}
}

func (e *entornoCobro) rubroID(nombre string) int64 {
	e.t.Helper()
	var id int64
	if err := e.base.Lector().QueryRowContext(e.t.Context(), `SELECT id FROM rubro WHERE nombre = ?`, nombre).Scan(&id); err != nil {
		e.t.Fatalf("rubro %s: %v", nombre, err)
	}
	return id
}

func (e *entornoCobro) productoDeRubro(rubro, nombre string, precio int64, cod string) catdominio.Producto {
	e.t.Helper()
	var cat int64
	if err := e.base.Lector().QueryRowContext(e.t.Context(), `SELECT c.id FROM categoria c JOIN rubro r ON r.id = c.rubro_id
		WHERE r.nombre = ? AND c.deleted_at IS NULL ORDER BY c.id LIMIT 1`, rubro).Scan(&cat); err != nil {
		e.t.Fatalf("categoría de %s: %v", rubro, err)
	}
	pv := dinero.Centavos(precio)
	p, err := e.cat.CrearProducto(conCaja(e.t), catdominio.DatosProducto{Nombre: nombre, CategoriaID: cat,
		Tipo: catdominio.TipoNormal, CostoCentavos: dinero.Centavos(precio / 2), PrecioVentaCentavos: &pv})
	if err != nil {
		e.t.Fatal(err)
	}
	if _, err := e.cat.AgregarCodigo(conCaja(e.t), p.ID, cod, catdominio.DatosCodigoBarra{UnidadesPorPack: 1}); err != nil {
		e.t.Fatal(err)
	}
	return p
}

type receptorBase struct {
	Tipo, Cond, Tope sql.NullInt64
	Nro              sql.NullString
}

func (e *entornoCobro) receptorDe(venta int64) receptorBase {
	e.t.Helper()
	var r receptorBase
	if err := e.base.Lector().QueryRowContext(e.t.Context(), `SELECT receptor_doc_tipo, receptor_doc_nro, receptor_condicion_iva,
		receptor_tope_centavos FROM venta WHERE id = ?`, venta).Scan(&r.Tipo, &r.Nro, &r.Cond, &r.Tope); err != nil {
		e.t.Fatalf("receptor de la venta %d: %v", venta, err)
	}
	return r
}

func (e *entornoCobro) quieroReceptor(venta int64, tipo int64, nro string, cond int64) {
	e.t.Helper()
	r := e.receptorDe(venta)
	if !r.Tipo.Valid || r.Tipo.Int64 != tipo || r.Nro.String != nro || r.Cond.Int64 != cond {
		e.t.Fatalf("receptor guardado = %+v; quiero %d/%s/%d", r, tipo, nro, cond)
	}
}

func (e *entornoCobro) quieroSinReceptor(venta int64) {
	e.t.Helper()
	if r := e.receptorDe(venta); r.Tipo.Valid || r.Nro.Valid || r.Cond.Valid {
		e.t.Fatalf("receptor guardado = %+v; quiero ninguno", r)
	}
}

func (e *entornoCobro) quieroTope(venta int64, quiero int64) {
	e.t.Helper()
	if r := e.receptorDe(venta); !r.Tope.Valid || r.Tope.Int64 != quiero {
		e.t.Fatalf("tope congelado = %+v; quiero %d", r.Tope, quiero)
	}
}

func (e *entornoCobro) estadoVenta(id int64) string {
	e.t.Helper()
	var s string
	if err := e.base.Lector().QueryRowContext(e.t.Context(), `SELECT estado FROM venta WHERE id = ?`, id).Scan(&s); err != nil {
		e.t.Fatal(err)
	}
	return s
}

// quieroNada: el rechazo no dejó intento, pago ni cambio de estado (no se llamó a Mercado Pago).
func (e *entornoCobro) quieroNada(venta int64) {
	e.t.Helper()
	if n, p, o := e.contar(`SELECT count(*) FROM intento_cobro`), e.contar(`SELECT count(*) FROM pago`),
		len(e.filasOutbox(servicio.EventoVentaConfirmada)); n != 0 || p != 0 || o != 0 {
		e.t.Fatalf("intentos = %d, pagos = %d, confirmadas = %d; quiero 0", n, p, o)
	}
	if s := e.estadoVenta(venta); s != "EnCurso" {
		e.t.Fatalf("venta %s; quiero EnCurso", s)
	}
}

// casoApertura es una forma de abrir el cobro de todo el ticket (un solo ítem) con un medio.
type casoApertura struct {
	e     *entornoCobro
	fis   *fiscalApertura
	tope  *atomic.Int64
	venta int64
	abrir func(rec *servicio.ReceptorPedido, confirmo bool) error
	mp    func() int // pedidos que llegaron a Mercado Pago
}

func (c *casoApertura) abierto() bool {
	c.e.t.Helper()
	return c.e.contar(`SELECT count(*) FROM intento_cobro`) > 0 || c.e.contar(`SELECT count(*) FROM venta WHERE estado = 'Confirmada'`) > 0
}

type medioApertura struct {
	nombre string
	nuevo  func(t *testing.T, rubro string, precio int64) *casoApertura
}

func casoQR(t *testing.T, rubro string, precio int64) *casoApertura {
	e := nuevoEntornoTransf(t)
	c := &casoApertura{e: e.entornoCobro}
	c.fis, c.tope = cablear(c.e)
	e.productoDeRubro(rubro, "Prueba", precio, codApert)
	c.venta = e.escanear(codApert, 1).ID
	c.mp = func() int { return len(e.mp.pedidos) }
	c.abrir = func(rec *servicio.ReceptorPedido, confirmo bool) error {
		_, err := e.pos.IniciarCobroQR(conCaja(t), servicio.PedidoCobroQR{CuentaCobroID: e.cuenta,
			MontoCentavos: dinero.Centavos(precio), Imprimir: ptr(true), Receptor: rec, ConfirmoRubro: confirmo})
		return err
	}
	return c
}

func casoTransferencia(t *testing.T, rubro string, precio int64) *casoApertura {
	e := nuevoEntornoTransf(t)
	c := &casoApertura{e: e.entornoCobro, mp: func() int { return 0 }}
	c.fis, c.tope = cablear(c.e)
	e.productoDeRubro(rubro, "Prueba", precio, codApert)
	c.venta = e.escanear(codApert, 1).ID
	c.abrir = func(rec *servicio.ReceptorPedido, confirmo bool) error {
		_, err := e.pos.IniciarCobroTransferencia(conCaja(t), servicio.PedidoCobroTransferencia{CuentaCobroID: e.cuentaT,
			MontoCentavos: dinero.Centavos(precio), Imprimir: ptr(true), Receptor: rec, ConfirmoRubro: confirmo})
		return err
	}
	return c
}

func casoPoint(t *testing.T, rubro string, precio int64) *casoApertura {
	e := nuevoEntornoPoint(t, "")
	c := &casoApertura{e: e.entornoCobro, mp: func() int { return len(e.tp.LlamadasCobro()) }}
	c.fis, c.tope = cablear(c.e)
	e.productoDeRubro(rubro, "Prueba", precio, codApert)
	c.venta = e.escanear(codApert, 1).ID
	c.abrir = func(rec *servicio.ReceptorPedido, confirmo bool) error {
		_, err := e.pos.IniciarCobroPoint(conCaja(t), servicio.PedidoCobroPoint{CuentaCobroID: e.cuenta,
			MontoCentavos: dinero.Centavos(precio), Cuotas: 1, Imprimir: ptr(false), Receptor: rec, ConfirmoRubro: confirmo})
		return err
	}
	return c
}

func casoTarjetaManual(t *testing.T, rubro string, precio int64) *casoApertura {
	e := nuevoEntornoPoint(t, "")
	e.conTerminalManual()
	c := &casoApertura{e: e.entornoCobro, mp: func() int { return 0 }}
	c.fis, c.tope = cablear(c.e)
	e.productoDeRubro(rubro, "Prueba", precio, codApert)
	c.venta = e.escanear(codApert, 1).ID
	c.abrir = func(rec *servicio.ReceptorPedido, confirmo bool) error {
		tr := e.tarjetaManual(precio, 1, 0)
		p := servicio.CobrarPedido{Receptor: rec, Tramos: []dominio.TramoCobro{tr}}
		if confirmo {
			p.RubrosConfirmados = []int64{*tr.CuentaCobroID}
		}
		_, err := e.pos.CobrarTicket(conCaja(t), p)
		return err
	}
	return c
}

func casoEfectivoC(t *testing.T, rubro string, precio int64) *casoApertura {
	e := nuevoEntornoCobro(t)
	c := &casoApertura{e: e, mp: func() int { return 0 }}
	c.fis, c.tope = cablear(e)
	e.productoDeRubro(rubro, "Prueba", precio, codApert)
	c.venta = e.escanear(codApert, 1).ID
	if _, err := e.pos.AlternarFactura(conCaja(t), true); err != nil {
		t.Fatal(err)
	}
	c.abrir = func(rec *servicio.ReceptorPedido, confirmo bool) error {
		p := e.efectivoExacto(precio)
		p.Receptor = rec
		if confirmo {
			p.RubrosConfirmadosC = []string{cuitPruebaA}
		}
		_, err := e.pos.CobrarTicket(conCaja(t), p)
		return err
	}
	return c
}

var mediosApertura = []medioApertura{
	{"QR", casoQR}, {"Transferencia", casoTransferencia}, {"Point", casoPoint},
	{"TarjetaManual", casoTarjetaManual}, {"EfectivoConC", casoEfectivoC},
}

// CP-28, RF-54, RN-16, @PC-3 "Rubro no habilitado": la cuenta cuyo CUIT no tiene el rubro del ticket avisa y pide
// confirmar; sin «confirmo_rubro» no se crea el intento ni se llama a Mercado Pago.
func TestAperturaCobro_CP28_RubroNoHabilitado(t *testing.T) {
	for _, m := range mediosApertura {
		t.Run(m.nombre, func(t *testing.T) {
			t.Run("sin confirmar: error y nada se crea", func(t *testing.T) {
				c := m.nuevo(t, "Fiambrería", 495_000)
				c.fis.fijarRubros(c.e.rubroID("Almacén"))
				quiero := "rubro_no_habilitado"
				if m.nombre == "EfectivoConC" {
					quiero = "rubro_no_habilitado_c" // la C avisa por CUIT, no por cuenta (F1)
				}
				if got := codigoPos(c.abrir(nil, false)); got != quiero {
					t.Fatalf("error = %q; quiero %s", got, quiero)
				}
				c.e.quieroNada(c.venta)
				if n := c.mp(); n != 0 {
					t.Fatalf("llamadas a Mercado Pago = %d; quiero 0", n)
				}
			})
			t.Run("confirmando: abre", func(t *testing.T) {
				c := m.nuevo(t, "Fiambrería", 495_000)
				c.fis.fijarRubros(c.e.rubroID("Almacén"))
				if err := c.abrir(nil, true); err != nil {
					t.Fatalf("con confirmo_rubro: %v", err)
				}
				if !c.abierto() {
					t.Fatal("no abrió el cobro")
				}
			})
			t.Run("rubro habilitado: abre sin confirmar", func(t *testing.T) {
				c := m.nuevo(t, "Fiambrería", 495_000)
				c.fis.fijarRubros(c.e.rubroID("Almacén"), c.e.rubroID("Fiambrería"))
				if err := c.abrir(nil, false); err != nil {
					t.Fatalf("rubro habilitado: %v", err)
				}
			})
			t.Run("CUIT sin filas habilita todo (dec. 2)", func(t *testing.T) {
				c := m.nuevo(t, "Fiambrería", 495_000)
				if err := c.abrir(nil, false); err != nil {
					t.Fatalf("sin rubros cargados: %v", err)
				}
			})
		})
	}
}

// CP-08, RN-09, @PC-3 "Identificación": exactamente el tope pide documento; con DNI y condición 5 abre y guarda.
func TestAperturaCobro_CP08_TopeIdentificacion(t *testing.T) {
	for _, m := range mediosApertura {
		t.Run(m.nombre, func(t *testing.T) {
			c := m.nuevo(t, "Almacén", topeRN09)
			if got := codigoPos(c.abrir(nil, false)); got != "falta_receptor" {
				t.Fatalf("1.000.000.000 sin receptor: error = %q; quiero falta_receptor", got)
			}
			c.e.quieroNada(c.venta)
			if n := c.mp(); n != 0 {
				t.Fatalf("llamadas a Mercado Pago = %d; quiero 0", n)
			}
			if err := c.abrir(dni(), false); err != nil {
				t.Fatalf("con DNI y condición 5: %v", err)
			}
			c.e.quieroReceptor(c.venta, 96, prefijoDNI, 5)
			c.e.quieroTope(c.venta, topeRN09)
		})
	}
	t.Run("999.999.999 no pide documento y congela el tope", func(t *testing.T) {
		c := casoTransferencia(t, "Almacén", topeRN09-1)
		if err := c.abrir(nil, false); err != nil {
			t.Fatalf("un centavo bajo el tope: %v", err)
		}
		c.e.quieroSinReceptor(c.venta)
		c.e.quieroTope(c.venta, topeRN09)
	})
	t.Run("tope 0 es sin tope: no pide, y congela 0", func(t *testing.T) {
		c := casoTransferencia(t, "Almacén", topeRN09)
		c.tope.Store(0)
		if err := c.abrir(nil, false); err != nil {
			t.Fatalf("tope 0: %v", err)
		}
		c.e.quieroSinReceptor(c.venta)
		c.e.quieroTope(c.venta, 0)
	})
	t.Run("tope 0 con receptor: lo guarda igual", func(t *testing.T) {
		c := casoTransferencia(t, "Almacén", topeRN09)
		c.tope.Store(0)
		if err := c.abrir(dni(), false); err != nil {
			t.Fatal(err)
		}
		c.e.quieroReceptor(c.venta, 96, prefijoDNI, 5)
	})
	t.Run("receptor inválido sobre el tope no abre", func(t *testing.T) {
		for nombre, r := range map[string]*servicio.ReceptorPedido{
			"DNI corto":           {DocTipo: 96, DocNro: "123", CondicionIVA: 5},
			"CUIT con DV malo":    {DocTipo: 80, DocNro: "20123456787", CondicionIVA: 5},
			"condición 1 con DNI": {DocTipo: 96, DocNro: prefijoDNI, CondicionIVA: 1},
			"condición 9":         {DocTipo: 96, DocNro: prefijoDNI, CondicionIVA: 9},
		} {
			c := casoQR(t, "Almacén", topeRN09)
			if err := c.abrir(r, false); err == nil {
				t.Errorf("%s: abrió", nombre)
			}
			c.e.quieroNada(c.venta)
		}
	})
}

// Dec. 8, RNF offline: con la caché de condiciones vacía rige el respaldo {1, 4, 5, 6} y abrir no consulta a ARCA
// (el puerto de esta prueba no tiene red).
func TestAperturaCobro_Offline(t *testing.T) {
	c := casoQR(t, "Almacén", topeRN09)
	if err := c.abrir(&servicio.ReceptorPedido{DocTipo: 80, DocNro: cuitPruebaA, CondicionIVA: 6}, false); err != nil {
		t.Fatalf("respaldo con Monotributo (6) y CUIT: %v", err)
	}
	c.e.quieroReceptor(c.venta, 80, cuitPruebaA, 6)
}

// Dec. 19: solo el receptor nuevo se valida contra la caché; el ya fijado no, aunque su condición haya salido.
func TestAperturaCobro_CondicionFijadaFueraDeCache(t *testing.T) {
	cuit6 := func() *servicio.ReceptorPedido {
		return &servicio.ReceptorPedido{DocTipo: 80, DocNro: cuitPruebaA, CondicionIVA: 6}
	}
	t.Run("el fijado no se revalida", func(t *testing.T) {
		e := nuevoEntornoTransf(t)
		fis, _ := cablear(e.entornoCobro)
		fis.fijarConds(5, 6)
		e.productoDeRubro("Almacén", "Prueba", 2_100_000_000, codApert)
		v := e.escanear(codApert, 1)
		e.iniciarQRRec(e.cuenta, 1_000_000_000, cuit6()) // sobre el tope: el receptor queda guardado (P1)
		e.aprobarTramo("PAY-A")
		e.mp.fijar(func() { e.mp.status = "created" })
		fis.fijarConds(5) // la 6 sale de la caché
		if _, err := e.pos.IniciarCobroQR(conCaja(t), servicio.PedidoCobroQR{CuentaCobroID: e.cuentaT, MontoCentavos: 1_000_000_000}); err != nil {
			t.Fatalf("tramo posterior sobre el tope con el receptor ya fijado: %v", err)
		}
		e.quieroReceptor(v.ID, 80, cuitPruebaA, 6)
	})
	t.Run("un receptor nuevo con esa condición se rechaza", func(t *testing.T) {
		c := casoQR(t, "Almacén", topeRN09)
		c.fis.fijarConds(5)
		if err := c.abrir(cuit6(), false); err == nil {
			t.Fatal("aceptó la condición 6 fuera de la caché")
		}
		c.e.quieroNada(c.venta)
	})
}

func (e *entornoTransf) iniciarQRRec(cuenta, monto int64, r *servicio.ReceptorPedido) {
	e.t.Helper()
	if _, err := e.pos.IniciarCobroQR(conCaja(e.t), servicio.PedidoCobroQR{CuentaCobroID: cuenta,
		MontoCentavos: dinero.Centavos(monto), Imprimir: ptr(true), Receptor: r}); err != nil {
		e.t.Fatalf("IniciarCobroQR(%d): %v", monto, err)
	}
}

// Dec. 5, RN-04: el tope se compara por comprobante: dos QR de 600.000.000 no lo alcanzan; una tarjeta con el recargo
// incluido sí, en los dos caminos (Manual: recargo dentro de la tx; Point: base y total).
func TestAperturaCobro_TopePorComprobante(t *testing.T) {
	t.Run("dos QR de 600.000.000 no piden documento", func(t *testing.T) {
		e := nuevoEntornoTransf(t)
		cablear(e.entornoCobro)
		e.productoDeRubro("Almacén", "Prueba", 1_200_000_000, codApert)
		e.escanear(codApert, 1)
		e.iniciarQRRec(e.cuenta, 600_000_000, nil)
		e.aprobarTramo("PAY-A")
		e.mp.fijar(func() { e.mp.status = "created" })
		if _, err := e.pos.IniciarCobroQR(conCaja(t), servicio.PedidoCobroQR{CuentaCobroID: e.cuentaT, MontoCentavos: 600_000_000}); err != nil {
			t.Fatalf("segundo QR de 600.000.000: %v", err)
		}
	})
	t.Run("tarjeta Manual 950.000.000 + 6% pide; sin recargo no", func(t *testing.T) {
		c := casoTarjetaManual(t, "Almacén", 950_000_000)
		e := c.e
		pe := e.pos
		tramo := func(pb dinero.PuntosBasicos) dominio.TramoCobro {
			return dominio.TramoCobro{Medio: dominio.MedioTarjeta, MontoCentavos: 950_000_000, MarcaTarjeta: ptrS("Visa"),
				Ultimos4: ptrS("1234"), Cuotas: ptrI(3), RecargoPB: pb, Lote: ptrS("001"), Cupon: ptrS("0042")}
		}
		var cuenta int64
		if err := e.base.Lector().QueryRowContext(t.Context(), `SELECT id FROM cuenta_cobro ORDER BY id LIMIT 1`).Scan(&cuenta); err != nil {
			t.Fatal(err)
		}
		pedido := func(pb dinero.PuntosBasicos) servicio.CobrarPedido {
			tr := tramo(pb)
			tr.CuentaCobroID = &cuenta
			return servicio.CobrarPedido{Tramos: []dominio.TramoCobro{tr}}
		}
		if got := codigoPos(func() error { _, err := pe.CobrarTicket(conCaja(t), pedido(600)); return err }()); got != "falta_receptor" {
			t.Fatalf("con recargo (1.007.000.000): error = %q; quiero falta_receptor", got)
		}
		e.quieroNada(c.venta)
		if _, err := pe.CobrarTicket(conCaja(t), pedido(0)); err != nil {
			t.Fatalf("sin recargo (950.000.000): %v", err)
		}
	})
	t.Run("Point 950.000.000 + 6% pide; sin recargo no", func(t *testing.T) {
		c := casoPoint(t, "Almacén", 950_000_000)
		e := c.e
		var cuenta int64
		if err := e.base.Lector().QueryRowContext(t.Context(), `SELECT id FROM cuenta_cobro ORDER BY id LIMIT 1`).Scan(&cuenta); err != nil {
			t.Fatal(err)
		}
		pedido := func(pb dinero.PuntosBasicos) servicio.PedidoCobroPoint {
			return servicio.PedidoCobroPoint{CuentaCobroID: cuenta, MontoCentavos: 950_000_000, Cuotas: 3, RecargoPB: pb, Imprimir: ptr(false)}
		}
		if _, err := e.pos.IniciarCobroPoint(conCaja(t), pedido(600)); codigoPos(err) != "falta_receptor" {
			t.Fatalf("con recargo (1.007.000.000): error = %q; quiero falta_receptor", codigoPos(err))
		}
		e.quieroNada(c.venta)
		if _, err := e.pos.IniciarCobroPoint(conCaja(t), pedido(0)); err != nil {
			t.Fatalf("sin recargo (950.000.000): %v", err)
		}
	})
}

// Dec. 6, @PC-3: efectivo o fiado sin C no genera comprobante: no pide documento y un receptor inválido se ignora.
func TestAperturaCobro_EfectivoSinC_IgnoraReceptor(t *testing.T) {
	e := nuevoEntornoCobro(t)
	cablear(e)
	e.productoDeRubro("Almacén", "Prueba", topeRN09, codApert)
	v := e.escanear(codApert, 1)
	p := e.efectivoExacto(topeRN09)
	p.Receptor = &servicio.ReceptorPedido{DocTipo: 96, DocNro: "abc", CondicionIVA: 99}
	if _, err := e.pos.CobrarTicket(conCaja(t), p); err != nil {
		t.Fatalf("efectivo sin C con receptor inválido: %v", err)
	}
	e.quieroSinReceptor(v.ID)
}

// Dec. 5 y 6: la C (efectivo neto de vuelto + fiado, acumulados de toda la venta) pide documento desde el tope.
func TestAperturaCobro_C_EfectivoYFiado(t *testing.T) {
	t.Run("efectivo 1.000.000.000 con C pide", func(t *testing.T) {
		c := casoEfectivoC(t, "Almacén", topeRN09)
		if got := codigoPos(c.abrir(nil, false)); got != "falta_receptor" {
			t.Fatalf("error = %q; quiero falta_receptor", got)
		}
		c.e.quieroNada(c.venta)
		if err := c.abrir(dni(), false); err != nil {
			t.Fatalf("con DNI: %v", err)
		}
		c.e.quieroReceptor(c.venta, 96, prefijoDNI, 5)
	})
	t.Run("el vuelto no cuenta: 999.000.000 con 1.050.000.000 recibidos no pide", func(t *testing.T) {
		e := nuevoEntornoCobro(t)
		cablear(e)
		e.productoDeRubro("Almacén", "Prueba", 999_000_000, codApert)
		e.escanear(codApert, 1)
		if _, err := e.pos.AlternarFactura(conCaja(t), true); err != nil {
			t.Fatal(err)
		}
		_, err := e.pos.CobrarTicket(conCaja(t), servicio.CobrarPedido{Tramos: []dominio.TramoCobro{
			{Medio: dominio.MedioEfectivo, MontoCentavos: 999_000_000, EfectivoRecibidoCentavos: cent(1_050_000_000)}}})
		if err != nil {
			t.Fatalf("neto de vuelto bajo el tope: %v", err)
		}
	})
	t.Run("6.000.000 efectivo + 5.000.000 fiado con C: la suma pide", func(t *testing.T) {
		e := nuevoEntornoCobro(t)
		cablear(e)
		cli := e.crearCliente("Rosa Díaz", 2_000_000_000, 0)
		e.productoDeRubro("Almacén", "Prueba", 1_100_000_000, codApert)
		v := e.escanear(codApert, 1)
		e.asignar(cli)
		if _, err := e.pos.AlternarFactura(conCaja(t), true); err != nil {
			t.Fatal(err)
		}
		ped := servicio.CobrarPedido{Tramos: []dominio.TramoCobro{
			{Medio: dominio.MedioEfectivo, MontoCentavos: 600_000_000, EfectivoRecibidoCentavos: cent(600_000_000)},
			{Medio: dominio.MedioFiado, MontoCentavos: 500_000_000}}}
		if _, err := e.pos.CobrarTicket(conCaja(t), ped); codigoPos(err) != "falta_receptor" {
			t.Fatalf("error = %q; quiero falta_receptor (1.100.000.000 acumulados)", codigoPos(err))
		}
		e.quieroNada(v.ID)
		ped.Receptor = dni()
		if _, err := e.pos.CobrarTicket(conCaja(t), ped); err != nil {
			t.Fatalf("con DNI: %v", err)
		}
	})
	t.Run("mixto: QR aprobado + efectivo con C sobre el tope pide al cerrar", func(t *testing.T) {
		e := nuevoEntornoTransf(t)
		cablear(e.entornoCobro)
		e.productoDeRubro("Almacén", "Prueba", 1_100_000_000, codApert)
		v := e.escanear(codApert, 1)
		if _, err := e.pos.AlternarFactura(conCaja(t), true); err != nil {
			t.Fatal(err)
		}
		e.iniciarQRRec(e.cuenta, 100_000_000, nil)
		e.aprobarTramo("PAY-A")
		ped := e.efectivoExacto(1_000_000_000)
		if _, err := e.pos.CobrarTicket(conCaja(t), ped); codigoPos(err) != "falta_receptor" {
			t.Fatalf("error = %q; quiero falta_receptor", codigoPos(err))
		}
		if s := e.estadoVenta(v.ID); s != "EsperandoPago" {
			t.Fatalf("venta %s; quiero EsperandoPago (el tramo aprobado no se toca)", s)
		}
		ped.Receptor = dni()
		if _, err := e.pos.CobrarTicket(conCaja(t), ped); err != nil {
			t.Fatalf("con DNI: %v", err)
		}
		e.quieroReceptor(v.ID, 96, prefijoDNI, 5)
	})
}

// Dec. 11: reabrir el cobro. EnCurso (QR vencido): el receptor nuevo pisa. EsperandoPago (tramo aprobado): NULL→valor se
// permite, el mismo valor se reutiliza y uno distinto es receptor_fijado.
func TestAperturaCobro_Reabrir(t *testing.T) {
	t.Run("QR vencido: el receptor nuevo pisa al anterior", func(t *testing.T) {
		e := nuevoEntornoTransf(t)
		cablear(e.entornoCobro)
		e.productoDeRubro("Almacén", "Prueba", topeRN09, codApert)
		v := e.escanear(codApert, 1)
		e.iniciarQRRec(e.cuenta, topeRN09, dni())
		e.reloj.Avanzar(11 * time.Minute)
		e.mp.fijar(func() { e.mp.status = "expired" })
		e.seguir()
		e.quieroEstados(v.ID, "EnCurso/Vencido")
		e.mp.fijar(func() { e.mp.status = "created" })
		e.iniciarQRRec(e.cuenta, topeRN09, otroDNI())
		e.quieroReceptor(v.ID, 96, "27999888", 5)
	})
	mixto := func(t *testing.T, primero *servicio.ReceptorPedido) (*entornoTransf, dominio.Venta) {
		t.Helper()
		e := nuevoEntornoTransf(t)
		cablear(e.entornoCobro)
		e.productoDeRubro("Almacén", "Prueba", 2_100_000_000, codApert)
		v := e.escanear(codApert, 1)
		primerMonto := int64(1_000_000_000) // sobre el tope: el receptor queda guardado (P1)
		if primero == nil {
			primerMonto = 100_000_000 // sin receptor, el primer tramo tiene que quedar bajo el tope
		}
		e.iniciarQRRec(e.cuenta, primerMonto, primero)
		e.aprobarTramo("PAY-A")
		e.mp.fijar(func() { e.mp.status = "created" })
		return e, v
	}
	segundo := func(e *entornoTransf, r *servicio.ReceptorPedido) error {
		_, err := e.pos.IniciarCobroQR(conCaja(e.t), servicio.PedidoCobroQR{CuentaCobroID: e.cuentaT, MontoCentavos: 1_000_000_000, Receptor: r})
		return err
	}
	t.Run("mixto con receptor fijado: el mismo se reutiliza", func(t *testing.T) {
		e, v := mixto(t, dni())
		if err := segundo(e, dni()); err != nil {
			t.Fatalf("mismo receptor: %v", err)
		}
		e.quieroReceptor(v.ID, 96, prefijoDNI, 5)
	})
	t.Run("mixto con receptor fijado: uno distinto es receptor_fijado", func(t *testing.T) {
		e, v := mixto(t, dni())
		if got := codigoPos(segundo(e, otroDNI())); got != "receptor_fijado" {
			t.Fatalf("error = %q; quiero receptor_fijado", got)
		}
		e.quieroReceptor(v.ID, 96, prefijoDNI, 5)
	})
	t.Run("mixto sin receptor: el tramo sobre el tope lo pide y NULL→valor se permite", func(t *testing.T) {
		e, v := mixto(t, nil)
		if got := codigoPos(segundo(e, nil)); got != "falta_receptor" {
			t.Fatalf("error = %q; quiero falta_receptor", got)
		}
		if err := segundo(e, dni()); err != nil {
			t.Fatalf("NULL→valor en EsperandoPago: %v", err)
		}
		e.quieroReceptor(v.ID, 96, prefijoDNI, 5)
		if s := e.estadoVenta(v.ID); s != "EsperandoPago" {
			t.Fatalf("venta %s; quiero EsperandoPago", s)
		}
	})
}

// 3.ª consulta (a): un QR pasado a mano (esManualPendiente) cierra en CobrarTicket y la C no lo incluye: 100.000.000 de
// efectivo con C no pide documento aunque el ticket sea de 1.100.000.000.
func TestAperturaCobro_QRPasadoAManual_NoSumaALaC(t *testing.T) {
	e := nuevoEntornoQR(t)
	cablear(e.entornoCobro)
	e.productoDeRubro("Almacén", "Prueba", 1_100_000_000, codApert)
	v := e.escanear(codApert, 1)
	if _, err := e.pos.AlternarFactura(conCaja(t), true); err != nil {
		t.Fatal(err)
	}
	if _, err := e.pos.IniciarCobroQR(conCaja(t), servicio.PedidoCobroQR{CuentaCobroID: e.cuenta, MontoCentavos: 1_000_000_000,
		Receptor: dni()}); err != nil {
		t.Fatal(err)
	}
	e.aManualQR()
	_, err := e.pos.CobrarTicket(conCaja(t), servicio.CobrarPedido{Tramos: []dominio.TramoCobro{
		{Medio: dominio.MedioQR, MontoCentavos: 1_000_000_000, CuentaCobroID: &e.cuenta},
		{Medio: dominio.MedioEfectivo, MontoCentavos: 100_000_000, EfectivoRecibidoCentavos: cent(100_000_000)}}})
	if err != nil {
		t.Fatalf("efectivo con C de 100.000.000 tras el QR a mano: %v", err)
	}
	if s := e.estadoVenta(v.ID); s != "Confirmada" {
		t.Fatalf("venta %s; quiero Confirmada", s)
	}
}

func (e *entornoCobro) topeDelEvento() (valor int64, presente bool) {
	e.t.Helper()
	fs := e.filasOutbox(servicio.EventoVentaConfirmada)
	if len(fs) != 1 {
		e.t.Fatalf("VentaConfirmada = %d eventos; quiero 1", len(fs))
	}
	var p map[string]any
	if err := json.Unmarshal([]byte(fs[0].Payload), &p); err != nil {
		e.t.Fatal(err)
	}
	v, ok := p["tope_centavos"]
	if !ok {
		return 0, false
	}
	f, _ := v.(float64)
	return int64(f), true
}

// Dec. 18 y 12: un pago asíncrono aprobado siempre confirma, aunque después cambien los rubros del CUIT, el tope o
// la caché de condiciones; el evento lleva el tope congelado al abrir.
func TestPagoAsincrono_NoRevalida(t *testing.T) {
	cambiarTodo := func(c *casoApertura) {
		c.fis.fijarRubros(c.e.rubroID("Panadería")) // el rubro del ticket ya no está
		c.fis.fijarConds(1)                         // la condición 5 sale de la caché
		c.tope.Store(2_000_000_000)                 // el tope sube
	}
	t.Run("QR", func(t *testing.T) {
		e := nuevoEntornoTransf(t)
		c := &casoApertura{e: e.entornoCobro}
		c.fis, c.tope = cablear(e.entornoCobro)
		e.productoDeRubro("Almacén", "Prueba", topeRN09, codApert)
		v := e.escanear(codApert, 1)
		e.iniciarQRRec(e.cuenta, topeRN09, dni())
		cambiarTodo(c)
		e.aprobarTramo("PAY-A")
		e.quieroEstados(v.ID, "Confirmada/Aprobado")
		if got, ok := e.topeDelEvento(); !ok || got != topeRN09 {
			t.Fatalf("tope_centavos del evento = %d (presente %v); quiero el congelado %d", got, ok, topeRN09)
		}
	})
	t.Run("Point", func(t *testing.T) {
		e := nuevoEntornoPoint(t, "")
		c := &casoApertura{e: e.entornoCobro}
		c.fis, c.tope = cablear(e.entornoCobro)
		e.productoDeRubro("Almacén", "Prueba", topeRN09, codApert)
		v := e.escanear(codApert, 1)
		if _, err := e.pos.IniciarCobroPoint(conCaja(t), servicio.PedidoCobroPoint{CuentaCobroID: e.cuenta,
			MontoCentavos: topeRN09, Cuotas: 1, Imprimir: ptr(false), Receptor: dni()}); err != nil {
			t.Fatal(err)
		}
		cambiarTodo(c)
		e.reloj.Avanzar(10 * time.Second)
		for range 3 {
			e.seguir()
		}
		e.quieroEstados(v.ID, "Confirmada/Aprobado")
		if got, ok := e.topeDelEvento(); !ok || got != topeRN09 {
			t.Fatalf("tope_centavos del evento = %d (presente %v); quiero el congelado %d", got, ok, topeRN09)
		}
	})
}

// Dec. 12: el evento lleva el tope de la apertura aunque la configuración cambie; 0 (apagado) es distinto de ausente.
func TestAperturaCobro_TopeCongelado(t *testing.T) {
	t.Run("congelado 1.000.000.000, tope bajado a 100.000.000", func(t *testing.T) {
		e := nuevoEntornoTransf(t)
		c := &casoApertura{}
		c.fis, c.tope = cablear(e.entornoCobro)
		e.productoDeRubro("Almacén", "Prueba", 900_000_000, codApert)
		v := e.escanear(codApert, 1)
		e.iniciarQRRec(e.cuenta, 900_000_000, nil)
		c.tope.Store(100_000_000)
		e.aprobarTramo("PAY-A")
		e.quieroEstados(v.ID, "Confirmada/Aprobado")
		if got, ok := e.topeDelEvento(); !ok || got != topeRN09 {
			t.Fatalf("tope_centavos = %d (presente %v); quiero %d", got, ok, topeRN09)
		}
	})
	t.Run("congelado 0, tope subido: el evento lleva 0, no lo omite", func(t *testing.T) {
		e := nuevoEntornoTransf(t)
		c := &casoApertura{}
		c.fis, c.tope = cablear(e.entornoCobro)
		c.tope.Store(0)
		e.productoDeRubro("Almacén", "Prueba", topeRN09, codApert)
		v := e.escanear(codApert, 1)
		e.iniciarQRRec(e.cuenta, topeRN09, nil)
		c.tope.Store(topeRN09)
		e.aprobarTramo("PAY-A")
		e.quieroEstados(v.ID, "Confirmada/Aprobado")
		if got, ok := e.topeDelEvento(); !ok || got != 0 {
			t.Fatalf("tope_centavos = %d (presente %v); quiero 0 presente", got, ok)
		}
	})
}

// SugerenciaTope: sin topes en este falso (T-PC3-09).
func (*fiscalApertura) SugerenciaTope(context.Context, db.Ejecutor) (servicio.SugerenciaTope, error) {
	return servicio.SugerenciaTope{}, nil
}
