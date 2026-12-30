# Cierre — T-AND1-02 Productos, cobro, etiquetas y carteles desde el celular

Estado (2026-12-30): **cerrada salvo [Persona]**. Resultados en `05-verificacion.md`. Commits aprobados por el Dueño. El P4 sigue en T-NUE-154.

## Qué se hizo

Desde el celular vinculado se trabaja con productos, precios, etiquetas, carteles (Dueño), ventas y cobros, clientes y
avisos, en cinco tandas (plan aprobado el 2026-12-29):

1. **Base y Cierre Z destrabable:** migración 0134, lista cerrada de rutas del celular (`permisos.Celular`), no se
   cobra ni imprime ni abre el cajón desde un celular, PIN del Dueño contado aparte, y en la PC el Cierre Z dice qué
   celular tiene la venta abierta y deja cancelarla con motivo (y «Cancelar igual»).
2. **Productos, escáner y etiquetas:** cámara con `zxing-wasm` 3.1.9 (ADR 0145), ficha, alta con clave de pedido, cambio de
   precio con «precio visto» y clave, `ya_estaba` en las etiquetas, CSP propia de la entrada del celular.
3. **Carteles (solo Dueño):** lista, modelo e impresión, sin «Publicar».
4. **Vender:** estado de la venta tras un corte, cuentas con lista positiva, un solo medio por el total, espera y corte.
5. **Clientes, cobros recibidos, avisos, Faltantes e Inicio:** migración 0135 (`espera_transferencia_cc.dispositivo_id` y
   `pago_celular`), migración 0136 (índice del outbox), deuda con una sola clave por cliente, `pago_sin_anotar`.

Documentación de este cambio, en el mismo commit:
- ADR `docs/decisiones/0144-operar-desde-el-celular.md` y `0145-lector-de-codigos-zxing-wasm.md`, con su fila en el índice.
- Reglas: `dependencias.md` (zxing-wasm), `seguridad.md` (PIN del celular, lo que no va al celular, CSP), `cobros.md`
  (cobro desde celular, Cierre Z), `impresion.md` (cajón y celular).
- Propuesta `docs/propuestas/0174-cancelar-igual-y-cobros-del-celular.md`: aprobada por el Dueño el 2026-12-29 y aplicada (maestro v3.50).
- `docs/sistema/`: `frontend/celular.md` (reescrito), nuevo `flujos/venta-desde-celular.md`, `modulos/pos.md`,
  `modulos/contabilidad.md`, `modulos/catalogo-productos.md`, `modulos/shared-seguridad.md`, `flujos/cambio-de-precio.md`,
  `flujos/cierre-z.md`, `datos/cobros.md`, índice `README.md`.
- Skill: `escpos-tm-t20` (el cajón nunca desde un celular).
- `CHANGELOG.md`: entradas de T-AND1-02 en «Sin publicar», y se corrige la frase de T-AND1-01 que decía que las secciones
  estaban vacías.
- Láminas `04d-pantallas.html` y `04e-pantallas.html`: «Sin aprobar» pasa a «Aprobadas por el Dueño el 2026-12-29»; nada más.
- `docs/PLAN_IMPLEMENTACION.md`: T-AND1-02 queda sin tildar, anotada como «cerrada salvo [Persona]».

## Desvíos del plan

- **Desde el celular no se usa `EsCelular(dispositivoID)`.** Se usan `desdeCelular(ctx)` (tipo `PWA` de la sesión) para el
  cajón y el cobro, y `CelularDeVenta(ventaID)` para el visor y la cancelación (`cancelar_celular.go`, `cobro.go`).
- **Migraciones:** el plan tenía solo la 0134. Se sumaron la 0135 (`dispositivo_id` en la espera y `pago_celular`) y la 0136
  (índice parcial del outbox, por la revisión de datos: la consulta de «ya se pidió el ticket» recorría todo el outbox).
- **Rutas nuevas, fuera del plan:** `POST /api/celular/productos/{id}/precio-subido` (los +5/+10/+15 % los calcula el servidor,
  por M1 de dinero), `GET /api/celular/pagos-cuenta/{clave_solicitud}` (la pide la lámina tras un corte),
  `POST /api/clientes/{id}/transferencia/{eid}/revisar` (A1, «Revisar ahora» daba 403) y `GET /api/caja/tickets-celular`
  (solo lectura, para el aviso del Cierre Z).
- **Rutas que el plan abría y no se abren:** foto del producto, `aptitud-cobro-cc`, `impresora/avisos`,
  `cobro-qr/manual`, `cobro-qr/entendido`, `reimprimir-ultimo`, `POST /api/clientes` (crear clientes), `no-es-venta`,
  `volver-a-revisar` y `facturar`, por la revisión de alcance y seguridad.
- **Rutas que el plan no abría y se abrieron por decisión del Dueño:** `POST /api/catalogo/precio-sugerido` y
  `GET /api/productos/{id}/ventas-resumen` (solo Dueño, «Sugerido $» y «Vendido en 7 días»), `GET /api/catalogo/ean/{codigo}`
  (nombre sugerido por código, Cajero y Dueño).
- **`Imprimir` se fija en falso** al crear el intento en efectivo, QR y transferencia; la primera impresión del ticket es
  `POST /api/celular/ventas/{id}/imprimir`.
- **Errores nuevos:** `clave_repetida`, `precio_cambio`, `precio_muy_bajo`, `sin_precio_fijo`, `cobro_en_curso`,
  `venta_ya_cobrada`, `venta_no_encontrada`, `mp_no_contesta`, `un_solo_medio`, `tarjeta_en_la_caja`, `pago_sin_anotar`,
  `ticket_modificado` y `ticket_en_curso` con el celular. El PIN malo del Dueño desde un celular trae `intentos_restantes`.
- **«Cancelar igual»** va más allá del plan: también cancela si el pago informado no coincide (decisión del Dueño), con
  `PAGO_QR_NO_COINCIDE` y el aviso «El pago que informó Mercado Pago ya está en otra venta. Revisalo.».
- **Cajero y precios:** por la decisión del Dueño (P3), el Cajero cambia precios desde el celular. Por debajo del costo no se
  guarda (`PRECIO_BAJO_RECHAZADO`), distinto de la recomendación del análisis (que pedía solo avisar).
- **Tarjeta:** el plan dejaba la tarjeta fuera del celular; el servidor la rechaza con `tarjeta_en_la_caja` en ventas y deudas.

## Diferencias con las láminas (detalle en `03-implementacion.md` y `04-revision.md`)

Coinciden en estructura, textos y colores, en claro, oscuro y 360×800. Quedan distinto:
- «Proveedor» muestra solo el nombre (sin «bulto de 10»), porque el backend no lo da.
- Un importe puesto por botón se ve «30.000» sin «,00» (así lo muestra la PC); al tocar el campo se quitan los puntos.
- Los avisos no muestran fecha ni hora: la ruta no las manda.
- «Cuenta que cobra» aparece en la deuda por transferencia y QR; no se cobra más de lo que debe.
- **C3, resuelto:** el Dueño aprobó «Si el pago entra después, la caja te avisa.»; cambiado en la pantalla, su prueba y la lámina.

## P4, tarea propuesta aparte (no entra en esta)

Una transferencia cargada a mano puede confirmar otra venta del mismo monto y cuenta: la prueba temporal de la revisión de
pagos mostró dos ventas confirmadas, dos pagos y un solo `id_externo`. **Ya pasaba en la PC**; el celular no lo agrava. En
cuentas con «ver cobros» el poller lo cierra al traer la transferencia (por lectura). **Las facturas dobles no se probaron.**
Propuesta: una tarea aparte, que el Dueño decida el orden. No se toca acá.

## Pendiente de la verificación y de la documentación

- `make lint`: en verde (2 min 46 s, 2026-12-29), con el control de documentación al día.
- Las listas de `docs/sistema/generado/` y los adaptadores de agentes quedaron regenerados.
- `frontend/src/celular/lib/foto.ts` y su prueba se borraron (A3, sin uso).

## Encontrado al verificar, para commit aparte
La caja no siempre reabría la ventana de espera del QR de una deuda al recargar (error de T-NUE-124). Corregido en
`frontend/src/stores/cobrosCuenta.svelte.ts`, con su prueba.

## Pasos [Persona]

1. Probar en un celular real: escanear un EAN y un UPC con la cámara; instalar la app; que la sesión se mantenga; y uso con
   la PC apagada o sin internet.
2. Cortar la señal al cobrar en efectivo, QR y transferencia, y comprobar que la app consulta antes de reintentar y que no
   cobra dos veces.
3. Un QR que llega tarde, con «Cancelar igual», y ver el aviso en la caja.
4. Imprimir una etiqueta desde el celular con un modelo predeterminado propio (los e2e no lo cubren).
5. Confirmar la primera impresión real de la etiqueta en la TM-T20II.

## Decisiones que esperan al Dueño

- **P4:** si se abre la tarea aparte.

## Mensaje de commit propuesto

```
T-AND1-02: productos, cobro, etiquetas y carteles desde el celular

Desde el celular vinculado: escanear, cambiar precio (el Cajero también, sin bajar del costo), cargar productos,
imprimir etiquetas, carteles (solo Dueño), vender y cobrar con un solo medio, clientes, cobros recibidos, avisos,
Faltantes e Inicio. Sin cajón ni visor desde un celular. Si se corta la señal, consulta antes de reintentar. La PC
cancela una venta de un celular con motivo y «Cancelar igual». Migraciones 0134 a 0136, ADR 0144 y 0145, propuesta 0174.

Co-Authored-By: Claude Opus 5.6 <noreply@anthropic.com>
Claude-Session: https://claude.ai/code/session_01Rxqm1mpkhA1mbWR3AJ6AYx
```
