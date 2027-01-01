package dominio

import (
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"pos/backend/internal/shared/dinero"
)

const (
	// tamanoNumeros y moduloCupon: los números a triple tamaño y el QR grande de la lámina del cupón.
	tamanoNumeros = 3
	moduloCupon   = 8
	// numerosPorRenglon baja a dos cuando con tres no entran (números de cinco cifras).
	numerosPorRenglon = 3
	// enlaceCanal es el comienzo del enlace de un canal de WhatsApp; los demás son de un grupo (RN-32).
	enlaceCanal = "https://whatsapp.com/channel/"
)

// PremioCupon es un producto del premio y cuánto se entrega.
type PremioCupon struct {
	Nombre            string
	CantidadMilesimas dinero.Milesimas
}

// DatosCuponSorteo es lo que lleva el cupón de un sorteo. RF-100, RN-32.
type DatosCuponSorteo struct {
	Comercio     Comercio // solo se imprime el nombre de fantasía
	Sorteo       string
	FechaSorteo  string // "AAAA-MM-DD"
	RetiraHasta  string // "AAAA-MM-DD"
	Premio       []PremioCupon
	Numeros      []int
	NumeroTicket int64     // 0 = cupón gratis
	Creado       time.Time // se imprime en Buenos Aires
	Enlace       string    // grupo o canal de WhatsApp; vacío no lleva QR
	Reimpresion  bool
}

// ImpresoCuponSorteo compone y codifica el cupón, con un corte y sin pulso de cajón. RF-100.
func ImpresoCuponSorteo(d DatosCuponSorteo, columnas int) ([]byte, error) {
	lineas, err := componerCuponSorteo(d, columnas)
	if err != nil {
		return nil, err
	}
	return CodificarLineas(lineas), nil
}

func componerCuponSorteo(d DatosCuponSorteo, n int) ([]Linea, error) {
	if err := validarColumnas(n); err != nil {
		return nil, fmt.Errorf("componer cupón: %w", err)
	}
	fecha, err := time.Parse(time.DateOnly, d.FechaSorteo)
	if err != nil {
		return nil, fmt.Errorf("componer cupón: fecha del sorteo: %w", err)
	}
	retira, err := time.Parse(time.DateOnly, d.RetiraHasta)
	if err != nil {
		return nil, fmt.Errorf("componer cupón: plazo de retiro: %w", err)
	}

	var l []Linea
	centrada := func(texto string, negrita bool) {
		l = append(l, Linea{Texto: texto, Alineacion: AlinearCentro, Negrita: negrita})
	}
	raya := func() { centrada(separadorLinea(n).Texto, false) }

	if d.Reimpresion {
		l = append(l, bandaInvertida("REIMPRESIÓN", n))
	}
	l = append(l, encabezadoComercio(Comercio{NombreFantasia: d.Comercio.NombreFantasia}, n)...)
	nombre := strings.ToUpper(d.Sorteo)
	for _, r := range partirPorPalabra(nombre, n/2, utf8.RuneCountInString(nombre)) {
		l = append(l, Linea{Texto: r, Alineacion: AlinearCentro, Negrita: true, DobleAlto: true, DobleAncho: true})
	}
	centrada(recortar("Se sortea el "+diaSemana(fecha)+" "+fecha.Format("02/01/2006"), n), true)
	raya()

	centrada("PREMIO", true)
	for _, p := range d.Premio {
		for _, r := range partirPorPalabra(cantidad(p.CantidadMilesimas, false)+" "+p.Nombre, n, lineasDescripcion) {
			centrada(r, false)
		}
	}
	raya()

	titulo := "TUS NÚMEROS"
	if len(d.Numeros) == 1 {
		titulo = "TU NÚMERO"
	}
	centrada(titulo, true)
	for _, r := range renglonesNumeros(d.Numeros, n) {
		l = append(l, Linea{Texto: r, Alineacion: AlinearCentro, Negrita: true, Tamano: tamanoNumeros})
	}
	origen := "Cupón gratis"
	if d.NumeroTicket != 0 {
		origen = fmt.Sprintf("Ticket %06d", d.NumeroTicket)
	}
	centrada(origen+" · "+d.Creado.In(locBuenosAires).Format("02/01/2006 15:04"), false)
	raya()

	// Un enlace que la impresora no puede codificar se trata como si no hubiera: sin las frases que lo anuncian.
	if d.Enlace != "" && qrValido(d.Enlace) {
		l = append(l, Linea{QR: d.Enlace, QRModulo: moduloCupon, Alineacion: AlinearCentro})
		destino := "grupo"
		if strings.HasPrefix(d.Enlace, enlaceCanal) {
			destino = "canal"
		}
		centrada("Entrá al "+destino+" de WhatsApp:", true)
		centrada("ofertas y el número ganador", true)
		raya()
	}
	centrada("El premio se retira hasta el "+retira.Format("02/01/2006"), false)
	centrada("con este cupón.", false)
	centrada("SIN OBLIGACIÓN DE COMPRA", true)
	return l, nil
}

// bandaInvertida es una franja negra a todo el ancho con el texto centrado en blanco.
func bandaInvertida(texto string, n int) Linea {
	libre := max(n-utf8.RuneCountInString(texto), 0)
	relleno := strings.Repeat(" ", libre/2) + texto + strings.Repeat(" ", libre-libre/2)
	return Linea{Texto: relleno, Alineacion: AlinearCentro, Negrita: true, Invertido: true}
}

// renglonesNumeros reparte los números (con cuatro cifras como mínimo) en renglones que entran a triple ancho.
func renglonesNumeros(numeros []int, n int) []string {
	textos := make([]string, len(numeros))
	ancho := 0
	for i, v := range numeros {
		s := strconv.Itoa(v)
		s = strings.Repeat("0", max(4-len(s), 0)) + s
		textos[i] = s
		ancho = max(ancho, len(s))
	}
	por := numerosPorRenglon
	for por > 1 && (por*ancho+por-1)*tamanoNumeros > n {
		por--
	}
	var renglones []string
	for i := 0; i < len(textos); i += por {
		renglones = append(renglones, strings.Join(textos[i:min(i+por, len(textos))], " "))
	}
	return renglones
}

var diasSemana = [...]string{"domingo", "lunes", "martes", "miércoles", "jueves", "viernes", "sábado"}

func diaSemana(t time.Time) string { return diasSemana[t.Weekday()] }
