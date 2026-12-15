package pdf

// Anchos AFM (por mil de em) de Helvetica y Helvetica-Bold para ASCII 32..126.
var anchoNormal = [95]int{
	278, 278, 355, 556, 556, 889, 667, 191, 333, 333, 389, 584, 278, 333, 278, 278,
	556, 556, 556, 556, 556, 556, 556, 556, 556, 556, 278, 278, 584, 584, 584, 556,
	1015, 667, 667, 722, 722, 667, 611, 778, 722, 278, 500, 667, 556, 833, 722, 778,
	667, 778, 722, 667, 611, 722, 667, 944, 667, 667, 611, 278, 278, 278, 469, 556,
	333, 556, 556, 500, 556, 556, 278, 556, 556, 222, 222, 500, 222, 833, 556, 556,
	556, 556, 333, 500, 278, 556, 500, 722, 500, 500, 500, 334, 260, 334, 584,
}

var anchoNegrita = [95]int{
	278, 333, 474, 556, 556, 889, 722, 238, 333, 333, 389, 584, 278, 333, 278, 278,
	556, 556, 556, 556, 556, 556, 556, 556, 556, 556, 333, 333, 584, 584, 584, 611,
	975, 722, 722, 722, 722, 667, 611, 778, 722, 278, 556, 722, 611, 833, 722, 778,
	667, 778, 722, 667, 611, 722, 667, 944, 667, 667, 611, 333, 278, 333, 584, 556,
	333, 556, 611, 556, 611, 556, 333, 611, 611, 278, 278, 556, 278, 889, 611, 611,
	611, 611, 389, 556, 333, 611, 556, 778, 556, 556, 500, 389, 280, 389, 584,
}

// Letra base de las vocales y letras acentuadas de Latin-1 (0xC0..0xFF).
const baseLatin1 = "AAAAAAACEEEEIIII" + "DNOOOOO?OUUUUYPs" + "aaaaaaaceeeeiiii" + "dnooooo?ouuuuypy"

// anchoCodigo devuelve el ancho AFM (por mil) del código WinAnsi c.
func anchoCodigo(f Fuente, c byte) int {
	tabla := &anchoNormal
	if f == Negrita {
		tabla = &anchoNegrita
	}
	switch {
	case c >= 0x20 && c < 0x7F:
		return tabla[c-0x20]
	case c >= 0xC0:
		b := baseLatin1[c-0xC0]
		switch c {
		case 0xD7, 0xF7:
			return 584
		case 0xDF:
			return tabla['s'-0x20]
		case 0xC6:
			return 1000
		case 0xE6:
			return 889
		case 0xD0, 0xDE:
			return tabla['D'-0x20]
		}
		return tabla[b-0x20]
	}
	switch c {
	case 0x85, 0x97:
		return 1000
	case 0x96:
		return 556
	case 0x91, 0x92:
		if f == Negrita {
			return 278
		}
		return 222
	case 0x93, 0x94:
		if f == Negrita {
			return 500
		}
		return 333
	case 0x95:
		return 350
	case 0xA1:
		return 333
	case 0xBF:
		return 611
	case 0xBA:
		return 365
	case 0xAA:
		return 370
	case 0xB0:
		return 400
	case 0xAB, 0xBB:
		return 556
	}
	return 556
}

// Ancho devuelve el ancho del texto en milésimas de punto (entero).
func Ancho(f Fuente, puntos int, texto string) int {
	total := 0
	for _, c := range Codificar(texto) {
		total += anchoCodigo(f, c)
	}
	return total * puntos
}
