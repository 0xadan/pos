// T-NUE-161 (tanda 1): el cupón del sorteo. RF-100, RN-32, CP-140. El volcado esperado de cada caso está escrito a
// mano en testdata/escpos/cupon_sorteo_*.txt (no se regenera con -actualizar).
//
// Contrato:
//
//	Linea suma: Tamano byte (0 = como hoy; 3 = triple alto y ancho, GS ! 34), QRModulo byte (0 = módulo 5 y corrección M,
//	    como hoy; >0 = ese módulo y corrección L, byte 0x30) e Invertido bool (GS B 1 / GS B 0, se manda al cambiar).
//	    En cada línea los cambios van en este orden: ESC a, ESC E, GS B, GS !.
//	type PremioCupon struct { Nombre string; CantidadMilesimas dinero.Milesimas }
//	type DatosCuponSorteo struct { Comercio Comercio; Sorteo string; FechaSorteo, RetiraHasta string // "AAAA-MM-DD"
//	    Premio []PremioCupon; Numeros []int; NumeroTicket int64 // 0 = cupón gratis
//	    Creado time.Time; Enlace string; Reimpresion bool }
//	func ImpresoCuponSorteo(d DatosCuponSorteo, columnas int) ([]byte, error)
//
// Todo centrado (un solo ESC a 1), también las rayas, que son «-» a todo el ancho y sin negrita. Solo va el nombre de
// fantasía del comercio. El nombre del sorteo va en mayúsculas, negrita, GS ! 17, en renglones de columnas/2 partidos
// por palabra. Los números van en negrita a Tamano 3, tres por renglón separados por un espacio (dos con 5 cifras).
// La banda «REIMPRESIÓN» se rellena con espacios hasta las columnas (centrada). Sin enlace no van el QR, las dos
// frases del grupo ni su raya. Un solo corte y sin pulso de cajón.
package dominio_test

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
	"time"

	"pos/backend/internal/hardware/dominio"
)

const soEnlace = "https://chat.whatsapp.com/Ab12Cd34Ef56"

// soCompra es el cupón de la lámina: ticket 004871 del 02/01/2027 a las 12:14 de Buenos Aires.
func soCompra() dominio.DatosCuponSorteo {
	return dominio.DatosCuponSorteo{
		Comercio: comercioEjemplo, Sorteo: "Canasta de Reyes", FechaSorteo: "2027-01-06", RetiraHasta: "2027-01-13",
		Premio: []dominio.PremioCupon{
			{Nombre: "Fernet Branca 750 ml", CantidadMilesimas: 1000}, {Nombre: "Coca-Cola 2,25 L", CantidadMilesimas: 2000},
			{Nombre: "Pan dulce Arcor 500 g", CantidadMilesimas: 1000}, {Nombre: "Sidra Real 720 ml", CantidadMilesimas: 1000},
		},
		Numeros: []int{145, 146, 147}, NumeroTicket: 4871,
		Creado: time.Date(2027, 1, 2, 15, 14, 0, 0, time.UTC), Enlace: soEnlace,
	}
}

// RF-100 CP-140: bytes del cupón a 42 columnas, y a 48 el de compra.
func TestGoldenCuponSorteo(t *testing.T) {
	gratis := soCompra()
	gratis.Numeros, gratis.NumeroTicket = []int{212}, 0
	gratis.Creado = time.Date(2027, 1, 2, 14, 52, 0, 0, time.UTC)
	reimpresion := soCompra()
	reimpresion.Numeros, reimpresion.NumeroTicket, reimpresion.Reimpresion = []int{205}, 4861, true
	reimpresion.Creado = time.Date(2027, 1, 2, 13, 47, 0, 0, time.UTC)
	sinQR := soCompra()
	sinQR.Numeros, sinQR.Enlace = []int{145, 146, 147, 148, 149}, ""
	cinco := soCompra()
	cinco.Numeros = []int{10000, 10001, 10002}
	largo := soCompra()
	largo.Sorteo = "Gran canasta navideña de fin de año"
	canal := soCompra() // propuesta 0197: el enlace de un canal dice «canal»
	canal.Enlace = "https://whatsapp.com/channel/Ab12Cd34Ef56"

	for _, c := range []struct {
		nombre   string
		datos    dominio.DatosCuponSorteo
		columnas int
	}{
		{"compra_42", soCompra(), 42},
		{"compra_48", soCompra(), 48},
		{"gratis_42", gratis, 42},
		{"reimpresion_42", reimpresion, 42},
		{"sin_qr_42", sinQR, 42},
		{"cinco_cifras_42", cinco, 42},
		{"nombre_largo_42", largo, 42},
		{"canal_42", canal, 42},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			got, err := dominio.ImpresoCuponSorteo(c.datos, c.columnas)
			if err != nil {
				t.Fatalf("ImpresoCuponSorteo: %v", err)
			}
			if !bytes.HasPrefix(got, prefijoTicket) || !bytes.HasSuffix(got, cmdCorte) {
				t.Errorf("no empieza con ESC @ ESC t 19 o no termina con el corte")
			}
			if bytes.Count(got, []byte{0x1D, 0x56}) != 1 || bytes.Contains(got, prefijoPulso) {
				t.Errorf("tiene que llevar un solo corte y ningún pulso de cajón")
			}
			quiero, err := os.ReadFile(filepath.Join(dirEscpos, "cupon_sorteo_"+c.nombre+".txt"))
			if err != nil {
				t.Fatal(err)
			}
			if v := volcar(got); v != string(quiero) {
				t.Errorf("volcado distinto:\n%s", diferenciaVolcados(v, string(quiero)))
			}
		})
	}
}
