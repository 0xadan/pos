package servicio

import (
	"context"
	"errors"
	"time"

	"pos/backend/internal/compras_ia/dominio"
)

// PlazoQuitarFondo es el plazo propio de la llamada a la IA (RF-56): no
// hereda el del cliente ni su cancelación.
// maxFotoAIA acota lo que se arma en memoria para el pedido a la IA.
const maxFotoAIA = 24 << 20

const PlazoQuitarFondo = 45 * time.Second

// FotoActual es la foto vigente de un producto. Formato: "jpeg" o "png".
type FotoActual struct {
	Nombre, Formato string
	Bytes           []byte
}

// FotoGuardada es la foto que quedó vigente.
type FotoGuardada struct {
	Nombre, Formato string
	Ancho, Alto     int
}

// FotosCatalogo es lo que compras_ia necesita de las fotos del catálogo.
// Errores esperados: dominio.ErrProductoNoExiste, dominio.ErrSinFoto (también
// con el archivo faltante) y dominio.ErrFotoCambio.
type FotosCatalogo interface {
	FotoActual(ctx context.Context, productoID int64) (FotoActual, error)
	ReemplazarFotoSi(ctx context.Context, productoID int64, anterior string, png []byte) (FotoGuardada, error)
}

// QuitarFondo le pide a la IA la foto vigente sin fondo y la guarda como
// vigente si nadie la cambió mientras tanto (RF-56). Cualquier error deja la
// original. Sin reintentos.
func (s *Servicio) QuitarFondo(ctx context.Context, productoID int64) (FotoGuardada, error) {
	if !s.d.IAHabilitada {
		return FotoGuardada{}, dominio.ErrIADesactivada
	}
	clave, err := s.d.Almacen.Leer(ctx, s.d.Base.Lector())
	if err != nil {
		return FotoGuardada{}, err
	}
	if !s.tomar(productoID) {
		return FotoGuardada{}, dominio.ErrQuitandoFondo
	}
	defer s.soltar(productoID)

	foto, err := s.d.Fotos.FotoActual(ctx, productoID)
	if err != nil {
		return FotoGuardada{}, err
	}
	if foto.Formato == "png" {
		if _, err := dominio.ValidarFotoSinFondo(foto.Bytes); err == nil {
			return FotoGuardada{}, dominio.ErrYaSinFondo
		}
	}

	if len(foto.Bytes) > maxFotoAIA {
		return FotoGuardada{}, dominio.ErrLLMRespuestaInvalida
	}
	llmCtx, cancelar := context.WithTimeout(context.WithoutCancel(ctx), PlazoQuitarFondo)
	defer cancelar()
	mime := "image/jpeg"
	if foto.Formato == "png" {
		mime = "image/png"
	}
	crudo, err := s.d.LLM.QuitarFondo(llmCtx, clave, dominio.ImagenEntrada{MimeType: mime, Datos: foto.Bytes})
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
			err = dominio.ErrLLMNoDisponible
		}
		s.d.Logger.Warn("ia: no se pudo quitar el fondo", "producto_id", productoID, "error", err)
		return FotoGuardada{}, err
	}
	sf, err := dominio.ValidarFotoSinFondo(crudo)
	if err != nil {
		s.d.Logger.Warn("ia: la imagen sin fondo no sirve", "producto_id", productoID)
		return FotoGuardada{}, err
	}
	return s.d.Fotos.ReemplazarFotoSi(context.WithoutCancel(ctx), productoID, foto.Nombre, sf.PNG)
}

func (s *Servicio) tomar(id int64) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.enVuelo[id]; ok {
		return false
	}
	s.enVuelo[id] = struct{}{}
	return true
}

func (s *Servicio) soltar(id int64) {
	s.mu.Lock()
	delete(s.enVuelo, id)
	s.mu.Unlock()
}
