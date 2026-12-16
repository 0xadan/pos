# Diseño — T-PC6-06 Auditoría

Bocetos en `../pos-rediseno/bocetos/T-PC6-06/project/<Nombre>.dc.html`; PNG en `../pos-rediseno/bocetos/T-PC6-06/render/<Nombre>.png` (1366×768). Generador: `gen/gen.py` + `gen/base.py` (la misma copia que T-PC6-05). Render: `make lienzo FRONTEND=/home/arod/Projects/pos/frontend LIENZO=../pos-rediseno/bocetos/T-PC6-06 PANTALLAS="…"`. **Para aprobar** (nada aprobado todavía).

| Artboard | Estado |
| :--- | :--- |
| `Auditoria` | Hoy, 7 acciones; la devolución de HU-15 (Ana, autorizó Dueño) |
| `AuditoriaDetalle` | Esa fila desplegada con sus pares clave/valor |
| `AuditoriaFiltro` | Esta semana + «Devolución» + «Ana» |
| `AuditoriaFiltroAccion` · `AuditoriaFiltroUsuario` | Listas abiertas (rótulos propuestos; «Lucas · De baja») |
| `AuditoriaOtroRango` · `AuditoriaFechaError` | Otro rango · 400 de fechas |
| `AuditoriaVerMas` | Fin de la página con «Ver más» |
| `AuditoriaVacia` · `AuditoriaError` | Sin acciones · no cargó, con «Reintentar» |
| `AuditoriaCajero` | Gestión con un Cajero: sin «Control» |

Base: `Conciliacion` (ítem propio en Gestión, segmentado, tabla con botón por fila), `Control` de T-PC4-05 (chips de período, «Usuario», «Autorizó», «—»), `RentabilidadFecha` (Otro rango y su error), `DeudoresVacia`/`DeudoresError`, `ConfigCajero`, `Productos`. Guía: 2.1, 3.1 (chico, secundario), 3.2 (chips, segmentado), 3.4, 3.5, 3.8, 3.9, 3.10, §7 «Desplegable».

## Decisiones
1. **Dónde vive:** pestaña «Auditoría» (la que abre) de la página «Control» de Gestión, junto a «Precios desactualizados · 14» de T-PC6-05 (motivo en su `diseno.md`, decisión 1). El Cajero no ve el ítem; si entra por la dirección, el aviso rojo con el texto del 403.
2. **Filtros en una fila:** chips «Hoy · Ayer · Esta semana» y «Otro rango» (el componente del informe de control) a la izquierda; desplegables «Acción» y «Usuario» con etiqueta a la derecha. Cambiar uno recarga la lista.
3. **Tabla:** Fecha («16/12 10:05») · Acción (600, sin insignia) · Usuario · Autorizó («—» si no hubo) · Dispositivo · chico «Detalle ⌄». Del más nuevo al más viejo. No se muestran `entidad` ni su id.
4. **Detalle:** se abre debajo de la fila (fila en `seleccion`, bloque en `suave`), varias a la vez. Un par por clave, en el orden que llega: etiqueta + valor. Regla única para todas las acciones: `*_centavos` como importe y sin el sufijo; `*_id` sin el sufijo; verdadero/falso como «Sí/No»; una lista, un renglón por elemento con «·»; lista vacía o nulo no se muestra; el resto, tal cual llega (por eso se ve «VENTA» o «EFECTIVO»). Sin detalle, el botón queda apagado.
5. **Rótulo de la clave:** guiones bajos a espacios y mayúscula inicial, más una tabla chica para las que llevan acento («Devolución», «Sin nota de crédito»).
6. **Usuario** lista también los dados de baja con la insignia neutra «De baja»; filtra por quien hizo la acción, no por quien autorizó.
7. **«Ver más»** al final de la lista (secundario de 48, centrado); desaparece en la última página.
8. Vacío con la cabecera de la tabla; error en lugar de la tabla, los filtros quedan. «Cargando» no se dibujó (es local). Los demás 400 no se alcanzan desde la pantalla.
9. Combinaciones nuevas: fila desplegable dentro de una tabla; lista de desplegable abierta (`shadow-desplegable`, opciones de 48, la elegida en `seleccion` con «✓»).

## Rótulos propuestos (código → texto; un código sin rótulo se muestra con la regla de la decisión 5)
`DEVOLUCION_REGISTRADA` Devolución · `DESCUENTO_MANUAL` Descuento · `RECARGO_MANUAL` Recargo · `CAJON_ABIERTO` Cajón sin venta · `FIADO_SOBRE_LIMITE` Fiado sobre el límite · `COBRO_DIGITAL_MANUAL` Cobro a mano · `TICKET_CANCELADO` Ticket cancelado · `ITEM_BORRADO` Ítem borrado · `RETIRO_CAJA` Retiro · `INGRESO_CAJA` Ingreso · `PAGO_PROVEEDOR` Pago a proveedor · `TURNO_ABIERTO` Apertura de caja · `CIERRE_X` Cierre X · `CIERRE_Z` Cierre Z · `PRECIO_CAMBIADO` Cambio de precio · `COSTO_CAMBIADO` Cambio de costo · `TICKET_REIMPRESO` Reimpresión de ticket · `CIERRE_REIMPRESO` Reimpresión de cierre · `CONFIGURACION_CAMBIADA` Cambio de configuración · `USUARIO_CREADO` Usuario nuevo · `PIN_RECHAZADO` PIN incorrecto. El catálogo real tiene unas 45; el resto se rotula igual en `modo: frontend`.

## Textos del contrato o de la entrada (tal cual)
«La fecha desde no puede ser posterior a la fecha hasta.» (contrato) · «No hay acciones en ese período.» (entrada, con punto final) · «Ana», «Dueño», «Caja PC» y el detalle `motivo: Vencido`, `monto_centavos: 120000` (ejemplo del contrato; las demás claves son las reales de `devolucion.go`).

## Preguntas
1. Detalle tal cual llega: se ven códigos como «VENTA» y «EFECTIVO», y «Total: No». ¿Alcanza o querés un detalle escrito por acción? Sugerencia: alcanza por ahora; lo otro son unas 45 plantillas.
2. ¿Los rótulos propuestos van? «Cajón sin venta» repite el del informe de control.
3. ¿Hace falta la columna «Dispositivo» mientras haya una sola caja? La entrada la pide; quedó.
4. Textos míos, ¿van?: «Auditoría», «Autorizó», «Detalle», «Ver más», «Todas», «Todos», «De baja», «No se pudo cargar la auditoría.».
