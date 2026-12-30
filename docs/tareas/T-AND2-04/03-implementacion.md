# Implementación — T-AND2-04 Vender sin sistema

## Hecho: backend (tandas 1 a 3)
- Migración 0138, dominio y servicio de `pos`: revisar, pasar, avisar pendientes y aviso del Cierre.
- `pagos`: espera, unión y duda `venta_sin_sistema`. `transferencias-a-elegir` trae `sin_sistema`.
- `contabilidad` y papel del cierre: renglón `sin_sistema` del resumen (`null` si no hubo).
- Fiado con la fecha de la venta. Textos del motivo y de la auditoría en el frontend.
- ADR 0149, propuesta 0178 (maestro v3.54), reglas y `docs/sistema/`.

Pruebas: `backend/cmd/server/contingencia_test.go`, `contingencia_cobros_test.go`, `contingencia_cierre_test.go`,
`pos/dominio/contingencia_test.go`, `hardware/dominio/cierre_test.go` y `frontend/src/lib/cobroVentaSinSistema.test.ts`.

## Falta, en orden
1. **Láminas: hechas y aprobadas** (04h y `propuestas-2026-12-30-sin-sistema`).
2. **Tanda 4, celular: lógica hecha, faltan las pantallas** (diseño abajo). Hecho: `lib/ofertas/`, `lib/ventaSinSistema.ts`,
   `lib/ventasIDB.ts` (base `pos-ventas`, que la baja no borra: CP-122), `stores/sinSistema.svelte.ts` enlazado en
   `celular.svelte.ts`, y la copia con vendedores y `comoVende`. `Escaner`, `HojaPeso`, `BuscarVender` y `HojaRenglon` ya aceptan
   cualquier `TicketCelular`, que cumplen la venta en línea y la sin sistema. `HojaPeso` ya tiene «Por peso / Por importe», sin
   prueba todavía. `celular.sinSistema` está expuesto pero ninguna vista lo usa.
3. **Tanda 4, PC.** `components/cierre/ResumenCierre.svelte`: bloque «Ventas sin sistema» con total por medio, «N ventas, ya sumadas
   arriba» y «Efectivo que ya se contó en el cierre anterior» (campo `sin_sistema`). «Para revisar antes de cerrar», desde
   `GET /api/caja/ventas-en-celulares`: «"Celular de Marta" tiene 3 ventas sin pasar por $21.300,00. Pasalas desde ese celular. Si
   cerrás antes, entran en el turno que sigue.» y «"Celular de Lucas" no se conectó desde que volvió el sistema. Puede tener ventas
   guardadas.» `components/pendientes/ElegirTransferencia.svelte`: textos de la venta sin sistema, con y sin cobros.
4. **Tanda 5.** `frontend/e2e/celular-sin-sistema.spec.ts`: HU-24, CP-109, CP-112, CP-120, CP-121 y CP-122.
5. **F4.** Revisores sobre todo el diff desde el commit base; el backend todavía no lo miró ninguno.
6. **F5 a F7.** `make test`, `make lint`, `make test-e2e`; CHANGELOG; `PARA-EL-DUENO.md` (QR suelto con un pago chico, Point sin
   vincular, celular real); plan y cierre.

## Pantallas del celular: diseño decidido
Textos y marcado exactos en `docs/diseno/android/04h-pantallas.html`, líneas 125 a 312; el CSS nuevo está en sus reglas «Nuevas».

- **Rutas:** `#/sin-sistema` (ticket y «Venta guardada»), `/quien`, `/buscar`, `/escanear`, `/cobrar`, `/guardadas`,
  `/guardadas/<clave>`; y `#/mas/pasar`, que pide operador y conexión.
- **`AppCelular.svelte`:** se ve si la pantalla no es vincular, dado de baja, cargando ni instalar, el rol no es Encargado y hay
  (sin red, operador, ticket en curso o venta recién hecha). Vender necesita `copia.hay`. Hay que sacarla del efecto que borra el hash.
- **Paso entre las dos ventas:** `#/mas/vender` sin red, sin ticket en línea ni cobro pendiente y con copia pasa a `#/sin-sistema`;
  también si hay un ticket sin sistema en curso. Con un ticket en línea a medias y sin red, botón «Vender sin sistema». Un cobro en
  duda por un corte **no** ofrece vender sin sistema. Con conexión, ticket vacío y operador, `#/sin-sistema` pasa a `#/mas/vender`.
- **Si vuelve la conexión con un ticket a medias:** «Volvió la conexión / Terminá esta venta: se guarda en el celular y después la
  pasás a la caja.» La franja lleva `precios`.
- **Piezas comunes:** `Escaner` recibe `venta={sinSistema}` y `ticketEn="#/sin-sistema"`; `BuscarVender`, `volver` y `precios`, sin
  `nuevo`. `detalleDe` y `cuantosProductos` están en `lib/ticketCelular.ts`.
- **Entradas y avisos:** «Vender» en Productos (consultando, sin nadie adentro); botón grande en la vista simple solo sin red;
  «Pasar N ventas a la caja»; aviso «Tenés N ventas para pasar a la caja / $X» en Inicio y Más; renglón «Ventas guardadas» en Más;
  en `NoVinculado`, «Hay N ventas guardadas sin pasar / Siguen en este celular. Se pasan cuando lo vincules de nuevo.»
- **Cancelar:** solo confirmar, sin motivo.
- **Pasar:** `revisar()`, elegir cobros, `pasar(pin)` y `terminar()`. Sellos: «Coincide con un cobro · HH:MM» (`cobroSeguro`), «Hay N
  cobros posibles», «No aparece el cobro» (solo con `espera_cobro`), «El precio hoy es otro», «Pasa el límite · $X», «Ya está en la
  caja», «No se puede pasar». Además «N cargada por error · No se pasa», `HojaPin`, «Se cortó mientras pasaban», «La caja está
  cerrada» y «Listo», con «Vinculá de nuevo el Point» si hubo tarjeta.
- **Pruebas:** rutas y accesos, `textoCopia` con `precios`, y `elegirVendedor` en `celular.svelte.test.ts` (CP-120: se borran los
  costos).

## Para mirar en F4
- `superaLimite` tomaba el límite de fiado 0 como tope; ahora es «sin límite» (`TestSinSistema_FiadoSinLimite`). Confirmarlo con la caja.
- La marca `mandada` se guarda antes de mandar el lote: mientras no se sepa si entró, la venta no se puede marcar por error.
- Una venta sin unir frena por 7 días los cobros del mismo monto de cualquier cuenta, también después de elegir «Ninguna de estas».
- La factura de un pago que espera se vuelve a mirar una vez por minuto (`EsperaTransferencia`).
- `pos` lee `caja_turno` y `dispositivo` por SQL directo; está anotado en `cruces_tablas_test.go`.

## Pruebas al cortar en la lógica de la tanda 4 (2026-12-30)
- En verde: Vitest de `src/celular` (455), `svelte-check`, eslint de `src/celular`, Go de `internal/pos` y `cmd/server` con
  `SinSistema_|CajaCelular`, y las e2e `celular-vender`, `celular-copia`, `celular-encargado` y `celular-productos`. No se corrieron las
  suites completas, y ningún revisor miró el diff.

## Suites al cerrar la fase (2026-12-30)
- `make test-go`, `make test-frontend` y `make lint`: en verde. No se corrieron `make test` entero ni las e2e.
- `TestCrearBackupCLI_DejaLaFraseCargada` falló una vez y pasó en 12 repeticiones y en la suite siguiente. Busca el PIN «7391» dentro de
  la auditoría, que guarda el nombre del archivo de la copia: lo más probable es que ese número haya caído en el nombre. No es de
  esta tarea y no se tocó.
