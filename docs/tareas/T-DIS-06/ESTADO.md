# Estado — T-DIS-06 Diseño «Mostrador»: pantallas de gestión

| Campo | Valor |
| :--- | :--- |
| Fase actual | cerrada |
| Próximo paso | Lado a lado de las pantallas de gestión contra el lienzo; relevamiento con Fable; bocetos del rol disenador para lo que no tiene artboard; plan y parada del Dueño |
| Plan aprobado | sí (2026-12-14): 01-relevamiento.md §(e) (tanda 0 en serie + carriles A Productos, B Clientes y Compras, C Configuración, D Cobros recibidos y Facturación pendiente) |
| Commit base | 25ab04e (el registro se abrió en 8757fb4, sobre 573a1cc) |
| Etapa | Rediseño |
| Marcas | método de T-DIS-04/05: relevamiento lado a lado, Opus programa, Fable compara, carriles en paralelo |

## Decisiones del Dueño (2026-12-14)
1. Alcance: todo como el diseño, incluidas funciones nuevas (barra lateral con contadores, búsqueda y filtros de Productos, saldo corrido y nº de ticket en la cuenta del cliente, «Reintentar ahora» en Facturación pendiente) con 3 API chicas (`codigo_principal` y filtro `tipo` en `GET /api/productos`; `venta_numero_ticket` en movimientos del cliente; `POST /api/fiscal/pendientes/{id}/reintentar`). Afuera: etiqueta impresa (papel; modelos de PC-5), «Pagada / A pagar» en Compras (sin dato ni requisito), casilla «Actualizar el costo» (RF-65 lo actualiza siempre). Se respetan las [REGLA] del relevamiento (sin nombre de quien transfiere, «Dados de baja» en lugar de «Sin rubro», rubro fijo por categoría, segmentado de tipo de producto, «Sin tope»).
2. Bocetos aprobados como referencia: `../pos-rediseno/t-dis-06/bocetos/` (42; LEEME-1 y LEEME-2).
3. Configuración en 12 secciones (las 8 del lienzo + Impresión, Balanza, Tope anual y Opciones), una por vez con menú lateral.
4. Detalles: Cobros recibidos y Facturación pendiente entran al menú Gestión de la caja; «Aumento masivo»; insignia roja «Debe $… · pasó el límite»; «Guardar · PIN» en Configuración; ×1,25 a 1920; «Categorías y rubros» y «Exportar a la balanza» dentro de Productos.
5. Método de T-DIS-04: tanda 0 en serie, carriles en worktrees, Opus programa, Fable compara, revisores, suite completa.

6. Cierre (2026-12-14): se mantiene «Pausar la facturación · PIN» en Cobros recibidos; se acepta JS 247.316 B / CSS 13.222 B como nueva base.

## Bitácora
| Fecha | Quién | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-14 | Claude Code | F0 | Dueño: «dale, arrancá T-DIS-06». Registro creado |
| 2026-12-14 | Claude Code | F2 | Inventario (44 pantallas), relevamiento de Fable, 42 bocetos del rol disenador; plan y decisiones 1–5 aprobados |
| 2026-12-14 | Claude Code | F3–F5 | Tanda 0 + API, carriles A–D con comparador Fable, integración, revisión F4 (alcance, seguridad, fiscal, caja) y correcciones, verificación: e2e 461 en verde |
| 2026-12-14 | Claude Code | F7 | Cerrada con aprobación del Dueño |
