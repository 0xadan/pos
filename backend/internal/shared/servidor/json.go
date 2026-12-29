package servidor

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
)

// MaxCuerpo es el tope de un cuerpo JSON de la API (64 KiB).
const MaxCuerpo = 64 << 10

// errVariosValores: el cuerpo trae algo más después del primer valor JSON.
var errVariosValores = errors.New("el cuerpo trae más de un valor JSON")

// errCaracterNulo: Go cuenta el carácter nulo como una letra y SQLite no: un nombre que era solo eso pasaba la validación
// y lo frenaba la base con un 500.
var errCaracterNulo = errors.New("el cuerpo trae un carácter nulo")

// LeerJSON decodifica el cuerpo en destino: hasta MaxCuerpo bytes, sin
// campos desconocidos y un solo valor. Los importes son enteros: un número
// con decimales o exponente no entra en un int64 y da error (RNF-12).
func LeerJSON(w http.ResponseWriter, r *http.Request, destino any) error {
	return LeerJSONHasta(w, r, destino, MaxCuerpo)
}

// LeerJSONHasta es LeerJSON con otro tope de cuerpo, para los pocos pedidos que no entran en MaxCuerpo.
func LeerJSONHasta(w http.ResponseWriter, r *http.Request, destino any, tope int64) error {
	var leido bytes.Buffer
	dec := json.NewDecoder(io.TeeReader(http.MaxBytesReader(w, r.Body, tope), &leido))
	dec.DisallowUnknownFields()
	if err := dec.Decode(destino); err != nil {
		return err
	}
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		if err == nil {
			return errVariosValores
		}
		return err
	}
	if traeNulo(leido.Bytes()) {
		return errCaracterNulo
	}
	return nil
}

// traeNulo busca el carácter nulo en un JSON ya validado: ahí solo puede venir escapado (\u0000). Una barra escapada (\\)
// se saltea entera, así el texto «\u0000» escrito tal cual sigue valiendo.
func traeNulo(cuerpo []byte) bool {
	for i := bytes.IndexByte(cuerpo, '\\'); i >= 0 && i < len(cuerpo); {
		if bytes.HasPrefix(cuerpo[i:], []byte(`\u0000`)) {
			return true
		}
		resto := min(i+2, len(cuerpo))
		sig := bytes.IndexByte(cuerpo[resto:], '\\')
		if sig < 0 {
			return false
		}
		i = resto + sig
	}
	return false
}

// ResponderJSON escribe v como JSON con el estado dado.
func ResponderJSON(w http.ResponseWriter, estado int, v any) {
	cuerpo, err := json.Marshal(v)
	if err != nil {
		ResponderError(w, http.StatusInternalServerError, "error_interno", "Algo falló. Probá de nuevo.")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(estado)
	_, _ = w.Write(append(cuerpo, '\n'))
}

// cuerpoError es el formato de error de la API (ADR 0003).
type cuerpoError struct {
	Error detalleError `json:"error"`
}

type detalleError struct {
	Codigo  string `json:"codigo"`
	Mensaje string `json:"mensaje"`
}

// ResponderError escribe {"error":{"codigo","mensaje"}} con el estado dado.
func ResponderError(w http.ResponseWriter, estado int, codigo, mensaje string) {
	cuerpo, _ := json.Marshal(cuerpoError{detalleError{codigo, mensaje}})
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(estado)
	_, _ = w.Write(append(cuerpo, '\n'))
}
