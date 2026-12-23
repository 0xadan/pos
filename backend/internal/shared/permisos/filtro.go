package permisos

import (
	"bytes"
	"encoding/json"
	"mime"
	"net/http"
	"strconv"
	"strings"
)

// ClavesCosto son las claves de costo y margen que el Cajero no ve ni manda.
var ClavesCosto = []string{
	"costo_centavos", "costo_real", "costo_estimado", "costo_unitario_centavos", "costo_pack_centavos",
	"margen_estimado_pb", "margen_objetivo_pb", "margen_pb", "sumar_iva_al_costo",
	"costo_neto_centavos", "costo_impuestos_ids",
	"costo_iva_pb", "costo_otros_impuestos_pb",
	"costo_antes_centavos", "costo_despues_centavos",
}

func esClaveCosto(k string) bool {
	for _, c := range ClavesCosto {
		if strings.EqualFold(c, k) {
			return true
		}
	}
	return false
}

// filtrador buferiza las respuestas JSON para sacarles las claves de costo; el
// resto pasa tal cual.
type filtrador struct {
	http.ResponseWriter
	estado   int
	buf      bytes.Buffer
	decidido bool
	json     bool
}

func (f *filtrador) decidir(estado int) {
	if f.decidido {
		return
	}
	f.decidido = true
	f.estado = estado
	tipo, _, _ := mime.ParseMediaType(f.Header().Get("Content-Type"))
	f.json = tipo == "application/json"
	if !f.json {
		f.ResponseWriter.WriteHeader(estado)
	}
}

func (f *filtrador) WriteHeader(estado int) { f.decidir(estado) }

func (f *filtrador) Write(b []byte) (int, error) {
	f.decidir(http.StatusOK)
	if !f.json {
		return f.ResponseWriter.Write(b)
	}
	return f.buf.Write(b)
}

// Unwrap deja que http.ResponseController llegue al escritor real.
func (f *filtrador) Unwrap() http.ResponseWriter { return f.ResponseWriter }

func (f *filtrador) terminar() {
	if !f.decidido {
		f.decidir(http.StatusOK)
	}
	if !f.json {
		return
	}
	cuerpo := f.buf.Bytes()
	if limpio, ok := sacarCostos(cuerpo); ok {
		cuerpo = limpio
	}
	f.Header().Set("Content-Length", strconv.Itoa(len(cuerpo)))
	f.ResponseWriter.WriteHeader(f.estado)
	if len(cuerpo) > 0 {
		_, _ = f.ResponseWriter.Write(cuerpo)
	}
}

// sacarCostos quita las claves de ClavesCosto a todos los niveles. ok es false
// si no es JSON (se devuelve tal cual) o si no había nada que sacar.
func sacarCostos(cuerpo []byte) ([]byte, bool) {
	var v any
	dec := json.NewDecoder(bytes.NewReader(cuerpo))
	dec.UseNumber()
	if dec.Decode(&v) != nil {
		return nil, false
	}
	if !limpiar(v) {
		return nil, false
	}
	var out bytes.Buffer
	enc := json.NewEncoder(&out)
	enc.SetEscapeHTML(false)
	if enc.Encode(v) != nil {
		return nil, false
	}
	return out.Bytes(), true
}

// limpiar borra las claves de costo; devuelve si cambió algo.
func limpiar(v any) bool {
	cambio := false
	switch x := v.(type) {
	case map[string]any:
		for k, h := range x {
			if esClaveCosto(k) {
				delete(x, k)
				cambio = true
				continue
			}
			if limpiar(h) {
				cambio = true
			}
		}
	case []any:
		for _, h := range x {
			if limpiar(h) {
				cambio = true
			}
		}
	}
	return cambio
}
