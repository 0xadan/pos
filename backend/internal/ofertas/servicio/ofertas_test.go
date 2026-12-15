// RF-14 RN-18 RN-25 RN-21 CP-58 @PC-5 HU-11 T-PC5-01 (tanda 2a): servicio de ofertas con SQLite temporal,
// reloj falso, catálogo y usuarios reales (PIN con argon2 liviano). Sin red.
//
// API que dev-backend tiene que crear (nombres definidos por qa-pruebas; ajustar acá solo con aviso):
//
//	ofertas/dominio (errores.go): los errores de servicio son *dominio.Error con Codigo estable:
//	  no_existe, bajo_piso, pin_requerido, pin_incorrecto, pin_formato, pin_bloqueado, falta_dueno,
//	  oferta_solapada, oferta_finalizada, oferta_con_ventas, transicion_invalida, datos_invalidos.
//	ofertas/servicio:
//	  type AutorizadorPIN interface { VerificarDueno(ctx, accion string, operadorID, dispositivoID int64, pin registro.Secreto) (int64, error) }
//	  type Catalogo interface { ProductosParaOferta(ctx, q db.Ejecutor, ids []int64) (map[int64]dominio.ItemOferta, error) }
//	    // precio normal, costo (real o no), margen estimado (producto o categoría), tipo y nombre; ausente/dado de baja = no está en el mapa
//	  type Repositorio interface{ ... }   // sqlite: ofertas/adaptadores/sqlite.NuevoRepositorio(base)
//	  func Acciones() []string            // incluye "OFERTA_BAJO_PISO"
//	  func Nuevo(base *db.Base, repo Repositorio, cat Catalogo, rel reloj.Reloj, aud *auditoria.Servicio,
//	             pin AutorizadorPIN, margenMinimoPB dinero.PuntosBasicos) *Servicio // margen por defecto (flag oferta_margen_minimo_pb)
//	  type Estado string; const EstadoBorrador, EstadoActiva, EstadoFinalizada ("BORRADOR","ACTIVA","FINALIZADA")
//	  type ItemPedido struct { ProductoID int64; CantidadMilesimas dinero.Milesimas; Rol dominio.Rol }
//	  type PedidoOferta struct { Titulo string; Tipo dominio.TipoOferta; PrecioCentavos, DescuentoCentavos dinero.Centavos
//	    CantidadMinima int64; DescuentoPB dinero.PuntosBasicos; MargenMinimoPB *dinero.PuntosBasicos (nil = el del flag)
//	    VigenciaDesde, VigenciaHasta time.Time; Items []ItemPedido; Estado Estado ("" = ACTIVA; solo alta)
//	    ForzarBajoPiso bool; PIN registro.Secreto }
//	  type Oferta struct { ID int64; dominio.Oferta; Estado Estado; Origen string; Vigente bool
//	    Evaluacion dominio.Evaluacion; CreatedAt, UpdatedAt time.Time }   // Items con Nombre/TipoProducto/PrecioNormal vigentes
//	  type Forzado struct { Forzar bool; PIN registro.Secreto }
//	  func (*Servicio) Crear(ctx, PedidoOferta) (Oferta, error)
//	  func (*Servicio) Modificar(ctx, id int64, PedidoOferta) (Oferta, error)
//	  func (*Servicio) Activar(ctx, id int64, Forzado) (Oferta, error)
//	  func (*Servicio) Finalizar(ctx, id int64) (Oferta, error)
//	  func (*Servicio) Oferta(ctx, id int64) (Oferta, error)
//	  func (*Servicio) Ofertas(ctx, estado Estado) ([]Oferta, error)  // "" = todas
//	  func (*Servicio) Simular(ctx, PedidoOferta) (dominio.Evaluacion, error) // no guarda ni audita
//	  type Alerta struct { OfertaID int64; Titulo string; Evaluacion dominio.Evaluacion }
//	  func (*Servicio) Alertas(ctx) ([]Alerta, error)
//	ofertas/adaptadores/sqlite.NuevoRepositorio(*db.Base); ofertas/adaptadores/catalogo.Nuevo(*catservicio.Servicio);
//	ofertas/adaptadores/usuarios.Nuevo(*usuarios.Servicio) servicio.AutorizadorPIN (mapea a los códigos de arriba).
//
// Auditoría OFERTA_BAJO_PISO: entidad "oferta", entidad_id = oferta, autorizado_por = Dueño, en la misma
// transacción que la oferta; detalle_json con oferta_id, costo_total_centavos, margen_centavos,
// margen_requerido_centavos, margen_minimo_pb, costo_estimado. El PIN se verifica fuera de la transacción.
package servicio_test

import (
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"testing"
	"time"

	catsqlite "pos/backend/internal/catalogo/adaptadores/sqlite"
	catdominio "pos/backend/internal/catalogo/dominio"
	catservicio "pos/backend/internal/catalogo/servicio"
	ofcatalogo "pos/backend/internal/ofertas/adaptadores/catalogo"
	ofsqlite "pos/backend/internal/ofertas/adaptadores/sqlite"
	ofusuarios "pos/backend/internal/ofertas/adaptadores/usuarios"
	"pos/backend/internal/ofertas/dominio"
	"pos/backend/internal/ofertas/servicio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/cifrado"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/operador"
	"pos/backend/internal/shared/reloj"
	"pos/backend/internal/shared/sesion"
	"pos/backend/internal/shared/usuarios"
	"pos/backend/migrations"
)

const pinDueno = "739154"

var inicio = time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)

type entorno struct {
	t     *testing.T
	base  *db.Base
	reloj *reloj.Falso
	cat   *catservicio.Servicio
	svc   *servicio.Servicio
	dueno int64
	ctx   context.Context
	aud   *auditoria.Servicio
	usu   *usuarios.Servicio

	hamburguesa, pan, pan2, yogur, yogur2, queso, cheddar int64 // productos
}

// nuevoEntorno arma la base, el Dueño con PIN y los productos de los escenarios:
// hamburguesa $1.700 (costo $1.200), pan $1.020 ($800), yogur $1.900 ($1.100), pan lactal $1.020 ($800), yogur frutilla $1.900 ($1.100), queso $2.000 (sin costo, margen estimado 30 %),
// cheddar pesable $12.000/kg ($8.000/kg). Margen mínimo por defecto: 1500 pb.
func nuevoEntorno(t *testing.T) *entorno {
	t.Helper()
	b, err := db.Abrir(t.Context(), filepath.Join(t.TempDir(), "pos.db"), migrations.Archivos)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })
	r := reloj.NuevoFalso(inicio)
	acciones := append(append(append([]string{}, catservicio.Acciones()...), usuarios.Acciones()...), servicio.Acciones()...)
	aud := auditoria.NuevoServicio(r, b, acciones...)
	h := usuarios.NuevoHasheador(cifrado.ClaveAleatoria(), cifrado.ParametrosArgon2{MemoriaKiB: 64, Pasadas: 1, Hilos: 1})
	usu := usuarios.NuevoServicio(b, r, h, aud)
	d, _, err := usu.AsegurarDueno(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	caja := sesion.Dispositivo{ID: 1, Nombre: "Caja PC", Tipo: "CAJA"}
	ctx := sesion.ConDispositivo(operador.Con(t.Context(), operador.Operador{UsuarioID: d.ID, Rol: "DUENO", DispositivoID: 1, DuenoVerificado: true}), caja)
	if err := usu.FijarPINDueno(ctx, pinDueno, 1); err != nil {
		t.Fatal(err)
	}
	cat := catservicio.Nuevo(b, catsqlite.NuevoRepositorio(b), r, aud)
	e := &entorno{t: t, base: b, reloj: r, cat: cat, dueno: d.ID, ctx: ctx, aud: aud, usu: usu}
	e.svc = servicio.Nuevo(b, ofsqlite.NuevoRepositorio(b), ofcatalogo.Nuevo(cat), r, aud, ofusuarios.Nuevo(usu), 1500)
	var catID int64
	if err := b.Lector().QueryRowContext(t.Context(), `SELECT c.id FROM categoria c JOIN rubro ru ON ru.id = c.rubro_id
		WHERE ru.nombre = 'Almacén' AND c.nombre = 'General' AND c.deleted_at IS NULL`).Scan(&catID); err != nil {
		t.Fatal(err)
	}
	e.hamburguesa = e.producto(catID, "Hamburguesa", 170000, 120000)
	e.pan = e.producto(catID, "Pan", 102000, 80000)
	e.yogur = e.producto(catID, "Tregar Yogur Bebible 900ml", 190000, 110000)
	e.pan2 = e.producto(catID, "Pan lactal", 102000, 80000)
	e.yogur2 = e.producto(catID, "Yogur frutilla", 190000, 110000)
	mq, qv := dinero.PuntosBasicos(3000), dinero.Centavos(200000) // sin costo: estimado con margen 30 %
	q, err := cat.CrearProducto(ctx, catdominio.DatosProducto{Nombre: "Queso en barra", CategoriaID: catID, Tipo: catdominio.TipoNormal,
		PrecioVentaCentavos: &qv, MargenEstimadoPB: &mq})
	if err != nil {
		t.Fatalf("CrearProducto(Queso): %v", err)
	}
	e.queso = q.ID
	pk := dinero.Centavos(1_200_000)
	plu := int64(101)
	p, err := cat.CrearProducto(ctx, catdominio.DatosProducto{Nombre: "Cheddar", CategoriaID: catID, Tipo: catdominio.TipoPesable,
		PLU: &plu, CostoCentavos: 800_000, PrecioKgCentavos: &pk})
	if err != nil {
		t.Fatalf("CrearProducto(Cheddar): %v", err)
	}
	e.cheddar = p.ID
	return e
}

func (e *entorno) producto(cat int64, nombre string, precio, costo int64) int64 {
	e.t.Helper()
	pv := dinero.Centavos(precio)
	p, err := e.cat.CrearProducto(e.ctx, catdominio.DatosProducto{Nombre: nombre, CategoriaID: cat, Tipo: catdominio.TipoNormal,
		CostoCentavos: dinero.Centavos(costo), PrecioVentaCentavos: &pv})
	if err != nil {
		e.t.Fatalf("CrearProducto(%s): %v", nombre, err)
	}
	return p.ID
}

// desde y hasta de una oferta que está vigente a la hora del reloj de prueba.
func (e *entorno) vigente(p servicio.PedidoOferta) servicio.PedidoOferta {
	if p.VigenciaDesde.IsZero() {
		p.VigenciaDesde = inicio.Add(-24 * time.Hour)
	}
	if p.VigenciaHasta.IsZero() {
		p.VigenciaHasta = inicio.Add(15 * 24 * time.Hour)
	}
	return p
}

// cruzada: hamburguesa dispara, pan es el complemento, con descuento en pesos (máximo seguro $420).
func (e *entorno) cruzada(descuento int64) servicio.PedidoOferta {
	return e.vigente(servicio.PedidoOferta{Titulo: "Hamburguesa + pan", Tipo: dominio.TipoCruzada,
		DescuentoCentavos: dinero.Centavos(descuento),
		Items: []servicio.ItemPedido{
			{ProductoID: e.hamburguesa, CantidadMilesimas: 1000, Rol: dominio.RolDisparador},
			{ProductoID: e.pan, CantidadMilesimas: 1000, Rol: dominio.RolComplemento}}})
}

// combo: hamburguesa + pan a un precio (mínimo seguro $2.300).
func (e *entorno) combo(precio int64) servicio.PedidoOferta {
	return e.vigente(servicio.PedidoOferta{Titulo: "Combo hamburguesa", Tipo: dominio.TipoCombo, PrecioCentavos: dinero.Centavos(precio),
		Items: []servicio.ItemPedido{
			{ProductoID: e.hamburguesa, CantidadMilesimas: 1000, Rol: dominio.RolItem},
			{ProductoID: e.pan, CantidadMilesimas: 1000, Rol: dominio.RolItem}}})
}

// yogures: 2 x $3.500.
func (e *entorno) yogures(titulo string) servicio.PedidoOferta {
	return e.vigente(servicio.PedidoOferta{Titulo: titulo, Tipo: dominio.TipoCantidad, CantidadMinima: 2, PrecioCentavos: 350000,
		Items: []servicio.ItemPedido{{ProductoID: e.yogur, CantidadMilesimas: 1000, Rol: dominio.RolItem}}})
}

func (e *entorno) crear(p servicio.PedidoOferta) servicio.Oferta {
	e.t.Helper()
	o, err := e.svc.Crear(e.ctx, p)
	if err != nil {
		e.t.Fatalf("Crear(%s): %v", p.Titulo, err)
	}
	return o
}

func (e *entorno) contar(q string, args ...any) int {
	e.t.Helper()
	var n int
	if err := e.base.Lector().QueryRowContext(e.t.Context(), q, args...).Scan(&n); err != nil {
		e.t.Fatalf("%s: %v", q, err)
	}
	return n
}

// quiere comprueba el código (y el mensaje si no es "") del error de dominio.
func quiere(t *testing.T, err error, codigo, mensaje string) {
	t.Helper()
	de, ok := errors.AsType[*dominio.Error](err)
	if !ok {
		t.Fatalf("err = %v; quiero *dominio.Error %s", err, codigo)
	}
	if de.Codigo != codigo || (mensaje != "" && de.Mensaje != mensaje) {
		t.Fatalf("err = %q / %q; quiero %s / %q", de.Codigo, de.Mensaje, codigo, mensaje)
	}
}

const (
	msgBajoPisoCruzada = "La oferta queda por debajo del margen mínimo (15 %). El descuento máximo seguro es $420."
	msgBajoPisoCombo   = "La oferta queda por debajo del margen mínimo (15 %). El precio mínimo seguro es $2.300."
	msgPINRequerido    = "Ingresá el PIN del Dueño para guardar la oferta bajo el margen mínimo."
)

// detalleAuditoria devuelve (autorizado_por, detalle) de las filas OFERTA_BAJO_PISO.
func (e *entorno) bajoPiso() (autorizados []int64, detalles []map[string]any) {
	e.t.Helper()
	rows, err := e.base.Lector().QueryContext(e.t.Context(),
		`SELECT COALESCE(autorizado_por, 0), detalle_json, COALESCE(entidad, ''), COALESCE(entidad_id, 0)
		 FROM log_auditoria WHERE accion = 'OFERTA_BAJO_PISO' ORDER BY id`)
	if err != nil {
		e.t.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var aut, eid int64
		var det, ent string
		if err := rows.Scan(&aut, &det, &ent, &eid); err != nil {
			e.t.Fatal(err)
		}
		var m map[string]any
		if err := json.Unmarshal([]byte(det), &m); err != nil {
			e.t.Fatal(err)
		}
		m["_entidad"], m["_entidad_id"] = ent, float64(eid)
		autorizados, detalles = append(autorizados, aut), append(detalles, m)
	}
	return autorizados, detalles
}

// CP-58 RN-25 @PC-5 HU-11 "No se guarda una oferta por debajo del piso": el máximo seguro es $420.
func TestEscenarioNoSeGuardaBajoPiso(t *testing.T) {
	e := nuevoEntorno(t)

	// El máximo seguro ($420) cumple y se guarda sin PIN; un centavo más no (CP-58).
	_, err := e.svc.Crear(e.ctx, e.cruzada(42001))
	quiere(t, err, "bajo_piso", "La oferta queda por debajo del margen mínimo (15 %). El descuento máximo seguro es $420.")
	if n := e.contar("SELECT count(*) FROM oferta"); n != 0 {
		t.Fatalf("se guardó una oferta bajo el piso: %d", n)
	}
	ok := e.crear(e.cruzada(42000))
	if !ok.Evaluacion.CumplePiso || ok.Evaluacion.DescuentoMaximoSeguroCentavos != 42000 || ok.Estado != servicio.EstadoActiva {
		t.Errorf("oferta en el piso = %+v", ok)
	}
	if a, _ := e.bajoPiso(); len(a) != 0 {
		t.Errorf("auditó OFERTA_BAJO_PISO para una oferta que cumple: %d", len(a))
	}

	if _, err := e.svc.Finalizar(e.ctx, ok.ID); err != nil { // libera los productos (AD-4)
		t.Fatal(err)
	}

	// $500 de descuento: 409 con el máximo; los de precio muestran el precio mínimo seguro.
	p := e.cruzada(50000)
	p.Titulo = "Hamburguesa + pan con $500"
	_, err = e.svc.Crear(e.ctx, p)
	quiere(t, err, "bajo_piso", msgBajoPisoCruzada)
	_, err = e.svc.Crear(e.ctx, e.combo(222000))
	quiere(t, err, "bajo_piso", msgBajoPisoCombo)

	// Forzar sin PIN: pide el PIN, no guarda.
	p.ForzarBajoPiso = true
	_, err = e.svc.Crear(e.ctx, p)
	quiere(t, err, "pin_requerido", msgPINRequerido)

	// PIN malo: no guarda, no audita OFERTA_BAJO_PISO, y el rechazo queda (el PIN va fuera de la transacción).
	p.PIN = "000000"
	_, err = e.svc.Crear(e.ctx, p)
	quiere(t, err, "pin_incorrecto", "PIN incorrecto.")
	p.PIN = "12"
	_, err = e.svc.Crear(e.ctx, p)
	quiere(t, err, "pin_formato", "")
	if n := e.contar("SELECT count(*) FROM log_auditoria WHERE accion = 'PIN_RECHAZADO'"); n != 1 {
		t.Errorf("PIN_RECHAZADO auditados = %d; quiero 1 (el PIN se verifica fuera de la transacción)", n)
	}
	if n := e.contar("SELECT count(*) FROM oferta WHERE titulo = ?", p.Titulo); n != 0 {
		t.Fatalf("guardó con PIN malo")
	}

	// Con el PIN del Dueño guarda y audita OFERTA_BAJO_PISO con quién autorizó.
	p.PIN = pinDueno
	o, err := e.svc.Crear(e.ctx, p)
	if err != nil {
		t.Fatalf("forzada con PIN: %v", err)
	}
	if o.Evaluacion.CumplePiso || o.Estado != servicio.EstadoActiva {
		t.Errorf("la oferta forzada = %+v", o)
	}
	aut, det := e.bajoPiso()
	if len(aut) != 1 || aut[0] != e.dueno {
		t.Fatalf("OFERTA_BAJO_PISO: autorizados %v; quiero [%d]", aut, e.dueno)
	}
	d := det[0]
	if d["_entidad"] != "oferta" || d["_entidad_id"] != float64(o.ID) || d["oferta_id"] != float64(o.ID) ||
		d["costo_total_centavos"] != float64(200000) || d["margen_centavos"] != float64(22000) ||
		d["margen_requerido_centavos"] != float64(30000) || d["margen_minimo_pb"] != float64(1500) || d["costo_estimado"] != false {
		t.Errorf("detalle = %v", d)
	}
}

// RN-25 RN-21: el piso se evalúa también al editar una ACTIVA y al activar un borrador.
func TestEditarActivaBajoPiso(t *testing.T) {
	e := nuevoEntorno(t)
	o := e.crear(e.cruzada(42000))

	// PUT de una ACTIVA que queda bajo el piso: 409 sin PIN y la oferta no cambia.
	p := e.cruzada(50000)
	_, err := e.svc.Modificar(e.ctx, o.ID, p)
	quiere(t, err, "bajo_piso", msgBajoPisoCruzada)
	if g, _ := e.svc.Oferta(e.ctx, o.ID); g.DescuentoCentavos != 42000 {
		t.Errorf("el 409 cambió la oferta: descuento %d", g.DescuentoCentavos)
	}
	p.ForzarBajoPiso = true
	_, err = e.svc.Modificar(e.ctx, o.ID, p)
	quiere(t, err, "pin_requerido", msgPINRequerido)

	// Con PIN guarda y audita.
	p.PIN = pinDueno
	g, err := e.svc.Modificar(e.ctx, o.ID, p)
	if err != nil || g.DescuentoCentavos != 50000 || g.Estado != servicio.EstadoActiva {
		t.Fatalf("Modificar forzada = %+v, %v", g, err)
	}
	if aut, _ := e.bajoPiso(); len(aut) != 1 || aut[0] != e.dueno {
		t.Errorf("OFERTA_BAJO_PISO: %v", aut)
	}

	// Activar un borrador que quedó bajo el piso porque subió el costo: 409; con PIN activa y audita.
	b := e.cruzada(42000)
	b.Titulo, b.Estado = "Borrador", servicio.EstadoBorrador
	b.Items[0].ProductoID, b.Items[1].ProductoID = e.yogur2, e.pan2 // otros productos: sin solape con la anterior
	bor := e.crear(b)
	if bor.Estado != servicio.EstadoBorrador {
		t.Fatalf("estado = %s; quiero BORRADOR", bor.Estado)
	}
	if err := exec(e, "UPDATE producto SET costo_centavos = 160000, costo_real = 1 WHERE id = ?", e.yogur2); err != nil {
		t.Fatal(err)
	}
	_, err = e.svc.Activar(e.ctx, bor.ID, servicio.Forzado{})
	quiere(t, err, "bajo_piso", "")
	if g, _ := e.svc.Oferta(e.ctx, bor.ID); g.Estado != servicio.EstadoBorrador {
		t.Errorf("activar rechazada dejó estado %s", g.Estado)
	}
	_, err = e.svc.Activar(e.ctx, bor.ID, servicio.Forzado{Forzar: true})
	quiere(t, err, "pin_requerido", msgPINRequerido)
	act, err := e.svc.Activar(e.ctx, bor.ID, servicio.Forzado{Forzar: true, PIN: pinDueno})
	if err != nil || act.Estado != servicio.EstadoActiva {
		t.Fatalf("Activar forzada = %+v, %v", act, err)
	}
	if aut, _ := e.bajoPiso(); len(aut) != 2 {
		t.Errorf("OFERTA_BAJO_PISO = %d; quiero 2", len(aut))
	}
	// Activar una ACTIVA: transición inválida.
	_, err = e.svc.Activar(e.ctx, act.ID, servicio.Forzado{})
	quiere(t, err, "transicion_invalida", "Solo se activa una oferta en borrador.")
}

func exec(e *entorno, q string, args ...any) error {
	_, err := e.base.Escritor().ExecContext(e.t.Context(), q, args...)
	return err
}

// 7.2: finalizar sin PIN; una finalizada no se edita ni se finaliza de nuevo; no_existe.
func TestOfertas_FinalizarYNoExiste(t *testing.T) {
	e := nuevoEntorno(t)
	o := e.crear(e.yogures("2 yogures"))
	f, err := e.svc.Finalizar(e.ctx, o.ID)
	if err != nil || f.Estado != servicio.EstadoFinalizada || f.Vigente {
		t.Fatalf("Finalizar = %+v, %v", f, err)
	}
	_, err = e.svc.Finalizar(e.ctx, o.ID)
	quiere(t, err, "oferta_finalizada", "")
	_, err = e.svc.Modificar(e.ctx, o.ID, e.yogures("otro"))
	quiere(t, err, "oferta_finalizada", "Esa oferta ya terminó: no se puede editar.")
	_, err = e.svc.Oferta(e.ctx, 999)
	quiere(t, err, "no_existe", "Esa oferta no existe.")
	_, err = e.svc.Finalizar(e.ctx, 999)
	quiere(t, err, "no_existe", "")
	// Un borrador también se finaliza.
	b := e.yogures("borrador")
	b.Estado = servicio.EstadoBorrador
	b.Items[0].ProductoID = e.yogur2
	bor := e.crear(b)
	if f, err := e.svc.Finalizar(e.ctx, bor.ID); err != nil || f.Estado != servicio.EstadoFinalizada {
		t.Errorf("finalizar borrador = %+v, %v", f, err)
	}
	if n := e.contar("SELECT count(*) FROM oferta"); n != 2 {
		t.Errorf("ofertas = %d; quiero 2 (nada se borra)", n)
	}
	if ls, _ := e.svc.Ofertas(e.ctx, servicio.EstadoFinalizada); len(ls) != 2 {
		t.Errorf("finalizadas = %d; quiero 2", len(ls))
	}
}

// AD-4 RN-25: un producto no puede estar en dos ofertas ACTIVA con vigencias que se superponen.
func TestOfertas_SinSolapes(t *testing.T) {
	e := nuevoEntorno(t)
	a := e.yogures("2 yogures")
	a.VigenciaDesde, a.VigenciaHasta = inicio.Add(-24*time.Hour), inicio.Add(10*24*time.Hour)
	oa := e.crear(a)
	const msg = `Tregar Yogur Bebible 900ml ya está en la oferta "2 yogures" en esas fechas. Terminala o cambiá las fechas.`

	// Alta ACTIVA superpuesta (mismo producto, otro rol/tipo, fechas que se pisan): 409 sin PIN.
	b := e.yogures("Yogur por unidad")
	b.Tipo, b.CantidadMinima, b.PrecioCentavos = dominio.TipoPrecio, 0, 180000
	b.VigenciaDesde, b.VigenciaHasta = inicio.Add(5*24*time.Hour), inicio.Add(20*24*time.Hour)
	_, err := e.svc.Crear(e.ctx, b)
	quiere(t, err, "oferta_solapada", msg)
	// Como complemento de una cruzada también cuenta (cualquier rol).
	c := e.cruzada(42000)
	c.Items[1].ProductoID = e.yogur
	c.Items[1].CantidadMilesimas = 1000
	_, err = e.svc.Crear(e.ctx, c)
	quiere(t, err, "oferta_solapada", msg)
	if n := e.contar("SELECT count(*) FROM oferta"); n != 1 {
		t.Fatalf("ofertas = %d; quiero 1 (el 409 no guarda)", n)
	}

	// Vigencias contiguas sin superponer: andan.
	b.VigenciaDesde = a.VigenciaHasta.Add(time.Second)
	ob := e.crear(b)

	// Edición que la pisa: 409; corrida a una fecha libre, anda.
	pisa := b
	pisa.VigenciaDesde = inicio
	_, err = e.svc.Modificar(e.ctx, ob.ID, pisa)
	quiere(t, err, "oferta_solapada", msg)
	pisa.VigenciaDesde = a.VigenciaHasta.Add(2 * time.Second)
	if _, err = e.svc.Modificar(e.ctx, ob.ID, pisa); err != nil {
		t.Errorf("edición sin solape: %v", err)
	}

	// BORRADOR no cuenta; al activarla, sí.
	d := e.yogures("borrador solapado")
	d.Estado = servicio.EstadoBorrador
	od := e.crear(d)
	_, err = e.svc.Activar(e.ctx, od.ID, servicio.Forzado{})
	quiere(t, err, "oferta_solapada", msg)
	// Una FINALIZADA libera el producto (también la que quedó contigua, ob).
	for _, id := range []int64{oa.ID, ob.ID} {
		if _, err := e.svc.Finalizar(e.ctx, id); err != nil {
			t.Fatal(err)
		}
	}
	if o, err := e.svc.Activar(e.ctx, od.ID, servicio.Forzado{}); err != nil || o.Estado != servicio.EstadoActiva {
		t.Errorf("activar tras finalizar la otra = %+v, %v", o, err)
	}
}

// AD-5: con ventas, la oferta solo admite cambiar el título y acortar la vigencia.
func TestOferta_ConVentasSoloTituloYVigenciaMasCorta(t *testing.T) {
	e := nuevoEntorno(t)
	p := e.yogures("2 yogures")
	o := e.crear(p)
	e.venderConOferta(o.ID)

	const msg = "Esa oferta ya tuvo ventas: terminala y creá una nueva."
	cambios := map[string]func(servicio.PedidoOferta) servicio.PedidoOferta{
		"precio":   func(q servicio.PedidoOferta) servicio.PedidoOferta { q.PrecioCentavos = 340000; return q },
		"cantidad": func(q servicio.PedidoOferta) servicio.PedidoOferta { q.CantidadMinima = 3; return q },
		"tipo": func(q servicio.PedidoOferta) servicio.PedidoOferta {
			q.Tipo = dominio.TipoPrecio
			q.CantidadMinima = 0
			return q
		},
		"ítems": func(q servicio.PedidoOferta) servicio.PedidoOferta { q.Items[0].ProductoID = e.yogur2; return q },
		"margen": func(q servicio.PedidoOferta) servicio.PedidoOferta {
			m := dinero.PuntosBasicos(500)
			q.MargenMinimoPB = &m
			return q
		},
		"alargar fin": func(q servicio.PedidoOferta) servicio.PedidoOferta {
			q.VigenciaHasta = q.VigenciaHasta.Add(time.Hour)
			return q
		},
		"mover inicio": func(q servicio.PedidoOferta) servicio.PedidoOferta {
			q.VigenciaDesde = q.VigenciaDesde.Add(time.Hour)
			return q
		},
	}
	for nombre, f := range cambios {
		q := e.yogures("2 yogures")
		q.Items = append([]servicio.ItemPedido(nil), q.Items...)
		_, err := e.svc.Modificar(e.ctx, o.ID, f(q))
		if de, ok := errors.AsType[*dominio.Error](err); !ok || de.Codigo != "oferta_con_ventas" || de.Mensaje != msg {
			t.Errorf("cambiar %s: err = %v; quiero oferta_con_ventas", nombre, err)
		}
	}
	// Título y acortar la vigencia (no antes de ahora): bien.
	q := e.yogures("2 yogures de la casa")
	q.VigenciaHasta = inicio.Add(24 * time.Hour)
	g, err := e.svc.Modificar(e.ctx, o.ID, q)
	if err != nil || g.Titulo != "2 yogures de la casa" || !g.VigenciaHasta.Equal(q.VigenciaHasta) {
		t.Fatalf("título + acortar = %+v, %v", g, err)
	}
	q.VigenciaHasta = inicio.Add(-time.Hour) // antes de ahora: no
	if _, err := e.svc.Modificar(e.ctx, o.ID, q); err == nil {
		t.Error("aceptó acortar la vigencia a antes de ahora")
	}
	// Sin ventas, la misma oferta sí se reconfigura por completo.
	otra := e.crear(e.cruzada(42000))
	m := e.cruzada(30000)
	if g, err := e.svc.Modificar(e.ctx, otra.ID, m); err != nil || g.DescuentoCentavos != 30000 {
		t.Errorf("sin ventas = %+v, %v", g, err)
	}
}

// venderConOferta inserta una venta confirmada con una línea con oferta_id (lo que hace pos al vender).
func (e *entorno) venderConOferta(ofertaID int64) {
	e.t.Helper()
	var usuario, turno, venta int64
	_ = e.base.Escritor().QueryRowContext(e.t.Context(), "SELECT id FROM usuario LIMIT 1").Scan(&usuario)
	ahora := db.Fecha(inicio)
	r, err := e.base.Escritor().ExecContext(e.t.Context(), `INSERT INTO caja_turno (usuario_id, dispositivo_id, estado, fondo_fijo_centavos, apertura, created_at)
		VALUES (?, 1, 'ABIERTO', 0, ?, ?)`, usuario, ahora, ahora)
	if err != nil {
		e.t.Fatal(err)
	}
	turno, _ = r.LastInsertId()
	r, err = e.base.Escritor().ExecContext(e.t.Context(), `INSERT INTO venta (numero_ticket, turno_id, usuario_id, dispositivo_id, fecha_hora,
		total_bruto_centavos, ajustes_centavos, total_final_centavos, estado, facturar_manual, created_at)
		VALUES (1, ?, ?, 1, ?, 380000, -30000, 350000, 'EnCurso', 0, ?)`, turno, usuario, ahora, ahora)
	if err != nil {
		e.t.Fatal(err)
	}
	venta, _ = r.LastInsertId()
	if err := exec(e, `INSERT INTO item_venta (venta_id, producto_id, rubro_id, oferta_id, tipo, descripcion, cantidad_milesimas,
		unidades_por_pack, precio_unitario_centavos, importe_centavos, costo_unitario_centavos, costo_estimado, devuelto_milesimas, created_at)
		SELECT ?, ?, c.rubro_id, ?, 'PRODUCTO', 'Yogur', 2000, 1, 190000, 380000, 110000, 0, 0, ?
		FROM producto p JOIN categoria c ON c.id = p.categoria_id WHERE p.id = ?`, venta, e.yogur, ofertaID, ahora, e.yogur); err != nil {
		e.t.Fatal(err)
	}
}

// RF-14 huecos 5 y 6: validaciones con sus mensajes, también contra el catálogo; Simular no guarda.
func TestOfertas_ValidacionYSimulador(t *testing.T) {
	e := nuevoEntorno(t)
	casos := []struct {
		nombre string
		p      func() servicio.PedidoOferta
		msg    string
	}{
		{"producto inexistente", func() servicio.PedidoOferta { p := e.combo(230000); p.Items[1].ProductoID = 9999; return p }, "Ese producto no existe o está dado de baja."},
		{"pesable en combo", func() servicio.PedidoOferta { p := e.combo(230000); p.Items[1].ProductoID = e.cheddar; return p }, "Los productos por peso solo van en una venta cruzada."},
		{"sin título", func() servicio.PedidoOferta { p := e.combo(230000); p.Titulo = " "; return p }, "Poné un título."},
		{"margen fuera de rango", func() servicio.PedidoOferta {
			p := e.combo(230000)
			m := dinero.PuntosBasicos(10001)
			p.MargenMinimoPB = &m
			return p
		}, "El margen mínimo va de 0 a 10000."},
		{"combo de uno", func() servicio.PedidoOferta { p := e.combo(230000); p.Items = p.Items[:1]; return p }, "Un combo lleva al menos dos productos distintos."},
	}
	for _, c := range casos {
		_, err := e.svc.Crear(e.ctx, c.p())
		quiere(t, err, "datos_invalidos", c.msg)
	}
	// Un genérico de precio libre nunca entra a una oferta.
	var gen int64
	if err := e.base.Lector().QueryRowContext(t.Context(), "SELECT id FROM producto WHERE codigo_generico = '01'").Scan(&gen); err != nil {
		t.Fatal(err)
	}
	p := e.combo(230000)
	p.Items[1].ProductoID = gen
	_, err := e.svc.Crear(e.ctx, p)
	quiere(t, err, "datos_invalidos", "Un producto de precio libre no puede ir en una oferta.")

	// El margen por defecto sale del flag; uno propio lo pisa (RN-25: editable por oferta).
	m := dinero.PuntosBasicos(0)
	sin := e.combo(222000)
	sin.MargenMinimoPB = &m
	o := e.crear(sin)
	if o.MargenMinimoPB != 0 || !o.Evaluacion.CumplePiso {
		t.Errorf("margen propio 0 = %+v", o.Evaluacion)
	}
	if def := e.crear(e.yogures("2 yogures")); def.MargenMinimoPB != 1500 {
		t.Errorf("margen por defecto = %d; quiero 1500", def.MargenMinimoPB)
	}
	// Costo estimado: el queso no tiene costo → la oferta se guarda y queda marcada.
	est := e.vigente(servicio.PedidoOferta{Titulo: "Queso x1", Tipo: dominio.TipoPrecio, PrecioCentavos: 190000,
		Items: []servicio.ItemPedido{{ProductoID: e.queso, CantidadMilesimas: 1000, Rol: dominio.RolItem}}})
	if o := e.crear(est); !o.Evaluacion.CostoEstimado {
		t.Errorf("oferta con costo estimado sin marcar: %+v", o.Evaluacion)
	}

	// Simular: el mismo cálculo sin guardar ni auditar, aun bajo el piso.
	antes := e.contar("SELECT count(*) FROM oferta")
	ev, err := e.svc.Simular(e.ctx, e.cruzada(50000))
	if err != nil {
		t.Fatalf("Simular: %v", err)
	}
	if ev.CumplePiso || ev.DescuentoMaximoSeguroCentavos != 42000 || ev.CostoTotalCentavos != 200000 || ev.MargenRequeridoCentavos != 30000 {
		t.Errorf("evaluación = %+v", ev)
	}
	if e.contar("SELECT count(*) FROM oferta") != antes {
		t.Error("Simular guardó una oferta")
	}
	if a, _ := e.bajoPiso(); len(a) != 0 {
		t.Error("Simular auditó")
	}
	_, err = e.svc.Simular(e.ctx, servicio.PedidoOferta{Tipo: dominio.TipoCombo})
	quiere(t, err, "datos_invalidos", "Poné un título.")
}
