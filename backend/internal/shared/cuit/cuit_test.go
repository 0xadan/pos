// CUIT con dígito verificador (RF-66: proveedores con CUIT opcional;
// criterio 19 de 01-analisis.md; resolución 6 de 02-plan.md: se aceptan
// guiones y se guarda sin ellos). Lo reutiliza PC-3 (CUIT_RUBRO).
// T-PC1-05 (b).
package cuit_test

import (
	"errors"
	"fmt"
	"testing"

	"pos/backend/internal/shared/cuit"
)

// Dígito verificador: pesos 5,4,3,2,7,6,5,4,3,2; 11 − (suma mod 11);
// 11 → 0; 10 → ningún dígito es válido.
func TestNormalizar_Validos_RF66(t *testing.T) {
	casos := []struct{ entrada, quiero string }{
		{"20123456786", "20123456786"},
		{"20-12345678-6", "20123456786"}, // resolución 6
		{"33-69345023-9", "33693450239"}, // CUIT de ARCA
		{"30500010912", "30500010912"},   // persona jurídica
		{"27-00000000-6", "27000000006"}, // prefijo 27
		{"20-00000006-0", "20000000060"}, // 11 − 0 = 11 → dígito 0
		{"30-71234567-1", "30712345671"}, // 'Distribuidora Sur' en las pruebas del servicio
		{"23-12345678-5", "23123456785"}, // prefijo 23
		// Decisión del orquestador (parte b): solo dígito verificador, sin validar prefijos.
		{"99-12345678-1", "99123456781"},
		{"11-12345678-7", "11123456787"},
		{"00-12345678-5", "00123456785"},
	}
	for _, c := range casos {
		t.Run(c.entrada, func(t *testing.T) {
			got, err := cuit.Normalizar(c.entrada)
			if err != nil {
				t.Fatalf("Normalizar(%q) = %v; quiero %q", c.entrada, err, c.quiero)
			}
			if got != c.quiero {
				t.Errorf("Normalizar(%q) = %q; quiero %q", c.entrada, got, c.quiero)
			}
		})
	}
}

func TestNormalizar_Invalidos_RF66(t *testing.T) {
	casos := []string{
		"",
		"20123456787",   // dígito verificador mal
		"20-12345678-7", // ídem con guiones
		"33693450238",   // ídem
		"2012345678",    // 10 dígitos
		"201234567860",  // 12 dígitos
		"20.12345678.6", // puntos: solo se aceptan guiones (resolución 6)
		"20/12345678/6", // barras
		"2O123456786",   // letra O en vez de cero
		"２0123456786",   // dígito de ancho completo
		"-----------",   // solo guiones
	}
	// 11 − (suma mod 11) = 10: ningún dígito final sirve.
	for d := 0; d <= 9; d++ {
		casos = append(casos, fmt.Sprintf("200000000%d%d", 1, d))
	}
	for _, c := range casos {
		t.Run(c, func(t *testing.T) {
			got, err := cuit.Normalizar(c)
			if err == nil {
				t.Fatalf("Normalizar(%q) = %q; quiero error", c, got)
			}
			if !errors.Is(err, cuit.ErrInvalido) {
				t.Errorf("Normalizar(%q) = %v; quiero cuit.ErrInvalido", c, err)
			}
		})
	}
}

// Revisión b (fiscal): los guiones se aceptan en cualquier posición y
// cantidad, y se sacan. Solo cuentan los 11 dígitos y el verificador.
func TestNormalizar_GuionesEnCualquierPosicion_RF66(t *testing.T) {
	for _, c := range []string{
		"2-0123456786",
		"201234567-86",
		"-20123456786",
		"20123456786-",
		"-20-12345678-6-",
		"2-0-1-2-3-4-5-6-7-8-6",
		"20--12345678--6",
	} {
		t.Run(c, func(t *testing.T) {
			got, err := cuit.Normalizar(c)
			if err != nil || got != "20123456786" {
				t.Errorf("Normalizar(%q) = %q, %v; quiero 20123456786", c, got, err)
			}
		})
	}
}

// Revisión b (fiscal): Normalizar no recorta espacios; quien llama recorta
// (el dominio del catálogo lo hace antes de llamarla).
func TestNormalizar_NoRecortaEspacios_RF66(t *testing.T) {
	for _, c := range []string{" 20123456786", "20123456786 ", "20 12345678 6", "\t20-12345678-6", "20-12345678-6\n"} {
		t.Run(c, func(t *testing.T) {
			if got, err := cuit.Normalizar(c); !errors.Is(err, cuit.ErrInvalido) {
				t.Errorf("Normalizar(%q) = %q, %v; quiero cuit.ErrInvalido", c, got, err)
			}
		})
	}
}
