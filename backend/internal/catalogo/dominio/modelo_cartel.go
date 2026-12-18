package dominio

// Modelos de cartel de oferta del Dueño para la Epson 80 mm (T-DIS-14, RF-16, propuesta 0060, ADR 0078).
// Mismo validador, mismos topes y mismo camino de imagen que los de etiqueta (ADR 0077); cambian las
// marcas (MarcasCartel) y no hay clásica ni predeterminado: los modelos fijos del sistema siguen en la
// pantalla.

// ModeloCartel es una fila de modelo_cartel.
type ModeloCartel struct {
	ID                int64
	Nombre            string
	SVG               string
	AltoPx            int
	Activo            bool
	Marcas            []string
	TieneCodigoBarras bool
}

// Errores de los modelos de cartel (mismos códigos que los de etiqueta).
var (
	ErrModeloCartelNoExiste = &Error{CodigoNoExiste, "Ese modelo de cartel no existe."}
	ErrModelosCartelTope    = &Error{"modelos_tope", "Ya hay 20 modelos de cartel. Eliminá uno para subir otro."}
)
