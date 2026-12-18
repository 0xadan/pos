package dominio

import (
	"strings"
	"time"
	"unicode/utf8"

	"pos/backend/internal/shared/cuit"
)

// Topes de texto del proveedor, en caracteres (iguales a 0002_catalogo.sql).
const (
	MaxTelefono   = 40
	MaxContacto   = 100
	MaxDiasVisita = 100
)

// DatosProveedor es lo que se escribe de un proveedor (PUT completo). Los
// punteros nil son NULL; todo menos el nombre es opcional (criterio 19).
type DatosProveedor struct {
	Nombre     string
	CUIT       *string
	Telefono   *string
	Contacto   *string
	DiasVisita *string // texto libre (criterio 19)
	Notas      *string
	// Impuestos es la preferencia de impuestos (RF-92). nil = en el alta, los
	// valores por defecto; al modificar, conservar los guardados.
	Impuestos *PreferenciaImpuestos
}

// Proveedor es un PROVEEDOR guardado (7.2, RF-66). Activo ⇔ sin deleted_at.
type Proveedor struct {
	ID int64
	DatosProveedor
	Activo    bool
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt *time.Time
}

// opcional recorta un texto opcional; en blanco queda nil. Con más de max
// caracteres devuelve el error.
func opcional(s *string, max int, mensaje string) (*string, error) {
	if s == nil {
		return nil, nil
	}
	v := strings.TrimSpace(*s)
	if v == "" {
		return nil, nil
	}
	if utf8.RuneCountInString(v) > max {
		return nil, DatosInvalidos(mensaje)
	}
	return &v, nil
}

// ValidarProveedor recorta los textos, deja en nil los opcionales en blanco
// y guarda la CUIT sin guiones si su dígito verificador es correcto
// (resolución 6). La CUIT puede repetirse entre proveedores.
func ValidarProveedor(d DatosProveedor) (DatosProveedor, error) {
	n, err := ValidarNombre(d.Nombre)
	if err != nil {
		return d, err
	}
	d.Nombre = n
	if d.CUIT != nil && strings.TrimSpace(*d.CUIT) == "" {
		d.CUIT = nil
	}
	if d.CUIT != nil {
		c, err := cuit.Normalizar(strings.TrimSpace(*d.CUIT))
		if err != nil {
			return d, DatosInvalidos("La CUIT no es válida: revisá los números.")
		}
		d.CUIT = &c
	}
	if d.Telefono, err = opcional(d.Telefono, MaxTelefono, "El teléfono es muy largo (hasta 40 letras)."); err != nil {
		return d, err
	}
	if d.Contacto, err = opcional(d.Contacto, MaxContacto, "El contacto es muy largo (hasta 100 letras)."); err != nil {
		return d, err
	}
	if d.DiasVisita, err = opcional(d.DiasVisita, MaxDiasVisita, "Los días de visita son muy largos (hasta 100 letras)."); err != nil {
		return d, err
	}
	if d.Notas, err = opcional(d.Notas, MaxNotas, "Las notas son muy largas (hasta 500 letras)."); err != nil {
		return d, err
	}
	if d.Impuestos != nil {
		if err := ValidarPreferenciaImpuestos(*d.Impuestos); err != nil {
			return d, err
		}
		v := *d.Impuestos
		d.Impuestos = &v
	}
	return d, nil
}
