# ADR 0088 — Pruebas de impresora y cajón desde la pantalla, subir una lista y datos nuevos de Informes

- Estado: aceptada (2026-12-23, Dueño delegado), backend
- Tarea: T-PC6-22 (backend pendiente del rediseño)

## Impresora y cajón

- `GET /api/impresora/estado`, `POST /api/impresora/prueba` y `POST /api/impresora/cajon`, solo el Dueño.
- El estado solo mira que la ruta de `POS_IMPRESORA` sea un dispositivo de caracteres (o FIFO): no lo abre ni le escribe. Con `POS_IMPRESORA=falso` responde encontrada.
- Los envíos van en el momento, por el mismo adaptador que los workers (un solo cerrojo), con plazo total de 8 s. **Nunca pasan por el outbox**: el sistema no reintenta nada. Se manda una prueba del panel a la vez: a las demás, 409, sin encolarse delante del ticket de una venta.
- **[Persona], sin verificar:** probar en la TM-T20II real, sin papel o con la tapa abierta, si acepta los bytes y los saca después. Si los guarda, una prueba o un pulso de cajón podrían salir al reponer el papel aunque la pantalla ya haya avisado otra cosa.
- El cajón pide el PIN del Dueño **siempre** (también con el Dueño verificado), y audita `CAJON_ABIERTO` con `origen: "configuracion"` y la conexión probada si el pulso salió o pudo salir. Si además falla la auditoría, el aviso solo afirma que se abrió cuando el envío fue completo. `cajon_pin` (2 o 5) no se guarda.
- La prueba de papel es la de `pos-server prueba-impresora`: sin PIN, sin pulso.

## Balanza

- `GET /api/balanza/plu/estado` lee el archivo exportado. `actualizada` es la fecha del archivo: la exportación no reescribe lo que no cambió, así que es la última vez que cambió la lista.
- El tipo de balanza ya se cambia con `PUT /api/configuracion/balanza`, que rechaza un formato que no existe. Hoy hay uno solo (`generico-1`).

## Subir una lista

- `POST /api/productos/importar` usa el importador StarPOS (columnas `nombre` y `precio`; opcionales `referencia`, `barra`, `costo`, `iva`, `categoria_nombre`, `marca_nombre`, `activo`), con su tope de 10 MiB y además 20.000 filas (413, sin cargar nada).
- Los importes se leen a la argentina (`dinero.ParsearImporteAR`): «1.200» son mil doscientos; lo ambiguo («1,200.50») es error de la fila. El importador StarPOS no cambia.
- Nunca actualiza lo que ya existe. Una fila sin referencia ni código de barras se reconoce por nombre, así repetir el archivo no duplica. Dos filas sin código con el mismo nombre y distinto precio van las dos a errores. Una fila con un código de barras nuevo y el nombre de un producto que no tiene código es ese producto (no se duplica y el código no se le agrega: se carga en la ficha).
- Límites: no lee Excel (`.xlsx` y `.xls` responden «Guardalo como CSV»: convertir celdas numéricas a centavos y códigos sin perder dígitos no es simple). Un producto dado de baja se vuelve a crear si está en el archivo. Una referencia del archivo igual a la de otro producto se toma como ese producto y no se carga.

## Informes

- Hora pico: ventas netas por hora argentina, con el mismo criterio que el informe (la devolución resta en su hora). Se prueban las 23 franjas de dos horas seguidas (de 0-2 a 22-24); empate, la que empieza con ventas y después la más temprana. Consecuencia: si una venta se devuelve en la hora siguiente, la franja que termina antes de la devolución puede ganar (venta 17 h devuelta 18 h: «16 a 18»). `null` sin ventas o sin neto positivo. El porcentaje es sobre el neto del período, con tope 100 %.
- `cobros` por medio: pagos aprobados de las ventas del período. Una devolución no suma ni resta; un medio devuelto entero aparece con monto 0 y sus cobros.
- Mapa: `margen_sobre_costo_pb` = (vendido − costo) ÷ costo del período, bruto como en la ficha (`dinero.MargenSobreCosto`); `null` sin ventas, sin costo o si alguna línea del producto no tenía costo congelado (se habría estimado con el margen). La clasificación y sus umbrales siguen sobre el margen neto.
