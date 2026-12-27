package configuracion

import (
	"fmt"
	"reflect"

	"pos/backend/internal/shared/atajos"
	"pos/backend/internal/shared/flags"
)

// Nombres de las secciones que arma este paquete.
const (
	seccionFlags  = "flags"
	seccionAtajos = "atajos"
)

// SeccionFlags es features.json. aplicar recibe los flags en uso: los del
// arranque con los de efecto instantáneo ya cambiados.
func SeccionFlags(aplicar func(flags.Features) error) Seccion {
	return Seccion{
		Nombre:  seccionFlags,
		Archivo: "features.json",
		Validar: validarFlags,
		// Una PC instalada antes de una llave nueva: vale su valor por defecto, igual que al arrancar.
		completar: func(leido []byte) []byte {
			f, err := flags.Decodificar(leido)
			if err != nil {
				return leido
			}
			b, err := flags.Serializar(f)
			if err != nil {
				return leido
			}
			return b
		},
		reservadas: []string{flags.ClaveEfectivoAvisoRetiro},
		Aplicar: func(b []byte) error {
			f, err := flags.Decodificar(b)
			if err != nil {
				return err
			}
			return aplicar(f)
		},
		enCaliente: func(cargado, nuevo []byte) ([]byte, error) {
			base, err := flags.Decodificar(cargado)
			if err != nil {
				return nil, err
			}
			n, err := flags.Decodificar(nuevo)
			if err != nil {
				return nil, err
			}
			destino, origen := reflect.ValueOf(&base).Elem(), reflect.ValueOf(n)
			instante := clavesFlags(func(f flags.Flag) bool { return f.Aplica == flags.AplicaInstante })
			for i := range destino.NumField() {
				if instante[destino.Type().Field(i).Tag.Get("json")] {
					destino.Field(i).Set(origen.Field(i))
				}
			}
			return flags.Serializar(base)
		},
	}
}

func clavesFlags(cumple func(flags.Flag) bool) map[string]bool {
	out := map[string]bool{}
	for _, f := range flags.Catalogo() {
		if cumple(f) {
			out[f.Clave] = true
		}
	}
	return out
}

// maxImporteCentavos es MAX_IMPORTE_CENTAVOS de frontend/src/lib/dinero.ts.
const maxImporteCentavos = 10_000_000_000

// Rango de lector_umbral_ms que se puede guardar desde la pantalla (decisión
// del Dueño); la carga admite el rango amplio de shared/atajos.
const (
	umbralMinMs = 20
	umbralMaxMs = 100
)

// validarFlags aplica las reglas de la carga, los topes del umbral del lector
// y del redondeo, y que no cambie ningún flag no editable.
func validarFlags(anterior, nuevo []byte) ([]byte, error) {
	a, err := flags.Decodificar(anterior)
	if err != nil {
		return nil, err
	}
	n, err := flags.Decodificar(nuevo)
	if err != nil {
		return nil, err
	}
	// Quien no es el Dueño verificado no recibe el monto del aviso de retiro (RF-20): si no viene, queda el guardado.
	if !traeAlguna(nuevo, []string{flags.ClaveEfectivoAvisoRetiro}) {
		n.EfectivoAvisoRetiroCentavos = a.EfectivoAvisoRetiroCentavos
	}
	if m := n.EfectivoAvisoRetiroCentavos; m != a.EfectivoAvisoRetiroCentavos && m > maxImporteCentavos {
		return nil, fmt.Errorf("%s supera el tope %d", flags.ClaveEfectivoAvisoRetiro, maxImporteCentavos)
	}
	if n.LectorUmbralMs != a.LectorUmbralMs {
		if ms := n.LectorUmbralMs; ms < umbralMinMs || ms > umbralMaxMs {
			return nil, fmt.Errorf("lector_umbral_ms = %d fuera de rango (%d…%d)", ms, umbralMinMs, umbralMaxMs)
		}
	}
	if m := n.RedondeoPrecioMultiploCentavos; m != a.RedondeoPrecioMultiploCentavos && m > maxImporteCentavos {
		return nil, fmt.Errorf("redondeo_precio_multiplo_centavos = %d supera el tope %d", m, maxImporteCentavos)
	}
	if v := n.MPQRVencimiento; v != a.MPQRVencimiento {
		if d, err := flags.Duracion(v); err != nil || d < flags.VencimientoQRMinimo {
			return nil, fmt.Errorf("mp_qr_vencimiento = %q: usar PT#H#M#S, desde 30 segundos", v)
		}
	}
	editables := clavesFlags(func(f flags.Flag) bool { return f.Editable })
	va, vn := reflect.ValueOf(a), reflect.ValueOf(n)
	for i := range va.NumField() {
		clave := va.Type().Field(i).Tag.Get("json")
		if !editables[clave] && !reflect.DeepEqual(va.Field(i).Interface(), vn.Field(i).Interface()) {
			return nil, fmt.Errorf("%s no se puede cambiar todavía", clave)
		}
	}
	return flags.Serializar(n)
}

// SeccionAtajos es atajos.json (RF-27, CP-46). aplicar recibe el mapa guardado: rige al instante (propuesta 0149).
func SeccionAtajos(aplicar func(atajos.Mapa)) Seccion {
	teclas := map[string]string{}
	for _, a := range atajos.PorDefecto().Atajos() {
		teclas[a.Accion] = a.Tecla
	}
	// Las teclas por defecto son válidas (lo prueba shared/atajos).
	porDefecto, _ := atajos.Serializar(teclas)
	return Seccion{
		Nombre:     seccionAtajos,
		Archivo:    "atajos.json",
		PorDefecto: porDefecto,
		completar:  atajos.Completar,
		Validar: func(_, nuevo []byte) ([]byte, error) {
			t, err := atajos.Decodificar(nuevo)
			if err != nil {
				return nil, err
			}
			return atajos.Serializar(t)
		},
		Aplicar: func(b []byte) error {
			m, err := atajos.MapaDe(b)
			if err != nil {
				return err
			}
			aplicar(m)
			return nil
		},
	}
}
