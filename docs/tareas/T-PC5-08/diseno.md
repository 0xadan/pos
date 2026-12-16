# Diseño — T-PC5-08 Conciliación del mes

Bocetos en `../pos-rediseno/bocetos/T-PC5-08/project/<Nombre>.dc.html`; PNG en `../pos-rediseno/bocetos/T-PC5-08/render/<Nombre>.png` (1366×768). Generador: `gen/gen.py`. Render: `make lienzo FRONTEND=/home/arod/Projects/pos/frontend LIENZO=../pos-rediseno/bocetos/T-PC5-08 PANTALLAS="…"`. **Aprobado por el Dueño el 2026-12-16** con los ajustes de abajo, ya aplicados.

| Artboard | Estado |
| :--- | :--- |
| `Conciliacion` | «Todos», dos CUIT, 9 para revisar |
| `ConciliacionCuit` | Filtro por un CUIT: las variantes que faltan, incluidas las dos de Nota de Crédito |
| `ConciliacionBien` | Mes con todo bien («Nada para revisar.») |
| `ConciliacionTope` | Tres CUIT: tope al 96 %, al 84 % y sin tope |
| `ConciliacionOtroMes` · `ConciliacionNC` · `ConciliacionDevoluciones` · `ConciliacionCuentas` | Las otras cuatro pestañas |
| `ConciliacionVacia` | Mes sin datos |
| `ConciliacionError` · `ConciliacionMesInvalido` | No cargó · 400 del contrato |
| `ConciliacionDescargando` · `ConciliacionDescargado` · `ConciliacionErrorDescarga` | Paquete del mes |

Base: `FacturacionPendiente` (esqueleto de gestión), `ConfigTopeAnual` de T-DIS-06 (tarjeta por CUIT), `CobrosRecibidos` (tabla con botones por fila), `Control` (segmentado, panel de error, «✓ Descargado»). Guía: 2.1, 3.1, 3.2, 3.3, 3.4 (barra), 3.8, 3.9, 3.10, §7 «Desplegable».

## Decisiones
1. Página de Gestión con ítem nuevo «Conciliación» después de «Facturación pendiente».
2. Mes en desplegable; CUIT en chips («Todos» + uno por CUIT, con guiones).
3. Una tarjeta por CUIT: nombre, CUIT, insignia («✓ Todo bien» / «! N para revisar»), Facturado (debajo «NC − $…» solo si hubo), Facturado con C, Cobrado digital, Tope anual (insignia de Configuración › Tope anual + barra + «$X de $Y») y «Descargar CSV» en cada tarjeta (no depende del filtro).
4. Aclaración del tope una sola vez, bajo las tarjetas, con el texto del contrato.
5. El resto va en cinco pestañas (segmentado) con su cantidad: Para revisar, Facturado en otro mes, Notas de Crédito, Devoluciones, Última consulta. Solo se desplaza la tabla.
6. Para revisar: una línea por tipo + «Venta 0412» debajo; botones con los nombres del maestro («Facturar», «No es venta», «Revisar») y una flecha «›» porque solo navegan. Con un CUIT elegido se saca la columna CUIT.
7. No se muestran `en_tramite_centavos`, cantidades de facturas ni el medio del pago (el contrato no trae medio ni cuenta en la inconsistencia).
8. Paquete: el botón pasa a «Descargando…» y a «✓ Descargado» (como T-PC4-05); si falla, aviso rojo. «Cargando» no se dibujó (es local): mismo criterio que `Control`.
9. Combinaciones nuevas: barra de 16 de alto dentro de la tarjeta (la guía la trae de 20 en `Informe`); segmentado de cinco opciones con ancho según el texto.

## Decisiones del Dueño (2026-12-16)
1. Ítem propio «Conciliación» en el menú de Gestión.
2. Abre con el mes anterior hasta el día 10; después, con el mes en curso.
3. «Facturar ›» solo navega; queda con la flecha.
4. El rótulo es «Facturado con C» (antes «Pedidas con C»).
5. El aviso de mes inválido se deja.
6. Devoluciones: el estado de la NC va a venir del backend (corrección pendiente); la trabada dice «! Nota de Crédito trabada».
7. Textos de «Última consulta» aprobados: «✓ Al día», «! Sin internet», «✕ Hay que reconectarla», «Todavía no consultó».
8. Con cuatro CUIT o más las tarjetas se pliegan (sin dibujar).
9. «24 h» va.
