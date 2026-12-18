# Propuesta 0054 — Reordenar el menú «Caja y cierres»

- Estado: aprobada (2026-12-18)
- Detectada en: análisis de pantallas y flujos pedido por el Dueño (2026-12-18)
- Sección del documento maestro: ninguna (el documento no define los grupos del menú; salen del dibujo CajaCierres, T-DIS-05)

## Motivo
El menú tiene 21 opciones en 4 grupos. El grupo «Otros» junta ocho cosas sin relación: Cierres, Informe de ventas, Informe de control, Rentabilidad, Mermas y consumo, Asistente, Etiquetas y Ayuda. Cuando un grupo se llama «Otros», el cajero tiene que leerlo entero para encontrar algo.

## Texto actual
El documento maestro no lo define. Hoy (`CajaPC.svelte`, `gruposCaja`):

| Grupo | Opciones |
|---|---|
| Dinero de la caja | Retiro · Ingreso · Pago a proveedor · Abrir cajón |
| Ventas | Consultar ventas · Reimprimir último · Cobro de cuenta · Consultar precio |
| Turno | Fondo fijo · Declaración · Cierre X · Cierre Z · Notas |
| Otros | Cierres · Informe de ventas · Informe de control · Rentabilidad · Mermas y consumo · Asistente · Etiquetas · Ayuda |

## Texto propuesto
Sin cambio en el documento maestro. El menú queda así (con la propuesta 0053 aplicada):

| Grupo | Opciones |
|---|---|
| Dinero de la caja | Retiro · Ingreso · Pago a proveedor · Abrir cajón |
| Ventas | Consultar ventas · Reimprimir último · Cobro de cuenta · Consultar precio · Etiquetas · Informe de ventas |
| Turno | Fondo fijo · Declaración · Cierre X · Cierre Z · Cierres anteriores · Notas |

- «Cierres» pasa a «Turno» y se llama «Cierres anteriores» (hoy el nombre no dice que es la reimpresión, `F6`).
- «Ayuda» sale del menú: ya tiene su botón propio en la cabecera (el del teclado) y la tecla `H`.
- Quedan 16 opciones y ningún grupo «Otros».
- Ninguna tecla cambia.

## Impacto
- Requisitos / CP: ninguno. Los atajos de la sección 5 no cambian.
- Tareas del plan: va en la misma tarea de diseño que la propuesta 0053.
- Código ya hecho: `gruposCaja` en `CajaPC.svelte`; el panel de teclas (`filasTeclas`) y la ayuda `H` no cambian. Las e2e que abren opciones por `menu-item-<id>` siguen andando porque los identificadores no cambian; cambian las que cuentan o comparan el menú entero (`caja-diseno-*`).
- Depende de: propuesta 0053 (sin ella, los cuatro informes del Dueño no tienen adónde ir).

## Alternativas
- **Dejar «Ayuda» también en el menú**: una opción más, por si el cajero no reconoce el botón del teclado.
- **Sin la 0053**: renombrar «Otros» a «Informes» y pasar Cierres a «Turno», Etiquetas a «Ventas». Mejora el nombre pero el menú sigue con 20 opciones.
