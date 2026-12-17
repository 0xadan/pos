# T-DIS-07 — Cierre

La caja pasa al estilo «Almacén» (ADR 0076, `docs/diseno/GUIA-ALMACEN.md`). Cinco tandas y dos rondas de correcciones, cada una comparada lado a lado contra los dibujos de `../pos-rediseno/almacen/`:
- tokens nuevos (`marca`, 7 rubros con su tinte, radios) y la letra Inter incluida (`@fontsource-variable/inter` 5.3.2, solo el woff2 latin, 48.368 B);
- productos a la izquierda en 3 columnas con filtros por rubro, ticket a la derecha con − cantidad +, cantidad siempre visible, último ítem más grande sin amarillo, Total en tarjeta y Cobrar como botón propio;
- cabecera `marca`, «N sin facturar», botón «Pagos que no pasaron por la caja» al pie que se ilumina 15 s;
- cobro, modales de la caja y botones principales de gestión con los colores y la letra nuevos.

Sin cambio de comportamiento ni de Go. Build gzip: JS 252.409 B, CSS 13.953 B (dentro de los topes).

Decisiones del Dueño y diferencias deliberadas: `ESTADO.md`. Capturas finales: `../pos-rediseno/t-dis-07/t6/`.

Al tildar la tarea se destraban en la cola las 29 pantallas de PC-4 a PC-6 («espera T-DIS-07») y se suelta la zona `pantalla-caja`.

Mensaje de commit: `T-DIS-07: cierre de la caja en estilo Almacén`
