# Análisis — T-PC6-02 Lista de reposición

## Tarea (del plan)
> RF-18 y RF-90 (armado y envío del pedido por `wa.me`). *Acepta:* escenario de HU-14 (y CP-70 según propuesta 0028).

Marcas: ninguna (10.6 sin pendientes bloqueantes). Modo `backend`: solo Go y API; pantalla diferida a `FRONTEND-PENDIENTE.md`.

## Alcance: Backend vs Pantalla diferida
- **Backend:** generación de lista de reposición por ventas recientes agrupada por proveedor (y grupo «Sin proveedor»); CRUD de `PEDIDO_PROVEEDOR` y `PEDIDO_PROVEEDOR_ITEM` en `BORRADOR` (cantidades en milésimas, `unidades_por_pack`, ítems sugeridos o manuales, `incluye_costos`); normalización de teléfono AR (`549...`), armado de texto y enlace `wa.me`, y paso a `ENVIADO` inmutable con fecha y usuario.
- **Pantalla diferida:** vista «Reposición y proveedores» (lista sugerida, edición, marca «Incluir último costo», botón `wa.me` / «Sin teléfono» + copiar texto), atajos si se definen en sección 5 y pruebas Playwright de HU-14 / CP-70.

## En alcance
| ID | Qué pide (resumen) | Parte de esta tarea |
| :--- | :--- | :--- |
| RF-18 | Lista de reposición basada en ventas + sugerencias IA. | Lista determinista por rotación de ventas agrupada por proveedor; sugerencias IA conversacionales quedan en T-PC6-09 (Hueco 2). |
| RF-90 | Pedido al proveedor por `wa.me` y comparación con compra. | Armado de borrador desde reposición, edición, `incluye_costos`, enlace `wa.me`, transición a `ENVIADO` inmutable (CP-70). |
| RN-05 | Stock opcional: apagado no bloquea ni descuenta. | Con `stock_control_global=false`, las ventas alimentan la reposición por rotación. |
| RN-21 | Acciones sensibles, PIN y auditoría. | Sin PIN ni entrada nueva en `LOG_AUDITORIA` (prop. 0028); rutas solo Dueño (`403` al Cajero, sec. 1.3). |
| RNF-03/12/14 | Offline, enteros, durabilidad. | Funciona 100 % sin internet; milésimas/centavos `int64`; `pedido_proveedor` enviado de solo agregado (7.2). |

### Escenarios de la etapa en curso y CP
- `@PC-6` HU-14 «Reposición por rotación» — ventas con stock desactivado alimentan la lista por más vendidos (Backend: dominio/API; Pantalla: diferida).
- `@PC-6` HU-14 «Pedido al proveedor desde la reposición» y **CP-70** — editar cantidad sugerida, enlace `wa.me/5491112345678` sin precios (o con último costo si se marca), pasa a `ENVIADO` inmutable con fecha y usuario; sin teléfono válido avisa sin teléfono y permite copiar texto (Backend: dominio/API; UI/copiado: diferido).

### Tablas 7.2 y reglas de CLAUDE.md
- **Ya existen:** `proveedor`, `producto`, `codigo_barra` (`0002`), `venta`, `item_venta` (`0006`), `usuario` (`0001`). No existen `controla_stock`/`stock_milesimas` (van en T-PC6-04).
- **Migración nueva (provisoria `0046`):** `pedido_proveedor` (`estado`: `BORRADOR|ENVIADO|RECIBIDO|ANULADO`, columna simple, no máquina de 7.4) y `pedido_proveedor_item` (`cantidad_sugerida_milesimas` NULL si manual). Triggers de solo agregado desde `ENVIADO` (en `BORRADOR` se edita/descarta). `COMPRA.pedido_id` va en T-PC6-03.
- **CLAUDE.md / Permisos:** centavos `int64`, milésimas, fechas UTC (`YYYY-MM-DDTHH:MM:SS.000Z`) y días en Argentina; solo Dueño en `permisos.Vedadas` (Cajero no ve costos, sec. 1.3 y prop. 0028); sin `float`; offline.

## Fuera de alcance (y quién lo hace)
- Pagos pendientes RF-43, pedido desde agenda, `COMPRA.pedido_id`, entregas parciales, paso a `RECIBIDO`/`ANULADO` y comparación pedido vs recibido (`@PC-6` HU-14 «Faltantes al recibir la compra», **CP-71**) → **T-PC6-03**.
- `controla_stock`, `stock_milesimas`, `Alt+S` y descuento al vender (`RF-19`, `RN-05`) → **T-PC6-04**.
- IA de listas de corredores (`RF-17`) → **T-PC6-01**.
- Borradores del Asistente IA (`RF-83`, `RN-24`, `armar_reposicion`, `ASISTENTE_ADJUNTO`) → **T-PC6-09**.
- Lista de compras offline con tildes en PWA (`RF-78`) → **T-AND2-03**.

## Dependencias
- **Usa tareas ya integradas en `main`:** catálogo/proveedores/compras (`0002`, `0011`), ventas (`0006`), usuarios/permisos (`0035`, `permisos.Vedadas`). No depende de T-PC6-01 ni de ninguna otra tarea pendiente de PC-6.
- **Deja preparado para:** **T-PC6-03** (`pedido_proveedor` y `pedido_proveedor_item`) y **T-PC6-09** (consulta de reposición sugerida).

## Huecos y preguntas
| # | Pregunta | Opciones | Recomendación | ¿Bloquea? |
| :--- | :--- | :--- | :--- | :--- |
| 1 | Ventana y fórmula de reposición (RF-18) | a) Período configurable (defecto 7 días, máx. 90), ventas confirmadas (o netas de devoluciones), sugerido = vendido en período para productos activos `NORMAL`/`PESABLE` b) Fijo 7 días sin parámetro | a (alineado a «Lista de Reposición Semanal» de HU-14 y flexible) | no |
| 2 | «+ sugerencias IA» de RF-18 vs RF-83 | a) T-PC6-02 cubre cálculo determinista por ventas y deja sugerencias IA al asistente de T-PC6-09 (`RF-83`) b) Agregar llamada LLM bajo `ia_module_enabled` (`POS_LLM=falso`) | a (no inventa flujo LLM no especificado en 10.5/RN-24; deja lectura lista para T-PC6-09) | no |
| 3 | Formato del texto `wa.me` (RF-90 / CP-70) | a) Encabezado comercio + fecha + ítems (`Nombre x N` o `N bultos x U` si `unidades_por_pack>1`; pesables en kg/g; si `incluye_costos`, suma último costo) armado en backend y guardado en `texto_enviado` b) Solo en frontend | a (asegura `texto_enviado` inmutable en BD y reutilizable en PWA) | no |
| 4 | Borradores simultáneos y grupo «Sin proveedor» | a) Múltiples `BORRADOR` permitidos, editables/descartables; ítems sin `proveedor_id` se agrupan aparte y piden proveedor para crear pedido b) Un solo `BORRADOR` por proveedor | a (evita rigidez innecesaria y respeta `proveedor_id` NOT NULL) | no |
| 5 | `unidades_por_pack` por defecto en ítem | a) Último pack de compra (o `codigo_barra` si único >1), sino `1`, editable b) Siempre `1` | a (consistente con `COMPRA_ITEM` y prop. 0028) | no |

## Riesgos
- Diseñar `pedido_proveedor` rígido dificultaría T-PC6-03 (entregas parciales y paso a `RECIBIDO`/`ANULADO`): respetar desde ahora columnas y 4 estados de 7.2.
- Exponer costos o rutas de reposición/pedidos al rol Cajero fuera de `permisos.Vedadas`.
