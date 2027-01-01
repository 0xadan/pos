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
	// DobleAncho duplica el ancho (GS ! junto con DobleAlto). RF-15.
	DobleAncho bool
	// Barras, si no está vacío, hace de la línea un código de barras EAN-13 o
	// EAN-8 (solo dígitos) sin texto; si es inválido, la línea no emite nada.
	// RF-15.
	Barras string
	// QR, si no está vacío, hace de la línea un QR nativo (GS ( k: modelo 2, módulo 5, corrección M), sin texto ni
	// LF. Solo ASCII imprimible y hasta MaxQR bytes; si no, la línea no emite nada. RF-55, 11.1.
	QR string
	// Tamano, si no es cero, multiplica el alto y el ancho por ese número (GS !) y reemplaza a DobleAlto y
	// DobleAncho: 3 = triple. RF-100.
	Tamano byte
	// QRModulo, si no es cero, es el módulo del QR, con corrección L; en cero, módulo 5 y corrección M. RF-100.
	QRModulo byte
	// Invertido imprime letra blanca sobre negro (GS B). RF-100.
	Invertido bool
}

// MaxQR es el largo máximo del dato de un QR (bytes). Con módulo 5 y corrección M, 700 bytes entran en la versión
// que la TM-T20II imprime en 80 mm.
const MaxQR = 700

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
// con los cambios de estilo que hagan falta (alineación, negrita, invertido con
// GS B y tamaño con GS !, en ese orden) y LF; una línea con Barras manda el código de barras, y al final GS V 66 0 (avance al corte y corte parcial).
// RNF-05 RF-04.
func CodificarLineas(lineas []Linea) []byte {
	out := []byte{esc, '@', esc, 't', 19}
	var alin Alineacion
	var negrita, invertido bool
	var tamano byte
	for _, l := range lineas {
		if l.QR != "" {
			if !qrValido(l.QR) {
				continue
			}
			if l.Alineacion != alin {
				out = append(out, esc, 'a', byte(l.Alineacion))
				alin = l.Alineacion
			}
			out = append(out, codificarQR(l.QR, l.QRModulo)...)
			continue
		}
		if l.Barras != "" {
			m, ok := tipoBarras(l.Barras)
			if !ok {
				continue
			}
			if l.Alineacion != alin {
				out = append(out, esc, 'a', byte(l.Alineacion))
				alin = l.Alineacion
			}
			out = append(out, gs, 'h', altoBarras, gs, 'w', moduloBarras, gs, 'H', 2, gs, 'k', m, byte(len(l.Barras)))
			out = append(out, l.Barras...)
			continue
		}
		if l.Alineacion != alin {
			out = append(out, esc, 'a', byte(l.Alineacion))
			alin = l.Alineacion
		}
		if l.Negrita != negrita {
			out = append(out, esc, 'E', b2b(l.Negrita))
			negrita = l.Negrita
		}
		if l.Invertido != invertido {
			out = append(out, gs, 'B', b2b(l.Invertido))
			invertido = l.Invertido
		}
		t := b2b(l.DobleAncho)<<4 | b2b(l.DobleAlto)
		if l.Tamano > 0 {
			t = (l.Tamano-1)<<4 | (l.Tamano - 1)
		}
		if t != tamano {
			out = append(out, gs, '!', t)
			tamano = t
		}
		out = append(out, CodificarPC858(l.Texto)...)
		out = append(out, lf)
	}
	return append(out, gs, 'V', 66, 0)
}

// qrValido: solo ASCII imprimible (nada que inyecte comandos) y de largo acotado.
func qrValido(s string) bool {
	if len(s) > MaxQR {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < 0x20 || s[i] > 0x7E {
			return false
		}
	}
	return true
}

// codificarQR arma la secuencia GS ( k: modelo 2, módulo y nivel de corrección, guardar el dato e imprimirlo.
// Sin módulo pedido son 5 y nivel M (0x31); con módulo, ese y nivel L (0x30).
func codificarQR(dato string, modulo byte) []byte {
	nivel := byte(0x30)
	if modulo == 0 {
		modulo, nivel = 5, 0x31
	}
	n := len(dato) + 3
	out := []byte{gs, '(', 'k', 4, 0, 0x31, 0x41, 0x32, 0,
		gs, '(', 'k', 3, 0, 0x31, 0x43, modulo,
		gs, '(', 'k', 3, 0, 0x31, 0x45, nivel,
		gs, '(', 'k', byte(n & 0xFF), byte(n >> 8), 0x31, 0x50, 0x30}
	out = append(out, dato...)
	return append(out, gs, '(', 'k', 3, 0, 0x31, 0x51, 0x30)
}

// Código de barras de la etiqueta: alto 80 puntos (10 mm), módulo 3 y números
// legibles debajo (GS H 2). RF-15.
const (
	altoBarras   = 80
	moduloBarras = 3
)

// tipoBarras devuelve el m de GS k (formato B) para un EAN-13 (67) o EAN-8
// (68) de solo dígitos.
func tipoBarras(s string) (byte, bool) {
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return 0, false
		}
	}
	switch len(s) {
	case 13:
		return 67, true
	case 8:
		return 68, true
	}
	return 0, false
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
