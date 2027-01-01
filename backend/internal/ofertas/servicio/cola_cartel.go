package servicio

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"pos/backend/internal/ofertas/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/pdf"
	"pos/backend/internal/shared/raster"
)

// Límites de la cola de carteles para la Epson (RF-16, ADR 0068).
const (
	AnchoCartelEpson    = 576
	AltoMaxCartel       = 4000
	MaxBytesCartel      = 1 << 20
	MaxCopiasCartel     = 10
	MaxPendientesCola   = 20
	VentanaDobleClic    = 10 * time.Second
	maxDescripcion      = 120
	descripcionLista    = "Lista de ofertas"
	mensajeSinRespuesta = "La impresora no responde. El cartel quedó en la cola."
)

// Estados de un cartel en la cola (mismo ciclo que cola_etiqueta).
const (
	CartelPendiente  = "PENDIENTE"
	CartelImpresa    = "IMPRESA"
	CartelDescartada = "DESCARTADA"
)

// ImpresoraCarteles imprime UNA copia de un cartel (imagen de 1 bit). Las copias las encadena la cola, una
// llamada por copia, para ceder la impresora entre ellas. Real: hardware/servicio.ImpresoraEtiquetas.
type ImpresoraCarteles interface {
	ImprimirCartel(ctx context.Context, m *raster.Mapa) error
}

// FilaCartel es una fila de cola_cartel. Imagen solo viene al leer una por id (y solo si está PENDIENTE).
type FilaCartel struct {
	ID       int64
	OfertaID *int64
	// ModeloCartelID es el modelo subido por el Dueño (nil = modelo fijo; T-DIS-14, ADR 0078).
	ModeloCartelID *int64
	Version        string
	Descripcion    string
	Copias         int
	AltoPx         int
	Huella         string
	Imagen         []byte
	Estado         string
	IntentoEn      *time.Time
	ImpresaEn      *time.Time
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

// NuevaFilaCartel es lo que se inserta: nace PENDIENTE y con imagen.
type NuevaFilaCartel struct {
	OfertaID       *int64
	ModeloCartelID *int64
	Version        string
	Descripcion    string
	Copias         int
	AltoPx         int
	Huella         string
	Imagen         []byte
}

// RepositorioCartel persiste cola_cartel. Todo corre en el ejecutor de quien llama.
type RepositorioCartel interface {
	RepositorioModelosFijos
	RepositorioCartelColgado
	InsertarCartel(ctx context.Context, q db.Ejecutor, f NuevaFilaCartel, ahora time.Time) (int64, error)
	ContarPendientesCartel(ctx context.Context, q db.Ejecutor) (int, error)
	PendientePorHuella(ctx context.Context, q db.Ejecutor, huella string) (FilaCartel, bool, error)
	// ImpresaPorHuella devuelve la última IMPRESA con esa huella.
	ImpresaPorHuella(ctx context.Context, q db.Ejecutor, huella string) (FilaCartel, bool, error)
	// MarcarIntentoCartel anota intento_en en una PENDIENTE (antes de mandar una copia).
	MarcarIntentoCartel(ctx context.Context, q db.Ejecutor, id int64, ahora time.Time) error
	// MarcarImpresaCartel pasa PENDIENTE a IMPRESA y vacía la imagen; cartel_no_pendiente si ya no lo está.
	MarcarImpresaCartel(ctx context.Context, q db.Ejecutor, id int64, ahora time.Time) error
	// DescartarCartel pasa PENDIENTE a DESCARTADA y vacía la imagen; cartel_no_pendiente si ya no lo está.
	DescartarCartel(ctx context.Context, q db.Ejecutor, id int64, ahora time.Time) error
	// ListarCartel devuelve las filas del estado por orden de alta, sin la imagen.
	ListarCartel(ctx context.Context, q db.Ejecutor, estado string) ([]FilaCartel, error)
	LeerCartel(ctx context.Context, q db.Ejecutor, id int64) (FilaCartel, bool, error)
}

// Cartel es un cartel de la cola tal como lo ve la pantalla (nunca lleva la imagen).
type Cartel struct {
	ID               int64
	OfertaID         *int64
	ModeloCartelID   *int64
	Version          string
	Descripcion      string
	Copias           int
	AltoPx           int
	Estado           string
	PuedeHaberSalido bool
	ImpresaEn        *time.Time
	CreatedAt        time.Time
	Mensaje          string
}

// ResultadoCartel: Creado es false cuando se devolvió uno que ya estaba (no se reimprimió).
type ResultadoCartel struct {
	Cartel Cartel
	Creado bool
}

// ModelosCartel dice si un modelo de cartel subido por el Dueño se puede usar (T-DIS-14, RF-16, ADR 0078). Real:
// el módulo catálogo (ofertas/adaptadores/catalogo). Devuelve el alto del modelo (la imagen mide 576 × alto) o
// un *dominio.Error de ofertas: no_existe o modelo_de_baja.
type ModelosCartel interface {
	AltoModeloCartel(ctx context.Context, id int64) (int, error)
}

// colaCartel es el estado de la cola dentro del Servicio: el candado (un cartel por vez, solo entre carteles).
type colaCartel struct {
	mu      sync.Mutex
	repo    RepositorioCartel
	imp     ImpresoraCarteles
	modelos ModelosCartel // nil = sin modelos subidos
}

// ConModelosCartel cablea los modelos de cartel del Dueño (T-DIS-14).
func (s *Servicio) ConModelosCartel(m ModelosCartel) *Servicio {
	s.cola.modelos = m
	return s
}

// ConCarteles cablea la cola de carteles y su impresora.
func (s *Servicio) ConCarteles(repo RepositorioCartel, imp ImpresoraCarteles) *Servicio {
	s.cola.repo, s.cola.imp = repo, imp
	return s
}

var errSinCola = errors.New("ofertas: cola de carteles sin cablear")

func aCartel(f FilaCartel) Cartel {
	return Cartel{ID: f.ID, OfertaID: f.OfertaID, ModeloCartelID: f.ModeloCartelID, Version: f.Version, Descripcion: f.Descripcion, Copias: f.Copias,
		AltoPx: f.AltoPx, Estado: f.Estado, PuedeHaberSalido: f.Estado == CartelPendiente && f.IntentoEn != nil,
		ImpresaEn: f.ImpresaEn, CreatedAt: f.CreatedAt}
}

func errCartelNoExiste() error {
	return dominio.NuevoError(dominio.CodigoNoExiste, "Ese cartel no existe.")
}

func errCartelNoPendiente() error {
	return dominio.NuevoError(dominio.CodigoCartelNoPendiente, "Ese cartel ya no está en la cola.")
}

func errDesactualizado() error {
	return dominio.NuevoError(dominio.CodigoCartelDesactualizado, "La oferta cambió. Armá el cartel de nuevo.")
}

func errNoImprimible() error {
	return dominio.NuevoError(dominio.CodigoOfertaNoImprimible, "Esa oferta no está activa o ya venció.")
}

// ErrorImagen traduce un error de shared/raster al de dominio con el mensaje del contrato.
func ErrorImagen(err error) error {
	switch {
	case errors.Is(err, raster.ErrMuyPesado):
		return dominio.NuevoError(dominio.CodigoImagenMuyGrande, "La imagen pesa demasiado.")
	case errors.Is(err, raster.ErrAnchoIncorrecto):
		return dominio.NuevoError(dominio.CodigoImagenInvalida, "El cartel para la Epson tiene que medir 576 puntos de ancho.")
	case errors.Is(err, raster.ErrMuyLargo):
		return dominio.NuevoError(dominio.CodigoImagenInvalida, "El cartel es demasiado largo.")
	default:
		return dominio.NuevoError(dominio.CodigoImagenInvalida, "La imagen no es un PNG válido.")
	}
}

// ComprobarVersion verifica que la oferta (o la lista de vigentes, con ofertaID nil) siga como la vio la
// pantalla: imprimible (ACTIVA y no vencida; desde futuro sí) y con la misma versión. Devuelve la descripción.
func (s *Servicio) ComprobarVersion(ctx context.Context, ofertaID *int64, version string) (string, error) {
	return s.comprobarCartel(ctx, ofertaID, nil, version)
}

// comprobarCartel es ComprobarVersion con el modelo subido: la versión de un cartel con modelo es la de la oferta
// combinada con el modelo (dominio.VersionConModelo, ADR 0078), y el modelo tiene que seguir activo.
func (s *Servicio) comprobarCartel(ctx context.Context, ofertaID, modeloID *int64, version string) (string, error) {
	if esEncargado(ctx) && (ofertaID == nil || modeloID != nil) {
		return "", errSoloActivas()
	}
	if modeloID != nil {
		if ofertaID == nil {
			return "", dominio.DatosInvalidos("Un modelo propio se usa con una oferta, no con la lista.")
		}
		if _, err := s.altoModelo(ctx, *modeloID); err != nil {
			return "", err
		}
	}
	if ofertaID == nil {
		lote, err := s.CartelesVigentes(ctx)
		if err != nil {
			return "", err
		}
		if lote.Version != version {
			return "", errDesactualizado()
		}
		return descripcionLista, nil
	}
	o, err := s.Oferta(ctx, *ofertaID)
	if err != nil {
		return "", err
	}
	if esEncargado(ctx) && (o.Estado != EstadoActiva || s.ahora().Before(o.VigenciaDesde) || !s.ahora().Before(o.VigenciaHasta)) {
		return "", errSoloActivas()
	}
	if string(o.Estado) != dominio.EstadoOfertaActiva || !s.ahora().Before(o.VigenciaHasta) || o.Apagada != nil {
		return "", errNoImprimible()
	}
	if modeloID != nil && dominio.CartelPropio(o.Tipo) {
		return "", dominio.DatosInvalidos("Esta oferta usa su propio cartel.")
	}
	if o.Participantes != nil && o.Participantes.Participan == 0 {
		return "", dominio.NuevoError(dominio.CodigoOfertaNoImprimible, "Esa oferta se quedó sin productos.")
	}
	p, err := s.partesDe(o, dominio.AjusteModelos{}) // solo se mira la versión
	if err != nil {
		return "", err
	}
	esperada := p.Version
	if modeloID != nil {
		esperada = dominio.VersionConModelo(p.Version, *modeloID)
	}
	if esperada != version {
		return "", errDesactualizado()
	}
	d := []rune(o.Titulo)
	if len(d) > maxDescripcion {
		d = d[:maxDescripcion]
	}
	return string(d), nil
}

// EncolarEImprimir valida la imagen y la versión, la guarda en la cola y la manda a la Epson, copia por copia.
// Si la impresora falla, el cartel queda PENDIENTE (Mensaje avisa). Sin reintento automático ni pulso de cajón.
func (s *Servicio) EncolarEImprimir(ctx context.Context, png []byte, copias int, ofertaID *int64, version string) (ResultadoCartel, error) {
	return s.EncolarEImprimirConModelo(ctx, png, copias, ofertaID, nil, version)
}

// altoModelo pregunta por un modelo subido; sin modelos cableados, no existe.
func (s *Servicio) altoModelo(ctx context.Context, id int64) (int, error) {
	if s.cola.modelos == nil {
		return 0, dominio.NuevoError(dominio.CodigoNoExiste, "Ese modelo de cartel no existe.")
	}
	return s.cola.modelos.AltoModeloCartel(ctx, id)
}

// EncolarEImprimirConModelo es EncolarEImprimir con un modelo subido por el Dueño (T-DIS-14, ADR 0078; nil = modelo
// fijo). version es la de las partes de la oferta, como siempre; el cartel se guarda con la versión combinada con el
// modelo y con el modelo, y la imagen tiene que medir 576 × el alto del modelo.
func (s *Servicio) EncolarEImprimirConModelo(ctx context.Context, png []byte, copias int, ofertaID, modeloID *int64, version string) (ResultadoCartel, error) {
	if s.cola.repo == nil || s.cola.imp == nil {
		return ResultadoCartel{}, errSinCola
	}
	if esEncargado(ctx) && (ofertaID == nil || modeloID != nil) {
		return ResultadoCartel{}, errSoloActivas()
	}
	if copias < 1 || copias > MaxCopiasCartel {
		return ResultadoCartel{}, dominio.DatosInvalidos("Las copias van de 1 a 10.")
	}
	if version == "" {
		return ResultadoCartel{}, dominio.DatosInvalidos("Falta la versión del cartel.")
	}
	mapa, err := raster.Decodificar(png, raster.Limites{Ancho: AnchoCartelEpson, AltoMax: AltoMaxCartel, MaxBytes: MaxBytesCartel})
	if err != nil {
		return ResultadoCartel{}, ErrorImagen(err)
	}
	if modeloID != nil {
		if ofertaID == nil {
			return ResultadoCartel{}, dominio.DatosInvalidos("Un modelo propio se usa con una oferta, no con la lista.")
		}
		alto, err := s.altoModelo(ctx, *modeloID)
		if err != nil {
			return ResultadoCartel{}, err
		}
		if mapa.Alto != alto {
			return ResultadoCartel{}, dominio.NuevoError(dominio.CodigoImagenInvalida, "La imagen no tiene el tamaño del modelo.")
		}
		version = dominio.VersionConModelo(version, *modeloID)
	}
	s.cola.mu.Lock()
	defer s.cola.mu.Unlock()
	desc, err := s.comprobarCartel(ctx, ofertaID, modeloID, version)
	if err != nil {
		return ResultadoCartel{}, err
	}
	suma := sha256.Sum256(png)
	huella := hex.EncodeToString(suma[:])
	var fila FilaCartel
	var existente bool
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		repo := s.cola.repo
		ahora := s.ahora()
		if p, ok, err := repo.PendientePorHuella(ctx, tx, huella); err != nil {
			return err
		} else if ok {
			if p.Copias != copias {
				return dominio.NuevoError(dominio.CodigoCartelEnCola, "Ese cartel ya está en la cola.")
			}
			fila, existente = p, true
			return nil
		}
		if i, ok, err := repo.ImpresaPorHuella(ctx, tx, huella); err != nil {
			return err
		} else if ok && i.ImpresaEn != nil && ahora.Sub(*i.ImpresaEn) < VentanaDobleClic {
			fila, existente = i, true
			return nil
		}
		// El tope se cuenta y se inserta en la misma transacción de escritura (una sola conexión).
		n, err := repo.ContarPendientesCartel(ctx, tx)
		if err != nil {
			return err
		}
		if n >= MaxPendientesCola {
			return errColaLlena()
		}
		id, err := repo.InsertarCartel(ctx, tx, NuevaFilaCartel{OfertaID: ofertaID, ModeloCartelID: modeloID, Version: version, Descripcion: desc,
			Copias: copias, AltoPx: mapa.Alto, Huella: huella, Imagen: png}, ahora)
		if err != nil {
			return err
		}
		f, _, err := repo.LeerCartel(ctx, tx, id)
		fila = f
		return err
	})
	if err != nil {
		return ResultadoCartel{}, err
	}
	if existente {
		return ResultadoCartel{Cartel: aCartel(fila)}, nil
	}
	c, err := s.imprimirCopias(ctx, fila, mapa)
	return ResultadoCartel{Cartel: c, Creado: true}, err
}

func errColaLlena() error {
	return dominio.NuevoError(dominio.CodigoColaLlena, fmt.Sprintf("Hay %d carteles en la cola. Imprimí o descartá alguno.", MaxPendientesCola))
}

// imprimirCopias manda cada copia: anota intento_en (transacción corta), después imprime FUERA de toda
// transacción. Una falla corta las que faltan y deja PENDIENTE; si salen todas, IMPRESA y sin imagen.
func (s *Servicio) imprimirCopias(ctx context.Context, f FilaCartel, mapa *raster.Mapa) (Cartel, error) {
	repo := s.cola.repo
	for i := 0; i < f.Copias; i++ {
		err := s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error { return repo.MarcarIntentoCartel(ctx, tx, f.ID, s.ahora()) })
		if err != nil {
			return Cartel{}, err
		}
		if err := s.cola.imp.ImprimirCartel(ctx, mapa); err != nil {
			slog.Warn("carteles: la impresora falló", "cartel", f.ID, "error", err)
			return s.cartelLeido(ctx, f.ID, mensajeSinRespuesta)
		}
		if i == 0 { // con una copia entera ya hay cartel colgado, aunque después se corte (ADR 0119)
			s.anotarImpresos(ctx, f.OfertaID)
		}
	}
	err := s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error { return repo.MarcarImpresaCartel(ctx, tx, f.ID, s.ahora()) })
	if err != nil {
		return Cartel{}, err
	}
	return s.cartelLeido(ctx, f.ID, "")
}

func (s *Servicio) cartelLeido(ctx context.Context, id int64, mensaje string) (Cartel, error) {
	var out Cartel
	err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		f, ok, err := s.cola.repo.LeerCartel(ctx, q, id)
		if err != nil {
			return err
		}
		if !ok {
			return errCartelNoExiste()
		}
		out = aCartel(f)
		out.Mensaje = mensaje
		return nil
	})
	return out, err
}

// ReintentarCartel vuelve a mandar un cartel PENDIENTE (todas sus copias) si su oferta sigue igual.
// Si cambió, 409 cartel_desactualizado: solo se puede descartar. Puede repetir papel (puede_haber_salido).
func (s *Servicio) ReintentarCartel(ctx context.Context, id int64) (Cartel, error) {
	if s.cola.repo == nil || s.cola.imp == nil {
		return Cartel{}, errSinCola
	}
	s.cola.mu.Lock()
	defer s.cola.mu.Unlock()
	var f FilaCartel
	err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		x, ok, err := s.cola.repo.LeerCartel(ctx, q, id)
		if err != nil {
			return err
		}
		if !ok {
			return errCartelNoExiste()
		}
		f = x
		return nil
	})
	if err != nil {
		return Cartel{}, err
	}
	if f.Estado != CartelPendiente {
		return Cartel{}, errCartelNoPendiente()
	}
	if _, err := s.comprobarCartel(ctx, f.OfertaID, f.ModeloCartelID, f.Version); err != nil {
		return Cartel{}, err
	}
	mapa, err := raster.Decodificar(f.Imagen, raster.Limites{Ancho: AnchoCartelEpson, AltoMax: AltoMaxCartel, MaxBytes: MaxBytesCartel})
	if err != nil {
		return Cartel{}, ErrorImagen(err)
	}
	return s.imprimirCopias(ctx, f, mapa)
}

// DescartarCartel saca un cartel PENDIENTE de la cola (queda DESCARTADA, sin imagen).
func (s *Servicio) DescartarCartel(ctx context.Context, id int64) error {
	if s.cola.repo == nil {
		return errSinCola
	}
	s.cola.mu.Lock()
	defer s.cola.mu.Unlock()
	return s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		f, ok, err := s.cola.repo.LeerCartel(ctx, tx, id)
		if err != nil {
			return err
		}
		if !ok {
			return errCartelNoExiste()
		}
		// RN-30: el Encargado saca solo carteles de los que él puede mandar, no la lista ni los de modelo propio.
		if esEncargado(ctx) && (f.OfertaID == nil || f.ModeloCartelID != nil) {
			return errSoloActivas()
		}
		if f.Estado != CartelPendiente {
			return errCartelNoPendiente()
		}
		return s.cola.repo.DescartarCartel(ctx, tx, id, s.ahora())
	})
}

// ListarCarteles devuelve los carteles de un estado por orden de alta ("" = PENDIENTE).
func (s *Servicio) ListarCarteles(ctx context.Context, estado string) ([]Cartel, error) {
	if s.cola.repo == nil {
		return nil, errSinCola
	}
	if estado == "" {
		estado = CartelPendiente
	}
	if estado != CartelPendiente && estado != CartelImpresa && estado != CartelDescartada {
		return nil, dominio.DatosInvalidos("Ese estado de cartel no existe.")
	}
	out := []Cartel{}
	err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		fs, err := s.cola.repo.ListarCartel(ctx, q, estado)
		for _, f := range fs {
			out = append(out, aCartel(f))
		}
		return err
	})
	return out, err
}

// Topes del PDF de carteles (RF-16).
const (
	MaxCartelesPDF = 20
	MaxCuerpoPDF   = 28 << 20
	MaxBytesImagen = MaxBytesCartel
)

// ImagenCartelPDF es un cartel del PDF: la imagen y la versión de la oferta (o de la lista, sin OfertaID).
type ImagenCartelPDF struct {
	PNG      []byte
	OfertaID *int64
	Version  string
}

// CartelesPDF arma las hojas A4 con 1, 2 o 4 carteles por hoja (300 dpi, tamaño exacto). Cada imagen lleva la
// versión de su oferta y se comprueba igual que al imprimir. Se decodifica una imagen por vez y se guarda
// solo el mapa de 1 bit.
func (s *Servicio) CartelesPDF(ctx context.Context, porHoja int, imagenes []ImagenCartelPDF) ([]byte, error) {
	validos := pdf.TamanosCartel(porHoja)
	if validos == nil {
		return nil, dominio.DatosInvalidos("Elegí 1, 2 o 4 carteles por hoja.")
	}
	if len(imagenes) < 1 || len(imagenes) > MaxCartelesPDF {
		return nil, dominio.DatosInvalidos(fmt.Sprintf("Mandá entre 1 y %d carteles.", MaxCartelesPDF))
	}
	mapas := make([]*raster.Mapa, 0, len(imagenes))
	for i, im := range imagenes {
		if im.Version == "" {
			return nil, dominio.DatosInvalidos(fmt.Sprintf("Falta la versión del cartel %d.", i+1))
		}
		m, err := raster.Decodificar(im.PNG, raster.Limites{Tamanos: validos, MaxBytes: MaxBytesImagen})
		switch {
		case errors.Is(err, raster.ErrTamanoIncorrecto):
			return nil, dominio.NuevoError(dominio.CodigoImagenInvalida,
				fmt.Sprintf("El cartel %d no mide lo que pide la hoja (%d × %d).", i+1, validos[0].Ancho, validos[0].Alto))
		case errors.Is(err, raster.ErrMuyPesado):
			return nil, ErrorImagen(err)
		case err != nil:
			return nil, dominio.NuevoError(dominio.CodigoImagenInvalida, fmt.Sprintf("El cartel %d no es un PNG válido.", i+1))
		}
		if _, err := s.ComprobarVersion(ctx, im.OfertaID, im.Version); err != nil {
			return nil, err
		}
		mapas = append(mapas, m)
	}
	b, err := pdf.HojasCarteles(mapas, porHoja)
	if err != nil {
		return nil, fmt.Errorf("armar el PDF de carteles: %w", err)
	}
	ofertas := make([]*int64, 0, len(imagenes))
	for _, im := range imagenes {
		ofertas = append(ofertas, im.OfertaID)
	}
	s.anotarImpresos(ctx, ofertas...) // no se sabe si lo imprime: cuenta igual (propuesta 0134)
	return b, nil
}
