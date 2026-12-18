# Propuesta 0055 — Barra de Gestión en tres grupos

- Estado: aprobada (2026-12-18)
- Detectada en: análisis de pantallas y flujos pedido por el Dueño (2026-12-18)
- Sección del documento maestro: ninguna (el orden de la barra sale del lienzo; T-DIS-06 tanda 0, T-DIS-08)

## Motivo
La barra lateral nació con seis pantallas y hoy tiene nueve, todas al mismo nivel: Productos, Ofertas, Clientes, Compras, Cobros recibidos, Facturación pendiente, Conciliación, Control y Configuración. Con la propuesta 0053 serían once. Mezcla lo que se usa todos los días con lo fiscal y con lo que es solo del Dueño, y no hay nada que ayude a ubicarse.

## Texto actual
El documento maestro no lo define. Hoy (`lib/gestion.ts`, `NAV_GESTION`): la lista plana de arriba, en ese orden.

## Texto propuesto
Sin cambio en el documento maestro. La barra queda con tres rótulos chicos:

| Grupo | Pantallas | Cajero |
|---|---|---|
| **Día a día** | Productos · Clientes · Ofertas · Compras | ve Productos y Clientes |
| **Plata y facturas** | Cobros recibidos · Facturación pendiente · Conciliación | ve las dos primeras |
| **Dueño** | Informes · Asistente · Control · Configuración | ve Informes (solo Ventas) y Configuración |

- Un grupo sin pantallas visibles para el rol no se muestra.
- Los contadores (cobros nuevos, facturas pendientes, ofertas bajo el piso, pagos por vencer) siguen igual.
- El menú «Gestión» de la caja muestra los mismos grupos, en el mismo orden.
- Sin la propuesta 0053, el grupo «Dueño» queda con Control y Configuración.

## Impacto
- Requisitos / CP: ninguno. RN-21 (qué ve el Cajero) no cambia.
- Tareas del plan: misma tarea de diseño que las propuestas 0053 y 0054. El dibujo tiene que confirmar que las once pantallas y los tres rótulos entran sin desplazar a 1366×768 (hoy sobran unos 200 px de alto).
- Código ya hecho: `NAV_GESTION` suma el campo `grupo`; `BarraGestion.svelte` dibuja los rótulos; `gruposGestion` de `CajaPC.svelte` se arma desde `NAV_GESTION` (ver propuesta 0056, punto 1). Cambian las e2e que verifican el orden de la barra (`gestion-diseno-*`) y `gestion.cajero.test.ts`.
- Depende de: nada (mejora con la 0053).

## Alternativas
- **Solo separadores, sin rótulo**: menos texto, pero no explica qué es cada grupo.
- **Grupos plegables**: ahorran alto, pero esconden los contadores; no lo recomiendo.
- **Otro nombre para «Plata y facturas»**: «Cobros y facturas». Lo decide el Dueño.
