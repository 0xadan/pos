# Propuesta 0058 — Una sola versión de las pantallas que hoy están dos veces

- Estado: aprobada (2026-12-18)
- Detectada en: análisis de pantallas y flujos pedido por el Dueño (2026-12-18)
- Sección del documento maestro: ninguna (no cambia requisitos)

## Motivo
Tres funciones se abren desde dos lugares, cada lugar con su propio armado:

| Función | En la caja | En Gestión |
|---|---|---|
| Cola de etiquetas (RF-15) | `components/ModalEtiquetas.svelte` (`Alt+E`); para el Dueño suma la pestaña «Carteles» | `components/productos/ModalEtiquetas.svelte` («Etiquetas · N»), sin carteles |
| Cobro de cuenta (RF-21, ADR 0062) | `components/ModalCobroCC.svelte` (`Alt+W`): todos los medios | `components/clientes/ModalCobroCuenta.svelte`: solo Efectivo, con la nota «Para otro medio, usá la caja (Alt+W).» |
| Cobros recibidos (RF-80) | `VentanaCobrosRecibidos` + `PanelCobrosRecibidos` | `views/CobrosRecibidos.svelte` (460 líneas), con filtros y «Pausar la facturación» |

**Aclaración respecto del análisis del 2026-12-18:** al revisarlo en detalle, la duplicación es menor de lo que dije. Las dos colas de etiquetas ya comparten `ColaEtiquetas`, y los dos cobros de cuenta ya comparten las piezas de `components/cobrocc/`. Lo que está repetido es el armazón de cada modal (teclas, pie, estados) y, en cobros recibidos, la lista entera.

Lo que sí nota el que usa el sistema:
- Los carteles se imprimen desde la caja pero no desde Productos, que es donde el Dueño cambia los precios.
- Desde la ficha del cliente no se puede cobrar con transferencia, QR ni tarjeta: hay que volver a la caja, buscar de nuevo al cliente y cobrar ahí.
- El relevamiento del 2026-12-14 ya encontró diferencias entre las dos versiones del cobro de cuenta (pantalla 38) que hubo que corregir a mano.

## Texto actual
El documento maestro no define desde dónde se abre cada una.

## Texto propuesto
Sin cambio en el documento maestro. Tres decisiones, que se pueden aprobar por separado:

1. **Etiquetas:** un solo modal «Etiquetas y carteles» con la variante `caja` o `gestion`. Desde Productos el Dueño también ve la pestaña «Carteles».
2. **Cobro de cuenta:** un solo modal. Desde la ficha del cliente se abre con el cliente ya elegido y con todos los medios, igual que `Alt+W`. Requiere turno abierto, como hoy; sin turno, avisa «Abrí el turno para cobrar.».
3. **Cobros recibidos:** la ventana de la caja y la pantalla de Gestión usan la misma lista y la misma fila; la pantalla suma los filtros y la pausa.

## Impacto
- Requisitos / CP: ninguno nuevo. El punto 2 amplía lo que se decidió en T-DIS-06 (03-b: «Gestión cobra solo efectivo»): **es una decisión del Dueño**, porque el cobro es una de las cuatro pantallas que solo aprueba él. La idempotencia no cambia (`clave_solicitud`, ADR 0062). El lector en Clientes sigue ignorándose (RN-15), salvo dentro del modal si el medio lo pide.
- Tareas del plan: tres correcciones independientes. El punto 2 toca la zona `cobro` (riesgo alto: revisor-pagos y revisor-caja). Los puntos 1 y 3 son de riesgo bajo.
- Código ya hecho: los archivos de la tabla; `Clientes.svelte` (guarda del lector), `flujoCobroCC.svelte.ts`; e2e `gestion-diseno-b`, `etiquetas*`, `cobros-recibidos*`.
- Depende de: nada.

## Alternativas
- **Punto 2 sin cambio de alcance:** unificar solo el armazón y dejar que Gestión siga cobrando solo efectivo. Elimina el código repetido pero no el ir y venir.
- **No hacer nada:** es viable; las piezas de adentro ya son compartidas. El costo es mantener dos armazones por función.
