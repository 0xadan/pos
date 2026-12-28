package openfoodfacts

import (
	"context"
	"errors"
	"io"
	"mime"
	"net/http"
	"slices"
	"time"

	"pos/backend/internal/catalogo/adaptadores/eancomun"
)

// Valores fijos de la descarga de la foto sugerida (ADR 0080).
const (
	TimeoutFoto     = 5 * time.Second
	MaxBytesFotoEAN = 2 << 20 // 2 MiB: una foto de frente pesa decenas de KiB
	TopeFotosPorMin = 120     // la pantalla para revisar muestra varias a la vez (ADR 0135)
)

// Errores de la descarga. Ninguno llega a la pantalla tal cual.
var (
	ErrFotoURL    = errors.New("foto sugerida: dirección no permitida")
	ErrFotoTope   = errors.New("foto sugerida: tope por minuto")
	ErrFotoRed    = errors.New("foto sugerida: sin conexión")
	ErrFotoEstado = errors.New("foto sugerida: respuesta inesperada")
	ErrFotoTipo   = errors.New("foto sugerida: no es una imagen JPG o PNG")
	ErrFotoGrande = errors.New("foto sugerida: pesa demasiado")
)

// Descargador baja la foto sugerida (puerto servicio.DescargadorFotoEAN).
// Solo acepta una dirección https de la lista cerrada de hosts de imágenes,
// no sigue ninguna redirección, exige image/jpeg o image/png y corta en
// MaxBytesFotoEAN. No viaja nada más que el pedido de la imagen.
type Descargador struct {
	ua    string
	hosts []string
	http  *http.Client
	tope  *eancomun.Tope
}

// NuevoDescargador arma el descargador (Timeout cero = TimeoutFoto).
func NuevoDescargador(o Opciones) *Descargador {
	if o.Timeout <= 0 {
		o.Timeout = TimeoutFoto
	}
	if len(o.HostsImagenes) == 0 {
		o.HostsImagenes = hostsImagenes
	}
	return &Descargador{
		ua:    eancomun.UserAgent(o.Version),
		hosts: slices.Clone(o.HostsImagenes),
		tope:  eancomun.NuevoTope(o.Reloj, TopeFotosPorMin),
		http: &http.Client{Timeout: o.Timeout, Transport: o.Transporte,
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }},
	}
}

// Descargar baja los bytes de la foto.
func (d *Descargador) Descargar(ctx context.Context, direccion string) ([]byte, error) {
	if !URLFotoValida(direccion, d.hosts) {
		return nil, ErrFotoURL
	}
	if !d.tope.Reservar() {
		return nil, ErrFotoTope
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, direccion, nil)
	if err != nil {
		return nil, ErrFotoURL
	}
	req.Header.Set("User-Agent", d.ua)
	req.Header.Set("Accept", "image/jpeg, image/png")
	res, err := d.http.Do(req)
	if err != nil {
		return nil, ErrFotoRed
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, ErrFotoEstado
	}
	tipo, _, err := mime.ParseMediaType(res.Header.Get("Content-Type"))
	if err != nil || (tipo != "image/jpeg" && tipo != "image/png") {
		return nil, ErrFotoTipo
	}
	if res.ContentLength > MaxBytesFotoEAN {
		return nil, ErrFotoGrande
	}
	b, err := io.ReadAll(io.LimitReader(res.Body, MaxBytesFotoEAN+1))
	if err != nil {
		return nil, ErrFotoEstado
	}
	if len(b) > MaxBytesFotoEAN {
		return nil, ErrFotoGrande
	}
	return b, nil
}
