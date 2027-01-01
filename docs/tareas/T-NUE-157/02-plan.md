# Plan — T-NUE-157 Oferta que se apaga sola bajo el costo

Estado: **aprobado por delegación del Dueño (2026-12-31)** · Riesgo: **alto** (cálculo del ticket, migración)

> **Ajuste al contrato (2026-12-31, láminas):** el objeto `Apagada` de la API suma `"grupo": bool`; `producto_nombre` es null solo cuando la causa es el costo del conjunto (combo, cruzada); `costo_centavos` es el de una unidad (o 1 kg) cuando hay producto, también en ofertas por cantidad. Láminas nuevas: `P-Oferta-apagada*`, `P-Ofertas-apagadas-*`, `I-Hoy-oferta-apagada-1920`, `I-Hoy-apagadas-y-terminadas-1920` (carpeta `project/` de la propuesta).

## Resumen (lo que ve el Dueño)
Si el costo de un producto pasa el precio de su oferta, la caja deja de aplicarla en ese momento a lo que se cargue después. En Ofertas y en Hoy sale «Sacá el cartel de…», con «Ya lo saqué». La oferta queda «Apagada sola: bajo el costo» hasta que el Dueño la guarda corregida, o la fuerza con PIN. Lo que ya estaba en un ticket no cambia. Se prueba con CP-150 ($1.380,00 → $1.700,00, oferta a $1.650,00).

## Archivos
| Archivo (`backend/internal/` salvo aviso) | Nuevo/Modif. | Para qué |
| :--- | :--- | :--- |
| `backend/migrations/0147_oferta_apagada.sql` | nuevo | Tabla del apagado, marca de forzada y carga de las viejas |
| `ofertas/dominio/apagado.go` | nuevo | `BajoCosto(Oferta)`, motivo y datos del aviso; puro |
| `ofertas/dominio/cartel_colgado.go` | modif. | El aviso puede ser de una terminada o de una apagada |
| `ofertas/servicio/apagado.go` | nuevo | `RevisarCostos` (en la transacción de catálogo), `RevisarTodas` (arranque), prender |
| `ofertas/servicio/servicio.go` | modif. | `Guardada.Apagada`, `Guardada.BajoPisoAutorizada`; métodos nuevos del repositorio |
| `ofertas/servicio/ofertas.go` | modif. | Guardar y activar: marca de forzada, prender y volver a revisar; `Alertas`; `componer` |
| `ofertas/servicio/caja.go` | modif. | `VigentesParaCaja`, `ParaCaja`, `ParaCopia` y `MarcarAviso` dejan afuera la apagada |
| `ofertas/servicio/cartel_colgado.go`, `carteles.go`, `cola_cartel.go` | modif. | Aviso y «Ya lo saqué»; no se imprime ni entra en «las vigentes» |
| `ofertas/adaptadores/sqlite/apagado.go`, `repositorio.go` | nuevo / modif. | Leer y escribir lo de la migración |
| `ofertas/adaptadores/http/salida.go`, `cartel_colgado.go`, `rutas.go` | modif. | Campos del contrato |
| `catalogo/servicio/cambios_precio.go` | nuevo | Puerto `AlCambiarPrecios` y el juntador de productos tocados |
| `catalogo/servicio/{productos,grupos_precio,grupos_precio_pendientes,compras,compras_anular,compras_precios,aumento,importador,genericos,celular}.go` | modif. | Las transacciones que llegan a `guardar` o `FijarGrupoProducto` usan el juntador (confirmar la lista siguiendo las llamadas) |
| `catalogo/adaptadores/ofertas/ofertas.go` | modif. | Implementa el puerto llamando a `ofertas.RevisarCostos` |
| `pos/dominio/ofertas.go`, `ofertas_competencia.go`, `ticket.go` | modif. | `OfertaTicket.Apagada`: conserva lo puesto, no toma nada nuevo |
| `pos/servicio/ticket.go`, `restaurar.go`; `pos/adaptadores/ofertas/adaptador.go` | modif. | Pasar la marca; deshacer recupera lo puesto |
| `backend/cmd/server/main.go` | modif. | Cablear el puerto y `RevisarTodas` antes de escuchar |
| `frontend/src/lib/{ofertasApi,ofertasVista,cartelesApi,hoyVista}.ts`, `stores/ofertasAlertas.svelte.ts` | modif. | Campos nuevos, estado, filtros y texto del aviso |
| `frontend/src/components/ofertas/{ListaOfertas,FichaOferta}.svelte`, `views/{Ofertas,Hoy}.svelte` | modif. | Aviso, estado de fila y ficha apagada |
| `docs/sistema/` (ofertas, carteles, catálogo-precios, pos-ticket, datos, generado), `CHANGELOG.md`, ADR 0153, propuesta 0193 | modif. / nuevo | Mismo commit |

## Diseño
**Cuándo está bajo el costo** (`BajoCosto`, conjunto mínimo de `Evaluar`): `precio < costo`, sin comisión; igual no apaga.
- Solo suma costos reales; uno estimado cuenta $0. Así una estimación nunca apaga, y un combo cuyo costo real solo ya pasa el precio sí.
- Grupo: producto por producto (precio contra costo, o N × costo). No usa `ComoUno`, que toma el costo de uno.
- Cruzada con un producto dado de baja: no se evalúa (precio normal en $0, daría un falso bajo costo).
- `Evaluar` no cambia. `autorizarPiso` pide PIN si no cumple el piso **o** si `BajoCosto`: solo agrega el caso del grupo con costos distintos.

**Cómo se entera `ofertas`:** puerto en `catalogo/servicio`, `AlCambiarPrecios.PreciosCambiados(ctx, tx, []CambioProducto{ProductoID, SubioCosto})`, con adaptador real en `catalogo/adaptadores/ofertas` y falso en las pruebas. Corre en la **misma transacción** que el cambio.
- El aviso sale **una vez, al final** de la transacción, con todos los productos juntos. En el medio de una boleta o de un grupo hay costos a medio cambiar y se apagaría una oferta que termina bien.
- `enTxConPrecios` pone el juntador en el `ctx`; `guardar`, el alta y `FijarGrupoProducto` anotan, y también la reactivación. Si no hay juntador, `guardar` avisa en el acto: un camino olvidado no pierde el apagado.
- Un error de base corta el cambio de costo. Un desborde al evaluar una oferta se registra (sin importes de clientes) y sigue: no puede impedir cargar una compra.
- Se revisan las `ACTIVA` no vencidas, incluso las que todavía no empezaron.
- **Red de seguridad:** `VigentesParaCaja`, `ParaCaja`, `ParaCopia` y `MarcarAviso` también miran `BajoCosto` al leer. Sin marca guardada igual no se cobra bajo el costo.
- **Al arrancar:** `RevisarTodas`, idempotente, guarda el apagado de las que ya existían. Si falla, se registra y el servidor arranca igual.

**Datos: migración `0147_oferta_apagada.sql`**
- `oferta.bajo_piso_autorizada INTEGER NOT NULL DEFAULT 0 CHECK (IN (0,1))`. Se reescribe en cada guardado o activación: 1 solo si se usó la autorización del Dueño.
- Viejas (no `FINALIZADA`): 1 si su última `OFERTA_BAJO_PISO` tiene `costo_total_centavos + margen_centavos = precio_centavos`. Si no coincide, después se corrigió el precio y ya no es la forzada. Cruzada: alcanza con que exista.
- Tabla `oferta_apagada`: `id` PK, `oferta_id` FK, `motivo` (`SUBIO_COSTO` | `BAJO_COSTO`; texto sin lista cerrada, la valida el dominio), `producto_id` FK NULL (NULL = conjunto), `costo_centavos`, `precio_centavos`, `apagada_en`, `resuelta_en` NULL, `sacado_en` NULL, `sacado_por` FK NULL. `STRICT`; índice único parcial por `oferta_id` con `resuelta_en IS NULL`; trigger que impide borrar; sacado_en y sacado_por, los dos o ninguno.
- Va en tabla aparte y no en columnas de `oferta`: el trigger `oferta_estados` impide tocar una `FINALIZADA`, y «Ya lo saqué» tiene que andar si la oferta terminó antes. Además deja historia y no mueve `updated_at`.

**Estados:** ninguno nuevo. La oferta sigue `ACTIVA`; «apagada» es una fila abierta. Las cuatro máquinas de 7.4 y el outbox no se tocan. T-NUE-158 a 160 suman su caso a `BajoCosto` y usan la misma tabla.

**Prender** (`resuelta_en`): al guardar o activar, en la misma transacción, se cierra la fila y se revisa de nuevo con los costos de ese momento; si subieron en el medio y no está forzada, vuelve a apagarse.
- Sin ventas: el control de piso de siempre.
- Con ventas (solo título y fin): `modificarConVentas` prende también si no cambió nada. Bajo el costo pide forzar con PIN y audita `OFERTA_BAJO_PISO` con acción `reactivacion`. Entre costo y piso prende sin PIN.
- Si el costo baja solo, sigue apagada.

**Ticket (`pos`):** `Vigente=false` y `Apagada=true`. Las terminadas siguen exactamente como hoy.
- Unidad nueva: entra a precio normal en otra línea (`ConOferta` solo mira vigentes y `AgregarProducto` no junta líneas de distinta oferta).
- Hueco real: si dos ofertas se pisan, la línea va sin oferta y el descuento es un `AJUSTE`; una unidad nueva se juntaría y agrandaría el descuento. Con una apagada, `AgregarProducto` no agrupa en una línea que ella ajusta, y `usable` le deja solo sus líneas o las que ya ajustaba.
- Cruzada apagada: el descuento se **topea** en lo que ya tenía. Hoy `soloConservados` lo descarta entero si crece; eso le sacaría al cliente lo ya cargado.
- Deshacer: `renglonQuitado` guarda qué ofertas ajustaban cada línea, para volver al mismo total.

**Avisos:** se unen las terminadas con cartel impreso (como hoy) y las apagadas abiertas sin sacar, con o sin cartel. Una por oferta; gana la apagada. «Ya lo saqué» marca las dos tablas, así no se repite al vencer. Si la oferta termina antes de marcarlo, el aviso sigue.

**Frontend:** imitar `P-Ofertas-tipos-nuevos-1920.dc.html` (sin la pestaña Sorteos, los tipos nuevos ni el aviso de productos que salieron). `Aviso` y `Estado` ya existen. La apagada no cuenta en «Vigentes», «Vencen pronto» ni «Bajo tu margen», ni en «terminan» de Hoy; no lleva «Cartel» ni «Publicar». Menú y aviso de compra la siguen contando. Sin teclas nuevas.

### Estados visibles sin lámina (para `disenador`)
1. Hoy: renglón de la apagada (imitar el de cartel de Hoy), y mezclado con terminadas. Las apagadas van una por una; el agrupado de más de tres queda para terminadas.
2. Ficha apagada sin ventas (base `P-Oferta-1920`): aviso y botón para guardar.
3. Ficha apagada **con ventas** (base `P-Oferta-con-ventas-1920`): «Guardar» habilitado sin cambios, y el pedido de PIN si sigue bajo el costo.
4. Textos: grupo (nombra el producto), combo y cruzada (costo del conjunto), por kilo, y motivo `BAJO_COSTO`: «Quedó por debajo del costo ($X): …».
5. Ofertas: varios avisos juntos, «Ya lo saqué» en curso y error al marcar.

## Contrato de la API
Sin rutas nuevas: «Ya lo saqué» usa la que ya existe. Todas solo Dueño, sin cambios en permisos.
| Ruta | Pide | Devuelve | Errores (código y mensaje) | PIN |
| :--- | :--- | :--- | :--- | :--- |
| `GET /api/ofertas`, `GET /api/ofertas/{id}` | — | Suma `apagada: null \| Apagada`; con apagada, `vigente: false` | los de hoy | no |
| `GET /api/ofertas/alertas` | — | Cada alerta suma `apagada: bool` | — | no |
| `POST /api/ofertas/simular` | igual | `evaluacion` suma `bajo_costo: bool` | — | no |
| `GET /api/ofertas/carteles/colgados` | — | `{avisos: [Aviso]}` | — | no |
| `POST /api/ofertas/carteles/sacados` | `{"oferta_ids":[1]}` | Los avisos que quedan; idempotente | `400 datos_invalidos` «Elegí al menos una oferta.»; `404 no_existe` | no |
| `PUT /api/ofertas/{id}`, `POST …/{id}/activar` | igual (`forzar_bajo_piso`, `pin`) | La oferta, con `apagada: null` si prendió | `409 bajo_piso` «El precio queda por debajo del costo ($X).» si `BajoCosto` y no lo dice ya el piso; `pin_requerido` y los demás, los de hoy | si queda bajo el piso o el costo (con ventas, solo bajo el costo) |
| Imprimir cartel o reintentar | igual | igual | `409 oferta_no_imprimible`, el de hoy | no |

- `Apagada`: `{"motivo":"SUBIO_COSTO","desde":"<UTC>","producto_nombre":"…"|null,"costo_centavos":170000,"precio_centavos":165000,"por_kilo":false,"cartel_sacado":false}`. `producto_nombre` null = costo del conjunto.
- `Aviso`: los campos de hoy más `"tipo":"TERMINADA"|"APAGADA"` y `"apagada": null | Apagada`. En `APAGADA`, `impreso_en` puede ser null y `termino_en`/`termino_dia` son del apagado.
- Eventos de WebSocket: ninguno. El ticket abierto se entera en su próximo cambio, como hoy.

## Tandas de F3
1. **Dominio:** `BajoCosto` y aviso (`ofertas`); `Apagada` en el reparto (`pos`), con las terminadas sin cambios.
2. **Integración:** migración, repositorio, puerto y juntador de `catalogo`, guardar y prender, caja, copia, carteles, arranque, HTTP. Al final, fixtures del contrato.
3. **Pantalla:** en paralelo con la 2 desde el contrato, después de las láminas que faltan.

## Plan de pruebas
Que no falten: CP-150 por la API; boleta que sube un costo y baja otro del mismo combo; grupo con un solo producto bajo el costo; las viejas al arrancar y la forzada vieja con y sin precio corregido; costo que sube y vuelve; ticket con ofertas que se pisan (`+`, escaneo, retomar, deshacer); cruzada con más disparadores; vectores de ofertas sin cambios.

| Prueba | Tipo | Cubre | Archivo |
| :--- | :--- | :--- | :--- |
| **Tanda 1** (rojas, escritas) | | | |
| `TestBajoCosto_RN25` | tabla Go | CP-150, igual, estimado $0, grupo, combo, cruzada, de baja, por kilo | `ofertas/dominio/apagado_test.go` |
| `TestCartelColgado_Apagada_CP150` | tabla Go | aviso sin cartel, vencida o terminada: gana la apagada | ídem |
| `TestOfertaApagada_*` (no se pone, conserva, juegos, se pisan, cruzada topeada, deshacer) | tabla Go | RN-25, riesgos del ticket | `pos/dominio/ofertas_apagada_test.go` |
| `TestOfertaTerminada_PrecioEnLineaLibre_ComoHoy` (verde hoy) | tabla Go | terminadas sin cambios | `pos/dominio/ofertas_terminadas_test.go` |
| `TestVectoresTicket`, vectores de ofertas y celular, **sin regenerar** | golden | las ofertas existentes siguen igual | `testdata/ofertas/` |
| **Tanda 2** | | | |
| CP-150 por la API: compra a $1.700, ticket a precio normal, aviso, «Ya lo saqué» (dos veces), guardar o forzar con PIN | integración | CP-150, contrato | `ofertas/adaptadores/http/` |
| Boleta que sube un costo y baja otro del mismo combo; grupo con uno bajo costo; costo que sube y vuelve (sigue apagada) | integración | aviso al final de la transacción | `catalogo/servicio`, `ofertas/servicio` |
| Cada camino de `catalogo` que cambia costo avisa una vez (puerto falso); error de base deshace el cambio | integración | puerto y juntador | `catalogo/servicio` |
| Migración: forzada vieja con y sin precio corregido; `RevisarTodas` dos veces; trigger de borrado y fila abierta única | integración | viejas al arrancar | `ofertas/adaptadores/sqlite` |
| Red de seguridad: sin fila, caja, copia y carteles no la usan; no imprime cartel | integración | RF-16, RF-84, RF-95 | `ofertas/servicio` |
| Ticket por la API: `+`, escaneo, retomar y deshacer con ofertas que se pisan; cruzada con más disparadores | integración | riesgos del ticket | `pos/servicio` |
| **Tanda 3** | | | |
| Estado «Apagada sola», filtros, conteos y textos del aviso (grupo, combo, kilo, `BAJO_COSTO`) | Vitest | contrato, huecos 10 a 12 | `frontend/src/lib/` |
| Aviso en Ofertas y Hoy, «Ya lo saqué», ficha apagada con y sin ventas y PIN | Playwright | CP-150 | `e2e/` |

## Verificación
- `make test`, `make lint`, `make test-e2e` en verde. Sin pruebas a mano para el Dueño.

## Decisiones
- ADR 0153: el apagado se guarda en tabla aparte y `catalogo` avisa por un puerto al final de la misma transacción.
- Propuesta 0193 al maestro: (a) 7.2, `OFERTA.bajo_piso_autorizada` y `OFERTA_APAGADA`; (b) pregunta: ¿se apaga la forzada por encima del costo si después el costo la pasa? Hoy no, por la letra de RN-25.
- Dependencias nuevas: ninguna.

## Revisores previstos
revisor-alcance, verificador, disenador, revisor-dinero, revisor-datos, revisor-caja, revisor-pruebas.

## Fuera de alcance
- Escalera, categoría, monto, sorteo; auditoría del apagado; cambiar cómo se comportan las ofertas terminadas.

## Riesgos
- Un camino de `catalogo` sin juntador puede apagar de más (a mitad de una boleta), nunca de menos.
- Una copia vieja del celular aplica la oferta hasta actualizarse (aceptado).
- Forzada vieja editada después sin cambiar el precio: queda como forzada y no se apaga.
- Descartado: apagar solo al leer (se pierde si el costo sube y baja), triggers SQL (la cuenta saldría del dominio) y outbox (dejaría un rato vendiendo bajo el costo).
