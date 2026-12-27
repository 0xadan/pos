# Auditoría transversal: contrato entre frontend y backend — 2026-12-26

- Base: rama `frontend/desde-cero`, commit `ecad1889`, con los cambios sin commitear del árbol.
- Alcance: rutas HTTP (`backend/internal/*/adaptadores/http/`, `backend/internal/shared/*`, `backend/cmd/server`), mensajes del WebSocket `/ws`, y todo lo que llama la pantalla (`frontend/src/lib`, `stores`, `components`, `views`; sin los `*.test.ts`).
- Método: solo lectura. Cruce automático con scripts propios fuera del repo (lista de rutas, nombres de campos, códigos de error, parámetros de consulta, tipos de mensaje, estados) y lectura a mano de lo que el cruce marcó. No se corrió ninguna suite ni `make dev`. No se dejó ningún archivo en el repo salvo este.
- Skills leídos: `backend-go`, `frontend-svelte`, `maquinas-estados`.

## 1. Veredicto

El contrato está **sano**. No encontré ninguna ruta que la pantalla llame y no exista, ningún método cruzado, ningún mensaje de WebSocket sin oyente ni oyente sin emisor, ningún estado de las cuatro máquinas que la pantalla no conozca, y ninguna `clave_solicitud` exigida que la pantalla no mande. Ayuda mucho que el backend rechaza los campos desconocidos (`DisallowUnknownFields` en `backend/internal/shared/servidor/json.go:26`): un campo mal escrito en un pedido da 400 en la primera prueba, no pasa en silencio.

Lo que queda son un dato que la pantalla espera y el backend no manda (ya anotado como pendiente), rutas hechas sin pantalla, y tres fragilidades chicas.

| Gravedad | Cantidad |
| :-- | :-- |
| Crítico | 0 |
| Alto | 0 |
| Medio | 1 |
| Bajo | 5 |

### Tabla de cruce por módulo

Rutas del backend: 430 (método + patrón). «Sin pantalla» = ninguna llamada en `frontend/src`.

| Módulo (rutas.go) | Rutas | Llamadas que no existen | Método cruzado | Sin pantalla | Campos | Errores con datos extra |
| :-- | --: | --: | --: | --: | :-- | :-- |
| pos (caja, ticket, cobro, ventas, informes) | 68 | 0 | 0 | 1 (`POST /api/ventas/{id}/items/{item_id}/restaurar`) | bien | `cupon_repetido`: bien |
| contabilidad (turno, cierres, clientes, mermas, notas) | 57 | 0 | 0 | 1 (`GET /api/caja/turno/mas-usados`) | bien | `ticket_en_curso`, `esperado_cambio`: bien |
| pagos (cuentas, MP, cobros recibidos, comisiones) | 30 | 0 | 0 | 0 | API-01 (`factura_pedida`) | `pago_anotado` (`motivos`, `candidatos`): bien |
| fiscal (CUIT, comprobantes, contingencia, conciliación, tope) | 31 | 0 | 0 | 0 | bien | `conflicto_arca`, `facturas_atrasadas`: bien |
| catalogo (productos, compras, stock, etiquetas, grupos…) | 148 | 0 | 0 | 8 (ver API-02) | bien | — |
| ofertas (ofertas, carteles, combos, difundir) | 31 | 0 | 0 | 3 (`/api/ofertas/publicacion/disenos*`) | bien | — |
| compras_ia (asistente, boleta, listas, clave) | 18 | 0 | 0 | 0 | bien | `boleta_ya_cargada` (`compra_id`): bien |
| backups + restaurar (cmd/server) | 13 | 0 | 0 | 0 | bien | — |
| hardware (impresora) | 3 | 0 | 0 | 0 | bien | — |
| shared (sesión, operador, usuarios, permisos, configuración, auditoría, atajos, flags) | ~27 | 0 | 0 | 0 | bien | `pin_incorrecto` (`intentos_restantes`), 429 `pin_bloqueado`: bien |
| WebSocket `/ws` | 13 tipos | — | — | 0 sin oyente | bien | — |

`GET /salud`, `GET /{$}`, `GET /assets/` y `GET /ws` no son llamadas de la API y no cuentan.

## 2. Hallazgos

### API-01 — «Elegir el cobro» dice «Todavía sin factura» de un cobro con la factura ya pedida
- Gravedad: Medio (conocido: está anotado en `docs/tareas/BACKEND-PENDIENTE.md:955-956` como «Falta el backend»)
- Módulo y archivos: `frontend/src/lib/transferenciasAElegir.ts:40` y `:50`; `backend/internal/pagos/adaptadores/http/transferencia_a_elegir.go:20` y `cobros_recibidos.go:17-40` (`cobroRecibidoSalida`).
- Regla que rompe: ADR 0084 y ADR 0114 (la pantalla tiene que mostrar qué cobro ya tiene la factura pedida para que el Dueño elija bien).
- Qué pasa: la pantalla lee `factura_pedida` de cada candidato. El backend no manda ese campo en ningún lado (no existe la etiqueta `json:"factura_pedida"` en todo `backend/`). El dominio sí lo sabe (`FacturaPedida` y `FacturaEnCola` en `backend/internal/pagos/dominio/cobro_recibido.go:135-137`). Caso: el Cierre Z pidió la factura de un cobro y el worker todavía no la emitió → el cobro sigue `Recibido`, sin comprobante → la pantalla muestra «Todavía sin factura» cuando lo correcto es «Factura pedida».
- Cómo se comprobó: lectura con la cadena completa. `GET /api/transferencias-a-elegir` → `transferencia_a_elegir.go:32-37` arma `[]cobroRecibidoSalida` → la estructura no tiene el campo → `textoFactura` (`transferenciasAElegir.ts:44-54`) cae en «Todavía sin factura». Motivo por el que podría ser falso: que el estado ya fuera `AFacturar`; no lo es, porque pasa a `AFacturar` recién al crear el comprobante (skill `maquinas-estados`).
- Arreglo sugerido: sumar `factura_pedida` (omitido si es falso) a la salida de los candidatos, como dice BACKEND-PENDIENTE.
- Esfuerzo: S

### API-02 — Rutas del backend que ninguna pantalla usa
- Gravedad: Bajo
- Módulo y archivos:
  - `POST /api/ventas/{id}/items/{item_id}/restaurar` (`backend/internal/pos/adaptadores/http/rutas.go:88`). Es T-NUE-03 «Restaurar el último renglón quitado», sin tildar en `docs/PLAN_IMPLEMENTACION.md:366`: el backend está, la pantalla no.
  - `GET /api/caja/turno/mas-usados` (`contabilidad/adaptadores/http/rutas.go:34`). La caja saca los más usados de `GET /api/caja/panel` (`frontend/src/lib/panel.ts:138`).
  - `GET /api/productos/{id}/resumen-ventas` (`catalogo/adaptadores/http/rutas.go:78`). La ficha usa la otra, `ventas-resumen` (`rutas.go:62`, `frontend/src/lib/fichaProductoApi.ts:86`). Dos rutas con casi el mismo nombre invitan al error.
  - `POST /api/rubros/{id}/baja` y `/reactivar`, `POST /api/categorias/{id}/baja` y `/reactivar` (`catalogo/.../rutas.go:48-49`, `55-56`). La pantalla solo borra rubros con `DELETE /api/rubros/{id}` (`frontend/src/lib/rubrosAjustesApi.ts:39`); no hay control para dar de baja ni reactivar una categoría.
  - `GET /api/rubros/{id}`, `GET /api/categorias/{id}`, `GET /api/proveedores/{id}` (`catalogo/.../rutas.go:46`, `53`, `127`): la pantalla trabaja con los listados.
  - `GET` y `POST /api/ofertas/publicacion/disenos`, `POST /api/ofertas/publicacion/disenos/{id}/baja` (`ofertas/adaptadores/http/rutas.go:59-61`). La pantalla los dejó afuera a propósito: `guardarDiseno` tira `no_disponible` (`frontend/src/lib/difundirApi.ts:79-82`).
- Regla que rompe: ADR 0028 (toda acción con control visible) en las que son acciones (restaurar renglón, baja y reactivar de categoría). Las demás no rompen nada: CLAUDE.md pide que todo esté por API, no que todo tenga pantalla.
- Qué pasa: código y permisos (`backend/internal/shared/permisos/rutas.go`) que se mantienen sin uso; en el caso de categorías, una acción que solo se puede hacer con `curl`.
- Cómo se comprobó: cruce de las 430 rutas contra todas las cadenas `/api/...` de `frontend/src` (incluidas las armadas con `${RUTA}/…`), y búsqueda a mano del último tramo de cada una que quedó sin pareja.
- Arreglo sugerido: decidir una por una: sumar el control (restaurar renglón; baja de categoría si el Dueño la quiere) o sacar la ruta (`mas-usados`, `resumen-ventas`, `disenos`).
- Esfuerzo: S cada una

### API-03 — La pantalla reconoce un Point vencido comparando el texto del mensaje
- Gravedad: Bajo
- Módulo y archivos: `frontend/src/lib/cobroQR.ts:156`; `backend/internal/pos/servicio/cobro_point.go:266`, `:480`, `:488`; `seguidor_qr.go:323-326`.
- Regla que rompe: ninguna escrita; es una fragilidad (skill `frontend-svelte`: «el backend es la fuente de verdad»).
- Qué pasa: `estado: medio === 'POINT' && o.estado === 'Cancelado' && o.mensaje === 'El cobro venció.' ? 'Vencido' : …`. Si alguien corrige ese texto en el backend (un punto, una coma), la pantalla deja de mostrar «Vencido» con sus botones «otro medio / volver» y muestra un cancelado común, sin que falle ninguna prueba de Go.
- Cómo se comprobó: lectura; el texto hoy coincide letra por letra en los cuatro lugares del backend.
- Arreglo sugerido: que la vista del cobro mande un dato propio (por ejemplo `vencido: true`) y la pantalla lea eso.
- Esfuerzo: S

### API-04 — El aviso de «PIN bloqueado» se dispara por el status 429, no por el código
- Gravedad: Bajo
- Módulo y archivos: `frontend/src/lib/api.ts:120-121`; emisores de 429 sin PIN: `compras_ia/adaptadores/http/fondo.go:72`, `lista.go:273`, `boleta.go:406`, `asistente.go:458`, `backups/adaptadores/http/rutas.go:300`.
- Regla que rompe: ninguna hoy.
- Qué pasa: cualquier 429 con `Retry-After` numérico bloquea el teclado de PIN del operador (`operador.fijarBloqueo`). Hoy solo `pin_bloqueado` manda ese encabezado, así que funciona. El día que el tope de la IA o el de Drive sume un `Retry-After`, la caja va a mostrar el PIN bloqueado sin motivo.
- Cómo se comprobó: lectura de `api.ts` y búsqueda de todos los `StatusTooManyRequests` y `Retry-After` del backend.
- Arreglo sugerido: condicionar a `e.codigo === 'pin_bloqueado'`.
- Esfuerzo: S

### API-05 — Dos datos más que la pantalla necesita y el backend todavía no manda (conocidos)
- Gravedad: Bajo
- Módulo y archivos: `docs/tareas/BACKEND-PENDIENTE.md:371-377`; `backend/internal/contabilidad/adaptadores/http/clientes.go:157-164` (`facturaCobroSalida` sin `saldo_centavos`); `GET /api/ventas/{id}` sin `refacturable_centavos`.
- Regla que rompe: ADR 0109 (cuándo ofrecer nota de crédito y «Facturar de nuevo»).
- Qué pasa: la pantalla ofrece «Nota de crédito» sobre una factura de cobro de cuenta ya anulada, y «Facturar de nuevo» cuando un cobro de la cuenta ya usó ese saldo. El backend rechaza los dos pedidos (por ejemplo `nada_para_facturar`): no se factura nada de más, pero el Dueño ve un botón que termina en error.
- Cómo se comprobó: lectura; los dos campos no existen en las salidas de Go y siguen marcados «Falta el backend».
- Arreglo sugerido: el que ya está escrito en BACKEND-PENDIENTE.
- Esfuerzo: S cada uno

### API-06 — El backend avisa si una operación fue repetida (200 en vez de 201) y varias pantallas no lo miran
- Gravedad: Bajo
- Módulo y archivos: el backend distingue en `contabilidad/adaptadores/http/anulacion_cobro.go:72`, `deuda_inicial.go:65`, `control_lote.go:127`, `cobro_integrado.go:76`, `espera_transferencia.go:102`, `catalogo/adaptadores/http/compras.go:199`, `faltantes.go:57`. La pantalla solo lo mira en `frontend/src/lib/stockApi.ts:157`, `agendaApi.ts:285`, `clientesApi.ts:822` y `:922`, `cajaApi.ts:331`.
- Regla que rompe: ninguna; la plata no se duplica (la clave ya lo evita).
- Qué pasa: al repetir, por ejemplo, una anulación de cobro o una corrección de deuda inicial, la pantalla muestra «hecho» como si fuera nueva, sin decir «ya estaba registrada».
- Cómo se comprobó: lectura de los dos lados.
- Arreglo sugerido: mostrar el aviso de repetido donde sirva (anulación y corrección de deuda), o dejarlo así a conciencia.
- Esfuerzo: S

## 3. Revisado y bien

1. **Rutas que la pantalla llama y no existen, o con otro método:** ninguna. 396 referencias a `/api/...` en `frontend/src`; todas tienen ruta y método en el backend. Los únicos avisos del cruce eran falsos (rutas armadas por partes: `cobroIntegradoCC.ts:118`, `cuentasMP.ts:33`, `pendientesApi.ts:252`, `proveedores.ts:167`, `ofertasApi.ts:258`) y se revisaron a mano.
2. **Rutas sin pantalla:** las de API-02. El resto de las 430 tiene al menos una llamada.
3. **Campos:**
   - Nombres: todo identificador con guion bajo que usa la pantalla (1.117) existe como etiqueta JSON, clave de mapa o código en el backend, salvo `factura_pedida` (API-01). Se repitió el cruce por módulo (pos, contabilidad, pagos, fiscal, catalogo, ofertas, backups, compras_ia) con el mismo resultado.
   - Pedidos: `LeerJSON` rechaza campos desconocidos y cuerpos con más de un valor (`shared/servidor/json.go:26-35`), así que un nombre mal escrito no pasa callado. Revisados a mano: cobrar (`pos/adaptadores/http/cobro.go:16-40` contra `ticket.ts:741-760`), factura de nuevo (`fiscal/.../nota_credito_venta.go:117-123` contra `facturaDeNuevo.ts:125-136`), deuda inicial, anulación de cobro, espera de transferencia, cobro integrado.
   - Parámetros de consulta: todos los que manda la pantalla los lee el backend (`sin_ventas`, `solo_activos`, `antes_de_id`, `conversacion_id` del multipart, etc.).
   - Nulos contra listas vacías: el backend arma las listas con `make(…, 0, …)` (venta, pendientes fiscales, movimientos de stock) y la pantalla usa `?? []` o `Array.isArray` donde el campo puede faltar. No encontré un `.map` sobre algo que pueda llegar `null`.
   - Centavos, milésimas y puntos básicos: viajan como enteros en los dos sentidos; la pantalla valida `Number.isSafeInteger` antes de mandar. Los id de pago de Mercado Pago viajan como número (`pago_mp_id`) y entran holgados en 2^53.
   - Documento del receptor: va como texto (`doc_nro: '0'`) y el backend lo convierte; coincide.
4. **Errores:** los 93 códigos que la pantalla compara existen en el backend (los fiscales salen en mayúscula del dominio y el adaptador los pasa a minúscula, `fiscal/adaptadores/http/rutas.go:95-97`). Los ocho errores que traen datos extra dentro de `error` se leen bien: `intentos_restantes` (`Emparejar.svelte:46`), `compra_id` (`boleta.svelte.ts:203`, `asistenteVista.ts:310`), `tickets` y `cambio_centavos` (`ModalDeclaracion.svelte:436-445`), `motivos` y `candidatos` (`cobrosFacturacion.ts:197-215`), `cupon_repetido` (`ModalCobro.svelte:1237`), `arca`/`propio` (`pendientesApi.ts:327`), `facturas`/`total_centavos` (`fiscalApi.ts:57-58`). `401 sin_sesion`, `403 sin_permiso` y `429` con `Retry-After` los maneja `api.ts:119-121`.
5. **`clave_solicitud`:** las 15 entradas del backend que la piden la reciben: cobro de cuenta, espera de transferencia, cobro integrado, anulación de cobro, deuda inicial, movimiento de caja, devolución de venta y de seña o envase, las dos notas de crédito, compra, boleta, lista, ajuste de stock y pago de la agenda. La clave se conserva cuando la respuesta se pierde (`sin_conexion`) y se renueva solo al cambiar los datos o cuando el backend dice que la cuenta cambió (`ModalAnularCobro.svelte:131-136`, `ModalCorregirDeuda.svelte:98-103`, `devolucionesApi.ts:231-244`). `X-Idempotency-Key` es solo del backend hacia Mercado Pago; la pantalla no tiene que mandarlo.
6. **WebSocket:** 13 tipos emitidos y los 13 con oyente: `hola` (`ws.ts:71`), `configuracion_cambiada`, `impresora`, `ticket_visor`, `cobro_visor`, `cobro_qr`, `cobro_qr_pagado`, `cobro_qr_sin_venta`, `cobro_point_cuotas`, `cobro_cc_cambio`, `esperas_cuenta_cambio`, `cobros_recibidos_nuevos`, `cobros_recibidos_estado`. Ningún oyente espera un tipo que nadie manda. La pantalla no le manda mensajes al servidor. Al reconectar relee el estado.
7. **Estados:** los valores coinciden letra por letra. Venta (7), intento de cobro (7), comprobante (6, `comprobantesApi.ts:7-12`), cobro recibido (4, `cobrosRecibidos.ts:7`), cobro de cuenta integrado (7, `cobroIntegradoCC.ts:12`) y espera de transferencia (3, `clientesApi.ts:138`). La pantalla trata `Creado`, `EsperandoPago` y `Timeout` como «en espera» y `Vencido`/`Rechazado` como «terminó sin pago» (`cobroQR.ts:415-427`); `Cancelada` no necesita insignia porque no entra al listado de ventas.

## 4. Sospechas sin comprobar

- **Nota de crédito parcial repetida al reabrir la ventana.** `VentanaNotaCreditoVenta.svelte:67` crea la clave al montar. Si el pedido de una nota parcial llegó pero la respuesta se perdió, y el Dueño cierra y vuelve a abrir la ventana, viaja una clave nueva. El tope Σ NC ≤ factura y el bloqueo por nota en trámite probablemente lo frenen; no lo probé. (Las devoluciones sí guardan la clave fuera del modal, `devolucionesApi.ts:231`.)
- **Estado de las facturas en pantalla sin aviso en vivo.** No hay mensaje de WebSocket cuando un comprobante pasa a `FacturadaCAE` o `RechazadaARCA`; las pantallas se enteran al releer. No revisé si todas las que muestran «en trámite» releen solas.

## 5. Para otros

- Backend/arquitectura: `resumen-ventas` y `ventas-resumen` conviven en `catalogo/adaptadores/http/rutas.go:62` y `:78`; una de las dos sobra.
- Backend/pagos: `POST /api/fiscal/cobros-recibidos/{id}/nota-credito` y las acciones de `pagos-pendientes` (`pagado`, `anular`, `reabrir`) no llevan `clave_solicitud`; conviene confirmar que son idempotentes por estado.
- Frontend: `guardarDiseno` en `difundirApi.ts:80` es una función que siempre tira error; si no se va a usar, se puede sacar junto con sus rutas.
- Pruebas: no existe una prueba que compare la lista de rutas del backend con las que llama la pantalla (`backend/cmd/server/contratos_test.go` cubre el outbox y estados entre módulos, no el contrato HTTP). Este cruce hoy es manual.

## 6. No revisado

- El tipo y la obligatoriedad de **cada** campo de las 430 rutas uno por uno: se cruzaron todos los nombres de forma automática y se leyeron a mano solo los flujos de plata (cobro, cobro de cuenta, devolución, factura de nuevo, cobros recibidos, pendientes fiscales, stock).
- La tabla de permisos por rol (`shared/permisos/rutas.go`) contra lo que la pantalla muestra u oculta a cada rol.
- Formato y huso de cada fecha mostrada.
- Los CSV y PDF que se bajan (se confirmó que la ruta existe, no el contenido).
- El paquete ya compilado en `backend/internal/shared/web/interfaz/` (está fuera de git; puede ser más viejo que `frontend/src`).
- No se corrió nada contra el binario: todo es lectura y cruce de texto.
