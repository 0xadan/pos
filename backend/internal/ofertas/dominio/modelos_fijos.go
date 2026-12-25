package dominio

import "slices"

// Modelos de cartel que trae el sistema (RF-16, ADR 0082): se dibujan en la pantalla; acá se decide cuáles se pueden
// eliminar y cuáles se ofrecen. Un modelo es uno solo en todos los lugares donde aparece.

// ModelosFijos son las claves de todos, en el orden de la pantalla.
var ModelosFijos = []string{"precio_gigante", "semana", "estrella", "antes_ahora", "cinta", "estante", "verduleria", "dos_por_uno", "combo",
	"precio", "porcentaje", "pesable", "segunda_al_50", "fiambreria", "solo_hoy", "condicion"}

// modelosQueQuedan son los únicos que le sirven a algún tipo de oferta en un lugar: sin ellos no habría cartel.
var modelosQueQuedan = []string{"estante", "dos_por_uno", "combo", "precio", "condicion"}

// modelosBase sirven a cualquier oferta en Góndola y Mostrador (los demás piden un ahorro): queda al menos uno.
var modelosBase = []string{"precio_gigante", "semana"}

// AjusteModelos es lo que el Dueño cambió de los modelos fijos.
type AjusteModelos struct {
	Eliminados map[string]bool
	// Predeterminado es la clave de un fijo, "subido:<id>" o "" (el último usado).
	Predeterminado string
}

// EsModeloFijo dice si la clave es de un modelo del sistema.
func EsModeloFijo(clave string) bool { return slices.Contains(ModelosFijos, clave) }

// SePuedeEliminar dice si el modelo se puede sacar sin dejar a una oferta sin cartel.
func (a AjusteModelos) SePuedeEliminar(clave string) bool {
	if slices.Contains(modelosQueQuedan, clave) {
		return false
	}
	if !slices.Contains(modelosBase, clave) {
		return true
	}
	return slices.ContainsFunc(modelosBase, func(c string) bool { return c != clave && !a.Eliminados[c] })
}

// Aplicar saca de los modelos los eliminados. Un lugar nunca queda vacío por eso.
func (a AjusteModelos) Aplicar(m Modelos) Modelos {
	filtrar := func(claves []string) []string {
		out := make([]string, 0, len(claves))
		for _, c := range claves {
			if !a.Eliminados[c] {
				out = append(out, c)
			}
		}
		if len(out) == 0 {
			return claves
		}
		return out
	}
	return Modelos{Vertical: filtrar(m.Vertical), Horizontal: filtrar(m.Horizontal), Tira: filtrar(m.Tira), A4: filtrar(m.A4)}
}
