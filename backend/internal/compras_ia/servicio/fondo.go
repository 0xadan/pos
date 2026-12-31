package servicio

import (
	"context"
	"errors"
	"time"

	"pos/backend/internal/compras_ia/dominio"
	"pos/backend/internal/shared/operador"
	"pos/backend/internal/shared/reloj"
	"pos/backend/internal/shared/sesion"
)

// UsoFondo es un pedido de «Quitar fondo» que se cuenta para el tope diario.
type UsoFondo struct {
	ProductoID, UsuarioID int64
	DispositivoID         *int64
	FechaHora             time.Time
}

// RegistroUsosFondo guarda los usos de «Quitar fondo», de solo agregado (RF-56).
type RegistroUsosFondo interface {
	// RegistrarUso cuenta y guarda en una sola transacción corta: si en [desde, hasta) ya hay
	// tope usos devuelve dominio.ErrTopeQuitarFondo sin guardar.
	RegistrarUso(ctx context.Context, u UsoFondo, desde, hasta time.Time, tope int) error
	// Usados cuenta los usos de [desde, hasta).
	Usados(ctx context.Context, desde, hasta time.Time) (int, error)
}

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
	if !s.iaHabilitada() {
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
	if err := s.registrarUsoFondo(ctx, productoID); err != nil {
		return FotoGuardada{}, err
	}
	llmCtx, cancelar := context.WithTimeout(context.WithoutCancel(ctx), PlazoQuitarFondo)
	defer cancelar()
	mime := "image/jpeg"
	if foto.Formato == "png" {
		mime = "image/png"
	}
	crudo, err := s.d.LLM.QuitarFondo(llmCtx, clave, dominio.ImagenEntrada{Modelo: s.d.Modelos.Vigentes().Imagen, MimeType: mime, Datos: foto.Bytes})
	anotarClave(llmCtx, s.d.Base, s.d.Almacen, s.d.Reloj.Ahora(), s.d.Logger, err)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
			err = dominio.ErrLLMNoDisponible
		}
		s.d.Logger.Warn("ia: no se pudo quitar el fondo", "producto_id", productoID, "motivo", motivoLLM(err))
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

// registrarUsoFondo cuenta el pedido contra el tope del día local y lo guarda; la transacción
// se confirma antes de llamar a la IA. Un error de la IA después sí cuenta.
func (s *Servicio) registrarUsoFondo(ctx context.Context, productoID int64) error {
	if s.d.UsosFondo == nil {
		// Sin registro no hay tope: se falla cerrado en lugar de llamar a la IA
		// sin límite (RNF-06; revisión F4 de T-PC6-13).
		return dominio.ErrLLMNoDisponible
	}
	ahora := s.d.Reloj.Ahora()
	local := ahora.In(reloj.ZonaAR())
	desde := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, reloj.ZonaAR())
	hasta := desde.AddDate(0, 0, 1)
	u := UsoFondo{ProductoID: productoID, UsuarioID: operador.ID(ctx, s.d.DuenoID), FechaHora: ahora}
	if disp, ok := sesion.DispositivoDe(ctx); ok {
		id := disp.ID
		u.DispositivoID = &id
	}
	return s.d.UsosFondo.RegistrarUso(ctx, u, desde.UTC(), hasta.UTC(), s.d.Config.FotoQuitarFondoPorDia)
}

// motivoLLM resume un error de la IA para el log sin su texto crudo, que podría
// traer una URL o un cuerpo de respuesta (skill seguridad-secretos).
func motivoLLM(err error) string {
	switch {
	case errors.Is(err, dominio.ErrLLMClaveRechazada):
		return "clave_rechazada"
	case errors.Is(err, dominio.ErrLLMNoDisponible):
		return "no_disponible"
	case errors.Is(err, dominio.ErrLLMRespuestaInvalida):
		return "respuesta_invalida"
	default:
		return "otro"
	}
}
