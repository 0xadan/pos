// RF-18, RF-19, RF-54 (T-PC6-22, ADR 0086, migración 0069): valores por defecto y controles.
package migrations_test

import "testing"

func TestRubroCajaYStockMinimo(t *testing.T) {
	b := abrir(t)
	prod, _ := productoNormalDePrueba(t, b)
	var boton, sinColor, sinMinimo int
	if err := b.Lector().QueryRowContext(t.Context(), `SELECT min(boton_en_caja), count(*) - count(color),
		(SELECT stock_minimo_milesimas IS NULL FROM producto WHERE id = ?) FROM rubro`, prod).Scan(&boton, &sinColor, &sinMinimo); err != nil {
		t.Fatal(err)
	}
	if boton != 1 || sinColor == 0 || sinMinimo != 1 {
		t.Errorf("por defecto: botón %d, sin color %d, sin mínimo %d", boton, sinColor, sinMinimo)
	}
	debeAndar(t, b, "UPDATE rubro SET color = '#4A6FA5', boton_en_caja = 0")
	debeAndar(t, b, "UPDATE producto SET stock_minimo_milesimas = 0 WHERE id = ?", prod)
	for _, mal := range []string{
		"UPDATE rubro SET color = 'azul'", "UPDATE rubro SET boton_en_caja = 2",
		"UPDATE producto SET stock_minimo_milesimas = -1", "UPDATE producto SET stock_minimo_milesimas = 1000000001",
	} {
		if _, err := b.Escritor().ExecContext(t.Context(), mal); err == nil {
			t.Errorf("se aceptó %q", mal)
		}
	}
}
