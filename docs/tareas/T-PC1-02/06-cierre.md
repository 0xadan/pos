# Cierre — T-PC1-02 Dinero y cantidades

## Qué se hizo
- Paquete `backend/internal/shared/dinero/`: tipos `Centavos`, `Milesimas` y `PuntosBasicos` (`int64`), `MultiplicarDividir` (128 bits, una sola división, mitad lejos de cero), `ImporteLinea`, `GramosPorImporte` (pesables por gramos y por importe, RN-06), `AplicarPorcentaje`, `Prorratear` (RN-08, partes truncadas y resto al de mayor importe) y `RedondearEfectivo` (RF-40, hacia abajo, sin redondear si el importe es menor que el múltiplo).
- Formato `FormatearImpreso` (`$3.000,00`) y `FormatearPantalla` (`$3.000`, `$1.250,50`, `-$30`), con vectores en `testdata/dinero/formato.json`.
- Pruebas de tabla, propiedades y fuzz con semillas; prueba con `go/ast` que impide `float` en el paquete.
- Comentario de unidad en `backend/internal/shared/flags/flags.go` (centavos: 5000 = $50).
- ADR `docs/decisiones/0004-dinero-y-redondeos.md` y su fila en el índice.
- Propuesta `docs/propuestas/0001-redondeo-efectivo-prorrateo.md` sobre RF-40 (importe menor que el múltiplo), la unidad de la clave en 10.5 y RN-08 (truncado de partes). El documento maestro no se editó.
- Entrada en `CHANGELOG.md`.

## Qué quedó fuera
- Panel de pesables (T-PC1-12) y su prueba real de la línea de CP-40.
- Línea de redondeo y cobro (T-PC1-16).
- Teclas `E` y `D` (T-PC1-19).
- Informes por producto y rubro (T-PC5-06).
- Formato en TypeScript y formato de cantidades.
- Texto de importes para Mercado Pago y ARCA.
- Cambios de SQL.
- Cambio de nombre de la clave `redondeo_efectivo_multiplo` (queda como alternativa en la propuesta 0001).

## Entrada de CHANGELOG
```markdown
- T-PC1-02: el sistema ya calcula los importes con centavos exactos, sin errores de redondeo. Quedan listas las reglas de cálculo que después vas a ver en pantalla: pesables por kilo o por importe (si pedís $1.000 de jamón a $12.000 el kilo, son 83 g), reparto de un recargo o descuento total entre los productos para los informes (el sobrante de centavos va al producto más caro) y redondeo del efectivo hacia abajo: con múltiplo de $50, una venta de $4.980 pasa a $4.950. Si la venta en efectivo es menor que el múltiplo (por ejemplo $30), no se redondea. Los importes se muestran como $3.000 en pantalla y $3.000,00 en el ticket. Todavía no hay pantalla de venta: esto se verifica con las pruebas.
```

## Mensaje de commit propuesto
```text
T-PC1-02: agrega dinero, cantidades y redondeos

Importes en centavos int64, redondeo solo en shared/dinero, prorrateo
con partes truncadas (RN-08), redondeo de efectivo hacia abajo (RF-40)
y formato impreso/pantalla. Decisiones en docs/decisiones/0004.

Co-Authored-By: Claude Sonnet 5.5 <noreply@anthropic.com>
```

## Pasos [Persona]
- (ninguno)

Pendiente para el Dueño, sin paso manual: decidir sobre `docs/propuestas/0001-redondeo-efectivo-prorrateo.md` (no bloquea el commit de esta tarea).

## Aprobación
- Dueño aprobó: sí (2026-11-29) · Commit: el que lleva este registro (`T-PC1-02: …`)
