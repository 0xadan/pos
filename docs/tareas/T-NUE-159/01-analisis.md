# Análisis — T-NUE-159 Oferta por categoría

## Tarea (del plan, línea 450)
> Un porcentaje para los productos de una categoría, con piso de margen producto por producto (costo real, comisión más alta cargada), lista de los que quedan afuera con su motivo, y aceptación de un producto nuevo auditada (`OFERTA_PRODUCTO_ACEPTADO`). Láminas `P-Oferta-categoria-1920` y `P-Cartel-categoria-80mm`. Depende de T-NUE-158.
> *Acepta:* CP-134, CP-135, CP-146, CP-147.

Marcas: ninguna. Etapa POST (adelantada por orden del Dueño, 2026-12-31). Sin escenarios `@POST` en el maestro: mandan los CP.

## En alcance
| ID | Qué pide (resumen) | Parte de esta tarea |
| :--- | :--- | :--- |
| RF-14 | Tipo «Por categoría»: %, vigencia, días, margen mínimo; la arma solo el Dueño y solo en la PC | Solo categoría |
| RN-31 | Participa quien tiene costo real, cumple el margen y no queda bajo costo tras la comisión más alta; sin PIN ni forzado; control al cargar cada línea; sale solo, no vuelve solo; cambiar de categoría = sale | Parte categoría |
| RN-31 (último punto) | Descuento a mano que deja un renglón con oferta bajo el margen: avisar antes de aplicar | Verificar si 158 lo hizo; si no, acá (hueco 12) |
| RN-18 | Compite (cada unidad en una sola, la mejor para el cliente); disparador de cruzada habilitada = unidad en oferta; pesable como oferta por kilo; etiqueta con importe sin descuento; % truncado, sin redondeo a múltiplo; línea devuelta sola | Parte categoría |
| RN-25 | Margen por oferta (`oferta_margen_minimo_pb`), fórmula sobre costo | La fórmula |
| RF-16 | Cartel 80 mm; «en productos participantes»; aviso «Sacá el cartel» al terminar | Solo categoría |
| RF-57 | El anuncio dice «en productos participantes» (propuesta 0192, «Trazabilidad») | Solo categoría |
| RF-30 / RF-84 | Consultor, búsqueda y visor muestran el precio con el descuento | Solo categoría |
| RF-95 | La copia del celular no lleva este tipo; «Vender» sin sistema lo nombra | Verificar lo que dejó 158; como mínimo, excluir `CATEGORIA` de la copia |
| RN-30 / RN-21 | Encargado no la arma; aceptar producto = solo Dueño, sin PIN, auditado | Total |

### Casos de prueba
- CP-134 — 10 % y mínimo 10 %: A (700/1.000) queda en 900; B (900/1.000) afuera (necesita 990).
- CP-135 — costo de A a 850: A sale sola y avisa; la cargada conserva 900, otra que se sume paga 1.000 (también con ticket en espera).
- CP-146 — pack de 6 a 5.000 en la categoría: se cobra 5.000.
- CP-147 — el disparador de una cruzada aplicada no recibe el 10 %.

### Reglas de CLAUDE.md que aplican
- Centavos y puntos básicos, sin `float`; redondeo solo en `shared/dinero`.
- Auditoría en la misma transacción; offline (todo local); tablas de registro de solo agregado.
- Mouse además de teclado; diseño antes que código (ver «Estados sin lámina»).
- Migración solo hacia adelante; cartel por su cola, con adaptador falso.

## Lo que hoy existe
- Devolución: `pos/servicio/ofertas.go` `controlarDevolucionConOferta` obliga a devolver juntas las líneas con ajuste (salvo por kilo, ADR 0125): **la categoría tiene que quedar exceptuada**.
- `ofertas`: tipos `PRECIO|CANTIDAD|COMBO|CRUZADA` con ítems fijos (`oferta_item`), `dominio/piso.go` evalúa el conjunto, con costo estimado si falta. Acá el piso es por producto y sin estimado.
- `oferta.tipo` y los `CHECK` de 0039 exigen precio en todo lo que no es cruzada: hace falta migración (ver qué dejó 158).
- Comisiones: `comision_cobro` por cuenta, medio y cuotas, con vigencia (`TarifaVigente`). Carteles: `ofertas/dominio/cartel.go` y modelos por tipo.

## Fuera de alcance (y quién lo hace)
- Escalera y apagado bajo costo → T-NUE-158 / 157 (hechas).
- Descuento por monto (`AJUSTE` repartido, «le faltan $X», devolución recalculada, CP-136/137/144/145) → T-NUE-160.
- Sorteo → T-NUE-161. Encargado y celular: no arman este tipo.

## Dependencias
- Usa: competencia de ofertas y tipos de 157/158, costo real y categoría del catálogo, comisiones, carteles y cola.
- Deja para 160 (conviene que no dependa de «categoría»): el evaluador por producto (precio, costo real, %, margen, comisión → participa + motivo) sobre un universo que se le pasa (una categoría o todo el catálogo); `OFERTA_PARTICIPANTE`; la salida sola y la aceptación auditada; la lista «Quedan afuera» como componente; la comisión más alta vigente como dato de una sola fuente.

## Huecos y preguntas (ninguno bloquea; vale la recomendada)
| # | Pregunta | Opciones | Recomendación | ¿Propuesta? |
| :--- | :--- | :--- | :--- | :--- |
| 1 | «Comisión más alta cargada» | a) máximo vigente hoy entre cuentas activas, medios digitales, tarjeta 1 pago; sin filas = 0; b) también la informada por MP | a (la letra dice «cargada»); re-evaluar al cambiar una comisión | Sí, aclara |
| 2 | Motivo si fallan varias cosas (la lámina: Manteca «No cubre la comisión») | a) Sin costo cargado > No cubre la comisión > No llega a tu margen; b) todos | a, un motivo por fila | No |
| 3 | Cambian comisión o margen de la oferta, no costo ni precio | a) sale igual, solo; b) solo avisa | a | Sí, aclara |
| 4 | Cuándo quedan fijados los participantes | a) al activar entran los que cumplen (borrador: se recalcula); después, nuevos o recuperados piden «Sumarlo»; b) aceptar uno por uno | a. Al bajar el margen o subir el costo y volver: piden «Sumarlo» | No |
| 5 | Salida y vuelta a la categoría; producto dado de baja | a) se trata como nuevo; b) recupera | a | No |
| 6 | Qué productos cuentan | a) activos con precio de venta, incluidos pesables (piso sobre 1 kg); fuera precio libre, genéricos y la venta como pack (el producto suelto participa) | a | No |
| 7 | Truncado: por unidad o por línea | a) sobre el importe de la línea, como las cruzadas; el piso se mira por unidad o kg; b) precio unitario rebajado | a | No |
| 8 | Cruzada contra categoría en el disparador (RN-18 «la que más conviene») | a) las compara la competencia; si va la cruzada, el disparador no lleva %; sin complemento, sí lo lleva y lo pierde si la cruzada se aplica; b) nunca % en disparadores | a | No |
| 9 | Cuántas ofertas por categoría a la vez | a) se guardan y la pantalla avisa que se pisan (RN-18), gana la mayor; b) prohibir | a | No |
| 10 | Cambiar categoría o % de una activa con ventas | a) misma restricción que hoy (`modificarConVentas`): terminar y crear otra | a | No |
| 11 | Activar con 0 participantes / quedarse en 0 después | a) no activar; si queda en 0, sigue vigente sin aplicar y avisa «Sacá el cartel» | a | Sí, aclara |
| 12 | Aviso del descuento a mano (botón `D`) sin lámina | a) texto en el mismo modal antes de confirmar, sin bloquear ni cambiar el PIN; b) diferirlo | a, en 159 si 158 no lo hizo | No |
| 13 | Hasta cuándo se ve «Salió N producto» y la franja | a) estado mientras haya salidos sin aceptar; franja hasta abrir la ficha | a | No |
| 14 | Carteles que no son el vertical 80 mm | a) lámina 80 mm como modelo «Categoría»; A4/PDF y lote con los mismos textos en la maqueta actual; sin tira de estante ni horizontal | a | No |
| 15 | Botón «Publicar en WhatsApp» (está en la lámina) | a) la pieza muestra «10 % menos en <categoría>, en productos participantes», sin precios ni costos; b) deshabilitado | a | No |
| 16 | Rango del porcentaje | 0,01 % a 99,99 %, como la cruzada | ese | No |

## Estados sin lámina (para el diseñador)
- Ficha nueva/borrador (sin vender: sin «¿Conviene?» histórico ni «Cómo le fue»; con «Activar»); ficha terminada (solo lectura).
- Selector de categoría abierto; categoría sin productos; 0 participantes (error y vigente); ninguno afuera.
- Fila de un producto que volvió a cumplir (texto «Vuelve a cumplir» + «Sumarlo») y de uno salido con su fecha («subió el 20/12»); pack no se lista.
- Lista de afuera larga (desplazamiento) y aviso «se pisa con…».
- Caja: renglón con el descuento y ticket impreso (usar el renglón de oferta actual, con el título); aviso del hueco 12.
- Aviso al Dueño en Hoy de «salieron N productos» (hay franja en Ofertas, no en Hoy).

## Riesgos
- Devolución parcial bloqueada si no se exceptúa la categoría.
- «Sale solo» debe persistirse (no recalcular al vuelo): si no, el producto vuelve sin aceptación.
- Las unidades ya cargadas conservan precio aunque el producto haya salido: el recálculo del ticket no puede quitarles el ajuste.
- Costo que cambia por compra, edición, aumento masivo, grupo de precio o importador: todos los caminos tienen que re-evaluar.
- Apps viejas y copia del celular: un tipo desconocido no debe romper.
- Las cuatro ofertas actuales no cambian de comportamiento (regresión en competencia y devoluciones).
