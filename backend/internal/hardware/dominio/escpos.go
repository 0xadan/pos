package dominio

import (
	"strconv"
	"strings"
)

// Alineacion de una línea impresa (ESC a n).
type Alineacion byte

const (
	AlinearIzquierda Alineacion = 0
	AlinearCentro    Alineacion = 1
	AlinearDerecha   Alineacion = 2
)

// Linea es un renglón del impreso, con su estilo. El texto no lleva saltos.
type Linea struct {
	Texto      string
	Alineacion Alineacion
	Negrita    bool
	DobleAlto  bool
}

const (
	esc = 0x1B
	gs  = 0x1D
	lf  = 0x0A
)

// Pulso del cajón: ESC p m t1 t2, con t1·2 ms encendido (50 ms) y t2·2 ms
// apagado (500 ms, más de 4 veces el pulso). RF-39.
const (
	pulsoEncendido = 25
	pulsoApagado   = 250
)

// CodificarLineas arma los bytes ESC/POS: ESC @, ESC t 19 (PC858), cada línea
// con los cambios de estilo que hagan falta (alineación, negrita, doble alto,
// en ese orden) y LF, y al final GS V 66 0 (avance al corte y corte parcial).
// RNF-05 RF-04.
func CodificarLineas(lineas []Linea) []byte {
	out := []byte{esc, '@', esc, 't', 19}
	var alin Alineacion
	var negrita, dobleAlto bool
	for _, l := range lineas {
		if l.Alineacion != alin {
			out = append(out, esc, 'a', byte(l.Alineacion))
			alin = l.Alineacion
		}
		if l.Negrita != negrita {
			out = append(out, esc, 'E', b2b(l.Negrita))
			negrita = l.Negrita
		}
		if l.DobleAlto != dobleAlto {
			out = append(out, gs, '!', b2b(l.DobleAlto))
			dobleAlto = l.DobleAlto
		}
		out = append(out, CodificarPC858(l.Texto)...)
		out = append(out, lf)
	}
	return append(out, gs, 'V', 66, 0)
}

func b2b(b bool) byte {
	if b {
		return 1
	}
	return 0
}

// PulsoCajon devuelve solo el pulso al cajón (sin ESC @): pin 2 → m=0,
// pin 5 → m=1. RF-39.
func PulsoCajon(pin int) ([]byte, error) {
	m, err := pinAPulso(pin)
	if err != nil {
		return nil, err
	}
	return []byte{esc, 'p', m, pulsoEncendido, pulsoApagado}, nil
}

func pinAPulso(pin int) (byte, error) {
	switch pin {
	case 2:
		return 0, nil
	case 5:
		return 1, nil
	}
	return 0, ErrPinCajonInvalido
}

// PaginaPrueba es lo que imprime `pos-server prueba-impresora`: encabezado
// del comercio, acentos, regla de N columnas y corte; nunca abre el cajón.
// RNF-05.
func PaginaPrueba(c Comercio, columnas int) ([]byte, error) {
	if err := validarColumnas(columnas); err != nil {
		return nil, err
	}
	lineas := encabezadoComercio(c, columnas)
	lineas = append(lineas,
		separadorLinea(columnas),
		Linea{Texto: "Prueba de impresora", Alineacion: AlinearCentro, Negrita: true},
		Linea{Texto: "Ancho: " + strconv.Itoa(columnas) + " columnas"},
		Linea{Texto: "áéíóúüñÑ¿¡º$"},
		Linea{Texto: regla(columnas)},
		separadorLinea(columnas),
		Linea{Texto: "Si se lee bien, está lista.", Alineacion: AlinearCentro},
	)
	return CodificarLineas(lineas), nil
}

func regla(n int) string {
	var sb strings.Builder
	for i := 1; i <= n; i++ {
		sb.WriteByte(byte('0' + i%10))
	}
	return sb.String()
}
