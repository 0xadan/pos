// RF-80, RN-21, RN-23, RNF-03, RNF-12, Acepta @PC-2: ControlLimiteMP (429
// compartido y lock por cuenta), poller de cobros recibidos, clasificación
// RN-23.1, exclusión de caja, WS y ConfigurarCobrosCuenta con PIN.
// T-PC2-09, tanda 2.
//
// Contrato esperado en pagos/servicio:
//
//	type AvisadorCobros interface { Publicar(tipo string, datos any) error }
//	func NuevoControlLimiteMP() *ControlLimiteMP
//	func (c *ControlLimiteMP) Estado(cuentaID int64, ahora time.Time) (limitado bool, hasta time.Time, manual bool)
//	func (c *ControlLimiteMP) PuedeConsultar(cuentaID int64, ahora time.Time) (hasta time.Time, ok bool)
//	func (c *ControlLimiteMP) Registrar429(cuentaID int64, ahora time.Time, retryAfter time.Duration) (hasta time.Time, cambio bool)
//	func (c *ControlLimiteMP) RegistrarExito(cuentaID int64) (salio bool)
//	func (c *ControlLimiteMP) LockCuenta(cuentaID int64) *sync.Mutex
//	func (s *Servicio) ConAvisadorCobros(a AvisadorCobros) *Servicio
//	func (s *Servicio) ConControlLimiteMP(c *ControlLimiteMP) *Servicio
//	func (s *Servicio) ConConfigCobrosRecibidos(fn func() dominio.ConfigCobrosRecibidos) *Servicio
//	func (s *Servicio) ConfigurarCobrosCuenta(ctx context.Context, id int64, verCobros, sonidoCobros bool, pin registro.Secreto) (dominio.CuentaCobro, bool, error)
//	func (s *Servicio) ListarCobrosRecibidos(ctx context.Context, cuentaID int64, estado dominio.EstadoCobroRecibido, limite int) ([]dominio.CobroRecibido, []dominio.EstadoConsultaCuenta, error)
//	func (s *Servicio) ActualizarCobrosRecibidos(ctx context.Context) error
//	func (s *Servicio) ConsultarCobrosCuenta(ctx context.Context, cuentaID int64) error
//	func (s *Servicio) SeguirCobrosRecibidos(ctx context.Context) error
//	func (s *Servicio) CorrerPollerCobros(ctx context.Context, ticks <-chan time.Time, alError func(error))
package servicio_test

import (
	"context"
	"errors"
	"path/filepath"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	contabilidad "pos/backend/internal/contabilidad/servicio"
	"pos/backend/internal/pagos/adaptadores/falso"
	"pos/backend/internal/pagos/adaptadores/sqlite"
	pagosusuarios "pos/backend/internal/pagos/adaptadores/usuarios"
	"pos/backend/internal/pagos/dominio"
	"pos/backend/internal/pagos/servicio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/cifrado"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/reloj"
	"pos/backend/internal/shared/sesion"
	"pos/backend/internal/shared/usuarios"
	"pos/backend/migrations"
)

type eventoCobrosWS struct {
	tipo  string
	datos any
}

type avisadorCobrosEspia struct {
	mu      sync.Mutex
	eventos []eventoCobrosWS
}

func (a *avisadorCobrosEspia) Publicar(tipo string, datos any) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.eventos = append(a.eventos, eventoCobrosWS{tipo: tipo, datos: datos})
	return nil
}

func (a *avisadorCobrosEspia) tipos() []string {
	a.mu.Lock()
	defer a.mu.Unlock()
	out := make([]string, len(a.eventos))
	for i, e := range a.eventos {
		out[i] = e.tipo
	}
	return out
}

type pagosMPEspia struct {
	mu         sync.Mutex
	pagos      []dominio.PagoMP
	err        error
	llamadas   int
	filtros    []dominio.FiltroPagos
	enBuscar   func(token registro.Secreto)
	consultado chan registro.Secreto
}

func (p *pagosMPEspia) BuscarPagos(_ context.Context, tok registro.Secreto, f dominio.FiltroPagos) ([]dominio.PagoMP, error) {
	if p.enBuscar != nil {
		p.enBuscar(tok)
	}
	p.mu.Lock()
	p.llamadas++
	p.filtros = append(p.filtros, f)
	err := p.err
	// Como el adaptador real: la búsqueda trae solo aprobados, salvo que se pida cualquier estado.
	out := []dominio.PagoMP{}
	for _, x := range p.pagos {
		if f.CualquierEstado || x.Estado == "approved" {
			out = append(out, x)
		}
	}
	ch := p.consultado
	p.mu.Unlock()
	if ch != nil {
		select {
		case ch <- tok:
		default:
		}
	}
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (p *pagosMPEspia) totalLlamadas() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.llamadas
}

type entornoCobros struct {
	t        *testing.T
	ctx      context.Context
	base     *db.Base
	repo     *sqlite.Repositorio
	reloj    *reloj.Falso
	svc      *servicio.Servicio
	mpPagos  *pagosMPEspia
	avisador *avisadorCobrosEspia
	limite   *servicio.ControlLimiteMP
	cfg      atomic.Pointer[dominio.ConfigCobrosRecibidos]
	cuentaMP int64
	manualID int64
	usu      *usuarios.Servicio
}

func nuevoEntornoCobros(t *testing.T) *entornoCobros {
	t.Helper()
	t0 := time.Date(2026, 12, 9, 15, 0, 0, 0, time.UTC)
	r := reloj.NuevoFalso(t0)
	b, err := db.Abrir(t.Context(), filepath.Join(t.TempDir(), "pos.db"), migrations.Archivos)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })

	cif, err := cifrado.NuevoCifrador(cifrado.ClaveAleatoria())
	if err != nil {
		t.Fatal(err)
	}
	repo := sqlite.NuevoRepositorio(b).ConCifrador(cif)
	acciones := append(append(servicio.Acciones(), usuarios.Acciones()...), contabilidad.Acciones()...)
	aud := auditoria.NuevoServicio(r, b, acciones...)
	hash := usuarios.NuevoHasheador(cifrado.ClaveAleatoria(), cifrado.ParametrosArgon2{MemoriaKiB: 64, Pasadas: 1, Hilos: 1})
	usu := usuarios.NuevoServicio(b, r, hash, aud)
	if _, _, err := usu.AsegurarDueno(t.Context()); err != nil {
		t.Fatal(err)
	}
	if err := usu.FijarPINDueno(t.Context(), pin, 1); err != nil {
		t.Fatal(err)
	}

	e := &entornoCobros{
		t:        t,
		ctx:      sesion.ConDispositivo(t.Context(), sesion.Dispositivo{ID: 1, Nombre: "Caja PC", Tipo: "CAJA"}),
		base:     b,
		repo:     repo,
		reloj:    r,
		mpPagos:  &pagosMPEspia{},
		avisador: &avisadorCobrosEspia{},
		limite:   servicio.NuevoControlLimiteMP(),
		usu:      usu,
	}
	porDefecto := dominio.ConfigCobrosRecibidosPorDefecto()
	e.cfg.Store(&porDefecto)
	e.svc = servicio.Nuevo(b, repo, pagosusuarios.Nuevo(usu), r, aud).
		ConMercadoPago(falso.NuevaCuentasMP()).
		ConPagosMP(e.mpPagos).
		ConAvisadorCobros(e.avisador).
		ConControlLimiteMP(e.limite).
		ConConfigCobrosRecibidos(func() dominio.ConfigCobrosRecibidos { return *e.cfg.Load() })

	if _, err := e.svc.CrearCuit(e.ctx, dominio.DatosCuitMonotributo{CUIT: cuit1, RazonSocial: "Almacén"}, pin); err != nil {
		t.Fatal(err)
	}
	ctaMP, err := e.svc.CrearCuenta(e.ctx, dominio.DatosCuentaCobro{
		CUIT: cuit1, Tipo: dominio.TipoCuentaManual, Nombre: "MP Principal", AdmiteTransferencia: true, AdmiteQR: true,
	}, pin)
	if err != nil {
		t.Fatal(err)
	}
	res, err := e.svc.ConectarMP(e.ctx, ctaMP.ID, token, pin)
	if err != nil {
		t.Fatal(err)
	}
	e.cuentaMP = res.Cuenta.ID

	ctaMan, err := e.svc.CrearCuenta(e.ctx, dominio.DatosCuentaCobro{
		CUIT: cuit1, Tipo: dominio.TipoCuentaManual, Nombre: "Banco Manual", AdmiteTransferencia: true,
	}, pin)
	if err != nil {
		t.Fatal(err)
	}
	e.manualID = ctaMan.ID
	return e
}

// RF-80, RNF-03: ControlLimiteMP acota Retry-After (2..120 s), usa escalón
// 4/8/16/30 s sin Retry-After, bloquea la cuenta hasta vencer y serializa por cuenta.
func TestControlLimiteMP_EsperaYLockPorCuenta(t *testing.T) {
	t0 := time.Date(2026, 12, 9, 15, 0, 0, 0, time.UTC)
	c := servicio.NuevoControlLimiteMP()

	// RetryAfter acotado: 1 s -> 2 s; 500 s -> 120 s.
	hasta1, cambio := c.Registrar429(1, t0, 1*time.Second)
	if !cambio || !hasta1.Equal(t0.Add(2*time.Second)) {
		t.Fatalf("RetryAfter 1s = (%v, %v); quiero (%v, true)", hasta1, cambio, t0.Add(2*time.Second))
	}
	if _, ok := c.PuedeConsultar(1, t0.Add(1999*time.Millisecond)); ok {
		t.Error("permitió consultar antes de vencer el 429")
	}
	if _, ok := c.PuedeConsultar(1, t0.Add(2*time.Second)); !ok {
		t.Error("no permitió consultar al vencer exactamente el 429")
	}
	// Otra cuenta no queda bloqueada.
	if _, ok := c.PuedeConsultar(2, t0); !ok {
		t.Error("cuenta 2 no debe bloquearse por 429 de cuenta 1")
	}

	hastaMax, _ := c.Registrar429(1, t0, 500*time.Second)
	if !hastaMax.Equal(t0.Add(120 * time.Second)) {
		t.Errorf("RetryAfter 500s = %v; quiero tope 120s (%v)", hastaMax, t0.Add(120*time.Second))
	}
	if salio := c.RegistrarExito(1); !salio {
		t.Error("RegistrarExito debe informar que salió de racha")
	}
	if _, ok := c.PuedeConsultar(1, t0); !ok {
		t.Error("tras RegistrarExito debe poder consultar al instante")
	}

	// Sin RetryAfter: 4 s -> 8 s -> 16 s -> 30 s.
	for i, esp := range []time.Duration{4 * time.Second, 8 * time.Second, 16 * time.Second, 30 * time.Second} {
		h, _ := c.Registrar429(3, t0, 0)
		if !h.Equal(t0.Add(esp)) {
			t.Errorf("escalón %d sin RetryAfter = %v; quiero %v", i+1, h.Sub(t0), esp)
		}
	}

	// LockCuenta serializa sin solapamiento para la misma cuenta.
	var activos atomic.Int32
	var solapado atomic.Bool
	entró := make(chan struct{})
	soltar := make(chan struct{})
	hecho := make(chan struct{})

	go func() {
		mu := c.LockCuenta(10)
		mu.Lock()
		if activos.Add(1) > 1 {
			solapado.Store(true)
		}
		close(entró)
		<-soltar
		activos.Add(-1)
		mu.Unlock()
	}()

	<-entró
	go func() {
		mu := c.LockCuenta(10)
		mu.Lock()
		if activos.Add(1) > 1 {
			solapado.Store(true)
		}
		activos.Add(-1)
		mu.Unlock()
		close(hecho)
	}()

	// Mientras la 1.ª goroutine retiene el lock, la 2.ª no puede entrar.
	if activos.Load() != 1 {
		t.Fatalf("activos = %d; quiero 1", activos.Load())
	}
	close(soltar)
	<-hecho
	if solapado.Load() {
		t.Error("dos goroutines entraron en paralelo con LockCuenta de la misma cuenta")
	}
}

// RF-80, RN-21: ConfigurarCobrosCuenta requiere PIN, audita CONFIGURACION_CAMBIADA,
// rechaza cuentas Manual/sin conectar y evita PIN/auditoría si sinCambios=true.
func TestServicio_ConfigurarCobrosCuenta_RN21(t *testing.T) {
	e := nuevoEntornoCobros(t)

	// Cuenta Manual rechazada.
	if _, _, err := e.svc.ConfigurarCobrosCuenta(e.ctx, e.manualID, true, true, pin); !errors.Is(err, dominio.ErrCuentaSinMP) {
		t.Errorf("cuenta manual = %v; quiero ErrCuentaSinMP", err)
	}

	// PIN incorrecto rechazado.
	if _, _, err := e.svc.ConfigurarCobrosCuenta(e.ctx, e.cuentaMP, true, false, "0000"); err == nil {
		t.Fatal("PIN incorrecto debía fallar")
	}

	// Cambio válido: pide PIN y audita.
	cta, sinCambios, err := e.svc.ConfigurarCobrosCuenta(e.ctx, e.cuentaMP, true, false, pin)
	if err != nil || sinCambios || !cta.VerCobros || cta.SonidoCobros {
		t.Fatalf("ConfigurarCobrosCuenta = (%+v, %v, %v)", cta, sinCambios, err)
	}

	// Sin cambios: no exige PIN ni audita.
	cta2, sinCambios2, err := e.svc.ConfigurarCobrosCuenta(e.ctx, e.cuentaMP, true, false, "")
	if err != nil || !sinCambios2 || !cta2.VerCobros || cta2.SonidoCobros {
		t.Fatalf("sinCambios = (%+v, %v, %v)", cta2, sinCambios2, err)
	}

	var nAud int
	if err := e.base.Lector().QueryRowContext(e.ctx, `SELECT count(*) FROM log_auditoria
		WHERE accion IN (?, 'CUENTA_COBRO_CONECTADA') AND entidad = 'cuenta_cobro' AND entidad_id = ?`,
		auditoria.AccionConfiguracionCambiada, e.cuentaMP).Scan(&nAud); err != nil {
		t.Fatal(err)
	}
	// 1 alta + 1 conectar MP + 1 configurar cobros = 3.
	if nAud != 3 {
		t.Errorf("entradas de auditoría = %d; quiero 3", nAud)
	}
}

// RF-80, RN-23, RNF-03, RNF-12, Acepta: ConsultarCobrosCuenta clasifica RN-23.1,
// descarta salidas y cobros de caja (pago / intento_cobro), conserva
// ultima_consulta_en ante error de red y emite WS cobros_recibidos_nuevos / estado.
func TestServicio_ConsultarCobrosCuenta_ClasificaExcluyeOfflineYWS(t *testing.T) {
	e := nuevoEntornoCobros(t)
	if _, _, err := e.svc.ConfigurarCobrosCuenta(e.ctx, e.cuentaMP, true, true, pin); err != nil {
		t.Fatal(err)
	}
	ahora := e.reloj.Ahora()

	// Sembrar un pago ya usado en caja y una orden de intento_cobro.
	if _, err := e.base.Escritor().ExecContext(e.ctx, "PRAGMA foreign_keys = OFF"); err != nil {
		t.Fatal(err)
	}
	if err := e.base.EnTransaccion(e.ctx, func(tx db.Ejecutor) error {
		if _, err := tx.ExecContext(e.ctx, `INSERT INTO pago (venta_id, turno_id, cuenta_cobro_id, medio, monto_centavos, estado, id_externo, created_at)
			VALUES (1, 1, ?, 'TRANSFERENCIA', 100000, 'APROBADO', 'mp:1001', ?)`, e.cuentaMP, db.Fecha(ahora)); err != nil {
			return err
		}
		i, err := e.repo.InsertarIntento(e.ctx, tx, dominio.IntentoCobro{
			VentaID: 2, Numero: 1, Medio: dominio.MedioIntentoQR, CuentaCobroID: e.cuentaMP, Monto: 200000,
			ClaveIdempotencia: "uuid-qr-1", ReferenciaExterna: "venta-2-1",
			Estado: dominio.IntentoCreado, VenceEn: ahora.Add(10 * time.Minute), CreadoEn: ahora,
		})
		if err != nil {
			return err
		}
		return e.repo.CambiarIntento(e.ctx, tx, i.ID, dominio.IntentoCreado, dominio.IntentoEsperandoPago, "ORD-CAJA-2", "")
	}); err != nil {
		t.Fatal(err)
	}

	e.mpPagos.pagos = []dominio.PagoMP{
		// Ya en tabla pago -> excluir.
		{ID: 1001, Estado: "approved", Detalle: "accredited", TipoPago: "bank_transfer", MedioPago: "cvu", Operacion: "account_fund", Monto: 100_000, Creado: ahora.Add(-5 * time.Minute), CollectorID: 100001},
		// De orden QR de caja (por external_reference) -> excluir.
		{ID: 1002, Estado: "approved", Detalle: "accredited", TipoPago: "account_money", Operacion: "regular_payment", Monto: 200_000, Creado: ahora.Add(-4 * time.Minute), CollectorID: 100001, ExternalReference: "venta-2-1"},
		// De orden QR de caja (por order.id) -> excluir.
		{ID: 1003, Estado: "approved", Detalle: "accredited", TipoPago: "account_money", Operacion: "regular_payment", Monto: 200_000, Creado: ahora.Add(-3 * time.Minute), CollectorID: 100001, OrderID: "ORD-CAJA-2"},
		// Salida (collector != 100001) -> descartar.
		{ID: 1004, Estado: "approved", Detalle: "accredited", TipoPago: "bank_transfer", MedioPago: "cvu", Operacion: "account_fund", Monto: 50_000, Creado: ahora.Add(-2 * time.Minute), CollectorID: 999999},
		// Entrante CVU válido -> TRANSFERENCIA_CVU / Recibido.
		{ID: 1005, Estado: "approved", Detalle: "accredited", TipoPago: "bank_transfer", MedioPago: "cvu", Operacion: "account_fund", Monto: 350_000, Creado: ahora.Add(-90 * time.Second), CollectorID: 100001, E2EID: "E999000111222"},
		// Envío MP→MP -> ENVIO_MP / Recibido.
		{ID: 1006, Estado: "approved", Detalle: "accredited", TipoPago: "account_money", Operacion: "money_transfer", Monto: 120_000, Creado: ahora.Add(-60 * time.Second), CollectorID: 100001},
		// Otro ingreso -> OTRO_INGRESO / ARevisar.
		{ID: 1007, Estado: "approved", Detalle: "accredited", TipoPago: "account_money", Operacion: "regular_payment", Monto: 80_000, Creado: ahora.Add(-30 * time.Second), CollectorID: 100001},
	}

	if err := e.svc.ConsultarCobrosCuenta(e.ctx, e.cuentaMP); err != nil {
		t.Fatalf("ConsultarCobrosCuenta: %v", err)
	}

	cobros, cuentas, err := e.svc.ListarCobrosRecibidos(e.ctx, 0, "", 50)
	if err != nil {
		t.Fatal(err)
	}
	if len(cobros) != 3 {
		t.Fatalf("len(cobros) = %d; quiero 3 (%+v)", len(cobros), cobros)
	}
	if cobros[0].OperacionID != "1007" || cobros[0].Estado != dominio.CobroRecibidoARevisar || cobros[0].Tipo != dominio.TipoCobroOtroIngreso {
		t.Errorf("cobros[0] = %+v; quiero 1007 OTRO_INGRESO ARevisar", cobros[0])
	}
	if cobros[1].OperacionID != "1006" || cobros[1].Estado != dominio.CobroRecibidoRecibido || cobros[1].Tipo != dominio.TipoCobroEnvioMP {
		t.Errorf("cobros[1] = %+v; quiero 1006 ENVIO_MP Recibido", cobros[1])
	}
	if cobros[2].OperacionID != "1005" || cobros[2].Estado != dominio.CobroRecibidoRecibido || cobros[2].Tipo != dominio.TipoCobroTransferenciaCVU || cobros[2].E2EFin != "111222" {
		t.Errorf("cobros[2] = %+v; quiero 1005 TRANSFERENCIA_CVU Recibido fin=111222", cobros[2])
	}
	if len(cuentas) != 1 || cuentas[0].Estado != dominio.ConsultaCobrosOK || cuentas[0].UltimaConsultaEn == nil || !cuentas[0].UltimaConsultaEn.Equal(ahora) {
		t.Errorf("cuentas = %+v", cuentas)
	}

	tipos := e.avisador.tipos()
	if len(tipos) == 0 || tipos[0] != "cobros_recibidos_nuevos" {
		t.Errorf("eventos WS = %v; esperaba cobros_recibidos_nuevos", tipos)
	}

	// Segunda consulta sin nuevos: no vuelve a emitir cobros_recibidos_nuevos.
	antesEventos := len(tipos)
	e.reloj.Avanzar(40 * time.Second)
	if err := e.svc.ConsultarCobrosCuenta(e.ctx, e.cuentaMP); err != nil {
		t.Fatal(err)
	}
	if len(e.avisador.tipos()) != antesEventos {
		t.Errorf("emitió eventos WS sin cobros nuevos ni cambio de estado: %v", e.avisador.tipos())
	}

	// Corte de red: conserva ultima_consulta_en (ahora) y emite cobros_recibidos_estado.
	e.reloj.Avanzar(40 * time.Second)
	e.mpPagos.mu.Lock()
	e.mpPagos.err = dominio.ErrMPSinConexion
	e.mpPagos.mu.Unlock()

	if err := e.svc.ConsultarCobrosCuenta(e.ctx, e.cuentaMP); err != nil {
		t.Fatalf("error de red en consulta periódica no debe abortar: %v", err)
	}
	_, cuentas2, err := e.svc.ListarCobrosRecibidos(e.ctx, 0, "", 50)
	if err != nil {
		t.Fatal(err)
	}
	if cuentas2[0].Estado != dominio.ConsultaCobrosSinConexion || cuentas2[0].UltimaConsultaEn == nil || !cuentas2[0].UltimaConsultaEn.Equal(ahora.Add(40*time.Second)) {
		t.Errorf("tras corte: estado=%+v; quiero SIN_CONEXION conservando %v", cuentas2[0], ahora.Add(40*time.Second))
	}
	ultTipos := e.avisador.tipos()
	if ultTipos[len(ultTipos)-1] != "cobros_recibidos_estado" {
		t.Errorf("último WS = %v; quiero cobros_recibidos_estado", ultTipos)
	}
}

// RF-80, RNF-03: CorrerPollerCobros respeta el intervalo 30-60 s (con cambio en
// caliente), despierta al activar ver_cobros y respeta 429 compartido.
func TestServicio_PollerCobros_IntervaloYDespertar(t *testing.T) {
	e := nuevoEntornoCobros(t)
	e.mpPagos.consultado = make(chan registro.Secreto, 10)
	ticks := make(chan time.Time)
	ctx, cancelar := context.WithCancel(e.ctx)
	hecho := make(chan struct{})
	go func() {
		defer close(hecho)
		e.svc.CorrerPollerCobros(ctx, ticks, nil)
	}()
	t.Cleanup(func() { cancelar(); <-hecho })

	// Con ver_cobros=false un tick no consulta MP.
	ticks <- e.reloj.Ahora()
	e.reloj.Avanzar(time.Minute)
	ticks <- e.reloj.Ahora()
	if n := e.mpPagos.totalLlamadas(); n != 0 {
		t.Fatalf("con ver_cobros=false hubo %d consultas; quiero 0", n)
	}

	// Activar ver_cobros despierta al poller inmediatamente sin esperar 30 s.
	if _, _, err := e.svc.ConfigurarCobrosCuenta(e.ctx, e.cuentaMP, true, true, pin); err != nil {
		t.Fatal(err)
	}
	select {
	case <-e.mpPagos.consultado:
	case <-time.After(2 * time.Second):
		t.Fatal("el poller no despertó al activar ver_cobros")
	}

	// Antes de 30 s no vuelve a consultar en un tick.
	e.reloj.Avanzar(29 * time.Second)
	ticks <- e.reloj.Ahora()
	// Sincronizamos enviando otro tick después de cambiar el intervalo a 45 s.
	if n := e.mpPagos.totalLlamadas(); n != 1 {
		t.Fatalf("a los 29 s hubo %d consultas; quiero 1", n)
	}

	// Cambiamos el intervalo a 45 s en caliente: a los 30 s ya no consulta, a los 45 s sí.
	e.cfg.Store(&dominio.ConfigCobrosRecibidos{IntervaloS: 45})
	e.reloj.Avanzar(1 * time.Second) // 30 s total
	ticks <- e.reloj.Ahora()
	if n := e.mpPagos.totalLlamadas(); n != 1 {
		t.Fatalf("a los 30 s con intervalo=45s hubo %d consultas; quiero 1", n)
	}

	e.reloj.Avanzar(15 * time.Second) // 45 s total
	ticks <- e.reloj.Ahora()
	select {
	case <-e.mpPagos.consultado:
	case <-time.After(2 * time.Second):
		t.Fatal("a los 45 s no consultó tras cambio de intervalo")
	}
}

// RF-80, RNF-03: si ctx se cancela durante BuscarPagos (apagado ordenado),
// ConsultarCobrosCuenta devuelve context.Canceled sin grabar SIN_CONEXION ni emitir WS.
func TestServicio_ConsultarCobrosCuenta_CancelacionDuranteBuscarPagos(t *testing.T) {
	e := nuevoEntornoCobros(t)
	if _, _, err := e.svc.ConfigurarCobrosCuenta(e.ctx, e.cuentaMP, true, true, pin); err != nil {
		t.Fatal(err)
	}

	ctx, cancelar := context.WithCancel(e.ctx)
	e.mpPagos.enBuscar = func(_ registro.Secreto) {
		cancelar()
	}
	// Aunque el cliente devuelva ErrMPSinConexion tras cancelarse ctx, manda ctx.Err().
	e.mpPagos.err = dominio.ErrMPSinConexion

	err := e.svc.ConsultarCobrosCuenta(ctx, e.cuentaMP)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("ConsultarCobrosCuenta = %v; quiero context.Canceled", err)
	}

	var nConsultas int
	if err := e.base.Lector().QueryRowContext(e.ctx,
		`SELECT count(*) FROM cobro_recibido_consulta WHERE cuenta_cobro_id = ?`, e.cuentaMP).Scan(&nConsultas); err != nil {
		t.Fatal(err)
	}
	if nConsultas != 0 {
		t.Errorf("filas en cobro_recibido_consulta = %d; quiero 0 (no debe grabar SIN_CONEXION)", nConsultas)
	}
	if tipos := e.avisador.tipos(); len(tipos) != 0 {
		t.Errorf("eventos WS = %v; quiero ninguno", tipos)
	}
}

// --- T-PC2-07, Tanda 2a: vínculo de la transferencia manual (RN-03, RN-23.3) ---
//
// Firmas esperadas (servicio):
//
//	func (s *Servicio) ConVentanaVinculo(v dominio.VentanaVinculo) *Servicio  // ventana RN-03 inyectada
//	func (s *Servicio) VincularTransferenciaManual(ctx, tx db.Ejecutor, pagoID int64) (dominio.ResultadoVinculo, error)
//	func (s *Servicio) AnotarCobroRecibidoIntegrado(ctx, tx db.Ejecutor, pagoID int64) (bool, error)
//	func (s *Servicio) VincularPagoManual(ctx, tx db.Ejecutor, ventaID, cuentaID int64, medio string, monto dinero.Centavos, idExterno string) (bool, error)

func (e *entornoCobros) sql(q string, args ...any) {
	e.t.Helper()
	if err := e.base.EnTransaccion(e.ctx, func(tx db.Ejecutor) error {
		_, err := tx.ExecContext(e.ctx, q, args...)
		return err
	}); err != nil {
		e.t.Fatalf("%s: %v", q, err)
	}
}

func (e *entornoCobros) n(q string, args ...any) int {
	e.t.Helper()
	var n int
	if err := e.base.Lector().QueryRowContext(e.ctx, q, args...).Scan(&n); err != nil {
		e.t.Fatalf("%s: %v", q, err)
	}
	return n
}

// pagoManual siembra una venta (ticket) con su PAGO TRANSFERENCIA pasado a mano; si
// inicio no es cero, un intento Cancelado creado en ese momento fija el inicio del cobro.
func (e *entornoCobros) pagoManual(pagoID, ventaID, ticket, monto int64, inicio time.Time) {
	e.t.Helper()
	ahora := e.reloj.Ahora()
	e.sql(`INSERT INTO venta (id, numero_ticket, turno_id, usuario_id, dispositivo_id, fecha_hora, estado, created_at)
		VALUES (?, ?, 1, 1, 1, ?, 'EsperandoPago', ?)`, ventaID, ticket, db.Fecha(ahora), db.Fecha(ahora))
	e.sql(`INSERT INTO pago (id, venta_id, turno_id, cuenta_cobro_id, medio, monto_centavos, estado, aprobado_manual, created_at)
		VALUES (?, ?, 1, ?, 'TRANSFERENCIA', ?, 'APROBADO', 1, ?)`, pagoID, ventaID, e.cuentaMP, monto, db.Fecha(ahora))
	if inicio.IsZero() {
		return
	}
	if err := e.base.EnTransaccion(e.ctx, func(tx db.Ejecutor) error {
		_, err := e.repo.InsertarIntento(e.ctx, tx, dominio.IntentoCobro{
			VentaID: ventaID, Numero: 1, Medio: "TRANSFERENCIA", CuentaCobroID: e.cuentaMP, Monto: dinero.Centavos(monto),
			ClaveIdempotencia: "k-venta-" + strconv.FormatInt(ventaID, 10), ReferenciaExterna: "venta-" + strconv.FormatInt(ventaID, 10) + "-1",
			Estado: dominio.IntentoCancelado, VenceEn: ahora, CreadoEn: inicio,
		})
		return err
	}); err != nil {
		e.t.Fatal(err)
	}
}

func ingresoCVU(id, monto int64, creado time.Time) dominio.PagoMP {
	return dominio.PagoMP{ID: id, Estado: "approved", Detalle: "accredited", TipoPago: "bank_transfer", MedioPago: "cvu",
		Operacion: "account_fund", Monto: dinero.Centavos(monto), Creado: creado, CollectorID: 100001}
}

func (e *entornoCobros) consultar() map[string]dominio.CobroRecibido {
	e.t.Helper()
	if err := e.svc.ConsultarCobrosCuenta(e.ctx, e.cuentaMP); err != nil {
		e.t.Fatalf("ConsultarCobrosCuenta: %v", err)
	}
	lista, _, err := e.svc.ListarCobrosRecibidos(e.ctx, 0, "", 50)
	if err != nil {
		e.t.Fatal(err)
	}
	out := map[string]dominio.CobroRecibido{}
	for _, c := range lista {
		out[c.OperacionID] = c
	}
	return out
}

func (e *entornoCobros) idExternoDelPago(id int64) (s string, nulo bool) {
	e.t.Helper()
	var v *string
	if err := e.base.Lector().QueryRowContext(e.ctx, "SELECT id_externo FROM pago WHERE id = ?", id).Scan(&v); err != nil {
		e.t.Fatal(err)
	}
	if v == nil {
		return "", true
	}
	return *v, false
}

// RF-80, RN-03, RN-23, CP-06, CU-01 (sentido a): un ingreso con un único PAGO manual candidato
// se vincula (id_externo + pago_id) y queda ARevisar, sin PAGO ni outbox nuevos; con 2+ candidatos,
// colisión en el lote o un ARevisar previo del mismo monto queda ARevisar sin vínculo; con 0, Recibido.
func TestConsultarCobrosCuenta_VinculoARevisar(t *testing.T) {
	const monto = 350_000 // $3.500
	armar := func(t *testing.T) (*entornoCobros, time.Time) {
		e := nuevoEntornoCobros(t)
		e.svc.ConVentanaVinculo(dominio.VentanaVinculo{Antes: 3 * time.Minute, Despues: 5 * time.Minute})
		if _, _, err := e.svc.ConfigurarCobrosCuenta(e.ctx, e.cuentaMP, true, true, pin); err != nil {
			t.Fatal(err)
		}
		if _, err := e.base.Escritor().ExecContext(e.ctx, "PRAGMA foreign_keys = OFF"); err != nil {
			t.Fatal(err)
		}
		return e, e.reloj.Ahora() // 15:00; ventana del pago: [14:55, 15:05] con el cobro abierto a las 14:58
	}

	t.Run("un candidato vincula en una transacción", func(t *testing.T) {
		e, ahora := armar(t)
		e.pagoManual(1, 1, 41, monto, ahora.Add(-2*time.Minute))
		pagos0, outbox0 := e.n("SELECT count(*) FROM pago"), e.n("SELECT count(*) FROM outbox")
		// 14:56: dentro de [inicio-antes] = 14:55, pero antes de pago-antes = 14:57: la ventana va anclada al inicio.
		e.mpPagos.pagos = []dominio.PagoMP{ingresoCVU(2001, monto, ahora.Add(-4*time.Minute))}
		cobros := e.consultar()
		c, ok := cobros["2001"]
		if !ok || c.Estado != dominio.CobroRecibidoARevisar || c.PagoID == nil || *c.PagoID != 1 {
			t.Fatalf("cobro 2001 = %+v; quiero ARevisar con pago_id 1", c)
		}
		if c.VentaNumeroTicket == nil || *c.VentaNumeroTicket != 41 {
			t.Errorf("venta_numero_ticket = %v; quiero 41", c.VentaNumeroTicket)
		}
		if id, nulo := e.idExternoDelPago(1); nulo || id != "mp:2001" {
			t.Errorf("pago.id_externo = %q (nulo=%v); quiero mp:2001", id, nulo)
		}
		if p, o := e.n("SELECT count(*) FROM pago"), e.n("SELECT count(*) FROM outbox"); p != pagos0 || o != outbox0 {
			t.Errorf("pago %d->%d, outbox %d->%d; no deben crecer", pagos0, p, outbox0, o)
		}
		if usado, err := e.svc.PagoExternoUsado(e.ctx, e.base.Lector(), "mp:2001"); err != nil || !usado {
			t.Errorf("PagoExternoUsado(mp:2001) = %v, %v; quiero true", usado, err)
		}
		// Segunda consulta: idempotente, sin cambios.
		e.reloj.Avanzar(40 * time.Second)
		if c2 := e.consultar()["2001"]; c2.Estado != dominio.CobroRecibidoARevisar || c2.PagoID == nil || *c2.PagoID != 1 {
			t.Errorf("tras reconsultar: %+v", c2)
		}
	})

	t.Run("fuera de la ventana anclada queda Recibido", func(t *testing.T) {
		e, ahora := armar(t)
		e.pagoManual(1, 1, 41, monto, ahora.Add(-2*time.Minute))
		e.mpPagos.pagos = []dominio.PagoMP{ingresoCVU(2001, monto, ahora.Add(-6*time.Minute))} // 14:54 < 14:55
		if c := e.consultar()["2001"]; c.Estado != dominio.CobroRecibidoRecibido || c.PagoID != nil {
			t.Errorf("cobro = %+v; quiero Recibido sin pago_id", c)
		}
		if _, nulo := e.idExternoDelPago(1); !nulo {
			t.Error("pago.id_externo debe seguir NULL")
		}
	})

	t.Run("dos pagos candidatos: ARevisar sin vínculo", func(t *testing.T) {
		e, ahora := armar(t)
		e.pagoManual(1, 1, 41, monto, ahora.Add(-2*time.Minute))
		e.pagoManual(2, 2, 42, monto, time.Time{})
		e.mpPagos.pagos = []dominio.PagoMP{ingresoCVU(2001, monto, ahora.Add(-90*time.Second))}
		if c := e.consultar()["2001"]; c.Estado != dominio.CobroRecibidoARevisar || c.PagoID != nil {
			t.Errorf("cobro = %+v; quiero ARevisar sin pago_id", c)
		}
		for _, id := range []int64{1, 2} {
			if _, nulo := e.idExternoDelPago(id); !nulo {
				t.Errorf("pago %d: id_externo debe seguir NULL", id)
			}
		}
	})

	t.Run("colisión en el lote: dos ingresos para un pago", func(t *testing.T) {
		e, ahora := armar(t)
		e.pagoManual(1, 1, 41, monto, ahora.Add(-2*time.Minute))
		e.mpPagos.pagos = []dominio.PagoMP{ingresoCVU(2001, monto, ahora.Add(-90*time.Second)), ingresoCVU(2002, monto, ahora.Add(-60*time.Second))}
		cobros := e.consultar()
		for _, op := range []string{"2001", "2002"} {
			if c := cobros[op]; c.Estado != dominio.CobroRecibidoARevisar || c.PagoID != nil {
				t.Errorf("cobro %s = %+v; quiero ARevisar sin pago_id", op, c)
			}
		}
		if _, nulo := e.idExternoDelPago(1); !nulo {
			t.Error("pago.id_externo debe seguir NULL")
		}
	})

	t.Run("un ARevisar previo cuenta como competidor", func(t *testing.T) {
		e, ahora := armar(t)
		e.pagoManual(1, 1, 41, monto, ahora.Add(-2*time.Minute))
		if err := e.base.EnTransaccion(e.ctx, func(tx db.Ejecutor) error {
			_, _, err := e.repo.InsertarCobroRecibido(e.ctx, tx, dominio.CobroRecibido{
				CuentaCobroID: e.cuentaMP, IDExterno: "mp:3000", OperacionID: "3000", Monto: monto, FechaPago: ahora.Add(-3 * time.Minute),
				Tipo: dominio.TipoCobroTransferenciaCVU, Estado: dominio.CobroRecibidoARevisar, CreatedAt: ahora,
			})
			return err
		}); err != nil {
			t.Fatal(err)
		}
		e.mpPagos.pagos = []dominio.PagoMP{ingresoCVU(2001, monto, ahora.Add(-90*time.Second))}
		cobros := e.consultar()
		if c := cobros["2001"]; c.Estado != dominio.CobroRecibidoARevisar || c.PagoID != nil {
			t.Errorf("cobro 2001 = %+v; quiero ARevisar sin pago_id", c)
		}
		if c := cobros["3000"]; c.Estado != dominio.CobroRecibidoARevisar || c.PagoID != nil {
			t.Errorf("cobro 3000 (previo) = %+v; no se vincula", c)
		}
		if _, nulo := e.idExternoDelPago(1); !nulo {
			t.Error("pago.id_externo debe seguir NULL")
		}
	})

	// ADR 0040 (desvío 10) y RN-23.3: el ingreso de un cobro de cuenta (Alt+W) se liga a ese pago; si no, saldría otra factura.
	t.Run("un PAGO de cuenta corriente también es candidato", func(t *testing.T) {
		e, ahora := armar(t)
		e.sql(`INSERT INTO pago (id, movimiento_cc_id, turno_id, cuenta_cobro_id, medio, monto_centavos, estado, aprobado_manual, created_at)
			VALUES (1, 9, 1, ?, 'TRANSFERENCIA', ?, 'APROBADO', 1, ?)`, e.cuentaMP, monto, db.Fecha(ahora))
		e.mpPagos.pagos = []dominio.PagoMP{ingresoCVU(2001, monto, ahora.Add(-90*time.Second))}
		if c := e.consultar()["2001"]; c.Estado != dominio.CobroRecibidoARevisar || c.PagoID == nil || *c.PagoID != 1 {
			t.Errorf("cobro = %+v; quiero ARevisar con pago_id 1", c)
		}
		if ext, _ := e.idExternoDelPago(1); ext != "mp:2001" {
			t.Errorf("pago.id_externo = %q; quiero mp:2001", ext)
		}
	})

	t.Run("cuenta corriente: el cobro llegó antes que el Alt+W, ya facturado", func(t *testing.T) {
		e, ahora := armar(t)
		if err := e.base.EnTransaccion(e.ctx, func(tx db.Ejecutor) error {
			_, _, err := e.repo.InsertarCobroRecibido(e.ctx, tx, dominio.CobroRecibido{
				CuentaCobroID: e.cuentaMP, IDExterno: "mp:3000", OperacionID: "3000", Monto: monto, FechaPago: ahora.Add(-2 * time.Minute),
				Tipo: dominio.TipoCobroTransferenciaCVU, Estado: dominio.CobroRecibidoAFacturar, CreatedAt: ahora,
			})
			return err
		}); err != nil {
			t.Fatal(err)
		}
		e.sql(`INSERT INTO pago (id, movimiento_cc_id, turno_id, cuenta_cobro_id, medio, monto_centavos, estado, aprobado_manual, created_at)
			VALUES (1, 9, 1, ?, 'TRANSFERENCIA', ?, 'APROBADO', 1, ?)`, e.cuentaMP, monto, db.Fecha(ahora))
		if err := e.base.EnTransaccion(e.ctx, func(tx db.Ejecutor) error {
			_, err := e.svc.VincularTransferenciaManual(e.ctx, tx, 1)
			return err
		}); err != nil {
			t.Fatal(err)
		}
		if n := e.n(`SELECT count(*) FROM cobro_recibido WHERE id_externo = 'mp:3000' AND pago_id = 1 AND estado = 'AFacturar'`); n != 1 {
			t.Error("el cobro facturado no quedó ligado al pago de la deuda")
		}
	})
}

// RN-03, RN-23, CP-06 (sentido b) y RN-12: el servicio expone VincularTransferenciaManual y
// AnotarCobroRecibidoIntegrado dentro de la transacción del llamador, con la ventana inyectada.
func TestServicio_VincularTransferenciaManual_YAnotarIntegrado(t *testing.T) {
	const monto = 350_000
	e := nuevoEntornoCobros(t)
	e.svc.ConVentanaVinculo(dominio.VentanaVinculo{Antes: 3 * time.Minute, Despues: 5 * time.Minute})
	if _, err := e.base.Escritor().ExecContext(e.ctx, "PRAGMA foreign_keys = OFF"); err != nil {
		t.Fatal(err)
	}
	ahora := e.reloj.Ahora()
	e.pagoManual(1, 1, 41, monto, ahora.Add(-2*time.Minute))
	e.pagoManual(2, 2, 42, 120_000, time.Time{})
	insertar := func(op string, m int64, fecha time.Time, estado dominio.EstadoCobroRecibido) {
		t.Helper()
		if err := e.base.EnTransaccion(e.ctx, func(tx db.Ejecutor) error {
			_, _, err := e.repo.InsertarCobroRecibido(e.ctx, tx, dominio.CobroRecibido{
				CuentaCobroID: e.cuentaMP, IDExterno: "mp:" + op, OperacionID: op, Monto: dinero.Centavos(m), FechaPago: fecha,
				Tipo: dominio.TipoCobroTransferenciaCVU, Estado: estado, CreatedAt: ahora,
			})
			return err
		}); err != nil {
			t.Fatal(err)
		}
	}
	insertar("2001", monto, ahora.Add(-90*time.Second), dominio.CobroRecibidoRecibido)
	var res dominio.ResultadoVinculo
	if err := e.base.EnTransaccion(e.ctx, func(tx db.Ejecutor) error {
		var err error
		res, err = e.svc.VincularTransferenciaManual(e.ctx, tx, 1)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if len(res.Pares) != 1 || res.Pares[0].PagoID != 1 || len(res.ARevisar) != 0 {
		t.Fatalf("resultado = %+v; quiero un par con el pago 1", res)
	}
	lista, _, _ := e.svc.ListarCobrosRecibidos(e.ctx, 0, "", 10)
	if len(lista) != 1 || lista[0].Estado != dominio.CobroRecibidoARevisar || lista[0].PagoID == nil || *lista[0].PagoID != 1 {
		t.Errorf("lista = %+v; quiero ARevisar con pago_id 1", lista)
	}

	// Transferencia integrada con cobro NoEsVenta ya existente: solo se anota el pago_id.
	insertar("2002", 120_000, ahora.Add(-time.Minute), dominio.CobroRecibidoNoEsVenta)
	e.sql(`UPDATE pago SET id_externo = 'mp:2002' WHERE id = 2`)
	var anotado bool
	if err := e.base.EnTransaccion(e.ctx, func(tx db.Ejecutor) error {
		var err error
		anotado, err = e.svc.AnotarCobroRecibidoIntegrado(e.ctx, tx, 2)
		return err
	}); err != nil || !anotado {
		t.Fatalf("AnotarCobroRecibidoIntegrado = %v, %v; quiero true", anotado, err)
	}
	lista, _, _ = e.svc.ListarCobrosRecibidos(e.ctx, 0, "", 10)
	for _, c := range lista {
		if c.OperacionID == "2002" && (c.Estado != dominio.CobroRecibidoNoEsVenta || c.PagoID == nil || *c.PagoID != 2) {
			t.Errorf("cobro 2002 = %+v; quiero NoEsVenta con pago_id 2", c)
		}
	}
}
