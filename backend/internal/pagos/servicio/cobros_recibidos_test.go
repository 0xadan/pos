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
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"pos/backend/internal/pagos/adaptadores/falso"
	"pos/backend/internal/pagos/adaptadores/sqlite"
	pagosusuarios "pos/backend/internal/pagos/adaptadores/usuarios"
	"pos/backend/internal/pagos/dominio"
	"pos/backend/internal/pagos/servicio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/cifrado"
	"pos/backend/internal/shared/db"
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
	out := append([]dominio.PagoMP(nil), p.pagos...)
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
	cfg      dominio.ConfigCobrosRecibidos
	cuentaMP int64
	manualID int64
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
	acciones := append(servicio.Acciones(), usuarios.Acciones()...)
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
		cfg:      dominio.ConfigCobrosRecibidosPorDefecto(),
	}
	e.svc = servicio.Nuevo(b, repo, pagosusuarios.Nuevo(usu), r, aud).
		ConMercadoPago(falso.NuevaCuentasMP()).
		ConPagosMP(e.mpPagos).
		ConAvisadorCobros(e.avisador).
		ConControlLimiteMP(e.limite).
		ConConfigCobrosRecibidos(func() dominio.ConfigCobrosRecibidos { return e.cfg })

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
		WHERE accion = ? AND entidad = 'cuenta_cobro' AND entidad_id = ?`,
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
		{ID: 1006, Estado: "approved", Detalle: "accredited", TipoPago: "money_transfer", Operacion: "account_fund", Monto: 120_000, Creado: ahora.Add(-60 * time.Second), CollectorID: 100001},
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
	e.cfg = dominio.ConfigCobrosRecibidos{IntervaloS: 45}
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
