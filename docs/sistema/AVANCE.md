# Avance de la documentación del sistema

**Próximo paso:** mostrarle al Dueño los dos cambios que esperan su aprobación: el control de la documentación en
`make lint` y la definición de terminado en `.agents/`. No queda otra tanda.

Cubre qué está documentado y qué falta. Leelo para seguir el trabajo, no para entender el sistema
(eso es `README.md`). El pedido completo está en `docs/auditoria/PROMPT_DOCUMENTACION.md`, Prompt 1.
El código que se describe es el de la rama `agentes/auditar`, desde el commit `9eade3a6`.

## Tandas

| # | Qué | Estado |
| :-- | :--- | :--- |
| 1 | `CLAUDE.md` corto, `.claude/rules/`, `README.md`, este archivo, `HALLAZGOS.md` | hecha |
| 2 | Script con `generado/` (rutas, tablas y columnas, eventos, variables, configuración) y su modo de control; `arquitectura.md` (índice) y `arquitectura/<tema>.md` | hecha |
| 3 | `datos.md` (índice) y `datos/<tema>.md` | hecha |
| 4 | `modulos/pos*.md`; flujos venta en efectivo, cobro mixto, devolución | hecha |
| 5 | `modulos/pagos*.md`; flujos QR, Point, transferencia, tarjeta a mano | hecha |
| 6 | `modulos/contabilidad*.md`; flujos fiado y cobro de cuenta, Cierre Z | hecha |
| 7 | `modulos/fiscal*.md`; flujos factura, nota de crédito, cobros recibidos | hecha |
| 8 | `modulos/catalogo*.md`; flujo cambio de precio con grupos | hecha |
| 9 | `modulos/compras_ia*.md`, `ofertas*.md`, `hardware.md`; flujos compra con boleta, ofertas, etiquetas y carteles | hecha |
| 10 | `modulos/shared*.md`, `backups.md`; flujos permisos y PIN, backup y restauración, actualización | hecha |
| 11 | `frontend.md` (índice) y `frontend/<zona>.md` | hecha |
| 12 | `recetas.md` (índice) y `recetas/<cambio>.md` | hecha |
| 13 | Prueba de los 10 cambios, en dos rondas, y documentación corregida | hecha |
| 13 | Control en `make lint` y definición de terminado en `.agents/`, sin aplicar | espera al Dueño |

### La prueba de los 10 cambios

Agentes sin contexto resolvieron 10 cambios por ronda leyendo solo `docs/sistema/`, y cada respuesta se comparó con el
código. La meta era leer menos de 600 líneas por cambio.

| Ronda | Bajo 600 líneas | Habrían funcionado | A medias | No |
| :-- | :-- | :-- | :-- | :-- |
| Primera | 6 de 10 | 4 | 5 | 1 |
| Segunda, con otros 10 cambios | 8 de 10 | 3 | 7 | 0 |

Después de cada ronda se agregó lo que faltaba. No hubo una tercera, así que lo corregido en la segunda no se probó con
lectores nuevos.

## Forma de trabajo

- El Dueño aprobó el plan el 2026-12-28 y pidió hacer todas las tandas seguidas, cada una con contexto limpio.
- Una tanda por vez: escribir, revisión de un agente que no escribió, corregir, actualizar este archivo y el
  `README.md` (sacar el «falta»), commit local. Sin `git push`.
- No se toca código del sistema ni el documento maestro. Lo raro va a `HALLAZGOS.md`.

## Sin confirmar

- Tanda 3. Los diagramas de `datos/` se revisaron leyendo la sintaxis, y los de seis archivos además con el
  analizador de Mermaid. Ninguno se vio dibujado.
- Tanda 4. Los diagramas de `flujos/` pasaron el analizador de Mermaid; no se vieron dibujados.
- Tanda 4. Todo sale de leer el código: no se corrió ninguna prueba ni la caja. Falta confirmar con Mercado Pago real que
  repetir un pedido de QR o Point con la misma clave no crea otra orden.
- Tanda 5. Todo sale de leer el código: nada se probó con Mercado Pago real ni con una terminal. Los diagramas pasaron el
  analizador de Mermaid; no se vieron dibujados.
- Tanda 5. Que la búsqueda de pagos traiga la referencia o el número de orden de un QR o un Point pagado. De eso depende
  que Cobros recibidos no lo muestre como plata sin venta. El ADR 0139 también lo deja por comprobar con un pago real.
- Tanda 6. Todo sale de leer el código: no se corrió ninguna prueba, no se usó la caja ni se probó un cobro de cuenta con
  Mercado Pago real. Los diagramas pasaron el analizador de Mermaid; no se vieron dibujados.
- Tanda 7. Todo sale de leer el código: no se corrió ninguna prueba y nada se probó con ARCA, ni el real ni el de prueba.
  Los diagramas pasaron el analizador de Mermaid; no se vieron dibujados.
- Tanda 7. Que ARCA no entregue otro permiso (TA) mientras vale el anterior sale de los comentarios del código, no de
  haberlo probado. Las pruebas citadas existen, pero no se revisó una por una qué comprueban.
- Tanda 8. Todo sale de leer el código: no se corrió ninguna prueba, no se usó la pantalla, la impresora ni la balanza, y
  no se consultó ninguna fuente de códigos real. El diagrama pasó el analizador de Mermaid; no se vio dibujado.
- Tanda 9. Todo sale de leer el código: no se corrió ninguna prueba, no se usó la pantalla ni la impresora real, y no se
  consultó a Gemini. Los diagramas pasaron el analizador de Mermaid; no se vieron dibujados.
- Tanda 10. Todo sale de leer el código: no se corrió ninguna prueba ni ningún guion de instalación, actualización,
  recuperación o firma, y no se probó con Google Drive real. Los diagramas pasaron el analizador de Mermaid; no se vieron
  dibujados.
- Tanda 11. Todo sale de leer el código: no se corrió ninguna prueba ni se abrió la pantalla. Las láminas se ubicaron por su
  nombre y por el índice del lienzo; no se comparó el dibujo con la pantalla. Las pruebas citadas existen, pero no se
  revisó una por una qué comprueban.
- Tanda 11. No se encontró lámina de Lotes de tarjeta ni de «Fotos de internet» en Productos.
- Tanda 12. Se probaron en una copia el campo de producto, la ruta y el atajo enteros, y solo el primer paso de la
  migración, la llave, el evento, la pantalla y el redondeo. Medio de cobro, sistema externo, dato del cliente y eliminar
  salen de leer el código y sus commits. No se corrió Playwright ni se abrió la pantalla.
- Tanda 12. Sacar una llave o una acción de teclado con el sistema ya instalado: que el programa no arranca sale de leer
  la lectura estricta de los archivos. No hay un caso anterior.
- Tanda 13. Rehacer la tabla `pago` se probó en una copia del repositorio, con la migración y sus pruebas en Go. No se probó
  con `cuenta_cobro` ni con una base grande. El resto del recorrido de un medio de cobro nuevo sale de leer el código.
- Tanda 13. Nada de la pantalla se corrió: ni Vitest, ni Playwright, ni la caja abierta. Los tres hallazgos nuevos salen de
  leer el código.
- Tanda 13, segunda ronda. Todo sale de leer el código, salvo la prueba de Go que cierra un QR sin confirmar, que se corrió.
  No se provocó ese caso con la caja abierta. No se buscó en todo el repositorio una prueba que cuide que el Cajero
  no vea costos en la planilla de Ventas; las del informe fijan las columnas, sin mirar quién la pide.
