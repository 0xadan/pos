# T-DIS-04 — API para los modales (rama `t-dis-04-api`)

Contratos JSON para los carriles del frontend. Todo en centavos `int64`, fechas UTC. Sin migraciones.
Tipos TS: `informesApi.ts`, `devolucionesApi.ts`, `etiquetasApi.ts` y `teclado.ts` (campos opcionales; no se tocó ningún componente).

## 1. Informe (§13)

`GET /api/informes/ventas?desde&hasta` suma:

```json
{ "tickets": 4, "ventas_centavos": 2500000, "devoluciones_centavos": 120000, "neto_centavos": 2380000,
  "ticket_promedio_centavos": 625000, "dias": [...], "medios": [...], "productos": [...], "rubros": [...] }
```

- `ticket_promedio_centavos` = `ventas_centavos / tickets` con `dinero.MultiplicarDividir` (mitad lejos de cero); 0 sin ventas. Usa lo **vendido** (bruto), no el neto: las devoluciones no bajan el promedio por ticket.
- TS: `InformeVentas.ticketPromedioCentavos?: number`.

`POST /api/informes/ventas/imprimir`, cuerpo `{"desde":"2026-12-05","hasta":"2026-12-05","vista":"dia|medio|producto|rubro"}`:

- 200 `{"impreso":true}`.
- 400 `datos_invalidos` (período o vista inválidos, JSON roto).
- 409 `no_disponible` «No se pudo imprimir el informe. Revisá la impresora y probá de nuevo.» (o «No hay impresora para el informe.»).
- Imprime totales (Ventas, Vendido, Devoluciones, Neto, Ticket promedio) y las filas de la vista, en el orden del JSON. Un solo corte, sin pulso de cajón, sin outbox y sin reintento. Usa la misma `POS_IMPRESORA` y el mismo ancho que las etiquetas. La lectura termina antes de imprimir. Golden: `testdata/escpos/informe-{medio,producto,vacio}-{42,48}`.
- TS: `crearClienteInformes(api).imprimir(vista, {desde, hasta})`.

## 2. Ventas (§14)

`GET /api/ventas?desde&hasta&numero_ticket&total_centavos&limite`: cada venta suma

```json
{ "...": "...", "medios": ["EFECTIVO", "QR"], "factura": "EN_TRAMITE" }
```

- `medios`: pagos `APROBADO` de la venta con monto > 0 (sin pendientes, rechazados, anulados ni devoluciones), sin repetir, en el orden `EFECTIVO, TRANSFERENCIA, QR, TARJETA, FIADO`; `[]` si no hay ninguno.
- `factura`: el peor estado de sus comprobantes (facturas tipo 11 y NC tipo 13, sin los `Descartado`) y de su pedido de facturación abierto:
  - `RECHAZADA`: alguna factura o NC `RechazadaARCA`;
  - `CON_ERROR`: alguna `PendienteCAE` sin emisión `PENDIENTE` ni `EN_PROCESO` (en `ERROR` o cerrada con incidente: `conflicto_cae`, `pv_cambiado`, `vencido`; mismo criterio que `EmisionesAbiertas` de Facturación pendiente), o el `VentaFacturacionPedida` en `ERROR`;
  - `REINTENTANDO`: el evento abierto ya tuvo un intento fallido (`EN_PROCESO` con intentos > 1 o `PENDIENTE` con intentos > 0);
  - `EN_TRAMITE`: alguna factura o NC `PendienteCAE` con su emisión en marcha, o el pedido todavía sin procesar;
  - `FACTURADA`: todas las facturas con CAE (incluye `ConNCParcial` y `AnuladaConNC`; una NC con CAE no suma);
  - `SIN`: ninguna de las anteriores.
- `factura_omitida`: `true` solo si un `VentaFacturacionPedida` de la venta se cerró con `omitido_receptor` (algún pago quedó sin factura a propósito); si no, el campo no viene. No cambia `factura`: es un aviso aparte para el frontend. TS: `VentaResumen.facturaOmitida?: boolean`.
- `total_centavos`: total exacto (`total_final_centavos`), con AND con los demás filtros. Si no es un entero > 0: 400 `datos_invalidos` «El importe no es válido.». Para «un entero busca por número **y** por importe», el frontend hace las dos consultas y une los resultados.
- La página sale en 2 consultas: lista + medios en una, conteo fiscal en otra (una fila por comprobante con `EXISTS` sobre su emisión: varios eventos abiertos no cuentan de más). Hay prueba que lo cuenta.
- TS: `VentaResumen.medios?`, `VentaResumen.factura?: FacturaVentaListado`, `listarVentas({ totalCentavos })`.

## 3. Etiquetas (§17)

`GET /api/etiquetas`: cada etiqueta suma

```json
{ "...": "...", "pesable": false, "precio_centavos": 480000, "precio_anterior_centavos": 450000 }
```

- `precio_centavos`: precio de venta, o por kg en un PESABLE; `null` sin precio fijo.
- `precio_anterior_centavos`: `valor_anterior` del último cambio de `PRECIO` (o de `PRECIO_KG` en un pesable) en `historial_precio`. Vale `null` si la etiqueta es `MANUAL`, si no hay historial, si el historial no tenía anterior o si el anterior es igual al actual.
- TS: `Etiqueta.pesable?`, `precioCentavos?`, `precioAnteriorCentavos?`.

## 4. Ayuda (§18)

`GET /api/caja/teclado`: cada atajo suma `"tema"` y `"corto"`, y la respuesta suma `"temas"`:

```json
{ "atajos": [{ "accion": "cobrar", "tecla": "Espacio", "modo": "escaneo", "descripcion": "Cobrar", "etapa": "PC-1",
               "tema": "venta", "corto": "Cobrar" }],
  "temas": ["venta", "cobro_panel", "turno_dinero", "otros"], "...": "..." }
```

- Temas del lienzo: Venta, Cobro y panel, Turno y dinero, Otros.
- `corto` es el texto del lienzo. Algunas acciones comparten `corto` y van en una sola fila: ↑/↓ «Moverse por las líneas» y Alt+1…5 «Pestañas del panel».
- Las teclas de etapas posteriores conservan `etapa` (PC-4, PC-6) y se ven atenuadas.
- TS: `Atajo.tema?: TemaAyuda`, `Atajo.corto?`, `ConfigTeclado.temas?`.
- **Desvío**: `tema` y `corto` no están en `config/atajos.json`, sino en el catálogo de `shared/atajos`, junto a `descripcion`. Están en `catalogo.go` y en el vector compartido `testdata/teclado/catalogo.json`. Motivo: `atajos.json` solo guarda `{acción: tecla}` con un formato estricto v1 que edita Configuración, y las descripciones tampoco viven ahí. Ponerlos en el archivo obligaba a cambiar el formato y el editor. Validación: prueba de que cada acción tiene un tema permitido y un `corto` de hasta 24 letras, y de que las teclas del cobro van en `cobro_panel`.

## 5. API a confirmar

| Ítem | Estado |
| :--- | :--- |
| `rubro_id` en `POST /api/caja/ticket/producto-rapido` | **No existe.** Hoy exige `categoria_id`. No hay una «categoría por defecto del rubro»: elegir una es una regla nueva. Sin backend, el frontend puede usar `GET /api/rubros` para las píldoras y mandar la primera categoría activa de ese rubro según `GET /api/categorias`. Ojo: los rubros del lienzo (Bebidas, Limpieza…) no existen en la semilla, así que las píldoras tienen que salir de la API. |
| Previa del ajuste | **Hecho.** `POST /api/caja/ticket/ajustes/previa`, con el mismo cuerpo que `/ajustes` (`tipo`, `alcance`, `item_id`, `modo`, `valor`; el PIN y la descripción se ignoran). Responde 200 `{"total_actual_centavos","ajuste_centavos","total_nuevo_centavos"}`, con el ajuste con signo. Usa la regla del dominio (`Venta.AgregarAjuste` sobre una copia, RN-08). No guarda, no pide PIN y no audita. Errores iguales a los de `/ajustes`: 400 `datos_invalidos`, 409 `sin_turno` o `ticket_vacio`. |
| `GET /api/caja/cierres` sin turno | **Ya existe.** No exige turno; lo cubre la prueba de contabilidad posterior al Z. Responde una **lista** `[{turno_id, apertura, cierre, diferencia_centavos}]` (`?limite=1` → `[0].cierre`); vacía si no hay cierres. |
| Consultor por nombre | **Hecho.** `GET /api/caja/consultor?q=<texto>` funciona sin turno y no escribe nada. Busca como «artículo»: nombre, marca o código. Misma forma que `GET /api/caja/busqueda`: `{"resultados":[…],"hay_mas":bool}`; un `q` faltante o corto da 400 `datos_invalidos`. `GET /api/caja/consultor/{codigo}?origen=` no cambia. |
| Motivo de devolución | **Obligatorio** en el dominio: de 1 a 500 caracteres después del trim. Sin motivo: 400 «Ingresá un motivo de hasta 500 caracteres para registrar la devolución.». La píldora tiene que mandar su texto, y «Otro», lo escrito. |

## Pruebas

- Go: dominio (ticket promedio, filas de la vista, resumen de factura, orden de medios, precio anterior); hardware (golden ×6, falla y un solo envío); integración SQLite (lista con 8 estados fiscales y conteo de consultas); HTTP (informe e impresión, ventas, etiquetas, teclado, previa, consultor).
- Vitest: `src/lib/tecladoTemas.test.ts`.
- Resultados: `go test ./...`, `make lint` y `make test` en verde; Vitest con 98 archivos y 3257 pruebas.

## Correcciones F4 (backend)

- Fiscal: una `PendienteCAE` trabada (sin emisión abierta: `ERROR` o cierre con `conflicto_cae`, `pv_cambiado`, `vencido`) ahora es `CON_ERROR`; antes salía `EN_TRAMITE` y `CON_ERROR` era casi inalcanzable para la emisión.
- `REINTENTANDO` solo con un intento fallido (`EN_PROCESO` > 1, `PENDIENTE` > 0), también para el pedido.
- Las NC (tipo 13) `PendienteCAE` y `RechazadaARCA` cuentan para el peor estado; una NC con CAE no suma a `ConCAE`.
- Conteo por comprobante con `EXISTS` (sin `JOIN` que duplique filas con varios eventos abiertos).
- `medios`: `p.monto_centavos > 0` además de `APROBADO`. Es defensivo: los pagos de devolución tienen `venta_id` nulo (CHECK de 0007), así que esa mutación no se puede matar.
- Nuevo `factura_omitida` (contrato arriba). Mientras no exista otra vía para facturar el pago omitido, el aviso queda aunque después se facture a mano.
- Pruebas: `TestListarVentas_CorreccionesF4` (14 casos), 3 casos nuevos en `TestResumirFactura`, `factura_omitida` en `TestHTTPVentas_MediosFacturaYTotal`. Mutaciones muertas a mano: `>`→`>=` en los dos reintentos, `p.estado = 'APROBADO'`→`1=1`, sin `PedidoConError`, `Pendientes` con CAE, `Rechazadas` con CAE, sin `!abierta`, solo tipo 11.
- Resultados: `go test ./...`, `go vet`, staticcheck, eslint, Vitest de `devolucionesApi` y svelte-check en verde.
