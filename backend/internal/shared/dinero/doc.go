// Package dinero tiene los tipos de importes, cantidades y porcentajes del POS
// (RNF-12) y es el único lugar donde se redondea.
//
//   - Centavos: 1 = $0,01 (int64).
//   - Milesimas: 1 unidad = 1000; en pesables 1 g = 1.
//   - PuntosBasicos: 10000 = 100 %.
//
// El redondeo es al centavo, mitad lejos de cero, con una sola división y el
// producto intermedio a 128 bits. El precio de venta calculado se redondea
// al múltiplo configurado más cercano, con la mitad hacia arriba (RF-40); los
// cobros no se redondean. No se usa punto flotante.
package dinero
