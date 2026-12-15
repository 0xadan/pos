# Análisis — T-PC5-01 Ofertas en caja

## Tarea (del plan)
> Precio, combo, cantidad y vigencia aplicados al escanear, convivencia con la agrupación de RF-60; venta cruzada con aviso en caja (RF-84), piso de margen (RN-25) y simulador (RF-85 b) (RF-14, RN-18). *Acepta:* CP-26, CP-58 a CP-61 y escenario "La oferta se aplica en caja" de HU-11.

Marcas: ninguna. Modo backend: **hay parte de backend** (Go + API); la pantalla va a `FRONTEND-PENDIENTE.md`.

## En alcance
| ID | Qué pide (resumen) | Parte de esta tarea |
| :--- | :--- | :--- |
| RF-14 | Oferta como entidad (productos, precio/combo, cantidad, cruzada, vigencia, margen mín.); caja aplica al escanear; no se guarda bajo piso | Backend: dominio, tablas, guardado con piso, aplicación en el ticket. ABM visual diferido |
| RF-60 | Agrupar escaneos iguales: mismo precio unitario **y misma oferta** | Hoy `AgregarProducto` no agrupa si `OfertaID != nil`: hay que ajustarlo (ver hueco 2) |
| RF-84 | Aviso de venta cruzada: 1 a la vez, no suena, no con cobro abierto; se registra mostrado/aceptado | Backend: calcular aviso candidato, registrar en `OFERTA_AVISO`, agregar complemento. Tarjeta/botón/recuadro: diferido |
| RF-85 (b) | Simulador: margen $ y %, costo real/estimado, ventas extra para igualar. (a) y "resultado real" **no** | Solo el simulador (calculo + endpoint sin guardar) |
| RN-18 | Precio/regla por oferta vigente, la línea guarda `oferta_id`; cruzada = `AJUSTE` sobre el complemento; quitar disparador quita el ajuste; sin IA | Total |
| RN-25 | Piso `costo_total × pb/10000`; descuento máximo seguro truncado; bajo piso solo con PIN + `OFERTA_BAJO_PISO`; marca "costo estimado"; aviso si el costo sube | Total (el aviso por costo: ver hueco 9) |
| RN-21 / RN-08 | `OFERTA_BAJO_PISO` (PIN Sí, auditoría Sí); ajustes como líneas `AJUSTE` | Se respetan |

### Escenarios de la etapa en curso (`@PC-5`, HU-11)
- "La oferta se aplica en caja": 2 yogures, ticket $3.500, venta con `oferta_id` (lo pide el *Acepta*).
- "Venta cruzada con piso de margen" y "No se guarda una oferta por debajo del piso": la lógica es de esta tarea (no están en el *Acepta*, pero RF-84/RN-25 sí); se verifican por API/dominio.
- Fuera: "Crear y compartir" (`@AND-3`), "Publicar desde la PC" (T-PC5-02), "Combo sugerido" (T-PC5-12).

### Casos de prueba del *Acepta*
- CP-26 oferta 2x$3.500 aplicada y venta asociada. CP-58 descuento máximo seguro (piso 15%, un centavo más no cumple). CP-59 quitar disparador quita el ajuste y el total vuelve al normal. CP-60 costo sube: aviso al Dueño, la oferta sigue vigente. CP-61 aviso y descuento sin internet ni IA.

### Reglas de CLAUDE.md que aplican
Dinero en centavos `int64`, cantidades en milésimas, puntos básicos; sin `float`. Redondeo solo en `shared/dinero`. Dominio sin importar adaptadores; módulo `ofertas` (hoy solo `doc.go`). Offline primero (sin IA ni red). Auditoría + PIN del Dueño (RN-21). Migración nueva numerada (reservar con `reservar.py`; la última es 0037). Registros de solo agregado: `item_venta`. Toda función por API. Cada prueba cita su ID.

## Fuera de alcance (y quién lo hace)
- Pantalla de ABM, simulador visual, tarjeta de aviso, recuadro pesable, tecla/ayuda `H` → diferido (`FRONTEND-PENDIENTE.md`).
- Diseñador de imagen, texto IA, WhatsApp → T-PC5-02. Carteles A4 → T-PC5-03. Fotos → T-PC5-04.
- Rentabilidad neta, ranking, comisiones → T-PC5-06. Alerta de costo por boleta (RF-41/72) → T-PC5-09.
- Combos sugeridos (RF-85 a), resultado real de la oferta al terminar la vigencia (RF-85 b, segunda frase) → T-PC5-12. Ofertas en borrador por IA → T-PC6-09.

## Dependencias
- Usa: `ItemVenta.OfertaID`, `TieneAjuste`, `AJUSTE` y anulación por ítem (`pos/dominio/ticket.go`, `ajustes.go`); `item_venta.oferta_id` existe **sin REFERENCES** (0006, con triggers de solo agregado); costos y precios de `catalogo`; PIN del Dueño (`pos/servicio/pin.go`) y `shared/auditoria`; `features.json` → `oferta_margen_minimo_pb` = 1500 (ya existe).
- Deja: `oferta` y `oferta_item` (7.2), `oferta_aviso` y el cálculo de piso/simulador para T-PC5-02, 03, 12 y T-PC6-09.

## Huecos y preguntas (propuesta conservadora; ninguno impide planificar)
| # | Pregunta | Opciones | Recomendación | ¿Bloquea? |
| :--- | :--- | :--- | :--- | :--- |
| 1 | ¿Qué es "vigente"? Estado y borde del rango | a) `ACTIVA` y `desde ≤ ahora ≤ hasta` con reloj inyectado, sin job que cambie estado; b) job que pasa a `FINALIZADA` | a; `BORRADOR` nunca se aplica; finalizar a mano sin PIN; la API recibe instantes UTC (el frontend resuelve fin de día en Buenos Aires) | no |
| 2 | ¿Cómo se representa PRECIO / CANTIDAD / COMBO en la línea? RN-18 solo define el `AJUSTE` para cruzada, y `TieneAjuste` hoy impide agrupar | a) todo como precio unitario (no divide exacto en 2x$3.501); b) PRECIO = precio unitario; CANTIDAD y COMBO = líneas a precio normal con `oferta_id` + `AJUSTE` de oferta; c) todo como `AJUSTE` | b, y la agrupación admite un `AJUSTE` de oferta (solo el descuento propio del cajero impide agrupar) | no (lo fija el arquitecto) |
| 3 | Dos ofertas vigentes para el mismo producto | a) la más nueva; b) la que más ahorra; c) rechazar al activar | a, una sola oferta por línea; el guardado devuelve aviso de solape | no |
| 4 | Cruzada: ¿cuántas veces y con qué cantidad? | a) veces = mín(⌊disparador/cant. requerida⌋); descuento por juego completo; b) una vez por ticket | a; si la cantidad del complemento es menor a la de la oferta, descuento proporcional truncado (nunca a favor del descuento); tope = descuento configurado | no |
| 5 | Descuento fijo vs porcentaje (`descuento_centavos`/`descuento_pb`) | a) exactamente uno; b) ambos | a, validar al guardar | no |
| 6 | ¿Qué productos admiten oferta? Genéricos son precio libre | a) genéricos no; pesables solo en PRECIO y como complemento de cruzada; CANTIDAD/COMBO solo unidades | a (RN-06 pesables por gramos) | no |
| 7 | Costo faltante (sin real ni estimado RN-17) al calcular el piso | a) rechazar; b) tratar como bajo piso (exige PIN, detalle "sin costo"); c) guardar marcada | b | no |
| 8 | "Margen %" del simulador: ¿sobre costo o sobre precio? Y "ventas más para ganar lo mismo" | a) sobre costo (igual que la fórmula de RN-25), etiquetado; ventas extra = ⌈M0/M1⌉−1, con M1 ≤ 0 → "no alcanza" | a, conjunto mínimo como unidad de venta | no |
| 9 | CP-60: ¿dónde queda el aviso de oferta bajo piso por costo que sube? 7.2 no define tabla | a) derivado: `GET` de ofertas con marca `bajo_piso`, recalculado al leer, más evento en outbox al cambiar el costo (RF-65 / catálogo); b) tabla de avisos nueva (cambia el maestro) | a; sin desactivar la oferta; la alerta por boleta IA es de T-PC5-09 | no |
| 10 | Guardar o activar: ¿cuándo se evalúa el piso y cómo se fuerza? | a) en cada guardado y en `BORRADOR→ACTIVA`; forzar con `forzar_bajo_piso` + PIN del Dueño, auditar `OFERTA_BAJO_PISO` (detalle: oferta, margen, piso) | a | no |
| 11 | RF-84: ¿cuándo cuenta "mostrado" y "aceptado"? ¿Reaparece el aviso descartado? | a) mostrado = POST del frontend, una vez por oferta y venta; aceptado = al tocar "Agregar"; sin reaparecer | a; el backend no devuelve aviso con cobro abierto ni con complemento ya agregado | no |
| 12 | Ticket abierto cuando la oferta vence o se activa | a) se evalúa al agregar o cambiar cantidad; las líneas ya puestas se mantienen | a | no |
| 13 | Descuento propio del cajero sobre una línea con oferta | a) permitido, como `AJUSTE` aparte (RN-08) | a | no |
| 14 | `item_venta.oferta_id` sin FK: ¿rehacer la tabla? | a) dejar sin FK y validar en servicio, con índice; b) reconstruir `item_venta` (trigger de solo agregado) | a | no |
| 15 | ¿El ABM por API (crear/editar/activar/finalizar) es de esta tarea? El plan no tiene otra | a) sí, solo API (RF-14, RN-25 lo necesitan para guardar) | a | no |

## Riesgos
- Tocar la agrupación de RF-60 puede romper `ticket_test.go` y `sumar_item_test.go`; cubrir con pruebas de tabla.
- Sumar `AJUSTE` por oferta afecta informes, devoluciones y la Nota de Crédito (prorrateo RN-08): comprobar que ya los toleran y no adelantar T-PC5-06.
- Tabla `oferta` nueva con `created_at/updated_at/deleted_at` (maestro, 7.2); `oferta_id` se escribe al crear la línea y los triggers impiden cambiarlo después.
