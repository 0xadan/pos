package atajos

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"slices"
	"sort"
	"strings"
)

// Versión del formato de atajos.json.
const versionFormato = "1"

// Rango válido de lector_umbral_ms al cargar (10.5).
const (
	UmbralMinMs = 1
	UmbralMaxMs = 500
)

// Atajo es una acción del catálogo con la tecla vigente.
type Atajo struct {
	Accion      string
	Tecla       string
	Modo        Modo
	Descripcion string
	Etapa       string
	Tema        Tema
	Corto       string
}

// Mapa es el mapa de atajos vigente (inmutable).
type Mapa struct {
	atajos []Atajo
}

// teclaValida es la gramática de atajos.json: A–Z, F1–F11, Alt+A–Alt+Z,
// Alt+1–Alt+9, Espacio, Supr, ↑ y ↓.
var teclaValida = regexp.MustCompile(`^(?:[A-Z]|F(?:[1-9]|1[01])|Alt\+[A-Z1-9]|Espacio|Supr|↑|↓)$`)

// letraSola: una letra sin modificador escribe en la Búsqueda.
var letraSola = regexp.MustCompile(`^[A-Z]$`)

// PorDefecto devuelve el mapa con las teclas por defecto del catálogo.
func PorDefecto() Mapa {
	teclas := make(map[string]string, len(catalogo))
	for _, a := range catalogo {
		teclas[a.ID] = a.Tecla
	}
	return armar(teclas)
}

// delTexto son teclas del campo de texto o del modal: no sirven en los modos
// global y búsqueda (RN-15, CP-46).
var delTexto = []string{"Espacio", "Supr", "↑", "↓"}

// nombre es la acción como se lee en la ayuda, con su id de atajos.json.
func nombre(a Accion) string { return fmt.Sprintf("«%s» [%s]", a.Descripcion, a.ID) }

// armar junta el catálogo con las teclas dadas (una por acción).
func armar(teclas map[string]string) Mapa {
	out := make([]Atajo, 0, len(catalogo))
	for _, a := range catalogo {
		out = append(out, Atajo{Accion: a.ID, Tecla: teclas[a.ID], Modo: a.Modo, Descripcion: a.Descripcion, Etapa: a.Etapa,
			Tema: a.Tema, Corto: a.Corto})
	}
	return Mapa{atajos: out}
}

// Atajos devuelve los atajos en el orden del catálogo (copia).
func (m Mapa) Atajos() []Atajo { return slices.Clone(m.atajos) }

// Tecla devuelve la tecla de la acción, o "" si la acción no existe.
func (m Mapa) Tecla(accion string) string {
	for _, a := range m.atajos {
		if a.Accion == accion {
			return a.Tecla
		}
	}
	return ""
}

// Cargar lee y valida atajos.json: {"version":1,"teclas":{<acción>:<tecla>}}
// con exactamente las acciones del catálogo. Si el archivo no existe, el
// error cumple errors.Is(err, fs.ErrNotExist) y el llamador usa PorDefecto().
// Cualquier otro problema es un error que nombra la acción (el servidor no
// arranca).
func Cargar(ruta string) (Mapa, error) {
	b, err := os.ReadFile(ruta)
	if err != nil {
		return Mapa{}, fmt.Errorf("atajos: %w", err)
	}
	teclas, err := Decodificar(b)
	if err != nil {
		return Mapa{}, fmt.Errorf("atajos %s: %w", ruta, err)
	}
	return armar(teclas), nil
}

// Decodificar lee y valida el contenido de atajos.json.
func Decodificar(b []byte) (map[string]string, error) {
	teclas, err := decodificar(b)
	if err != nil {
		return nil, err
	}
	if err := validar(teclas); err != nil {
		return nil, err
	}
	return teclas, nil
}

// Validar revisa {acción: tecla} con las reglas de la carga (CP-46).
func Validar(teclas map[string]string) error {
	_, err := Serializar(teclas)
	return err
}

// Serializar arma atajos.json con las teclas dadas, si son válidas.
func Serializar(teclas map[string]string) ([]byte, error) {
	b, err := json.MarshalIndent(map[string]any{"version": 1, "teclas": teclas}, "", "  ")
	if err != nil {
		return nil, err
	}
	if _, err := Decodificar(b); err != nil {
		return nil, err
	}
	return append(b, '\n'), nil
}

// decodificar lee la forma del archivo y devuelve {acción: tecla} con
// exactamente las acciones del catálogo (las agregadas pueden faltar).
func decodificar(b []byte) (map[string]string, error) {
	dec := json.NewDecoder(bytes.NewReader(b))
	var raiz map[string]json.RawMessage
	if err := dec.Decode(&raiz); err != nil {
		return nil, fmt.Errorf("JSON inválido: %w", err)
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return nil, errors.New("datos después del objeto")
	}
	if raiz == nil {
		return nil, errors.New("se esperaba un objeto")
	}
	for clave := range raiz {
		if clave != "version" && clave != "teclas" {
			return nil, fmt.Errorf("campo desconocido %q", clave)
		}
	}
	v, ok := raiz["version"]
	if !ok {
		return nil, errors.New("falta el campo version")
	}
	if string(bytes.TrimSpace(v)) != versionFormato {
		return nil, fmt.Errorf("version %s no soportada; quiero %s", bytes.TrimSpace(v), versionFormato)
	}
	t, ok := raiz["teclas"]
	if !ok || string(bytes.TrimSpace(t)) == "null" {
		return nil, errors.New("falta el campo teclas")
	}
	var crudas map[string]json.RawMessage
	if err := json.Unmarshal(t, &crudas); err != nil {
		return nil, fmt.Errorf("teclas: se esperaba un objeto: %w", err)
	}

	desconocidas := make([]string, 0)
	for accion := range crudas {
		if !slices.ContainsFunc(catalogo, func(a Accion) bool { return a.ID == accion }) {
			desconocidas = append(desconocidas, accion)
		}
	}
	if len(desconocidas) > 0 {
		sort.Strings(desconocidas)
		return nil, fmt.Errorf("acción desconocida %q", desconocidas[0])
	}

	teclas := make(map[string]string, len(catalogo))
	for _, a := range catalogo {
		cruda, ok := crudas[a.ID]
		if !ok && slices.Contains(agregadas, a.ID) {
			continue
		}
		if !ok {
			return nil, fmt.Errorf("falta la acción %s", a.ID)
		}
		if string(bytes.TrimSpace(cruda)) == "null" {
			return nil, fmt.Errorf("%s: la tecla no puede ser null", a.ID)
		}
		var tecla string
		if err := json.Unmarshal(cruda, &tecla); err != nil {
			return nil, fmt.Errorf("%s: la tecla tiene que ser un texto", a.ID)
		}
		teclas[a.ID] = tecla
	}
	completar(teclas)
	return teclas, nil
}

// esMedio dice si la acción elige un medio de pago en el cobro.
func esMedio(a Accion) bool { return strings.HasPrefix(a.ID, "medio_") }

// conviven dice si las dos acciones se escuchan a la vez, y entonces no pueden
// compartir la tecla: el mismo modo, el global con cualquiera y, en el cobro de
// un fiado sin cliente, asignar_cliente con los medios.
func conviven(a, b Accion) bool {
	return a.Modo == b.Modo || a.Modo == ModoGlobal || b.Modo == ModoGlobal ||
		(a.ID == "asignar_cliente" && esMedio(b)) || (esMedio(a) && b.ID == "asignar_cliente")
}

// completar pone la tecla de fábrica a las acciones agregadas que faltan. Si
// en su modo (o en el global) ya la usa otra acción, va la primera Alt+número
// o Alt+letra libre: actualizar nunca pisa una tecla elegida ni traba el arranque.
func completar(teclas map[string]string) {
	for _, a := range catalogo {
		if _, ok := teclas[a.ID]; ok {
			continue
		}
		ocupada := func(tecla string) bool {
			return slices.ContainsFunc(catalogo, func(b Accion) bool {
				if b.ID == a.ID || !conviven(a, b) {
					return false
				}
				puesta, ok := teclas[b.ID]
				if !ok {
					puesta = b.Tecla // otra que falta: su tecla de fábrica queda reservada
				}
				return puesta == tecla
			})
		}
		tecla := a.Tecla
		for _, c := range "123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ" {
			if !ocupada(tecla) {
				break
			}
			tecla = "Alt+" + string(c)
		}
		teclas[a.ID] = tecla
	}
}

// validar revisa cada tecla (gramática y listas especiales) y los choques
// entre acciones que conviven.
func validar(teclas map[string]string) error {
	for _, a := range catalogo {
		tecla := teclas[a.ID]
		switch {
		case slices.Contains(fijas, tecla):
			return fmt.Errorf("%s: %q es una tecla fija y no se reasigna", nombre(a), tecla)
		case slices.Contains(bloqueadas, tecla):
			return fmt.Errorf("%s: %q está bloqueada", nombre(a), tecla)
		case slices.Contains(eliminadas, tecla):
			return fmt.Errorf("%s: %q es una tecla eliminada", nombre(a), tecla)
		case slices.Contains(reservadas, tecla):
			return fmt.Errorf("%s: %q está reservada", nombre(a), tecla)
		case !teclaValida.MatchString(tecla):
			return fmt.Errorf("%s: %q no es una tecla válida", nombre(a), tecla)
		case (a.Modo == ModoBusqueda || a.Modo == ModoGlobal) && letraSola.MatchString(tecla):
			return fmt.Errorf("%s: en el modo %s una letra sola escribe; usá Alt o una F", nombre(a), a.Modo)
		case (a.Modo == ModoBusqueda || a.Modo == ModoGlobal) && slices.Contains(delTexto, tecla):
			return fmt.Errorf("%s: en el modo %s, %q se usa para escribir o moverse; usá Alt o una F", nombre(a), a.Modo, tecla)
		case esMedio(a) && (tecla == "↑" || tecla == "↓"):
			return fmt.Errorf("%s: en el cobro, %q ya recorre los medios; elegí otra", nombre(a), tecla)
		}
	}
	for i, a := range catalogo {
		for _, b := range catalogo[:i] {
			if teclas[a.ID] != teclas[b.ID] {
				continue
			}
			if conviven(a, b) {
				return fmt.Errorf("%s y %s usan la misma tecla %q", nombre(b), nombre(a), teclas[a.ID])
			}
		}
	}
	return nil
}

// ValidarUmbral revisa lector_umbral_ms (10.5): entre UmbralMinMs y UmbralMaxMs.
func ValidarUmbral(ms int) error {
	if ms < UmbralMinMs || ms > UmbralMaxMs {
		return fmt.Errorf("lector_umbral_ms = %d fuera de rango (%d…%d)", ms, UmbralMinMs, UmbralMaxMs)
	}
	return nil
}
