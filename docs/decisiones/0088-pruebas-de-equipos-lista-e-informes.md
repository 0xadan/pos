# ADR 0088 — Pruebas de impresora y cajón desde la pantalla, subir una lista y datos nuevos de Informes

- Estado: aceptada (2026-12-23, Dueño delegado), backend
- Tarea: T-PC6-22 (backend pendiente del rediseño)

## Impresora y cajón

- `GET /api/impresora/estado`, `POST /api/impresora/prueba` y `POST /api/impresora/cajon`, solo el Dueño.
- El estado solo mira que la ruta de `POS_IMPRESORA` sea un dispositivo de caracteres (o FIFO): no lo abre ni le escribe. Con `POS_IMPRESORA=falso` responde encontrada.
- Los envíos van en el momento, por el mismo adaptador que los workers (un solo cerrojo), con plazo total de 8 s. **Nunca pasan por el outbox**: si fallan, nada se reintenta y el cajón no se abre solo más tarde.
- El cajón pide el PIN del Dueño **siempre** (también con el Dueño verificado), y audita `CAJON_ABIERTO` con `origen: "configuracion"` y la conexión probada si el pulso salió o pudo salir. `cajon_pin` (2 o 5) no se guarda.
- La prueba de papel es la de `pos-server prueba-impresora`: sin PIN, sin pulso.

## Balanza

- `GET /api/balanza/plu/estado` lee el archivo exportado. `actualizada` es la fecha del archivo: la exportación no reescribe lo que no cambió, así que es la última vez que cambió la lista.
- El tipo de balanza ya se cambia con `PUT /api/configuracion/balanza`, que rechaza un formato que no existe. Hoy hay uno solo (`generico-1`).

## Subir una lista

- `POST /api/productos/importar` usa el importador StarPOS (columnas `nombre` y `precio`; opcionales `referencia`, `barra`, `costo`, `iva`, `categoria_nombre`, `marca_nombre`, `activo`), con su tope de 10 MiB.
- Nunca actualiza lo que ya existe. Una fila sin referencia ni código de barras se reconoce por nombre, así repetir el archivo no duplica.
- Límites: no lee Excel (`.xlsx` y `.xls` responden «Guardalo como CSV»: convertir celdas numéricas a centavos y códigos sin perder dígitos no es simple). Un producto dado de baja se vuelve a crear si está en el archivo. Una referencia del archivo igual a la de otro producto se toma como ese producto y no se carga.

## Informes

- Hora pico: ventas netas por hora argentina, con el mismo criterio que el informe (la devolución resta en su hora). Se toma la franja de dos horas seguidas que empieza en una hora con ventas; empate, la más temprana; a las 23 es 22 a 24. `null` sin ventas o sin neto positivo. El porcentaje es sobre el neto del período, con tope 100 %.
- `cobros` por medio: pagos aprobados de las ventas del período. Una devolución no suma ni resta; un medio devuelto entero aparece con monto 0 y sus cobros.
- Mapa: `margen_sobre_costo_pb` = (vendido − costo) ÷ costo del período, bruto como en la ficha (`dinero.MargenSobreCosto`); `null` sin ventas o sin costo. La clasificación y sus umbrales siguen sobre el margen neto.
