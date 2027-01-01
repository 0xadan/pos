package servicio

// Sorteo con cupones (T-NUE-161, RF-100, RN-32, RN-21): puertos, alta, edición, suspender, reanudar y lo que se
// muestra. No toca el cálculo de ofertas: tipos propios (Sorteos, no Servicio). Sin red.

import (
	"cmp"
	"context"
	"errors"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"pos/backend/internal/ofertas/dominio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/operador"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/reloj"
	"pos/backend/internal/shared/sesion"
)

// Acciones de auditoría del sorteo (RN-21).
const (
	AccionSorteoCambiado       = "SORTEO_CAMBIADO"
	AccionSorteoCuponGratis    = "SORTEO_CUPON_GRATIS"
	AccionSorteoCuponReimpreso = "SORTEO_CUPON_REIMPRESO"
	AccionSorteoGanador        = "SORTEO_GANADOR"
	AccionSorteoPremioRetirado = "SORTEO_PREMIO_RETIRADO"
)

const (
	entidadSorteo    = "sorteo"
	maxMotivoSorteo  = 200
	maxNombreSorteo  = 60
	maxPremioSorteo  = 50
	maxCantidadSorte = 1_000_000_000 // milésimas

	// MotivoPremioSorteo es el motivo del consumo interno del premio retirado (RF-51).
	MotivoPremioSorteo = "Premio de sorteo"
)

// Códigos de error propios del sorteo (todos 409).
const (
	codigoOtroEnMarcha     = "otro_en_marcha"
	codigoSorteoConNumeros = "sorteo_con_numeros"
	codigoTodaviaNo        = "todavia_no"
	codigoSinNumeros       = "sin_numeros"
	codigoYaHayGanador     = "ya_hay_ganador"
	codigoNumeroAnulado    = "numero_anulado"
	codigoYaRetirado       = "ya_retirado"
	codigoNoEnMarcha       = "no_en_marcha"
)

var (
	errSorteoNoExiste   = dominio.NuevoError(dominio.CodigoNoExiste, "Ese sorteo no existe.")
	errOtroSorteo       = dominio.NuevoError(codigoOtroEnMarcha, "Ya hay otro sorteo.")
	errSorteoConNumeros = dominio.NuevoError(codigoSorteoConNumeros, "Ya se entregaron números: solo se cambian el nombre y el enlace.")
	errSorteoNoEnMarcha = dominio.NuevoError(codigoNoEnMarcha, "El sorteo no está en marcha.")
	errSorteoSinPermiso = dominio.NuevoError(dominio.CodigoSinPermiso, "Esto lo puede hacer solo el Dueño.")
	errSorteoPIN        = dominio.NuevoError(dominio.CodigoPINRequerido, "Ingresá el PIN del Dueño.")
)

// Sorteo es el sorteo guardado, sin el premio. Datos.Premio va vacío salvo que se pida.
type Sorteo struct {
	ID               int64
	Estado           dominio.EstadoSorteo
	Datos            dominio.DatosSorteo
	MotivoSuspension string
	SuspendidoEn     time.Time // cero = nunca
}

// CuponSorteo es un cupón: el de una venta o uno gratis (VentaID 0).
type CuponSorteo struct {
	ID, SorteoID, VentaID int64
	Base, Fiado           dinero.Centavos
	TopeAplicado          bool
	UsuarioID             int64
	AutorizadoPor         *int64
	Clave                 string
	CreadoEn              time.Time
}

// NumeroSorteo es un número entregado.
type NumeroSorteo struct {
	ID, CuponID     int64
	Numero          int
	Anulado, Gratis bool
}

// ImpresionSorteo es un pedido de impresión de un cupón.
type ImpresionSorteo struct {
	ID, CuponID   int64
	Reimpresion   bool
	Clave         string
	UsuarioID     int64
	AutorizadoPor *int64
	PedidoEn      time.Time
	ImpresoEn     time.Time // cero = pendiente
}

// ResultadoSorteo es una elección de ganador, con su número y su retiro si lo hay.
type ResultadoSorteo struct {
	ID, SorteoID, NumeroID int64
	Orden, Numero          int
	VentaID                int64 // 0 = cupón gratis
	ElegidoEn              time.Time
	RetiraHasta            string
	UsuarioID              int64
	Usuario                string
	AutorizadoPor          int64
	Clave                  string
	EnJuego, Gratis        int
	Anulados, Indice       int
	ListaSHA256            string
	AnuladoEn              time.Time // cero = válido
	Retiro                 *RetiroSorteo
}

// RetiroSorteo es la entrega del premio.
type RetiroSorteo struct {
	ResultadoID int64
	RetiradoEn  time.Time
	UsuarioID   int64
	Usuario     string
	Clave       string
}

// ConteosSorteo son las cuatro tarjetas: números válidos y anulados, ventas con cupón y cupones gratis.
type ConteosSorteo struct{ EnJuego, Anulados, Ventas, Gratis int }

// RepositorioSorteos persiste el sorteo. Todo corre en el ejecutor de quien llama.
type RepositorioSorteos interface {
	Insertar(ctx context.Context, q db.Ejecutor, s Sorteo, clave string, ahora time.Time) (int64, error)
	Actualizar(ctx context.Context, q db.Ejecutor, s Sorteo) error
	ReemplazarPremio(ctx context.Context, q db.Ejecutor, sorteoID int64, premio []dominio.PremioSorteo) error
	Premio(ctx context.Context, q db.Ejecutor, sorteoID int64) ([]dominio.PremioSorteo, error) // sin nombres
	Leer(ctx context.Context, q db.Ejecutor, id int64) (Sorteo, bool, error)
	IDDeClave(ctx context.Context, q db.Ejecutor, clave string) (int64, bool, error)
	Listar(ctx context.Context, q db.Ejecutor) ([]Sorteo, error) // del último al primero
	// ActivosEn son los ACTIVO cuyas compras incluyen ese momento (a lo sumo uno).
	ActivosEn(ctx context.Context, q db.Ejecutor, momento time.Time) (Sorteo, bool, error)
	// HayOtroActivo: otro ACTIVO que todavía no terminó sus compras, o que pisa esas fechas.
	HayOtroActivo(ctx context.Context, q db.Ejecutor, excluirID int64, ahora time.Time, desde, hasta string) (bool, error)
	TieneNumeros(ctx context.Context, q db.Ejecutor, sorteoID int64) (bool, error)
	Conteos(ctx context.Context, q db.Ejecutor, sorteoID int64) (ConteosSorteo, error)

	InsertarCupon(ctx context.Context, q db.Ejecutor, c CuponSorteo) (int64, error)
	LeerCupon(ctx context.Context, q db.Ejecutor, id int64) (CuponSorteo, bool, error)
	CuponDeVenta(ctx context.Context, q db.Ejecutor, ventaID int64) (CuponSorteo, bool, error)
	CuponDeClave(ctx context.Context, q db.Ejecutor, clave string) (CuponSorteo, bool, error)
	// Cupones son los del sorteo con id menor que antesDe (0 = desde el último), del último al primero.
	Cupones(ctx context.Context, q db.Ejecutor, sorteoID, antesDe int64, limite int) ([]CuponSorteo, error)
	TotalCupones(ctx context.Context, q db.Ejecutor, sorteoID int64) (int, error)
	GratisEntre(ctx context.Context, q db.Ejecutor, ini, fin time.Time) (int, error)
	// InsertarNumeros guarda «cantidad» números seguidos al último del sorteo.
	InsertarNumeros(ctx context.Context, q db.Ejecutor, c CuponSorteo, cantidad int) error
	NumerosDeCupon(ctx context.Context, q db.Ejecutor, cuponID int64) ([]NumeroSorteo, error) // por número
	NumerosValidos(ctx context.Context, q db.Ejecutor, sorteoID int64) ([]NumeroSorteo, error)
	AnularNumero(ctx context.Context, q db.Ejecutor, numeroID, devolucionID int64, motivo string, ahora time.Time) error

	InsertarImpresion(ctx context.Context, q db.Ejecutor, i ImpresionSorteo) (int64, error)
	LeerImpresion(ctx context.Context, q db.Ejecutor, id int64) (ImpresionSorteo, bool, error)
	ImpresionDeClave(ctx context.Context, q db.Ejecutor, clave string) (ImpresionSorteo, bool, error)
	UltimaImpresion(ctx context.Context, q db.Ejecutor, cuponID int64) (ImpresionSorteo, bool, error)
	YaImpreso(ctx context.Context, q db.Ejecutor, cuponID int64) (bool, error) // algún pedido ya salió en papel
	MarcarImpresa(ctx context.Context, q db.Ejecutor, id int64, ahora time.Time) error

	Resultados(ctx context.Context, q db.Ejecutor, sorteoID int64) ([]ResultadoSorteo, error) // por orden
	InsertarResultado(ctx context.Context, q db.Ejecutor, r ResultadoSorteo) (int64, error)
	InsertarRetiro(ctx context.Context, q db.Ejecutor, r RetiroSorteo) error
}

// CatalogoSorteos da los productos del premio. ProductosPorID trae solo los activos; NombreProducto, cualquiera.
type CatalogoSorteos interface {
	ProductosPorID(ctx context.Context, q db.Ejecutor, ids []int64) (map[int64]dominio.ItemOferta, error)
	NombreProducto(ctx context.Context, id int64) (string, error)
}

// PINSorteos valida el PIN del Dueño sin dejarlo verificado. Con siempre=true no vale que ya lo esté (ganador).
type PINSorteos interface {
	VerificarSorteo(ctx context.Context, accion string, operadorID, dispositivoID int64, pin registro.Secreto, siempre bool) (int64, error)
}

// Azar elige un índice en [0, n).
type Azar interface {
	Indice(n int) (int, error)
}

// ColaCupones es el outbox (lo cumple *outbox.Outbox).
type ColaCupones interface {
	Publicar(ctx context.Context, tx db.Ejecutor, tipo string, payload any) (int64, error)
	Despertar()
}

// ConsumoInterno registra la salida del premio en la transacción del retiro (lo cumple contabilidad).
type ConsumoInterno interface {
	RegistrarConsumoTx(ctx context.Context, tx db.Ejecutor, productoID int64, cantidad dinero.Milesimas, motivo string) error
}

// VentaSorteada es lo que se muestra de la venta de un cupón.
type VentaSorteada struct {
	NumeroTicket    int64
	FechaHora       time.Time
	Total, Devuelto dinero.Centavos
	Anulada         bool
}

// VentasSorteo son las ventas, vistas desde el sorteo. Los dos métodos leen con su propia conexión.
type VentasSorteo interface {
	VentasDeCupones(ctx context.Context, ids []int64) (map[int64]VentaSorteada, error)
	// MargenDelMes es la ganancia neta sobre las ventas del mes de «ahora»; ok=false sin ventas o sin ganancia.
	MargenDelMes(ctx context.Context, ahora time.Time) (margen dinero.PuntosBasicos, ok bool, err error)
}

// ConfigSorteos son las llaves vigentes (sorteos, sorteo_gratis_por_dia).
type ConfigSorteos struct {
	Prendido     bool
	GratisPorDia int
}

// DepsSorteos son las dependencias del servicio.
type DepsSorteos struct {
	Base    *db.Base
	Repo    RepositorioSorteos
	Cat     CatalogoSorteos
	Reloj   reloj.Reloj
	Aud     *auditoria.Servicio
	PIN     PINSorteos
	Azar    Azar
	Cola    ColaCupones
	Consumo ConsumoInterno
	Ventas  VentasSorteo
	Config  func() ConfigSorteos
}

// Sorteos junta los casos de uso del sorteo.
type Sorteos struct{ d DepsSorteos }

// NuevoSorteos arma el servicio.
func NuevoSorteos(d DepsSorteos) *Sorteos { return &Sorteos{d} }

func (s *Sorteos) ahora() time.Time { return s.d.Reloj.Ahora().UTC().Truncate(time.Millisecond) }

func (s *Sorteos) lector(ctx context.Context, fn func(q db.Ejecutor) error) error {
	return s.d.Base.EnLectura(ctx, fn)
}

// quien es el operador y el equipo del pedido.
type quien struct {
	usuario, dispositivo int64
	cajero               bool
}

func quienDe(ctx context.Context) (quien, error) {
	disp, ok := sesion.DispositivoDe(ctx)
	if !ok {
		return quien{}, ErrSinDispositivo
	}
	op, ok := operador.De(ctx)
	if !ok || op.UsuarioID == 0 {
		return quien{}, errSinOperador
	}
	return quien{usuario: op.UsuarioID, dispositivo: disp.ID, cajero: op.Rol == operador.RolCajero}, nil
}

// autorizar pide el PIN del Dueño, siempre fuera de la transacción.
func (s *Sorteos) autorizar(ctx context.Context, accion string, q quien, pin registro.Secreto) (*int64, error) {
	dueno, err := s.d.PIN.VerificarSorteo(ctx, accion, q.usuario, q.dispositivo, pin, false)
	if err != nil {
		return nil, err
	}
	return &dueno, nil
}

func (s *Sorteos) auditar(ctx context.Context, tx db.Ejecutor, q quien, autorizado *int64, accion string, sorteoID int64, detalle any) error {
	_, err := s.d.Aud.Registrar(ctx, tx, auditoria.Entrada{UsuarioID: q.usuario, AutorizadoPor: autorizado,
		DispositivoID: q.dispositivo, Accion: accion, Entidad: entidadSorteo, EntidadID: &sorteoID, Detalle: detalle})
	return err
}

func (s *Sorteos) leer(ctx context.Context, q db.Ejecutor, id int64) (Sorteo, error) {
	so, ok, err := s.d.Repo.Leer(ctx, q, id)
	if err != nil {
		return Sorteo{}, err
	}
	if !ok {
		return Sorteo{}, errSorteoNoExiste
	}
	return so, nil
}

// vigente es el último resultado (nil = sin ganador).
func vigente(rs []ResultadoSorteo) *ResultadoSorteo {
	if len(rs) == 0 {
		return nil
	}
	return &rs[len(rs)-1]
}

func ganadorDe(r *ResultadoSorteo) *dominio.GanadorSorteo {
	if r == nil {
		return nil
	}
	return &dominio.GanadorSorteo{RetiraHasta: r.RetiraHasta, Anulado: !r.AnuladoEn.IsZero(), Retirado: r.Retiro != nil}
}

// situacion calcula lo que se muestra y devuelve los resultados.
func (s *Sorteos) situacion(ctx context.Context, q db.Ejecutor, so Sorteo) (dominio.SituacionSorteo, []ResultadoSorteo, error) {
	rs, err := s.d.Repo.Resultados(ctx, q, so.ID)
	if err != nil {
		return "", nil, err
	}
	return dominio.SituacionDelSorteo(so.Estado, so.Datos.Desde, so.Datos.Hasta, ganadorDe(vigente(rs)), s.ahora()), rs, nil
}

// PedidoSorteo es el formulario.
type PedidoSorteo struct {
	Datos   dominio.DatosSorteo // del premio solo ProductoID y CantidadMilesimas
	Activar bool
	PIN     registro.Secreto
	Clave   string // solo en el alta
}

func errCampo(campo, mensaje string) error {
	return &dominio.Error{Codigo: dominio.CodigoDatosInvalidos, Mensaje: mensaje, Campo: campo}
}

// normalizar limpia el formulario y junta los productos repetidos.
func normalizar(d dominio.DatosSorteo) (dominio.DatosSorteo, error) {
	d.Nombre = strings.TrimSpace(d.Nombre)
	if utf8.RuneCountInString(d.Nombre) > maxNombreSorteo {
		return d, errCampo("nombre", "El nombre es muy largo.")
	}
	if len(d.Premio) > maxPremioSorteo {
		return d, errCampo("premio", "Son demasiados productos.")
	}
	var premio []dominio.PremioSorteo
	for _, p := range d.Premio {
		if p.ProductoID <= 0 || p.CantidadMilesimas <= 0 || p.CantidadMilesimas > maxCantidadSorte {
			return d, errCampo("premio", "Revisá las cantidades del premio.")
		}
		if i := slices.IndexFunc(premio, func(x dominio.PremioSorteo) bool { return x.ProductoID == p.ProductoID }); i >= 0 {
			premio[i].CantidadMilesimas += p.CantidadMilesimas
			continue
		}
		premio = append(premio, p)
	}
	d.Premio = premio
	if e, ok := dominio.NormalizarEnlaceGrupo(d.Enlace); ok {
		d.Enlace = e // uno inválido queda como está: lo rechaza la validación
	}
	return d, nil
}

// conCostos pone el nombre y el costo de hoy en cada producto del premio.
func (s *Sorteos) conCostos(ctx context.Context, q db.Ejecutor, premio []dominio.PremioSorteo) ([]dominio.PremioSorteo, error) {
	ids := make([]int64, len(premio))
	for i, p := range premio {
		ids[i] = p.ProductoID
	}
	prods, err := s.d.Cat.ProductosPorID(ctx, q, ids)
	if err != nil {
		return nil, err
	}
	out := slices.Clone(premio)
	for i := range out {
		it, ok := prods[out[i].ProductoID]
		if !ok {
			return nil, errCampo("premio", "Ese producto no existe.")
		}
		out[i].Nombre, out[i].CostoCentavos = it.Nombre, 0
		if it.CostoReal {
			out[i].CostoCentavos = it.CostoCentavos
		}
	}
	return out, nil
}

func validar(d dominio.DatosSorteo, activar bool, ahora time.Time) error {
	if errs := dominio.ValidarSorteo(d, activar, ahora); len(errs) > 0 {
		return errCampo(errs[0].Campo, errs[0].Mensaje)
	}
	return nil
}

// borrable saca de un borrador lo que la base no guarda (días mal, números en cero).
func borrable(d dominio.DatosSorteo) dominio.DatosSorteo {
	for _, dia := range []*string{&d.Desde, &d.Hasta, &d.FechaSorteo} {
		if _, ok := dominio.LeerDia(*dia); !ok {
			*dia = ""
		}
	}
	d.MontoPorNumero = max(0, min(d.MontoPorNumero, dinero.MaxImporteCentavos))
	d.Tope = max(0, min(d.Tope, dominio.MaxTopeSorteo))
	d.PlazoDias = max(0, min(d.PlazoDias, 365))
	return d
}

func (s *Sorteos) sinOtro(ctx context.Context, q db.Ejecutor, id int64, d dominio.DatosSorteo) error {
	hay, err := s.d.Repo.HayOtroActivo(ctx, q, id, s.ahora(), d.Desde, d.Hasta)
	if err != nil {
		return err
	}
	if hay {
		return errOtroSorteo
	}
	return nil
}

// Crear guarda un sorteo, borrador o activo. La misma clave devuelve el que ya se creó.
func (s *Sorteos) Crear(ctx context.Context, p PedidoSorteo) (VistaSorteo, error) {
	var vacio VistaSorteo
	quien, err := quienDe(ctx)
	if err != nil {
		return vacio, err
	}
	if p.Clave == "" {
		return vacio, dominio.DatosInvalidos("Falta la clave del pedido.")
	}
	var previo int64
	var premio []dominio.PremioSorteo
	d, err := normalizar(p.Datos)
	if err != nil {
		return vacio, err
	}
	if err := s.lector(ctx, func(q db.Ejecutor) error {
		id, hay, err := s.d.Repo.IDDeClave(ctx, q, p.Clave)
		if err != nil || hay {
			previo = id
			return err
		}
		premio, err = s.conCostos(ctx, q, d.Premio)
		return err
	}); err != nil {
		return vacio, err
	}
	if previo != 0 {
		return s.Ver(ctx, previo)
	}
	d.Premio = premio
	if err := validar(d, p.Activar, s.ahora()); err != nil {
		return vacio, err
	}
	aut, err := s.autorizar(ctx, AccionSorteoCambiado, quien, p.PIN)
	if err != nil {
		return vacio, err
	}
	var id int64
	err = s.d.Base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		if x, hay, err := s.d.Repo.IDDeClave(ctx, tx, p.Clave); err != nil || hay {
			id = x
			return err
		}
		so := Sorteo{Estado: dominio.SorteoBorrador, Datos: borrable(d)}
		if p.Activar {
			so.Estado = dominio.SorteoActivo
			if err := s.sinOtro(ctx, tx, 0, so.Datos); err != nil {
				return err
			}
		}
		if id, err = s.d.Repo.Insertar(ctx, tx, so, p.Clave, s.ahora()); err != nil {
			return err
		}
		if err := s.d.Repo.ReemplazarPremio(ctx, tx, id, d.Premio); err != nil {
			return err
		}
		return s.auditar(ctx, tx, quien, aut, AccionSorteoCambiado, id, map[string]any{"cambio": "alta", "activo": p.Activar})
	})
	if err != nil {
		return vacio, err
	}
	return s.Ver(ctx, id)
}

// mismasCondiciones compara todo lo que queda fijo con números entregados.
func mismasCondiciones(a, b dominio.DatosSorteo) bool {
	ordenado := func(p []dominio.PremioSorteo) []dominio.PremioSorteo {
		out := slices.Clone(p)
		slices.SortFunc(out, func(x, y dominio.PremioSorteo) int { return cmp.Compare(x.ProductoID, y.ProductoID) })
		return out
	}
	mismoProducto := func(x, y dominio.PremioSorteo) bool {
		return x.ProductoID == y.ProductoID && x.CantidadMilesimas == y.CantidadMilesimas
	}
	return a.Desde == b.Desde && a.Hasta == b.Hasta && a.FechaSorteo == b.FechaSorteo && a.MontoPorNumero == b.MontoPorNumero &&
		a.Tope == b.Tope && a.PlazoDias == b.PlazoDias && slices.EqualFunc(ordenado(a.Premio), ordenado(b.Premio), mismoProducto)
}

// Modificar cambia un sorteo. Con números entregados, solo el nombre y el enlace (filas 48 y 69).
func (s *Sorteos) Modificar(ctx context.Context, id int64, p PedidoSorteo) (VistaSorteo, error) {
	var vacio VistaSorteo
	quien, err := quienDe(ctx)
	if err != nil {
		return vacio, err
	}
	d, err := normalizar(p.Datos)
	if err != nil {
		return vacio, err
	}
	// preparar mira lo guardado y devuelve cómo quedaría.
	preparar := func(q db.Ejecutor) (Sorteo, bool, error) {
		so, err := s.leer(ctx, q, id)
		if err != nil {
			return so, false, err
		}
		con, err := s.d.Repo.TieneNumeros(ctx, q, id)
		if err != nil {
			return so, false, err
		}
		if con {
			previo := so.Datos
			if previo.Premio, err = s.d.Repo.Premio(ctx, q, id); err != nil {
				return so, false, err
			}
			if !mismasCondiciones(previo, d) {
				return so, false, errSorteoConNumeros
			}
			if d.Nombre == "" {
				return so, false, errCampo("nombre", "Escribí el nombre.")
			}
			if _, ok := dominio.NormalizarEnlaceGrupo(d.Enlace); !ok {
				return so, false, validar(dominio.DatosSorteo{Enlace: d.Enlace}, false, s.ahora())
			}
			so.Datos.Nombre, so.Datos.Enlace = d.Nombre, d.Enlace
			return so, true, nil
		}
		premio, err := s.conCostos(ctx, q, d.Premio)
		if err != nil {
			return so, false, err
		}
		completo := d
		completo.Premio = premio
		activar := p.Activar || so.Estado != dominio.SorteoBorrador
		if err := validar(completo, activar, s.ahora()); err != nil {
			return so, false, err
		}
		if so.Estado == dominio.SorteoBorrador && p.Activar {
			so.Estado = dominio.SorteoActivo
		}
		so.Datos = borrable(completo)
		return so, false, nil
	}
	if err := s.lector(ctx, func(q db.Ejecutor) error { _, _, err := preparar(q); return err }); err != nil {
		return vacio, err
	}
	aut, err := s.autorizar(ctx, AccionSorteoCambiado, quien, p.PIN)
	if err != nil {
		return vacio, err
	}
	err = s.d.Base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		so, conNumeros, err := preparar(tx)
		if err != nil {
			return err
		}
		if !conNumeros && so.Estado == dominio.SorteoActivo {
			if err := s.sinOtro(ctx, tx, id, so.Datos); err != nil {
				return err
			}
		}
		if err := s.d.Repo.Actualizar(ctx, tx, so); err != nil {
			return err
		}
		if !conNumeros {
			if err := s.d.Repo.ReemplazarPremio(ctx, tx, id, so.Datos.Premio); err != nil {
				return err
			}
		}
		return s.auditar(ctx, tx, quien, aut, AccionSorteoCambiado, id, map[string]any{"cambio": "edicion"})
	})
	if err != nil {
		return vacio, err
	}
	return s.Ver(ctx, id)
}

// cambiarEstado pide el PIN y aplica el cambio en una transacción, con su auditoría.
func (s *Sorteos) cambiarEstado(ctx context.Context, id int64, pin registro.Secreto, detalle map[string]any,
	cambiar func(tx db.Ejecutor, so *Sorteo) error) (VistaSorteo, error) {
	var vacio VistaSorteo
	quien, err := quienDe(ctx)
	if err != nil {
		return vacio, err
	}
	if err := s.lector(ctx, func(q db.Ejecutor) error { _, err := s.leer(ctx, q, id); return err }); err != nil {
		return vacio, err
	}
	aut, err := s.autorizar(ctx, AccionSorteoCambiado, quien, pin)
	if err != nil {
		return vacio, err
	}
	err = s.d.Base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		so, err := s.leer(ctx, tx, id)
		if err != nil {
			return err
		}
		if err := cambiar(tx, &so); err != nil {
			return err
		}
		if err := s.d.Repo.Actualizar(ctx, tx, so); err != nil {
			return err
		}
		return s.auditar(ctx, tx, quien, aut, AccionSorteoCambiado, id, detalle)
	})
	if err != nil {
		return vacio, err
	}
	return s.Ver(ctx, id)
}

// Suspender deja de entregar números; se puede mientras no haya ganador (fila 78).
func (s *Sorteos) Suspender(ctx context.Context, id int64, motivo string, pin registro.Secreto) (VistaSorteo, error) {
	motivo = strings.TrimSpace(motivo)
	if motivo == "" || utf8.RuneCountInString(motivo) > maxMotivoSorteo {
		return VistaSorteo{}, errCampo("motivo", "Escribí el motivo.")
	}
	return s.cambiarEstado(ctx, id, pin, map[string]any{"cambio": "suspension", "motivo": motivo},
		func(tx db.Ejecutor, so *Sorteo) error {
			rs, err := s.d.Repo.Resultados(ctx, tx, id)
			if err != nil {
				return err
			}
			if so.Estado != dominio.SorteoActivo || len(rs) > 0 {
				return errSorteoNoEnMarcha
			}
			so.Estado, so.MotivoSuspension, so.SuspendidoEn = dominio.SorteoSuspendido, motivo, s.ahora()
			return nil
		})
}

// Reanudar vuelve a activar un suspendido. Pasado el último día de compras, solo si ya entregó números: queda «Listo
// para sortear», no entrega más y por eso no compite con otro sorteo programado o en marcha (RN-32, propuesta 0197).
func (s *Sorteos) Reanudar(ctx context.Context, id int64, pin registro.Secreto) (VistaSorteo, error) {
	return s.cambiarEstado(ctx, id, pin, map[string]any{"cambio": "reanudacion"}, func(tx db.Ejecutor, so *Sorteo) error {
		if so.Estado != dominio.SorteoSuspendido {
			return errSorteoNoEnMarcha
		}
		if dominio.DiaAR(s.ahora()) > so.Datos.Hasta {
			con, err := s.d.Repo.TieneNumeros(ctx, tx, id)
			if err != nil {
				return err
			}
			if !con {
				return errSorteoNoEnMarcha
			}
		} else if err := s.sinOtro(ctx, tx, id, so.Datos); err != nil {
			return err
		}
		so.Estado, so.MotivoSuspension, so.SuspendidoEn = dominio.SorteoActivo, "", time.Time{}
		return nil
	})
}

// esNegocio dice si el error es uno de dominio.
func esNegocio(err error, codigo string) bool {
	e, ok := errors.AsType[*dominio.Error](err)
	return ok && e.Codigo == codigo
}
