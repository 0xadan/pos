# Estado — los 99 puntos de la revisión visual completa

Fase actual: cerrada · rama `agentes/auditar` · motor claude.
Origen y numeración: `docs/auditoria/2026-12-28-visual-completa.md`. Capturas: `../pos-rediseno/visual-completa-2026-12-28/index.html`.

## Qué eligió el Dueño (2026-12-28)
«corregi todo»: los 99 puntos, con la recomendación escrita en el informe. «Para dejar como está» no se toca. Las 7 dudas del informe no entran: esperan su respuesta.

## Reglas de esta tarea
- No se saca ningún aviso de plata, facturas, PIN ni seguridad. La ayuda H conserva todos los atajos.
- Mejoras chicas con las piezas de `components/base/`. Lo que cambie el diseño de caja, cobro, ofertas o cierre se le muestra antes de cerrarlo.
- Por tanda: prueba que falla, arreglo, `make test-frontend` (y Go si toca el backend). Suites completas al cierre.

## Tandas
| Tanda | Puntos | Estado |
| :--- | :--- | :--- |
| 1. Plata y cortes | 1 a 8 | hecha |
| 2. Reglas iguales para todas las secciones | 11 a 34 | hecha |
| 3. Caja y cobro: lo que sobra | 9, 35 a 50 | hecha |
| 4. El resto que sobra | 51 a 64 | hecha |
| 5. Lo que se entiende mal | 65 a 92 | hecha |
| 6. Textos | 93 a 99 | hecha |
| 7. Precio de venta en amarillo | 10 | hecha |
| 8. Cierre: documentación, CHANGELOG, suites, antes y después | — | hecha |

## Avance 2026-12-28
- Tanda 1 (1 a 8) programada; falta mirarla en pantalla. Corrección al punto 1: en la deuda, Esc no cancela la espera (ADR 0102, la búsqueda sigue y la caja avisa); el que cancela de una es el botón «Cancelar el cobro», y ahí va el aviso en dos pasos. Al salir, la caja dice «Seguimos buscando la transferencia de…».
- Hechos además: 18 (caja), 20, 21, 30 (retiro e ingreso), 35, 36, 51, 52, 68, 69, 70, 97 (cierre).
- Fiambrería sigue por 100 g en el panel (RF-63), escrito «los 100 g».
- Maestro v3.43: RN-15 dice «Primero abrí el turno.» (propuesta 0165, aprobada y aplicada).
- Caja: terminada (9, 37 a 45, 77 a 80, 93, 97 y sus reglas comunes), revisada la nota de crédito. `ventanaPin` de `e2e/ayudas.ts` cambió: al cierre va la suite e2e entera.
- Configuración y Clientes e informes: terminadas. Punto 96: no hace falta un aviso nuevo en la caja (sin conexión ya lo dice la caja; apagado es una elección del Dueño). Los nombres de teclas cambiaron también en el servidor; maestro v3.44, propuesta 0166.
- Cobro: terminado y revisado (claves, reintentos y registro sin cambios). Mercadería: terminada. CHANGELOG escrito. Falta: e2e entera, `make test`, `make lint`, capturas de antes y después, y mostrárselo al Dueño.
- El resto se reparte en cinco secciones (caja, cobro, mercadería, clientes e informes, configuración) con `CONVENCIONES.md`.
- 2026-12-28, e2e: la primera corrida entera encontró cinco errores nuestros, ya corregidos: faltaba el aviso al anotar un pago tardío en la cuenta; «elegir la transferencia» había quedado solo en una pestaña de Facturas; el precio de los fiambres se salía del botón a 1366; «Con devolución parcial» no entraba en Ventas; y una fecha a medias buscaba igual con la anterior. Además, «Ver grupo» va a continuación del texto para que la ficha del Cajero entre a 1366. El resto eran textos viejos en las specs. Nueva: `e2e/cierre-incierto.spec.ts`.
- Sin hacer (contarle al Dueño): «Últimos 4» y recargo al cobrar una cuenta con tarjeta (no existen en el backend); el QR de la factura en cobros mixtos; «Subir un modelo» en el encabezado (punto 19).
- Verificación: `make test` y `make lint` en verde. e2e entera: 1091 pasan, 1 falla (`caracterizacion-dedupe-qr:188`, al recargar); repetida sola, 4 de 4 en verde: intermitente, sin causa encontrada. Después se retocó el pie del botón de fiambres y la tarjeta del efectivo de Hoy: Vitest y sus 68 e2e en verde.
- Antes y después: `../pos-rediseno/visual-completa-2026-12-28/antes-y-despues.html`. El Dueño lo miró el 2026-12-28: pidió los nueve cambios de abajo y con el resto está conforme. Sin commit.

## Segunda vuelta del Dueño (2026-12-28)
1. Alta rápida, ficha, alta, alta por código y grupo de precio: el amarillo sin borde adentro (`RecuadroPrecio`, `CampoConUnidad`); en la alta rápida, a todo el ancho.
2. Tickets en espera: sin el hueco de abajo. Las teclas que se ven con `Alt` pasaron al pie de la ventana.
3. Descuento o recargo: el amarillo a todo el ancho, con el importe del ajuste a la derecha.
4. Tarjeta a mano: sin últimos 4; marca, cuotas y recargo en un renglón (también al cobrar una cuenta). Lote y cupón siguen detrás de «Controlar lotes», apagado de fábrica: las capturas viejas los mostraban porque el servidor de pruebas lo prende. La opción se queda en Configuración (el Dueño delegó la decisión).
5. «Buscar fotos» fuera del encabezado; queda «Buscar las fotos en internet» al elegir «Sin foto».
6. Sin el aviso «Encontramos este código», tampoco en la caja. Propuesta 0167 (RF-12) aprobada por delegación y aplicada (maestro v3.45).

Verificación de la segunda vuelta: e2e entera, 1092 pasan y 1 falla por un texto viejo de la prueba (`productos-etiquetas:136`), corregida y repetida: 7 de 7. `make lint` en verde. Capturas rehechas (138). Página de los nueve cambios: `../pos-rediseno/visual-completa-2026-12-28/tus-9-cambios.html`. Sin commit.

## Las siete dudas (2026-12-28)
El Dueño: «hacé lo que vos recomiendes». Hechas la 1, 2, 3, 4 y 6; la 5 y la 7 quedan como están. Detalle en el ADR 0141 y la propuesta 0168 (maestro v3.46).
Verificación: `make test`, `make lint` y la e2e entera (1094 pasan, 0 fallas) en verde. Commits en `agentes/auditar`, sin push.
