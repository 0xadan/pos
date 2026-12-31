package servicio

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"pos/backend/internal/compras_ia/dominio"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/operador"
	"pos/backend/internal/shared/reloj"
	"pos/backend/internal/shared/sesion"
)

// Lectura de listas de corredores con IA (T-PC6-01, RF-17, CU-03, RN-17, RN-24). La lectura no cambia
// costos, precios ni cotizaciones: guarda el archivo pendiente, registra el pedido y devuelve una
// revisión. Confirmar guarda cotizaciones (no costos reales: producto.costo_centavos no se toca).

const (
	// PlazoLeerLista es el plazo propio de la llamada a la IA para una lista: 500 líneas no entran en un minuto.
	PlazoLeerLista = 120 * time.Second
	// MaxListaBytes es el tope del archivo de la lista (10 MiB).
	MaxListaBytes = 10 << 20

	avisoListaNoArchivada = "La lista quedó guardada, pero el archivo no se pudo archivar."
)

// ArchivoListas guarda los archivos de las listas bajo <POS_DIR_DATOS>/listas/ (fuera del backup).
type ArchivoListas interface {
	GuardarPendiente(token, ext string, datos []byte) error
	// Ubicar devuelve dónde está el archivo y su ruta relativa.
	Ubicar(token string) (UbicacionFoto, string, error)
	// Mover archiva el archivo en listas/<token>.<ext>; idempotente.
	Mover(token string) (string, error)
	// Purgar borra los pendientes de más de maxEdad salvo los que confirmado dice que ya se
	// guardaron (esos los mueve).
	Purgar(ahora time.Time, maxEdad time.Duration, confirmado func(token string) (bool, error)) (borradas, movidas int, err error)
}

// PedidoLecturaLista es un pedido de lectura de una lista que se registra antes de llamar a la IA (RN-24).
type PedidoLecturaLista struct {
	Token         string
	ProveedorID   int64
	UsuarioID     int64
	DispositivoID int64
	SHA256        string
	MimeType      string
	Modelo        string
	FechaHora     time.Time
}

// LecturaListaRegistrada es un pedido ya guardado.
type LecturaListaRegistrada struct {
	ID          int64
	ProveedorID int64
	SHA256      string
	FechaHora   time.Time
}

// RegistroLecturasLista guarda los pedidos de lectura de listas y su resultado, de solo agregado (RN-24).
type RegistroLecturasLista interface {
	// RegistrarPedido guarda el pedido si en [desde, hasta) hay menos de tope; si no,
	// dominio.ErrTopeLecturasLista. Devuelve el id y cuántos pedidos hay en la ventana contando este.
	RegistrarPedido(ctx context.Context, p PedidoLecturaLista, desde, hasta time.Time, tope int) (id int64, usadas int, err error)
	// Usadas cuenta los pedidos de [desde, hasta).
	Usadas(ctx context.Context, desde, hasta time.Time) (int, error)
	RegistrarResultado(ctx context.Context, lecturaID int64, codigo string, lineas, descartadas int, ahora time.Time) error
	// PorToken: ok es false si no hay pedido con ese token.
	PorToken(ctx context.Context, token string) (LecturaListaRegistrada, bool, error)
	// TokensPorSHA devuelve los tokens de las lecturas de ese archivo.
	TokensPorSHA(ctx context.Context, sha string) ([]string, error)
}

// ConsultaLista pide la revisión de un costo unitario de la lista contra el catálogo.
type ConsultaLista struct {
	ProductoID    int64
	CostoUnitario dinero.Centavos
}

// MejorCotizacion es la mejor cotización de otro proveedor para el producto (costo por unidad).
type MejorCotizacion struct {
	ProveedorID           int64
	ProveedorNombre       string
	CostoUnitarioCentavos dinero.Centavos
	VigenciaDesde         string
}

// RevisionLista es la revisión de una línea: costo vigente, variación y mejor otra cotización.
type RevisionLista struct {
	CostoVigenteCentavos dinero.Centavos
	VariacionGrande      bool
	FactorSospechoso     bool
	MejorOtra            *MejorCotizacion
}

// ItemGuardado es una cotización guardada.
type ItemGuardado struct {
	ID                    int64
	ProductoID            int64
	ProductoNombre        string
	ProductoTipo          string
	CodigoProveedor       string
	Descripcion           string
	UnidadesPorPack       int64
	PrecioCostoCentavos   dinero.Centavos
	CostoUnitarioCentavos dinero.Centavos
	VigenciaDesde         string
	ConfianzaPB           int
}

// CargaGuardada es la confirmación guardada de una lista.
type CargaGuardada struct {
	ID              int64
	ListaToken      string
	ProveedorID     int64
	ProveedorNombre string
	UsuarioID       int64
	VigenciaDesde   string
	ItemsGuardados  int
	CreatedAt       time.Time
	Items           []ItemGuardado
}

// LineaGuardar es una línea que confirma el Dueño.
type LineaGuardar struct {
	ProductoID          int64
	CodigoProveedor     string
	Descripcion         string
	UnidadesPorPack     int64
	PrecioCostoCentavos dinero.Centavos
	ConfianzaPB         int
}

// PedidoGuardarLista es la carga que se guarda en el catálogo (idempotente por ClaveSolicitud).
type PedidoGuardarLista struct {
	ClaveSolicitud string
	ListaToken     string
	ProveedorID    int64
	VigenciaDesde  string
	Lineas         []LineaGuardar
	PreciosConIVA  *bool // nil = la lista no lo aclara
}

// CatalogoLista es lo que la lectura de listas necesita del catálogo. Los errores del catálogo
// vuelven como *dominio.ErrorCompra.
type CatalogoLista interface {
	// ProveedorActivo: error si no existe (datos_invalidos) o está de baja (padre_inactivo).
	ProveedorActivo(ctx context.Context, id int64) error
	// Cruzar cruza las líneas con el catálogo, en el mismo orden (solo lectura).
	Cruzar(ctx context.Context, entradas []EntradaCruceBoleta) ([]CruceBoleta, error)
	// Revisar compara cada costo unitario con el vigente y busca la mejor cotización de otro
	// proveedor (solo lectura), en el mismo orden.
	Revisar(ctx context.Context, proveedorID int64, consultas []ConsultaLista) ([]RevisionLista, error)
	// CargaPorToken devuelve la carga de esa lectura, si ya se guardó.
	CargaPorToken(ctx context.Context, token string) (CargaGuardada, bool, error)
	// Guardar guarda la carga; nueva es false si la clave ya se había usado con los mismos datos.
	Guardar(ctx context.Context, p PedidoGuardarLista) (CargaGuardada, bool, error)
}

// PropuestaLista es el costo normalizado por unidad de una línea.
type PropuestaLista struct {
	UnidadesPorPack       int64
	PrecioCostoCentavos   dinero.Centavos
	CostoUnitarioCentavos dinero.Centavos
}

// LineaListaLeida es una línea de la lista ya validada, cruzada y revisada.
type LineaListaLeida struct {
	dominio.LineaLista
	Producto   *ProductoBoleta
	Candidatos []CandidatoBoleta
	Propuesta  *PropuestaLista
	Revision   *RevisionLista
}

// ResumenCarga es la carga previa con el mismo archivo.
type ResumenCarga struct {
	CargaID       int64
	ProveedorID   int64
	VigenciaDesde string
}

// ResultadoLecturaLista es lo que devuelve LeerLista.
type ResultadoLecturaLista struct {
	Token                string
	ProveedorID          int64
	Formato              string // pdf | jpg | png
	Lineas               []LineaListaLeida
	Descartadas          int
	YaCargada            *ResumenCarga
	LecturasRestantesHoy int
}

// formatoLista devuelve la extensión ("pdf", "jpg" o "png") y el mime por la magia de bytes.
func formatoLista(b []byte) (ext, mime string, ok bool) {
	if bytes.HasPrefix(b, []byte("%PDF-")) {
		return "pdf", "application/pdf", true
	}
	return formatoImagen(b)
}

// LeerLista lee la lista de un corredor con la IA y devuelve la revisión (RF-17, CU-03). No cambia
// costos, precios, cotizaciones ni auditoría: solo registra el pedido y guarda el archivo pendiente.
// Una lectura a la vez, con plazo propio y sin reintento.
func (s *Servicio) LeerLista(ctx context.Context, proveedorID int64, archivo []byte) (ResultadoLecturaLista, error) {
	if s.d.Listas == nil || s.d.LecturasLista == nil || s.d.ArchivoListas == nil {
		return ResultadoLecturaLista{}, dominio.ErrIADesactivada
	}
	if len(archivo) > MaxListaBytes {
		return ResultadoLecturaLista{}, dominio.ErrListaMuyGrande
	}
	ext, mime, ok := formatoLista(archivo)
	if !ok {
		return ResultadoLecturaLista{}, dominio.ErrListaInvalida
	}
	if err := s.d.Listas.ProveedorActivo(ctx, proveedorID); err != nil {
		return ResultadoLecturaLista{}, err
	}
	if !s.iaHabilitada() {
		return ResultadoLecturaLista{}, dominio.ErrIADesactivada
	}
	clave, err := s.d.Almacen.Leer(ctx, s.d.Base.Lector())
	if err != nil {
		return ResultadoLecturaLista{}, err
	}
	disp, ok := sesion.DispositivoDe(ctx)
	if !ok {
		return ResultadoLecturaLista{}, ErrSinDispositivo
	}
	if !s.tomarLista() {
		return ResultadoLecturaLista{}, dominio.ErrLeyendoLista
	}
	defer s.soltarLista()

	ahora := s.d.Reloj.Ahora()
	s.purgarListasPendientes(ctx, ahora)

	suma := sha256.Sum256(archivo)
	sha := hex.EncodeToString(suma[:])
	token := tokenNuevo()
	yaCargada, err := s.cargaDeArchivo(ctx, sha, token)
	if err != nil {
		return ResultadoLecturaLista{}, err
	}

	// RN-24: el pedido queda registrado antes de llamar a la IA, con o sin error después.
	local := ahora.In(reloj.ZonaAR())
	desde := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, reloj.ZonaAR())
	hasta := desde.AddDate(0, 0, 1)
	modelo := s.modeloTexto(ctx)
	lecturaID, usadas, err := s.d.LecturasLista.RegistrarPedido(ctx, PedidoLecturaLista{
		Token: token, ProveedorID: proveedorID, UsuarioID: operador.ID(ctx, s.d.DuenoID), DispositivoID: disp.ID,
		SHA256: sha, MimeType: mime, Modelo: modelo, FechaHora: ahora,
	}, desde.UTC(), hasta.UTC(), s.d.Config.ListaLecturasPorDia)
	if err != nil {
		return ResultadoLecturaLista{}, err
	}
	resultado := func(codigo string, lineas, descartadas int) {
		if err := s.d.LecturasLista.RegistrarResultado(context.WithoutCancel(ctx), lecturaID, codigo, lineas, descartadas, s.d.Reloj.Ahora()); err != nil {
			s.d.Logger.Error("ia: no se pudo registrar el resultado de la lectura de la lista", "error", err)
		}
	}

	llmCtx, cancelar := context.WithTimeout(context.WithoutCancel(ctx), PlazoLeerLista)
	defer cancelar()
	crudas, err := s.d.LLM.LeerLista(llmCtx, clave, dominio.DocumentoEntrada{Modelo: modelo, MimeType: mime, Datos: archivo})
	anotarClave(llmCtx, s.d.Base, s.d.Almacen, s.d.Reloj.Ahora(), s.d.Logger, err)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
			err = dominio.ErrLLMNoDisponible
		}
		s.d.Logger.Warn("ia: no se pudo leer la lista", "error", err)
		resultado(codigoResultado(err), 0, 0)
		return ResultadoLecturaLista{}, err
	}
	lectura := dominio.ValidarLecturaLista(crudas, s.d.Config.ListaConfianzaMinima)
	lineas, err := s.revisarLista(ctx, proveedorID, lectura.Lineas)
	if err != nil {
		resultado(resultadoOtroError, 0, lectura.Descartadas)
		return ResultadoLecturaLista{}, err
	}
	if err := s.d.ArchivoListas.GuardarPendiente(token, ext, archivo); err != nil {
		resultado(resultadoErrorFoto, len(lineas), lectura.Descartadas)
		return ResultadoLecturaLista{}, fmt.Errorf("guardar el archivo de la lista: %w", err)
	}
	resultado(resultadoOK, len(lineas), lectura.Descartadas)
	s.d.Logger.Info("ia: lista leída", "lineas", len(lineas), "descartadas", lectura.Descartadas)
	restantes := s.d.Config.ListaLecturasPorDia - usadas
	if restantes < 0 {
		restantes = 0
	}
	return ResultadoLecturaLista{
		Token: token, ProveedorID: proveedorID, Formato: ext, Lineas: lineas, Descartadas: lectura.Descartadas,
		YaCargada: yaCargada, LecturasRestantesHoy: restantes,
	}, nil
}

// revisarLista cruza las líneas con el catálogo, arma el costo por unidad de cada una y las clasifica.
func (s *Servicio) revisarLista(ctx context.Context, proveedorID int64, lineas []dominio.LineaLista) ([]LineaListaLeida, error) {
	out := make([]LineaListaLeida, len(lineas))
	if len(lineas) == 0 {
		return out, nil
	}
	entradas := make([]EntradaCruceBoleta, len(lineas))
	for i, l := range lineas {
		entradas[i].Descripcion = l.Descripcion
		if l.Codigo != nil {
			entradas[i].Codigo = *l.Codigo
		}
	}
	cruces, err := s.d.Listas.Cruzar(ctx, entradas)
	if err != nil {
		return nil, err
	}
	if len(cruces) != len(lineas) {
		return nil, errors.New("el cruce de la lista devolvió otra cantidad de líneas")
	}

	// Propuesta: solo con producto y precio, y un pack que tenga sentido (pesable: sin pack).
	propuestas := make([]*PropuestaLista, len(lineas))
	packMalo := make([]bool, len(lineas))
	var consultas []ConsultaLista
	var cuales []int
	for i, l := range lineas {
		c := cruces[i]
		if c.Producto == nil || l.PrecioCostoCentavos == nil {
			continue
		}
		pack := int64(1)
		if l.UnidadPack != nil {
			pack = *l.UnidadPack
		}
		if c.Producto.Tipo == tipoPesable && pack >= 2 {
			continue // pack_invalido lo suma ClasificarLineaLista
		}
		unitario, err := catalogoCostoUnitario(*l.PrecioCostoCentavos, pack)
		if err != nil {
			packMalo[i] = true // el costo por unidad queda en menos de un centavo, o el pack no es válido
			continue
		}
		propuestas[i] = &PropuestaLista{UnidadesPorPack: pack, PrecioCostoCentavos: *l.PrecioCostoCentavos, CostoUnitarioCentavos: unitario}
		consultas = append(consultas, ConsultaLista{ProductoID: c.Producto.ID, CostoUnitario: unitario})
		cuales = append(cuales, i)
	}
	var revisiones []RevisionLista
	if len(consultas) > 0 {
		if revisiones, err = s.d.Listas.Revisar(ctx, proveedorID, consultas); err != nil {
			return nil, err
		}
		if len(revisiones) != len(consultas) {
			return nil, errors.New("la revisión de la lista devolvió otra cantidad de líneas")
		}
	}
	revision := map[int]RevisionLista{}
	for k, i := range cuales {
		revision[i] = revisiones[k]
	}

	for i, l := range lineas {
		c := cruces[i]
		ctxLinea := dominio.ContextoLinea{Cruce: c.Motivo}
		if c.Producto != nil {
			ctxLinea.Pesable = c.Producto.Tipo == tipoPesable
			ctxLinea.ConProducto = true
		}
		r, hay := revision[i]
		if hay {
			ctxLinea.VariacionGrande = r.VariacionGrande
			ctxLinea.FactorSospechoso = r.FactorSospechoso
		}
		if packMalo[i] {
			l.Motivos = append(append([]string(nil), l.Motivos...), dominio.MotivoPackInvalido)
		}
		out[i] = LineaListaLeida{
			LineaLista: dominio.ClasificarLineaLista(l, ctxLinea, s.d.Config.ListaConfianzaMinima),
			Producto:   c.Producto, Candidatos: c.Candidatos, Propuesta: propuestas[i],
		}
		if out[i].Candidatos == nil {
			out[i].Candidatos = []CandidatoBoleta{}
		}
		if hay {
			rr := r
			out[i].Revision = &rr
		}
	}
	return out, nil
}

// maxPackLista es el tope de unidades por pack (coincide con el CHECK de lista_proveedor_item).
const maxPackLista = 9999

// catalogoCostoUnitario es el costo de una unidad: precio / pack, redondeado al centavo en
// shared/dinero. Error si el pack no es de 1 a 9999 o si el resultado queda en menos de un centavo.
func catalogoCostoUnitario(precio dinero.Centavos, pack int64) (dinero.Centavos, error) {
	if pack < 1 || pack > maxPackLista || precio <= 0 {
		return 0, errors.New("pack o precio fuera de rango")
	}
	u, err := dinero.MultiplicarDividir(int64(precio), 1, pack)
	if err != nil {
		return 0, err
	}
	if u < 1 {
		return 0, errors.New("el costo por unidad queda en menos de un centavo")
	}
	return dinero.Centavos(u), nil
}

// cargaDeArchivo devuelve la carga guardada de otra lectura del mismo archivo (excepto el token dado).
func (s *Servicio) cargaDeArchivo(ctx context.Context, sha, excepto string) (*ResumenCarga, error) {
	tokens, err := s.d.LecturasLista.TokensPorSHA(ctx, sha)
	if err != nil {
		return nil, err
	}
	for _, t := range tokens {
		if t == excepto {
			continue
		}
		c, ok, err := s.d.Listas.CargaPorToken(ctx, t)
		if err != nil {
			return nil, err
		}
		if ok {
			return &ResumenCarga{CargaID: c.ID, ProveedorID: c.ProveedorID, VigenciaDesde: c.VigenciaDesde}, nil
		}
	}
	return nil, nil
}

// purgarListasPendientes borra los archivos leídos hace más de 24 horas y sin carga. Un fallo no frena la lectura.
func (s *Servicio) purgarListasPendientes(ctx context.Context, ahora time.Time) {
	borradas, movidas, err := s.d.ArchivoListas.Purgar(ahora, VigenciaPendiente, func(token string) (bool, error) {
		_, ok, err := s.d.Listas.CargaPorToken(ctx, token)
		return ok, err
	})
	if err != nil {
		s.d.Logger.Warn("ia: no se pudieron purgar los archivos pendientes de listas", "error", err)
		return
	}
	if borradas > 0 || movidas > 0 {
		s.d.Logger.Info("ia: archivos de listas purgados", "borradas", borradas, "movidas", movidas)
	}
}

// PurgarListas borra los archivos de listas pendientes de más de 24 horas sin carga; el arranque la usa.
func (s *Servicio) PurgarListas(ctx context.Context) {
	if s.d.Listas == nil || s.d.ArchivoListas == nil {
		return
	}
	s.purgarListasPendientes(ctx, s.d.Reloj.Ahora())
}

func (s *Servicio) tomarLista() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.leyendoLista {
		return false
	}
	s.leyendoLista = true
	return true
}

func (s *Servicio) soltarLista() {
	s.mu.Lock()
	s.leyendoLista = false
	s.mu.Unlock()
}

// PedidoConfirmacionLista es la carga que el Dueño confirma a partir de una lista leída.
type PedidoConfirmacionLista struct {
	ClaveSolicitud       string
	ListaToken           string
	ProveedorID          int64
	VigenciaDesde        string
	AceptarListaRepetida bool
	Lineas               []LineaGuardar
	PreciosConIVA        *bool // nil = la lista no lo aclara
}

// ResultadoConfirmacionLista es la carga guardada. Nueva es false si la clave ya se había usado.
type ResultadoConfirmacionLista struct {
	Carga        CargaGuardada
	Nueva        bool
	AvisoArchivo string
}

// ConfirmarLista guarda las cotizaciones que confirma el Dueño (no las de la IA). Orden: la lectura
// existe y es del mismo proveedor, el archivo sigue (si no, vencida), no es un archivo ya cargado
// salvo que se acepte, se guarda la carga en el catálogo y recién después se mueve el archivo, de
// forma idempotente. Una cotización no es un costo real (RN-17): no toca costos, precios ni auditoría.
func (s *Servicio) ConfirmarLista(ctx context.Context, p PedidoConfirmacionLista) (ResultadoConfirmacionLista, error) {
	if s.d.Listas == nil || s.d.LecturasLista == nil || s.d.ArchivoListas == nil || !s.iaHabilitada() {
		return ResultadoConfirmacionLista{}, dominio.ErrIADesactivada
	}
	lectura, ok, err := s.d.LecturasLista.PorToken(ctx, p.ListaToken)
	if err != nil {
		return ResultadoConfirmacionLista{}, err
	}
	if !ok {
		return ResultadoConfirmacionLista{}, dominio.ErrListaNoExiste
	}
	if p.ProveedorID < 1 {
		return ResultadoConfirmacionLista{}, &dominio.ErrorCompra{Codigo: "datos_invalidos", Mensaje: "Elegí el proveedor."}
	}
	if p.ProveedorID != lectura.ProveedorID {
		return ResultadoConfirmacionLista{}, dominio.ErrListaOtroProveedor
	}
	ubic, _, err := s.d.ArchivoListas.Ubicar(p.ListaToken)
	if err != nil {
		return ResultadoConfirmacionLista{}, dominio.ErrListaNoExiste
	}
	ahora := s.d.Reloj.Ahora()
	// Una carga ya guardada con esta lectura no vence: el reintento con la misma clave devuelve la original
	// (o clave_repetida / lista_ya_cargada, lo decide el catálogo).
	_, guardada, err := s.d.Listas.CargaPorToken(ctx, p.ListaToken)
	if err != nil {
		return ResultadoConfirmacionLista{}, err
	}
	if !guardada && (ubic == FotoSinArchivo || (ubic == FotoPendiente && ahora.Sub(lectura.FechaHora) > VigenciaPendiente)) {
		return ResultadoConfirmacionLista{}, dominio.ErrListaVencida
	}
	// Un reintento de una lista ya archivada no vuelve a mirar si el archivo estaba repetido.
	if !p.AceptarListaRepetida && ubic == FotoPendiente && !guardada {
		otra, err := s.cargaDeArchivo(ctx, lectura.SHA256, p.ListaToken)
		if err != nil {
			return ResultadoConfirmacionLista{}, err
		}
		if otra != nil {
			return ResultadoConfirmacionLista{}, dominio.ErrListaRepetida
		}
	}
	carga, nueva, err := s.d.Listas.Guardar(ctx, PedidoGuardarLista{
		ClaveSolicitud: p.ClaveSolicitud, ListaToken: p.ListaToken, ProveedorID: p.ProveedorID,
		VigenciaDesde: strings.TrimSpace(p.VigenciaDesde), Lineas: p.Lineas, PreciosConIVA: p.PreciosConIVA,
	})
	if err != nil {
		return ResultadoConfirmacionLista{}, err
	}
	r := ResultadoConfirmacionLista{Carga: carga, Nueva: nueva}
	if _, err := s.d.ArchivoListas.Mover(p.ListaToken); err != nil {
		s.d.Logger.Warn("ia: la lista quedó guardada pero el archivo no se pudo archivar", "carga_id", carga.ID, "error", err)
		r.AvisoArchivo = avisoListaNoArchivada
	}
	return r, nil
}
