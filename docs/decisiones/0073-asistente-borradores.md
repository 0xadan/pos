# 0073 — Asistente con borradores: cinco funciones (cuatro escriben borradores), paso en la misma transacción, adjunto de boleta y revisión guardada 24 h

- Estado: aceptada (2026-12-16, Dueño delegado; backend en T-PC6-09, pantalla pendiente en `docs/tareas/historial/FRONTEND-PENDIENTE-2026-12.md`)
- Tarea: T-PC6-09
- Requisitos: RF-83 (borradores del asistente), RN-24 (IA: solo Dueño, nada cambia, dato hostil, tope y registro), RN-25 (piso de margen de ofertas), RN-21 (lo que confirma el Dueño sigue sus reglas), RF-41 y ADR 0057 (lectura de boletas), RF-15, RF-16, RF-18, RF-90 (etiquetas, cartel, reposición, pedido), HU-23 `@PC-6`, CP-53, CP-54, CP-55, CP-56, CP-57
- Complementa: ADR 0022 (asistente), 0058 (consultas y función calling), 0059 (conversador Gemini)

## Contexto
El asistente de consultas (ADR 0058) solo lee. El Dueño quiere pedirle cosas que hoy hace a mano y que dejen algo **preparado, sin aplicar**: etiquetas en la cola de `Alt+E`, una oferta en borrador, el texto de un cartel, una compra a revisar desde la foto de una boleta y un pedido de reposición en borrador (RF-83).

Cinco problemas hay que resolver sin romper RN-24:

1. **Qué puede escribir el modelo.** Las funciones de escritura no pueden tocar precio, costo, stock, compras aplicadas, cobros, cajón, impresión, ARCA ni configuración. Solo crean borradores, y cada borrador se confirma en su pantalla con las reglas de siempre.
2. **Registro sin huérfanos.** Si el borrador se guarda pero el paso del asistente no, no se puede auditar qué pidió el modelo. Si el paso se guarda pero el borrador no, el asistente le dice al Dueño que armó algo que no existe.
3. **La foto y lo leído.** El Dueño adjunta la foto de una boleta al mensaje. El modelo conversacional no debe verla ni ver lo leído (CP-54). Y la compra a revisar tiene que seguir abierta después de cerrar el chat (24 h), no solo en la respuesta.
4. **Topes.** Un pedido largo o un modelo que insiste no puede armar 50 ofertas ni 50 etiquetas. Los topes van por pedido y por día.
5. **Errores.** Un error de una función de borrador no puede llevar texto leído de una boleta ni datos de un error interno al modelo.

El maestro (7.2) ya prevé `ASISTENTE_PASO`, `origen` y `asistente_paso_id` en `OFERTA` y `COLA_ETIQUETA`, y `ASISTENTE_ADJUNTO` en la lista de registros, pero no da columnas para el adjunto ni para la revisión guardada, y tiene `COMPRA.asistente_paso_id` que este ADR no implementa (ver «Desvío de compra»).

## Opciones
| Opción | A favor | En contra |
| :--- | :--- | :--- |
| **A. Gancho en la transacción del borrador** (el módulo dueño del borrador recibe `Registrar(ctx, tx, resultado)` y el paso se inserta en la misma `tx`) | Sin huérfanos ni borradores sin paso; un solo punto de verdad | Un módulo (`catalogo`, `ofertas`) recibe una función de otro en la firma; hay que cuidar que nadie la use fuera de la `tx` |
| B. Escribir el borrador y después registrar el paso en otra transacción | Módulos sin acoplamiento | Puede quedar un borrador sin paso o un paso sin borrador si se corta el proceso |
| **A′. La compra a revisar se guarda en `lectura_boleta_revision` (solo agregado)** | Se abre después de cerrar el chat, con `vence_en` y 24 h de vigencia; sin tocar el alta de compras | Una tabla nueva (`LECTURA_BOLETA_REVISION`) fuera de 7.2 |
| B′. Revisión solo en la respuesta del chat | Sin tabla nueva | Si se cierra el chat antes de confirmar, la compra a revisar se pierde |
| **Adjunto en una tabla propia (`asistente_adjunto`), foto como pendiente de la lectura** | La foto no se guarda en la base; mismo ciclo de vida que una boleta leída (`boletas/pendientes/<token>`, 24 h, fuera del backup) | Tabla nueva fuera de 7.2 |
| Tabla de enlace `asistente_borrador` | Un solo lugar para todos los borradores | 7.2 ya prevé columnas (`origen`, `asistente_paso_id`); duplica datos |

## Decisión
1. **Cinco funciones nuevas, catálogo de 16** (12 de lectura + 4 de borrador). `ClaseBorrador` es una clase nueva en `compras_ia/dominio`; el catálogo acepta BORRADOR **solo** para los cuatro nombres de la lista fija:
   - `encolar_etiquetas(producto_ids[1–20])` (BORRADOR): deja PENDIENTE en `Alt+E` con `origen=ASISTENTE`. Una etiqueta que ya estaba PENDIENTE no se toca (`ya_estaban`). Baja o precio libre van en `omitidos` con motivo. No imprime.
   - `proponer_oferta(titulo, tipo PRECIO|CANTIDAD|COMBO, producto_ids[1–5], precio_centavos, unidades_minimas?, desde, hasta)` (BORRADOR): siempre en `BORRADOR`, `origen=ASISTENTE`, `ForzarBajoPiso=false`, sin PIN y sin posibilidad de bajar el piso (`MargenMinimoPB=nil`, el del flag). El solape contra ACTIVAS y BORRADOR se mira **dentro de la transacción de escritura**. Vigencia: desde las 00:00 del día `desde` hasta el fin del día `hasta`, en hora local, con `desde` ≥ hoy y hasta 92 días. CRUZADA queda afuera (ya la sugieren los combos).
   - `armar_cartel(oferta_id)` (LECTURA): devuelve los textos (T-PC5-03 retiró la clave `pdf` junto con la ruta `cartel.pdf`). No escribe nada.
   - `cargar_boleta()` (BORRADOR, sin argumentos): usa **solo** el adjunto del pedido en curso. Ver punto 4.
   - `armar_reposicion(proveedor, dias=7 [1–90])` (BORRADOR): el proveedor se elige por nombre normalizado (único; ambiguo o inexistente → error con hasta 10 nombres activos). Las cantidades son `CantidadSugerida` y el pack del backend: el modelo no escribe cantidades. `incluye_costos=false`. Nunca se envía. Si ya hay un pedido BORRADOR de ese proveedor, lo devuelve con `ya_habia:true` y no crea otro; la búsqueda corre **dentro de la transacción de escritura**. Sin ítems, no crea nada.
   - Ninguna toca precio, costo, stock, compras aplicadas, cobros, cajón, impresión, ARCA ni configuración (`TestHerramientas_SinFuncionesProhibidas`).

2. **Paso y borrador en la misma transacción (gancho).** Para una función BORRADOR, el asistente pasa `Registrar(ctx, tx, Resultado)` al servicio que escribe. Dentro de la `tx`: se inserta el borrador, luego se llama `Registrar` (serializa el resultado con el mismo recorte de 16 KiB e inserta el `asistente_paso`), y por último `UPDATE … SET origen='ASISTENTE', asistente_paso_id=?`. Si algo falla, vuelve todo atrás y el asistente registra el paso `ERROR` en su propia transacción, como hoy. Si la función responde OK sin haber llamado a `Registrar` (caso «ya existía»), el asistente registra el paso él mismo. Un `Ejecutar` simple de una función BORRADOR devuelve error: **nunca escribe sin paso**. Si alguien llama `Registrar` fuera de la transacción quedaría un paso sin borrador; lo cubre `TestBorradores_PasoYBorradorAtomicos` (exactamente un paso por llamada).

3. **Topes (`config/ia.json` → `asistente.borradores`).**
   - Por pedido: `etiquetas_por_pedido` 20 (rango 1–50), `ofertas_por_pedido` 1, `boletas_por_pedido` 1, `reposiciones_por_pedido` 1 (rango 1–3). Al pasarlo, el paso queda `ERROR` con «Ya hice ese borrador en este pedido.». En etiquetas, el tope cuenta **productos pedidos** por pedido, no etiquetas encoladas.
   - Por día (día local): `etiquetas_por_dia` 100, `ofertas_por_dia` 5, `reposiciones_por_dia` 5. Se cuentan los pasos OK del día; al pasarlo, `ERROR` con «Por hoy ya no armo más de esos borradores.». En etiquetas, el tope cuenta **etiquetas encoladas** por día.
   - Las boletas siguen con `boleta_lecturas_por_dia`. Sin estados nuevos de paso.

4. **Adjunto y «cargala».**
   - `POST /api/asistente/mensajes` acepta JSON (como hoy) o `multipart/form-data` (`texto`, `conversacion_id?`, `proveedor_id`, `foto`). Orden de chequeos, sin registrar nada antes: Dueño verificado → flags → clave → texto → foto (≤ 10 MiB, JPEG/PNG por bytes mágicos, proveedor activo) → conversación → ocupado → cupo. Si pasa, el `asistente_adjunto` se inserta en la misma transacción que el mensaje.
   - La foto **no** se guarda en la base: vive como pendiente de la lectura (`<POS_DIR_DATOS>/boletas/pendientes/<token>`, 0600, purga a las 24 h, fuera del backup, como ADR 0057).
   - Al modelo le llega, pegado al texto del Dueño, solo «[Adjunto: foto de una boleta de proveedor.]». La foto va únicamente al lector de boletas con esquema, **nunca** al `Conversador` (CP-54).
   - `cargar_boleta` no recibe argumentos. Si no hay adjunto en el pedido → «No hay ninguna foto adjunta en este pedido.». Si quedan menos de 60 s del plazo de 90 s del asistente (`MinRestanteBoleta` = 45 s de `PlazoLeerBoleta` + 15 s de margen) → error al modelo **sin** llamar al lector.
   - Resultado al modelo: `{lectura_id, proveedor, lineas, dudosas, descartadas, ya_cargada, vence_en}`. **Sin descripciones, códigos, costos ni token.**

5. **Revisión guardada 24 h.** `LeerBoletaAsistente` marca el adjunto, guarda la revisión en `lectura_boleta_revision` (solo agregado, ≤ 512 KiB) y deja la foto pendiente 24 h. La «compra a revisar» es la lectura pendiente (sin estado nuevo en 7.4). `GET /api/compras/boleta/lecturas/{id}` la reabre; vencida (más de 24 h) → 410 `boleta_vencida`; ya cargada → 409 `boleta_ya_cargada` con `compra_id`. Confirmar sigue por `POST /api/compras/boleta/confirmar` con sus reglas (`COSTO_CAMBIADO`, auditoría).

6. **Borradores en todo estado final.** La respuesta de `/mensajes` trae `borradores` armados desde los pasos OK del pedido, en **cualquier** estado final (`RESPONDIDO`, `CORTADO_PASOS`, `CORTADO_TIEMPO`, `CANCELADO`, `SIN_CONEXION`, `ERROR`). Así una lectura o un borrador guardado justo antes del corte siempre se puede abrir. El cupo diario y los 6 pasos y 90 s siguen igual (CP-57).

7. **Errores al modelo (CP-54).** De una función BORRADOR solo llega al modelo el mensaje de una **lista cerrada de errores tipados**: bajo el piso, solape, proveedor ambiguo o inexistente, sin ítems, sin adjunto, sin tiempo, topes y cupo de boletas. Los de oferta (bajo piso, solape, datos inválidos) llegan con el mensaje del servicio de ofertas. Los demás errores de borrador llegan con mensaje fijo. Cualquier otro error llega como el genérico de hoy («No se pudo hacer la consulta.»). Nunca texto leído de una boleta.

8. **Respuesta de `/mensajes` (contrato).** `adjunto: {id, proveedor_id, bytes} | null` y `borradores: [ {paso_id, tipo:"ETIQUETAS", etiqueta_ids[], ya_estaban[]} | {paso_id, tipo:"OFERTA", oferta_id} | {paso_id, tipo:"COMPRA_A_REVISAR", lectura_id, vence_en} | {paso_id, tipo:"PEDIDO", pedido_id, ya_habia} ]`. Importes `*_centavos`. Ninguna ruta nueva de escritura: confirmar usa las de siempre. Sin eventos de WebSocket (ADR 0058 §8).

9. **Desvío de `compra` respecto de 7.2.** La compra que arma el asistente sigue con `origen=BOLETA_IA` y **sin** `asistente_paso_id`; no se toca el alta de compras (costos, `COSTO_CAMBIADO`). La traza queda: `compra.archivo_path` → `lectura_boleta.boleta_token` → `lectura_boleta.asistente_adjunto_id` → mensaje → paso `cargar_boleta`. La propuesta 0048 alinea 7.2 (para aprobar; no bloquea).

10. **Vínculo de pedido solo en el paso.** `PEDIDO_PROVEEDOR` no gana columnas: el vínculo con el asistente vive en el resultado del `asistente_paso` (`pedido_id`, `ya_habia`). Un pedido BORRADOR se edita o descarta como cualquier otro.

11. **Datos (migración `0053_asistente_borradores.sql`, provisoria hasta el cierre).** `asistente_adjunto` (solo agregado, sin ruta de archivo); `cola_etiqueta.origen` y `asistente_paso_id` (nombres de 7.2; triggers: `MANUAL ⇔ paso NULL`, y después solo `(MANUAL,NULL) → (ASISTENTE,id)`); guardas en `oferta.asistente_paso_id` (existe, solo se fija una vez y con `origen='ASISTENTE'`); `lectura_boleta.asistente_adjunto_id`; `lectura_boleta_revision`; `UNIQUE(mensaje_id, numero)` en `asistente_paso` (un paso por número aunque el gancho y el bucle se crucen). Sin dependencias nuevas.

12. **Permisos y auditoría.** Todas las rutas son solo del Dueño (`permisos.Vedadas`; Cajero → `403 sin_permiso` sin llamar a la IA). Crear un borrador **no** es acción de RN-21: cero filas en `log_auditoria`. Confirmar sigue igual (`COSTO_CAMBIADO`, `OFERTA_BAJO_PISO`, PIN).

13. **Logs.** Solo ids, nombre de herramienta y estado. Nunca texto leído, foto ni argumentos.

14. **Errores de borrador que ve el modelo.** Datos inválidos de una oferta: mensaje fijo «Los datos de la oferta no son válidos.» (pueden llevar nombres). Bajo el piso: el mensaje del servicio con el precio mínimo seguro, que se acepta porque RN-24 no veda costos ni márgenes. Solape: el mensaje del servicio.
15. **Topes y reposición.** En etiquetas, el tope por pedido cuenta los productos pedidos (no las etiquetas encoladas). En la reposición, cada cantidad se acota a `MaxCantidadPedido` y, si los renglones pasan de `MaxItemsPedido`, se recortan y el resultado trae `omitidos` (cuántos quedaron afuera).
16. **Registro robusto.** Tras un borrador OK, el asistente verifica con una lectura que el paso existe; si la transacción del otro módulo se deshizo, el paso se registra como ERROR y no cuenta como borrador.

## Consecuencias
- La oferta que arma el asistente nunca sale activa sola ni baja el piso de margen (RN-25). Si cumple el piso queda en BORRADOR y el Dueño decide.
- Lo que el modelo puede hacer se limita a cuatro borradores y una lectura de boleta; `TestHerramientas_ListaBlanca` (16) y `TestHerramientas_SinFuncionesProhibidas` lo fijan.
- Costo de IA: la lectura de boleta cuenta en `boleta_lecturas_por_dia`; los otros borradores no llaman a ningún LLM extra.
- La pantalla no existe todavía: el backend queda «cerrada salvo [Frontend]» y la pantalla se anota en `docs/tareas/historial/FRONTEND-PENDIENTE-2026-12.md`.
- Desvíos de 7.2: `compra` (punto 9) y las tablas `asistente_adjunto`, `lectura_boleta_revision` y la columna `asistente_adjunto_id`. Se proponen en 0048; si no se aprueban, el código no cambia.
- Cambios en `CLAUDE.md`: sí. Stack: el asistente pasa de 11 a 16 funciones (12 de lectura + 4 de borrador). Red: la foto de boleta adjunta al asistente también va a Gemini cuando el Dueño pide «cargala», con el mismo tope `boleta_lecturas_por_dia`. Después se regeneran los adaptadores.

## Cómo se revierte
- Código: sacar las cuatro funciones de borrador del catálogo (`Todas` vuelve a 12) y la ruta multipart; los pasos ya guardados se conservan.
- Datos: la migración `0053` es solo hacia adelante y de solo agregado; no se borra nada. Si hace falta volver atrás, se restaura el backup previo (RF-74).
- Un borrador ya creado queda como cualquier borrador: se descarta a mano desde su pantalla (oferta o pedido), o queda en la cola (etiquetas) hasta imprimirlo o descartarlo.
