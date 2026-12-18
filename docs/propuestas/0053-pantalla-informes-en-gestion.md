# Propuesta 0053 — Pantalla «Informes» en Gestión (sección 11)

- Estado: aprobada y aplicada (2026-12-18, v3.15)
- Detectada en: análisis de pantallas y flujos pedido por el Dueño (2026-12-18)
- Sección del documento maestro: 11 (filas «Informes», «Analítica» y «Asistente»)

## Motivo
Los informes del Dueño hoy se abren solo desde la caja, como modales del grupo «Otros» del menú «Caja y cierres» (`CajaPC.svelte`, `gruposCaja`):
- Informe de ventas (`Alt+Z`, RF-64, CP-42).
- Informe de control (RF-76).
- Rentabilidad y mapa de productos (RF-22).
- Mermas y consumo (RF-51).
- Asistente (RF-82).

Consecuencias:
- Para mirar cómo va el negocio hay que estar parado en la pantalla de venta.
- No tienen dirección propia: no se puede volver a un informe con «atrás» ni llegar desde otra pantalla (por ejemplo, de Control a Rentabilidad).
- En la fase Android habría que rehacerlos, porque un modal de 1.200 px de ancho no entra en un celular.
- El menú de la caja carga 21 opciones, y 5 no son de la caja.

El documento maestro ya los trata como pantallas (sección 11: «Informes», «Analítica»), pero no dice dónde viven.

## Texto actual
Sección 11:
> | Informes | Ventas por día/medio/producto/rubro, exportación | PC-1 |

> | Analítica | Ranking, rentabilidad neta real/estimada, mapa de productos, mermas, exportación por CUIT | PC-5 |

> | Asistente | Conversación, datos usados, borradores creados e historial; botón visible en el menú | PC-5/PC-6 |

## Texto propuesto
Sección 11:
> | Informes | Pantalla de Gestión con pestañas: **Ventas** (por día/medio/producto/rubro, exportación), **Control** (aperturas de cajón, anulaciones y descuentos por usuario, RF-76), **Rentabilidad** (ranking, rentabilidad neta real/estimada y mapa de productos, RF-22) y **Mermas** (RF-51). El Cajero ve solo «Ventas». `Alt+Z` abre «Ventas» desde la caja | PC-1/PC-4/PC-5 |

> | Analítica | Vive en la pantalla «Informes» (pestañas Rentabilidad y Mermas); exportación por CUIT | PC-5 |

> | Asistente | Conversación, datos usados, borradores creados e historial; entrada propia en Gestión, solo para el Dueño | PC-5/PC-6 |

Historial de decisiones (10.3): una fila «Los informes del Dueño y el Asistente salen del menú de la caja y pasan a Gestión (propuesta 0053)».

## Impacto
- Requisitos / CP: no cambia ningún RF ni CP. CP-42 (el CSV es igual a la pantalla) sigue igual. RN-21 se mantiene: las rutas de Control, Rentabilidad, Mermas y Asistente siguen vedadas al Cajero.
- Tareas del plan: una tarea de diseño nueva (a numerar). Pasa por `modo: diseno` y `/pos:disenar` antes de programarse. Conviene hacerla antes de T-AND1-01, porque la PWA reutiliza estas pantallas.
- Código ya hecho:
  - Los cuerpos ya están separados de sus modales (`CuerpoControl`, `CuerpoRentabilidad`, `CuerpoMapa`, `CuerpoMermas`): se montan en la pantalla nueva sin reescribirlos.
  - `lib/gestion.ts`: ruta `#/informes/<pestaña>` y `#/asistente`; `VEDADAS_AL_CAJERO` suma el asistente.
  - `modalesCaja`: salen las banderas `informeControl`, `rentabilidad`, `mermas`, `mermaBaja` y `asistente` (5 de las 21).
  - «Dar de baja» de Mermas usa el lector en su campo de código (RN-15): en Gestión se instala con `instalarLector`, como en Productos.
  - Sin cambios de backend ni de API.
- Depende de: nada. Las propuestas 0054 y 0055 dependen de esta.

## Alternativas
- **A. `Alt+Z` sigue abriendo el modal de ventas en la caja** (recomendada): el cajero mira las ventas del día sin salir de la caja; el mismo cuerpo se usa en la pestaña. Las otras cuatro salen del menú.
- **B. `Alt+Z` navega a `#/informes/ventas`**: una sola superficie, pero saca al cajero de la caja con un ticket abierto.
- **C. Dejar todo como está** y solo sumar enlaces desde Gestión: no resuelve el problema del celular ni achica el menú.
