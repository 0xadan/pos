# Cierre — T-PC1-02 Dinero y cantidades

> **Nota (propuesta 0002, 2026-11-29):** RF-40 fue reemplazado. El redondeo de efectivo que describe este registro ya no aplica: el redondeo es del precio de venta calculado, hacia arriba (`RedondearPrecio`), y los cobros no se redondean. La versión vigente está en `03-implementacion.md`, sección «Corrección 0002». La propuesta 0001 quedó reemplazada por la 0002 en lo que toca a RF-40 y a la clave de 10.5; de la 0001 queda vigente el punto de RN-08 (partes truncadas).

## Qué se hizo
- Paquete `backend/internal/shared/dinero/`: tipos `Centavos`, `Milesimas` y `PuntosBasicos` (`int64`), `MultiplicarDividir` (128 bits, una sola división, mitad lejos de cero), `ImporteLinea`, `GramosPorImporte` (pesables por gramos y por importe, RN-06), `AplicarPorcentaje`, `Prorratear` (RN-08, partes truncadas y resto al de mayor importe) y `RedondearPrecio` (RF-40 corregido por la propuesta 0002: redondeo hacia arriba del precio de venta calculado; los cobros no se redondean). `RedondearPrecio` reemplaza a `RedondearEfectivo`, que se borró.
- Clave `redondeo_precio_multiplo_centavos` (campo `RedondeoPrecioMultiploCentavos`) en `config/features.json` y `backend/internal/shared/flags/flags.go`, en centavos (5000 = $50; 0 = sin redondeo).
- Formato `FormatearImpreso` (`$3.000,00`) y `FormatearPantalla` (`$3.000`, `$1.250,50`, `-$30`), con vectores en `testdata/dinero/formato.json`.
- Pruebas de tabla, propiedades y fuzz con semillas; prueba con `go/ast` que impide `float` en el paquete.
- ADR `docs/decisiones/0004-dinero-y-redondeos.md` (con la corrección 0002 al final) y su fila en el índice.
- Propuestas `docs/propuestas/0001-redondeo-efectivo-prorrateo.md` (reemplazada por la 0002 en RF-40 y 10.5) y `docs/propuestas/0002-redondeo-de-precios.md` (aprobada y aplicada al documento maestro en f7fb6f2).
- Entrada en `CHANGELOG.md`.

## Qué quedó fuera
- Panel de pesables (T-PC1-12) y su prueba real de la línea de CP-40.
- Uso de `RedondearPrecio` en el aumento masivo por % (T-PC1-20) y en el alta por costo + margen (el plan todavía no asigna esa alta a una tarea).
- Teclas `E` y `D` (T-PC1-19).
- Informes por producto y rubro (T-PC5-06).
- Formato en TypeScript y formato de cantidades.
- Texto de importes para Mercado Pago y ARCA.
- Cambios de SQL.

## Entrada de CHANGELOG
```markdown
- T-PC1-02: el sistema ya calcula los importes con centavos exactos, sin errores de redondeo. Quedan listas las reglas de cálculo que después vas a ver en pantalla: pesables por kilo o por importe (si pedís $1.000 de jamón a $12.000 el kilo, son 83 g) y reparto de un recargo o descuento total entre los productos para los informes (el sobrante de centavos va al producto más caro). Cuando el sistema calcula el precio de un producto (costo más margen, o un aumento masivo por porcentaje), lo redondea hacia arriba al múltiplo que configures: un cálculo de $1.130 queda en $1.150 y uno de $1.180 queda en $1.200. Un precio que escribas a mano no se toca, y un aumento en pesos tampoco se redondea. En la caja no se redondea ningún cobro: ni en efectivo ni con otros medios de pago. Los importes se muestran como $3.000 en pantalla y $3.000,00 en el ticket. Todavía no hay pantalla de venta: esto se verifica con las pruebas.
```

## Mensaje de commit propuesto
```text
T-PC1-02: redondeo de precios hacia arriba

Importes en centavos int64, redondeo solo en shared/dinero, prorrateo
con partes truncadas (RN-08) y redondeo de precios calculados hacia
arriba al múltiplo (RF-40, propuesta 0002). Los cobros no se redondean.
Decisiones en docs/decisiones/0004.

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
```

## Pasos [Persona]
- (ninguno)

Pendiente para el Dueño, sin paso manual de prueba: confirmar el valor de `redondeo_precio_multiplo_centavos` en `/var/lib/pos/config/` (la configuración por defecto del repositorio es `0`, o sea sin redondeo; la propuesta 0002 habla de múltiplo de $50 "hoy"). La propuesta 0001 no tiene nada pendiente: quedó reemplazada por la 0002.

## Aprobación
- Dueño aprobó: sí (2026-11-29) · Commit: el que lleva este registro (`T-PC1-02: …`)
- Corrección 0002: aprobada por el Dueño (2026-11-29) · Commit: `T-PC1-02: redondeo de precios hacia arriba`
