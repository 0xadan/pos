# FIX-20261231-prueba-real — Lo que encontró el Dueño probando con la impresora real

| Campo | Valor |
| :--- | :--- |
| Fase actual | F7 — cierre |
| Próximo paso | Aprobación del Dueño a las propuestas 0189 y 0191; prueba en la Epson real |
| Commit base | 4595402e |

Plan aprobado por el Dueño el 2026-12-31 («Perfecto, apruebo los cambios»):

1. **Flechas.** En el cobro, `←` `→` también cambian de medio (`↑` `↓` siguen). En un campo con texto mueven el cursor y recién en la punta cambian de medio. Revisar todas las filas de botones de la PC.
2. **`P` reimprime** el último ticket en Escaneo, además de `Alt+P`.
3. **Un solo papel** cuando un único medio digital paga toda la venta: la Factura C con los productos, el CAE y el QR. Mixtos, separados como hoy. Sin CAE a tiempo, sale el ticket como hoy.
4. **Carteles y etiquetas con modelo de 80 mm** sin marco y ocupando los 72 mm imprimibles.
5. Las 3 pruebas que fallaron en GitHub (mermas, productos-grupos, salud).
6. **Baja de mercadería** (aprobado por el Dueño el 2026-12-31: «dale hace la baja de mercaderia»): no se puede confirmar mientras carga el producto recién leído; antes se podía dar de baja el anterior.

## Avance
- [x] 1 y 2: flechas y `P`.
- [x] 3: papel único (`hardware/dominio/factura_detalle.go`).
- [x] 4: carteles y etiquetas de fábrica sin marco (migración 0146). Falta verlos en la Epson real.
- [x] 5: las tres fallas eran de las pruebas.
- [x] 6: baja de mercadería; la prueba e2e falla sin el arreglo y pasa con él.
- [x] 7: «REIMPRESIÓN» recién desde el segundo pedido del ticket, igual que en el celular.

## Decisiones del Dueño (2026-12-31)
- «Hace lo que vos recomiendes directamente toma vos las decisiones»: primer ticket sin marca; delega las decisiones que falten de esta tanda (FIX y T-NUE-156). El push lo corre el Dueño.
- Aprobó la lámina «Clave y modelos» (T-NUE-156), con los datos nuevos en «Qué sale de tu PC».

## Verificación (2026-12-31)
- `make lint`, `make test` (138 paquetes de Go, 8.562 de Vitest) y `make test-e2e` (1.204 en 4 partes): en verde.
- Revisión de caja: una lectura del lector cambiaba las cuotas y cambiar de medio borraba lo cargado; corregidos con prueba.
- Límite conocido (ADR 0013): un código que empieza con `P` leído en Escaneo reimprime el último ticket.
