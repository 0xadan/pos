package servicio

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"path"
	"slices"
	"time"
	_ "time/tzdata" // la zona de Argentina va dentro del binario

	"pos/backend/internal/compras_ia/dominio"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/operador"
	"pos/backend/internal/shared/reloj"
	"pos/backend/internal/shared/sesion"
)

// Lectura de boletas con IA (T-PC5-09, RF-41, RN-24, ADR 0057). La lectura no cambia costos ni
// precios: guarda la foto pendiente, registra el pedido y devuelve una revisión. Confirmar
// registra la compra BOLETA_IA por el camino de la compra manual.

const (
	// PlazoLeerBoleta es el plazo propio de la llamada a la IA: no hereda el del cliente.
	PlazoLeerBoleta = 45 * time.Second
	// MaxBoletaBytes es el tope de la foto (10 MiB).
	MaxBoletaBytes = 10 << 20
	// VigenciaPendiente es cuánto vive una foto leída y sin confirmar.
	VigenciaPendiente = 24 * time.Hour

	funcionLeerBoleta = "LeerBoleta"

	// Códigos de lectura_boleta_resultado.
	resultadoOK          = "ok"
	resultadoClave       = "ia_clave_rechazada"
	resultadoNoDisp      = "ia_no_disponible"
	resultadoInvalida    = "ia_respuesta_invalida"
	resultadoErrorFoto   = "error_archivo"
	resultadoOtroError   = "error"
	modoUnidad           = "UNIDAD"
	modoPack             = "PACK"
	tipoPesable          = "PESABLE"
	milesimasPorUnidad   = 1000
	avisoFotoNoArchivada = "La compra quedó guardada, pero la foto no se pudo archivar."
)

// ProductoBoleta es el producto con el que cruzó una línea.
type ProductoBoleta struct {
	ID          int64
	Nombre      string
	Tipo        string
	CategoriaID int64
}

// CandidatoBoleta es un producto que podría ser el de la línea.
type CandidatoBoleta struct {
	ID     int64
	Nombre string
}

// EntradaCruceBoleta es lo que se cruza con el catálogo: Codigo "" = sin código.
type EntradaCruceBoleta struct{ Codigo, Descripcion string }

// CruceBoleta es el cruce de una línea. Motivo: "" | "sin_cruce" | "ambiguo" |
// "codigo_sin_nombre" | "repetido".
type CruceBoleta struct {
	Producto   *ProductoBoleta
	Candidatos []CandidatoBoleta
	Motivo     string
}

// LineaPropuesta es lo que se le pide al catálogo para armar la propuesta de una línea.
type LineaPropuesta struct {
	ProductoID        int64
	Modo              string // UNIDAD | PACK
	CantidadMilesimas dinero.Milesimas
	CostoUnitario     dinero.Centavos
	Packs             int64
	UnidadesPorPack   int64
	CostoPack         dinero.Centavos
}

// PropuestaBoleta es la línea de compra propuesta (ya normalizada por el catálogo).
type PropuestaBoleta struct {
	Modo              string
	CantidadMilesimas dinero.Milesimas
	CostoUnitario     dinero.Centavos
	Packs             int64
	UnidadesPorPack   int64
	CostoPack         dinero.Centavos
}

// RevisionCosto es la cuenta del costo nuevo contra el vigente (RF-72).
type RevisionCosto struct {
	ProductoID       int64
	CostoAnterior    dinero.Centavos
	CostoNuevo       dinero.Centavos
	SubaPB           *dinero.PuntosBasicos
	VariacionPB      *dinero.PuntosBasicos
	VariacionGrande  bool
	FactorSospechoso bool
	AlertaCosto      bool
	MargenActualPB   *dinero.PuntosBasicos
	MargenObjetivoPB dinero.PuntosBasicos
	MargenBajo       bool
	PrecioVigente    *dinero.Centavos
	PrecioSugerido   *dinero.Centavos
}

// ResultadoPropuesta es la propuesta de una línea y su revisión. Propuesta nil = no se pudo armar.
type ResultadoPropuesta struct {
	Propuesta *PropuestaBoleta
	Revision  *RevisionCosto
}

// LineaConfirmada es una línea de la compra que confirma el Dueño (como POST /api/compras).
type LineaConfirmada struct {
	ProductoID        int64
	Modo              string
	CantidadMilesimas dinero.Milesimas
	CostoUnitario     dinero.Centavos
	Packs             int64
	UnidadesPorPack   int64
	CostoPack         dinero.Centavos
	// Neto: precio sin impuestos (por unidad o del pack), solo para mostrarlo; nil si ya es el final.
	Neto *dinero.Centavos
}

// PedidoCompraBoleta es el alta de la compra BOLETA_IA.
type PedidoCompraBoleta struct {
	ClaveSolicitud        string
	ProveedorID           int64
	Fecha                 string
	NumeroComprobante     *string
	AceptarNumeroRepetido bool
	Lineas                []LineaConfirmada
	ArchivoPath           string
	// PedidoID es el pedido ENVIADO del proveedor al que responde la compra (RF-90); nil = ninguno.
	PedidoID *int64
	// Pago es «Ya la pagué» o «Queda a pagar» (RF-65, RF-43); nil = sin el dato.
	Pago *PagoCompraBoleta
	// Opcionales: desglose y bonificación de la boleta (ver catalogo.PedidoCompra).
	IVACentavos          *dinero.Centavos
	PercepcionesCentavos *dinero.Centavos
	DescuentoCentavos    *dinero.Centavos
}

// PagoCompraBoleta es cómo se paga la compra: Estado PAGADA o PENDIENTE (con Vence, AAAA-MM-DD).
type PagoCompraBoleta struct {
	Estado string
	Vence  string
}

// ItemCompraBoleta es un ítem guardado de la compra.
type ItemCompraBoleta struct {
	ProductoID        int64
	Descripcion       string
	CantidadMilesimas dinero.Milesimas
	UnidadesPorPack   int64
	CostoUnitario     dinero.Centavos
}

// CompraBoleta es la compra guardada.
type CompraBoleta struct {
	ID                int64
	ProveedorID       int64
	UsuarioID         int64
	Fecha             string
	NumeroComprobante *string
	TotalCentavos     dinero.Centavos
	Origen            string
	ArchivoPath       *string
	PedidoID          *int64
	CreatedAt         time.Time
	// PagoEstado y PagoVence son el pago de la compra (RF-65); vacío/nil = sin el dato.
	PagoEstado string
	PagoVence  *string
	Items      []ItemCompraBoleta
}

// CatalogoBoleta es lo que la lectura de boletas necesita del catálogo. Los errores del catálogo
// vuelven como *dominio.ErrorCompra.
type CatalogoBoleta interface {
	// ProveedorActivo: error si no existe (datos_invalidos) o está de baja (padre_inactivo).
	ProveedorActivo(ctx context.Context, id int64) error
	// Cruzar cruza las líneas con el catálogo, en el mismo orden (solo lectura).
	Cruzar(ctx context.Context, entradas []EntradaCruceBoleta) ([]CruceBoleta, error)
	// Proponer arma la propuesta de cada línea y revisa su costo contra el vigente (solo lectura).
	Proponer(ctx context.Context, lineas []LineaPropuesta) ([]ResultadoPropuesta, error)
	// RegistrarCompra guarda la compra BOLETA_IA; nueva es false si la clave ya se había usado.
	RegistrarCompra(ctx context.Context, p PedidoCompraBoleta) (CompraBoleta, bool, []RevisionCosto, error)
	// CompraPorArchivo devuelve la compra cargada con esa foto, si hay: la vigente y, si no, una anulada.
	CompraPorArchivo(ctx context.Context, archivoPath string) (id int64, anulada, ok bool, err error)
}

// UbicacionFoto dice dónde está la foto de una boleta.
type UbicacionFoto int

const (
	FotoSinArchivo UbicacionFoto = iota
	FotoPendiente
	FotoFinal
)

// ArchivoBoletas guarda las fotos de las boletas bajo <POS_DIR_DATOS>/boletas/ (fuera del backup).
type ArchivoBoletas interface {
	GuardarPendiente(token, ext string, datos []byte) error
	// Ubicar devuelve dónde está la foto y su ruta relativa.
	Ubicar(token string) (UbicacionFoto, string, error)
	// Mover archiva la foto en boletas/<token>.<ext>; idempotente.
	Mover(token string) (string, error)
	// Purgar borra los pendientes de más de maxEdad salvo los que confirmado dice que ya
	// tienen compra (esos los mueve).
	Purgar(ahora time.Time, maxEdad time.Duration, confirmado func(token string) (bool, error)) (borradas, movidas int, err error)
}

// PedidoLectura es un pedido de lectura que se registra antes de llamar a la IA (RN-24).
type PedidoLectura struct {
	Token         string
	ProveedorID   int64
	UsuarioID     int64
	DispositivoID int64
	SHA256        string
	Funcion       string
	Modelo        string
	FechaHora     time.Time
	// AdjuntoID es el adjunto del asistente de donde sale la foto (T-PC6-09); 0 = lectura manual.
	AdjuntoID int64
}

// RevisionLectura es la revisión guardada de una lectura del asistente (lectura_boleta_revision).
type RevisionLectura struct {
	LecturaID   int64
	Token       string
	ProveedorID int64
	SHA256      string
	FechaHora   time.Time
	LineasJSON  string
}

// AdjuntoLectura es el adjunto de un pedido del asistente.
type AdjuntoLectura struct {
	ID          int64
	ProveedorID int64
}

// LecturaRegistrada es un pedido ya guardado.
type LecturaRegistrada struct {
	ID          int64
	ProveedorID int64
	SHA256      string
	FechaHora   time.Time
}

// RegistroLecturas guarda los pedidos de lectura y su resultado, de solo agregado (RN-24).
type RegistroLecturas interface {
	// RegistrarPedido guarda el pedido si en [desde, hasta) hay menos de tope; si no,
	// dominio.ErrTopeLecturas. Devuelve el id y cuántos pedidos hay en la ventana contando este.
	RegistrarPedido(ctx context.Context, p PedidoLectura, desde, hasta time.Time, tope int) (id int64, usadas int, err error)
	// Usadas cuenta los pedidos de [desde, hasta).
	Usadas(ctx context.Context, desde, hasta time.Time) (int, error)
	RegistrarResultado(ctx context.Context, lecturaID int64, codigo string, lineas, descartadas int, ahora time.Time) error
	// PorToken: ok es false si no hay pedido con ese token.
	PorToken(ctx context.Context, token string) (LecturaRegistrada, bool, error)
	// Ultima es el último pedido de lectura; UltimaRevisadaPorSHA, el último de esa imagen con revisión guardada.
	Ultima(ctx context.Context) (LecturaRegistrada, bool, error)
	UltimaRevisadaPorSHA(ctx context.Context, sha string) (LecturaRegistrada, bool, error)
	// TokensPorSHA devuelve los tokens de las lecturas de esa imagen.
	TokensPorSHA(ctx context.Context, sha string) ([]string, error)
	// GuardarRevision guarda las líneas leídas (solo agregado) para abrir la compra a revisar (T-PC6-09).
	GuardarRevision(ctx context.Context, lecturaID int64, lineasJSON string, ahora time.Time) error
	// LeerRevision: ok es false si la lectura no tiene revisión guardada.
	LeerRevision(ctx context.Context, lecturaID int64) (RevisionLectura, bool, error)
	// AdjuntoDeMensaje devuelve el adjunto del pedido del asistente, si lo hay.
	AdjuntoDeMensaje(ctx context.Context, mensajeID int64) (AdjuntoLectura, bool, error)
}

// LineaLeida es una línea de la boleta ya validada, cruzada y revisada.
type LineaLeida struct {
	dominio.LineaBoleta
	Producto   *ProductoBoleta
	Candidatos []CandidatoBoleta
	Propuesta  *PropuestaBoleta
	Revision   *RevisionCosto
}

// ResultadoLectura es lo que devuelve LeerBoleta.
type ResultadoLectura struct {
	// LecturaID y LeidaEn: el registro de la lectura (T-PC6-09).
	LecturaID   int64
	LeidaEn     time.Time
	Token       string
	ProveedorID int64
	Lineas      []LineaLeida
	Descartadas int
	// TotalCentavos es el total leído en la boleta; nil = no se leyó.
	TotalCentavos *dinero.Centavos
	// YaCargada es la compra con la misma foto, si la hay.
	YaCargada            *int64
	LecturasRestantesHoy int
}

// formatoImagen devuelve la extensión ("jpg" o "png") y el mime por la magia de bytes.
func formatoImagen(b []byte) (ext, mime string, ok bool) {
	switch {
	case len(b) >= 3 && b[0] == 0xFF && b[1] == 0xD8 && b[2] == 0xFF:
		return "jpg", "image/jpeg", true
	case bytes.HasPrefix(b, []byte("\x89PNG\r\n\x1a\n")):
		return "png", "image/png", true
	}
	return "", "", false
}

func tokenNuevo() string {
	var b [16]byte
	_, _ = rand.Read(b[:]) // nunca falla
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

// LeerBoleta lee la foto de una boleta con la IA y devuelve la revisión (RF-41, CU-03). No cambia
// costos, precios ni auditoría: solo registra el pedido y guarda la foto pendiente. Una lectura a
// la vez, con plazo propio y sin reintento.
func (s *Servicio) LeerBoleta(ctx context.Context, proveedorID int64, foto []byte) (ResultadoLectura, error) {
	return s.leerBoleta(ctx, proveedorID, foto, 0)
}

// leerBoleta es LeerBoleta con el adjunto del asistente (0 = lectura manual). Con adjunto guarda además la
// revisión para poder abrir la compra a revisar después (24 h).
func (s *Servicio) leerBoleta(ctx context.Context, proveedorID int64, foto []byte, adjuntoID int64) (ResultadoLectura, error) {
	if s.d.Boletas == nil || s.d.Lecturas == nil || s.d.ArchivoBoletas == nil {
		return ResultadoLectura{}, dominio.ErrIADesactivada
	}
	if len(foto) > MaxBoletaBytes {
		return ResultadoLectura{}, dominio.ErrBoletaMuyGrande
	}
	ext, mime, ok := formatoImagen(foto)
	if !ok {
		return ResultadoLectura{}, dominio.ErrBoletaInvalida
	}
	if err := s.d.Boletas.ProveedorActivo(ctx, proveedorID); err != nil {
		return ResultadoLectura{}, err
	}
	if !s.iaHabilitada() {
		return ResultadoLectura{}, dominio.ErrIADesactivada
	}
	clave, err := s.d.Almacen.Leer(ctx, s.d.Base.Lector())
	if err != nil {
		return ResultadoLectura{}, err
	}
	disp, ok := sesion.DispositivoDe(ctx)
	if !ok {
		return ResultadoLectura{}, ErrSinDispositivo
	}
	if !s.tomarBoleta() {
		return ResultadoLectura{}, dominio.ErrLeyendoBoleta
	}
	defer s.soltarBoleta()

	ahora := s.d.Reloj.Ahora()
	s.purgarPendientes(ctx, ahora)

	suma := sha256.Sum256(foto)
	sha := hex.EncodeToString(suma[:])
	yaCargada, err := s.compraDeImagen(ctx, sha, "")
	if err != nil {
		return ResultadoLectura{}, err
	}

	// RN-24: el pedido queda registrado antes de llamar a la IA, con o sin error después.
	local := ahora.In(reloj.ZonaAR())
	desde := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, reloj.ZonaAR())
	hasta := desde.AddDate(0, 0, 1)
	token := tokenNuevo()
	modelo := s.modeloTexto(ctx)
	lecturaID, usadas, err := s.d.Lecturas.RegistrarPedido(ctx, PedidoLectura{
		Token: token, ProveedorID: proveedorID, UsuarioID: operador.ID(ctx, s.d.DuenoID), DispositivoID: disp.ID,
		SHA256: sha, Funcion: funcionLeerBoleta, Modelo: modelo, FechaHora: ahora, AdjuntoID: adjuntoID,
	}, desde.UTC(), hasta.UTC(), s.d.Config.BoletaLecturasPorDia)
	if err != nil {
		return ResultadoLectura{}, err
	}
	resultado := func(codigo string, lineas, descartadas int) {
		if err := s.d.Lecturas.RegistrarResultado(context.WithoutCancel(ctx), lecturaID, codigo, lineas, descartadas, s.d.Reloj.Ahora()); err != nil {
			s.d.Logger.Error("ia: no se pudo registrar el resultado de la lectura", "error", err)
		}
	}

	llmCtx, cancelar := context.WithTimeout(context.WithoutCancel(ctx), PlazoLeerBoleta)
	defer cancelar()
	crudas, err := s.d.LLM.LeerBoleta(llmCtx, clave, dominio.ImagenEntrada{Modelo: modelo, MimeType: mime, Datos: foto})
	anotarClave(llmCtx, s.d.Base, s.d.Almacen, s.d.Reloj.Ahora(), s.d.Logger, err)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
			err = dominio.ErrLLMNoDisponible
		}
		s.d.Logger.Warn("ia: no se pudo leer la boleta", "error", err)
		resultado(codigoResultado(err), 0, 0)
		return ResultadoLectura{}, err
	}
	lectura := dominio.ValidarLecturaBoleta(crudas, s.d.Config.BoletaConfianzaMinima)
	lineas, err := s.revisarLineas(ctx, lectura.Lineas)
	if err != nil {
		resultado(resultadoOtroError, 0, lectura.Descartadas)
		return ResultadoLectura{}, err
	}
	if err := s.d.ArchivoBoletas.GuardarPendiente(token, ext, foto); err != nil {
		resultado(resultadoErrorFoto, len(lineas), lectura.Descartadas)
		return ResultadoLectura{}, fmt.Errorf("guardar la foto de la boleta: %w", err)
	}
	resultado(resultadoOK, len(lineas), lectura.Descartadas)
	// La revisión se guarda para «Abrir esa lectura»; solo la del asistente es imprescindible.
	{
		b, err := json.Marshal(revisionGuardada{Lineas: lineas, Descartadas: lectura.Descartadas, TotalCentavos: lectura.TotalCentavos})
		if err == nil {
			err = s.d.Lecturas.GuardarRevision(context.WithoutCancel(ctx), lecturaID, string(b), s.d.Reloj.Ahora())
		}
		if err != nil {
			s.d.Logger.Error("ia: no se pudo guardar la revisión de la boleta", "lectura_id", lecturaID)
			if adjuntoID > 0 {
				return ResultadoLectura{}, fmt.Errorf("guardar la revisión de la boleta: %w", err)
			}
		}
	}
	s.d.Logger.Info("ia: boleta leída", "lineas", len(lineas), "descartadas", lectura.Descartadas)
	restantes := s.d.Config.BoletaLecturasPorDia - usadas
	if restantes < 0 {
		restantes = 0
	}
	return ResultadoLectura{
		LecturaID: lecturaID, LeidaEn: ahora.UTC(), Token: token, ProveedorID: proveedorID, Lineas: lineas, Descartadas: lectura.Descartadas, TotalCentavos: lectura.TotalCentavos,
		YaCargada: yaCargada, LecturasRestantesHoy: restantes,
	}, nil
}

func codigoResultado(err error) string {
	switch {
	case errors.Is(err, dominio.ErrLLMClaveRechazada):
		return resultadoClave
	case errors.Is(err, dominio.ErrLLMNoDisponible):
		return resultadoNoDisp
	case errors.Is(err, dominio.ErrLLMRespuestaInvalida):
		return resultadoInvalida
	}
	return resultadoOtroError
}

// revisarLineas cruza las líneas con el catálogo, arma la propuesta de cada una y las clasifica.
func (s *Servicio) revisarLineas(ctx context.Context, lineas []dominio.LineaBoleta) ([]LineaLeida, error) {
	out := make([]LineaLeida, len(lineas))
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
	cruces, err := s.d.Boletas.Cruzar(ctx, entradas)
	if err != nil {
		return nil, err
	}
	if len(cruces) != len(lineas) {
		return nil, errors.New("el cruce de la boleta devolvió otra cantidad de líneas")
	}

	// Propuestas: solo las líneas con producto y costo.
	var pedidas []LineaPropuesta
	var cuales []int
	for i, l := range lineas {
		c := cruces[i]
		if c.Producto == nil || l.PrecioCostoCentavos == nil || slices.Contains(l.Motivos, dominio.MotivoNoEsProducto) {
			continue
		}
		p, valida := proponer(l, *c.Producto)
		if !valida {
			continue
		}
		pedidas = append(pedidas, p)
		cuales = append(cuales, i)
	}
	var resultados []ResultadoPropuesta
	if len(pedidas) > 0 {
		if resultados, err = s.d.Boletas.Proponer(ctx, pedidas); err != nil {
			return nil, err
		}
		if len(resultados) != len(pedidas) {
			return nil, errors.New("la propuesta de la boleta devolvió otra cantidad de líneas")
		}
	}
	porLinea := map[int]ResultadoPropuesta{}
	for k, i := range cuales {
		porLinea[i] = resultados[k]
	}

	for i, l := range lineas {
		c := cruces[i]
		if slices.Contains(l.Motivos, dominio.MotivoNoEsProducto) {
			out[i] = LineaLeida{LineaBoleta: l, Candidatos: []CandidatoBoleta{}}
			continue
		}
		ctxLinea := dominio.ContextoLinea{Cruce: c.Motivo}
		if c.Producto != nil {
			ctxLinea.Pesable = c.Producto.Tipo == tipoPesable
			ctxLinea.ConProducto = true
		}
		r, hayPropuesta := porLinea[i]
		if hayPropuesta && r.Revision != nil {
			ctxLinea.VariacionGrande = r.Revision.VariacionGrande
			ctxLinea.FactorSospechoso = r.Revision.FactorSospechoso
		}
		// Con pack y una cantidad que no son packs enteros, la línea no tiene propuesta.
		if c.Producto != nil && l.PrecioCostoCentavos != nil && !hayPropuesta && !ctxLinea.Pesable &&
			l.UnidadPack != nil && *l.UnidadPack >= 2 {
			l.Motivos = append(append([]string(nil), l.Motivos...), dominio.MotivoSinCantidad)
		}
		out[i] = LineaLeida{
			LineaBoleta: dominio.ClasificarLinea(l, ctxLinea, s.d.Config.BoletaConfianzaMinima),
			Producto:    c.Producto, Candidatos: c.Candidatos,
		}
		if out[i].Candidatos == nil {
			out[i].Candidatos = []CandidatoBoleta{}
		}
		if hayPropuesta {
			out[i].Propuesta, out[i].Revision = r.Propuesta, r.Revision
		}
	}
	return out, nil
}

// proponer arma lo que se le pide al catálogo para la línea. valida es false si no se puede
// proponer nada (pesable con pack, o packs no enteros).
func proponer(l dominio.LineaBoleta, prod ProductoBoleta) (LineaPropuesta, bool) {
	costo := *l.PrecioCostoCentavos
	pack := int64(1)
	if l.UnidadPack != nil {
		pack = *l.UnidadPack
	}
	if pack < 2 {
		cant := dinero.Milesimas(milesimasPorUnidad)
		if l.CantidadMilesimas != nil {
			cant = *l.CantidadMilesimas
		}
		return LineaPropuesta{ProductoID: prod.ID, Modo: modoUnidad, CantidadMilesimas: cant, CostoUnitario: costo}, true
	}
	if prod.Tipo == tipoPesable {
		return LineaPropuesta{}, false // pack_invalido
	}
	packs := int64(1)
	if l.CantidadMilesimas != nil {
		if int64(*l.CantidadMilesimas)%milesimasPorUnidad != 0 {
			return LineaPropuesta{}, false
		}
		packs = int64(*l.CantidadMilesimas) / milesimasPorUnidad
	}
	return LineaPropuesta{ProductoID: prod.ID, Modo: modoPack, Packs: packs, UnidadesPorPack: pack, CostoPack: costo}, true
}

// rutasDeToken son las dos rutas finales posibles de la foto de un token.
func rutasDeToken(token string) []string {
	return []string{"boletas/" + token + ".jpg", "boletas/" + token + ".png"}
}

// compraDeToken devuelve la compra cargada con la foto de ese token, si hay. Una anulada conserva su foto pero no
// ocupa la boleta (RF-65).
func (s *Servicio) compraDeToken(ctx context.Context, token string) (id int64, anulada, ok bool, err error) {
	for _, ruta := range rutasDeToken(token) {
		id, anulada, ok, err = s.d.Boletas.CompraPorArchivo(ctx, ruta)
		if err != nil || ok {
			return id, anulada, ok, err
		}
	}
	return 0, false, false, nil
}

// compraDeImagen devuelve la compra de otra lectura de la misma imagen (excepto el token dado).
func (s *Servicio) compraDeImagen(ctx context.Context, sha, excepto string) (*int64, error) {
	tokens, err := s.d.Lecturas.TokensPorSHA(ctx, sha)
	if err != nil {
		return nil, err
	}
	for _, t := range tokens {
		if t == excepto {
			continue
		}
		id, anulada, ok, err := s.compraDeToken(ctx, t)
		if err != nil {
			return nil, err
		}
		if ok && !anulada {
			return &id, nil
		}
	}
	return nil, nil
}

// purgarPendientes borra las fotos leídas hace más de 24 horas y sin compra. Un fallo no frena la lectura.
func (s *Servicio) purgarPendientes(ctx context.Context, ahora time.Time) {
	borradas, movidas, err := s.d.ArchivoBoletas.Purgar(ahora, VigenciaPendiente, func(token string) (bool, error) {
		_, _, ok, err := s.compraDeToken(ctx, token)
		return ok, err
	})
	if err != nil {
		s.d.Logger.Warn("ia: no se pudieron purgar las fotos pendientes", "error", err)
		return
	}
	if borradas > 0 || movidas > 0 {
		s.d.Logger.Info("ia: fotos de boletas purgadas", "borradas", borradas, "movidas", movidas)
	}
}

// PurgarBoletas borra las fotos pendientes de más de 24 horas sin compra; el arranque la usa.
func (s *Servicio) PurgarBoletas(ctx context.Context) {
	if s.d.Boletas == nil || s.d.ArchivoBoletas == nil {
		return
	}
	s.purgarPendientes(ctx, s.d.Reloj.Ahora())
}

func (s *Servicio) tomarBoleta() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.leyendoBoleta {
		return false
	}
	s.leyendoBoleta = true
	return true
}

func (s *Servicio) soltarBoleta() {
	s.mu.Lock()
	s.leyendoBoleta = false
	s.mu.Unlock()
}

// PedidoConfirmacion es la compra que el Dueño confirma a partir de una boleta leída.
type PedidoConfirmacion struct {
	ClaveSolicitud        string
	BoletaToken           string
	ProveedorID           int64
	Fecha                 string
	NumeroComprobante     *string
	AceptarNumeroRepetido bool
	AceptarBoletaRepetida bool
	Lineas                []LineaConfirmada
	PedidoID              *int64
	Pago                  *PagoCompraBoleta
	// Opcionales: desglose y bonificación de la boleta (ver catalogo.PedidoCompra).
	IVACentavos          *dinero.Centavos
	PercepcionesCentavos *dinero.Centavos
	DescuentoCentavos    *dinero.Centavos
}

// ResultadoConfirmacion es la compra registrada. Nueva es false si la clave ya se había usado.
type ResultadoConfirmacion struct {
	Compra    CompraBoleta
	Nueva     bool
	Alertas   []RevisionCosto
	AvisoFoto string
}

// ConfirmarBoleta registra la compra BOLETA_IA con las líneas que confirma el Dueño (no las de la
// IA). Orden (dec. 17): foto pendiente existe, transacción de la compra con la ruta final y
// recién después se mueve la foto, de forma idempotente. Los costos cambian por el camino de la
// compra manual; la boleta no toca precios ni encola etiquetas.
func (s *Servicio) ConfirmarBoleta(ctx context.Context, p PedidoConfirmacion) (ResultadoConfirmacion, error) {
	if s.d.Boletas == nil || s.d.Lecturas == nil || s.d.ArchivoBoletas == nil {
		return ResultadoConfirmacion{}, dominio.ErrIADesactivada
	}
	vistos := map[int64]bool{}
	for _, l := range p.Lineas {
		if l.ProductoID > 0 && vistos[l.ProductoID] {
			return ResultadoConfirmacion{}, &dominio.ErrorCompra{Codigo: "datos_invalidos",
				Mensaje: "Ese producto está dos veces. Sumá las cantidades en una línea."}
		}
		vistos[l.ProductoID] = true
	}
	lectura, ok, err := s.d.Lecturas.PorToken(ctx, p.BoletaToken)
	if err != nil {
		return ResultadoConfirmacion{}, err
	}
	if !ok {
		return ResultadoConfirmacion{}, dominio.ErrBoletaNoExiste
	}
	ubic, rel, err := s.d.ArchivoBoletas.Ubicar(p.BoletaToken)
	if err != nil {
		return ResultadoConfirmacion{}, dominio.ErrBoletaNoExiste
	}
	if ubic == FotoSinArchivo {
		return ResultadoConfirmacion{}, dominio.ErrBoletaVencida
	}
	// La ruta final es boletas/<token>.<ext>, también si la foto todavía está en pendientes/.
	final := "boletas/" + path.Base(rel)
	if !p.AceptarBoletaRepetida {
		otra, err := s.compraDeImagen(ctx, lectura.SHA256, p.BoletaToken)
		if err != nil {
			return ResultadoConfirmacion{}, err
		}
		if otra != nil {
			return ResultadoConfirmacion{}, dominio.ErrBoletaRepetida
		}
	}
	compra, nueva, alertas, err := s.d.Boletas.RegistrarCompra(ctx, PedidoCompraBoleta{
		ClaveSolicitud: p.ClaveSolicitud, ProveedorID: p.ProveedorID, Fecha: p.Fecha,
		NumeroComprobante: p.NumeroComprobante, AceptarNumeroRepetido: p.AceptarNumeroRepetido,
		Lineas: p.Lineas, ArchivoPath: final, PedidoID: p.PedidoID, Pago: p.Pago,
		IVACentavos: p.IVACentavos, PercepcionesCentavos: p.PercepcionesCentavos, DescuentoCentavos: p.DescuentoCentavos,
	})
	if err != nil {
		return ResultadoConfirmacion{}, err
	}
	r := ResultadoConfirmacion{Compra: compra, Nueva: nueva, Alertas: alertas}
	if _, err := s.d.ArchivoBoletas.Mover(p.BoletaToken); err != nil {
		s.d.Logger.Warn("ia: la compra quedó guardada pero la foto no se pudo archivar", "compra_id", compra.ID, "error", err)
		r.AvisoFoto = avisoFotoNoArchivada
	}
	return r, nil
}

// revisionGuardada es lo que se guarda en lectura_boleta_revision.
type revisionGuardada struct {
	Lineas        []LineaLeida     `json:"lineas"`
	Descartadas   int              `json:"descartadas"`
	TotalCentavos *dinero.Centavos `json:"total_centavos,omitempty"`
}

// ComprobarFotoBoleta controla la foto y el proveedor de un adjunto del asistente, sin leer nada: tamaño
// (ErrBoletaMuyGrande), formato JPG o PNG (ErrBoletaInvalida) y proveedor activo. Devuelve el mime y el SHA-256.
func (s *Servicio) ComprobarFotoBoleta(ctx context.Context, proveedorID int64, foto []byte) (mime, sha string, err error) {
	if s.d.Boletas == nil || s.d.Lecturas == nil || s.d.ArchivoBoletas == nil {
		return "", "", dominio.ErrIADesactivada
	}
	if len(foto) > MaxBoletaBytes {
		return "", "", dominio.ErrBoletaMuyGrande
	}
	_, mime, ok := formatoImagen(foto)
	if !ok {
		return "", "", dominio.ErrBoletaInvalida
	}
	if proveedorID < 1 {
		return "", "", &dominio.ErrorCompra{Codigo: "datos_invalidos", Mensaje: "Elegí el proveedor."}
	}
	if err := s.d.Boletas.ProveedorActivo(ctx, proveedorID); err != nil {
		return "", "", err
	}
	suma := sha256.Sum256(foto)
	return mime, hex.EncodeToString(suma[:]), nil
}

// LeerBoletaAsistente lee la foto adjunta al pedido (mensaje) del asistente: cuenta en el tope diario de
// lecturas, registra la lectura antes de llamar al lector, guarda la foto pendiente 24 h y la revisión
// (RF-83, RN-24). El proveedor sale del adjunto; la foto es la del pedido en curso y nunca va al modelo.
func (s *Servicio) LeerBoletaAsistente(ctx context.Context, mensajeID int64, foto []byte) (ResultadoLectura, error) {
	if s.d.Lecturas == nil {
		return ResultadoLectura{}, dominio.ErrIADesactivada
	}
	adj, ok, err := s.d.Lecturas.AdjuntoDeMensaje(ctx, mensajeID)
	if err != nil {
		return ResultadoLectura{}, err
	}
	if !ok {
		return ResultadoLectura{}, dominio.ErrBorradorSinAdjunto
	}
	return s.leerBoleta(ctx, adj.ProveedorID, foto, adj.ID)
}

// LecturaPendiente es una compra a revisar: la lectura del asistente que se puede abrir y confirmar.
type LecturaPendiente struct {
	TotalCentavos *dinero.Centavos
	LecturaID     int64
	Token         string
	ProveedorID   int64
	Lineas        []LineaLeida
	Descartadas   int
	YaCargada     *int64
	LeidaEn       time.Time
	VenceEn       time.Time
}

// ErrBoletaYaCargadaCompra avisa que la lectura ya se cargó como compra (409 boleta_ya_cargada).
type ErrBoletaYaCargadaCompra struct{ CompraID int64 }

func (e *ErrBoletaYaCargadaCompra) Error() string { return "esa boleta ya se cargó como compra" }

// LecturaPendiente reabre una lectura del asistente por su id: dominio.ErrBoletaNoExiste si no hay,
// *ErrBoletaYaCargadaCompra si ya se cargó y dominio.ErrBoletaVencida pasadas las 24 horas.
func (s *Servicio) LecturaPendiente(ctx context.Context, id int64) (LecturaPendiente, error) {
	if s.d.Boletas == nil || s.d.Lecturas == nil || s.d.ArchivoBoletas == nil {
		return LecturaPendiente{}, dominio.ErrIADesactivada
	}
	rev, ok, err := s.d.Lecturas.LeerRevision(ctx, id)
	if err != nil {
		return LecturaPendiente{}, err
	}
	if !ok {
		return LecturaPendiente{}, dominio.ErrBoletaNoExiste
	}
	if compra, anulada, hay, err := s.compraDeToken(ctx, rev.Token); err != nil {
		return LecturaPendiente{}, err
	} else if hay && !anulada {
		return LecturaPendiente{}, &ErrBoletaYaCargadaCompra{CompraID: compra}
	}
	vence := rev.FechaHora.Add(VigenciaPendiente)
	if s.d.Reloj.Ahora().After(vence) {
		return LecturaPendiente{}, dominio.ErrBoletaVencida
	}
	ubic, _, err := s.d.ArchivoBoletas.Ubicar(rev.Token)
	if err != nil || ubic == FotoSinArchivo {
		return LecturaPendiente{}, dominio.ErrBoletaVencida
	}
	var g revisionGuardada
	if err := json.Unmarshal([]byte(rev.LineasJSON), &g); err != nil {
		return LecturaPendiente{}, fmt.Errorf("leer la revisión guardada de la boleta: %w", err)
	}
	if g.Lineas == nil {
		g.Lineas = []LineaLeida{}
	}
	yaCargada, err := s.compraDeImagen(ctx, rev.SHA256, rev.Token)
	if err != nil {
		return LecturaPendiente{}, err
	}
	return LecturaPendiente{LecturaID: rev.LecturaID, Token: rev.Token, ProveedorID: rev.ProveedorID, Lineas: g.Lineas,
		Descartadas: g.Descartadas, YaCargada: yaCargada, LeidaEn: rev.FechaHora, VenceEn: vence,
		TotalCentavos: g.TotalCentavos}, nil
}

// MinRestanteBoleta es lo que tiene que quedar del plazo del pedido para leer una boleta: el plazo de la
// lectura (45 s) más 15 s de margen.
const MinRestanteBoleta = PlazoLeerBoleta + 15*time.Second
