# Plan — T-PC5-08 Exportación mensual por CUIT y conciliación del mes

Modo backend, sin migración. Decisiones: `docs/decisiones/0056-conciliacion-mes-contador.md`.

## Archivos
- `fiscal/dominio/conciliacion.go`: `Conciliar` (lógica pura), mes en hora argentina.
- `fiscal/adaptadores/sqlite/conciliacion.go`: `DatosConciliacion` (solo `SELECT`).
- `fiscal/servicio/conciliacion.go`: `Conciliador` (JSON de pantalla, CSV de RF-48, ZIP del mes).
- `fiscal/adaptadores/http/conciliacion.go` y cableado en `cmd/server/main.go`; rutas vedadas al Cajero en `shared/permisos/rutas.go`.

## Contrato de la API (importes en `*_centavos`; solo lectura; Dueño)
- `GET /api/fiscal/conciliacion?mes=AAAA-MM[&cuit=11 dígitos]` → 200
  `{mes, cuit, aclaracion_tope, cuits:[{cuit, razon_social, facturas_centavos, notas_credito_centavos, facturado_centavos, facturado_por_c_centavos, cobrado_digital_centavos, facturas_cantidad, notas_credito_cantidad, tope:{tope_anual_centavos|null, facturado_12_meses_centavos, en_tramite_centavos, nivel, porcentaje_pb|null}|null}], inconsistencias:[{tipo, cuit, fecha, detalle, monto_centavos, monto_comprobante_centavos|null, acciones:[facturar|marcar_no_es_venta|revisar], pantalla:comprobantes|contingencia|cobros_recibidos|devoluciones, pago_id?, venta_id?, venta_numero?, cobro_recibido_id?, comprobante_id?, devolucion_id?}], facturado_en_otro_mes:[{cuit, pago_id?, monto_centavos, comprobante_id, fecha_comprobante}], notas_credito:[{comprobante_id, cuit, fecha_comprobante, numero, factura_asociada, monto_centavos}], devoluciones:[{id, venta_id, venta_numero, cuit, fecha_hora, monto_centavos, digital_devuelto_centavos, pago_facturado, notas_credito, nota_credito_estado: null|"con_cae"|"en_tramite"|"trabada"}], ultima_consulta_cuentas:[{cuenta_id, cuit, nombre, ultima_consulta_en, estado_consulta}]}` (listas nunca `null`).
- `GET /api/fiscal/exportacion/comprobantes?mes=&cuit=` → 200 `text/csv` (CUIT obligatorio).
- `GET /api/fiscal/exportacion/paquete?mes=[&cuit=]` → 200 `application/zip`.
- Errores: 400 `datos_invalidos` (mes o CUIT mal formados, CSV sin CUIT), 401 sin sesión, 403 Cajero.

## Pruebas
`fiscal/servicio/conciliacion_test.go` (CP-68, CP-69, borde de 24 h, descartado, cuenta corriente imputada, cobro vinculado), `fiscal/dominio/conciliacion_test.go` (mes y UTC−3), `fiscal/adaptadores/http/conciliacion_test.go` (contrato).

## Pantalla diferida
La pantalla de conciliación y los botones de descarga: `docs/tareas/FRONTEND-PENDIENTE.md`.

## Plan de pantalla (modo frontend, 2026-12-17)
Manda el dibujo Almacén del mismo nombre (`../pos-rediseno/almacen/project/Conciliacion*.dc.html`, ADR 0076, `docs/diseno/GUIA-ALMACEN.md`); los PNG Mostrador de `bocetos/T-PC5-08/render/` solo dicen qué estados hay. Sin teclas nuevas ni cambios en `H` ni en `config/atajos.json`. La pantalla **solo lee y navega**: no hay ningún `POST`, `PUT` ni PIN. El dinero llega en centavos enteros y se muestra con `formatearPantalla` (`$1.250,50`, `$20.000`). Solo el Dueño la ve.

### Tanda 0: corrección de backend (sin zona; `internal/fiscal`, sin migración)
La pidió el Dueño al aprobar el diseño. Además, el dibujo muestra «Venta 0412», que es el número de ticket, y el contrato trae solo `venta_id`.
- **`devoluciones[].nota_credito_estado`**: `null` sin NC, o `"con_cae"`, `"en_tramite"` o `"trabada"`. Si hay varias NC, gana la peor (`trabada` > `en_tramite` > `con_cae`). `trabada` es una NC `RechazadaARCA` o `PendienteCAE` de más de 24 h desde su alta (el mismo criterio de H16, `pendienteVencido`). `en_tramite` es una `PendienteCAE` de 24 h o menos. `con_cae` es una NC con CAE. Se conserva `notas_credito` (la cantidad).
- **`venta_numero`** (el `numero_ticket`): va en `inconsistencias[]` (se omite sin venta) y en `devoluciones[]`.
- **Archivos.**
  - `fiscal/dominio/conciliacion.go`: `DevolucionConc` suma `NCs []ComprobanteConc` (estado y alta), `EstadoNC string` y `VentaNumero int64`. `Referencia` suma `VentaNumero`. `EntradaConciliacion` suma `NumerosVenta map[int64]int64`. Una función pura `estadoNCDevolucion(ncs, ahora)`, y `Conciliar` completa los dos campos.
  - `fiscal/adaptadores/sqlite/conciliacion.go`: una consulta lee las NC de las devoluciones del mes (`devolucion_nc` ⋈ `comprobante_fiscal` ⋈ `devolucion` por `d.fecha_hora`). Otra lee los números de venta: `SELECT id, numero_ticket FROM venta WHERE id IN (SELECT value FROM json_each(?1))`, con los ids que ya juntó. Solo `SELECT`.
  - `fiscal/adaptadores/http/conciliacion.go`: `devolucionSalida` suma `VentaNumero` y `EstadoNC *string` (`json:"nota_credito_estado"`; `null` sin NC). `inconsistenciaSalida` suma `VentaNumero int64` (`json:"venta_numero,omitempty"`).
- **Pruebas que fallan primero.**
  - `dominio/conciliacion_test.go` → `TestEstadoNCDevolucion`, de tabla:
    - sin NC da "";
    - una con CAE da `con_cae`;
    - pendiente de 23 h y de 24 h justas da `en_tramite`;
    - pendiente de 25 h da `trabada`;
    - rechazada da `trabada`;
    - con CAE + rechazada da `trabada`;
    - con CAE + pendiente reciente da `en_tramite`.
  - `servicio/conciliacion_nc_trabada_test.go`: `TestConciliacion_H16_NCTrabadaEsInconsistencia` suma `quieroEstadoDev` en cada caso: `trabada`, `trabada`, `en_tramite`, `en_tramite`, `con_cae`. En `TestConciliacion_CP68_…`, la devolución sin NC tiene `EstadoNC` "", y el rechazado y la devolución traen el `numero_ticket` de su venta.
  - `http/conciliacion_test.go` → `TestConciliacion_HTTP_DevolucionEstadoNC`: la clave `nota_credito_estado` está presente (`null` sin NC y `"trabada"` con la NC rechazada); `venta_numero` sale en la inconsistencia de pago y en la devolución, y no sale en la de un cobro recibido.
- **Contrato, versión que vale desde esta tanda:** `devoluciones:[{id, venta_id, venta_numero, cuit, fecha_hora, monto_centavos, digital_devuelto_centavos, pago_facturado, notas_credito, nota_credito_estado: null|"con_cae"|"en_tramite"|"trabada"}]` e `inconsistencias:[{…, venta_id?, venta_numero?, nota_credito?, comprobantes?}]`. El resto no cambia. Se actualiza el comentario del contrato en `http/conciliacion_test.go` y la línea del contrato de arriba.

### Tanda 1: zona `pantalla-conciliacion` (más el registro de la ruta)
| Archivo | Cambio |
| :--- | :--- |
| `src/lib/conciliacionApi.ts` | Tipos en camelCase y `parsearConciliacion(json)`, con listas vacías si faltan. Arma las URLs con `URLSearchParams`: `urlConciliacion(mes, cuit?)`, `urlCsvComprobantes(mes, cuit)` y `urlPaquete(mes, cuit?)`. `crearClienteConciliacion(api)` hace `obtener(mes, cuit?)` con `api.pedir`. `descargarPaquete(fetch, url)` devuelve `{ blob, nombre }` y toma el nombre de `Content-Disposition`; si la respuesta no es 2xx, tira `ErrorApi`. |
| `src/lib/conciliacionVista.ts` | Funciones puras, sin DOM (detalle abajo). |
| `src/views/Conciliacion.svelte` | Cabecera «Conciliación del mes», con «Descargar paquete del mes» a la derecha. Desplegable de mes y chips de CUIT. Tarjetas, aclaración del tope y pestañas con su tabla (lo único que se desplaza). Usa `crearVigencia` para descartar respuestas viejas. Ignora el lector con sonido de error y `AvisoLector` «En esta pantalla no se puede escanear.», como `CobrosRecibidos`. |
| `src/components/conciliacion/TarjetaCuit.svelte` | Nombre, CUIT con guiones e insignia. Facturado, con «NC − $…» debajo solo si `notasCreditoCentavos > 0`. «Facturado con C» y «Cobrado digital». Tope: `insigniaTope(nivel, pb)` de `lib/configuracionVista`, una barra de 16 de alto y «$X de $Y»; sin tope, «— Sin tope» y «Falta cargar el tope». Enlace «Descargar CSV» con `download`, que pasa a «✓ Descargado» con `crearMarcaDescarga` (`lib/informeControl`). Tiene una variante `plegada`. |
| `src/components/conciliacion/PestanasConciliacion.svelte` | Segmentado de cinco opciones con ancho según el texto (decisión 9), con las clases de `marco/Segmentado` (no se toca ese archivo), `role="tablist"`. |
| `src/components/conciliacion/TablaRevisar.svelte`, `TablaOtroMes.svelte`, `TablaNotasCredito.svelte`, `TablaDevoluciones.svelte`, `TablaCuentas.svelte` | Una por pestaña, sobre `TablaGestion` y `FilaGestion`, con las columnas y anchos del `.dc.html`. Los botones de fila son `.boton-fila` con el texto y una flecha «›» (ícono de trazo); al tocarlos llaman a `irA(destino)`. |
| `src/components/conciliacion/BotonPaquete.svelte` | «Descargar paquete del mes», «Descargando…» (deshabilitado) y «✓ Descargado». Hace blob → `URL.createObjectURL` → `<a download>` → `revokeObjectURL`. |
| `src/lib/gestion.ts` | `PantallaGestion` suma `'conciliacion'`. Se agrega `{ id: 'conciliacion', texto: 'Conciliación', href: '#/conciliacion' }` después de «Facturación pendiente», sin contador. `navGestionPara('CAJERO')` también la saca y `pantallaPermitida('conciliacion', 'CAJERO')` da `false`. `hashAlVolver('conciliacion', …)` da siempre `'#/'`: el mes en la ruta no es una subpantalla. |
| `src/stores/ruta.svelte.ts`, `src/App.svelte` | La ruta `conciliacion` lleva a `<Conciliacion />` dentro de `MarcoGestion`. |

**Ruta.** `#/conciliacion[/<AAAA-MM>[/<cuit>]]`. Sin mes, la vista reemplaza el hash por `mesPorDefecto(ahora)`. El desplegable y los chips cambian el hash; la carga sale de `ruta.partes`. El mes **no se valida en el frontend**: lo valida el backend con su 400, y así se llega a `ConciliacionMesInvalido`. Un CUIT que no está entre los chips pasa a «Todos». Los chips salen de `cuits[]` de la respuesta «Todos» del mismo mes, que se guarda: con un CUIT elegido, la respuesta trae solo ese.

**`conciliacionVista.ts`:**
- **`mesPorDefecto(ahora)`**: toma el día en `America/Argentina/Buenos_Aires`. Del 1 al 10 da el mes anterior; si no, el mes en curso (decisión 2 del Dueño).
- **Meses.** `opcionesMes(ahora, elegido?)` da los últimos 24 meses, del más nuevo al más viejo; suma el elegido si es válido y quedó afuera. `textoMes('2026-11')` da «Noviembre 2026».
- **`cuitConGuiones('20123456789')`** da «20-12345678-9»; si no tiene 11 dígitos, devuelve el texto tal cual, y vacío da «—».
- **`textoInconsistencia(i)`** da `{ titulo, detalle }`:

  | `tipo` | Título | Con `notaCredito` |
  | :--- | :--- | :--- |
  | `sin_comprobante` | «Pago sin factura» | |
  | `pendiente_vencido` | «Factura en trámite hace más de 24 h» | «Nota de Crédito en trámite hace más de 24 h» |
  | `rechazado` | «Factura rechazada por ARCA» | «Nota de Crédito rechazada por ARCA» |
  | `descartado` | «Factura descartada por el Dueño» | |
  | `cobro_sin_factura` | «Cobro recibido sin factura» | |
  | `monto_distinto` | «Factura por otro monto» | |
  | `devolucion_sin_nc` | «Devolución sin Nota de Crédito» | |
  | `doble_comprobante` | «Pago con dos facturas» | |
  | `cuit_distinto` | «Factura de otro CUIT» | |
  | desconocido | `detalle` del backend | |

  El detalle es «Venta 0412» si hay `ventaNumero` (con `numeroVenta`); en `monto_distinto` agrega « · factura por $9.000» (`montoComprobanteCentavos`). Sin venta, no hay detalle.
- **`etiquetaAccion`**: `facturar` da «Facturar», `marcar_no_es_venta` da «No es venta» y `revisar` da «Revisar».
- **`destinoAccion(i)`**:

  | `pantalla` | Va a |
  | :--- | :--- |
  | `contingencia` | `#/facturacion-pendiente` |
  | `cobros_recibidos` | `#/cobros-recibidos/<cobroRecibidoId>` |
  | `comprobantes` o `devoluciones`, con venta | `{ caja: { ventaId, dia: fecha } }`: abre Alt+T con esa venta (tanda 3) |
  | `comprobantes`, sin venta y con cobro recibido | `#/cobros-recibidos/<id>` (es donde está la factura del cobro) |
  | `comprobantes`, sin venta ni cobro (cuenta corriente) | `{ caja: null }`: Alt+T sin venta |

  Nunca devuelve una llamada a la API.
- **`insigniaCuit(n)`**: con 0 da «✓ Todo bien» (`exito`); si no, «! N para revisar» (`aviso`). `n` cuenta las inconsistencias con ese `cuit`.
- **Tope.** `anchoBarra(pb)` da un porcentaje acotado entre 0 y 100, sin `float` en importes; con `null` no hay barra. `textoTopeMontos(t)` da «$6.420.000 de $10.200.000».
- **`textoNC(c)`** da «− $4.500» (signo «−» y espacio).
- **`estadoDevolucion(d)`**:

  | Caso | Texto | Tono |
  | :--- | :--- | :--- |
  | `con_cae` | «✓ Con Nota de Crédito» | `exito` |
  | `trabada` | «! Nota de Crédito trabada» | `aviso`, como el dibujo |
  | `en_tramite` | «… Nota de Crédito en trámite» | `info` (sin dibujo) |
  | sin NC y con `pagoFacturado` | «! Sin Nota de Crédito» | `aviso` |
  | sin NC y sin `pagoFacturado` | «Sin factura» | `neutra` |

  La CUIT vacía se muestra «—».
- **`estadoConsulta(c)`**: `OK` da «✓ Al día»; `SIN_CONEXION`, «! Sin internet»; `TOKEN_RECHAZADO`, «✕ Hay que reconectarla»; sin `ultimaConsultaEn`, «Todavía no consultó» con la fecha «—».
- **Fechas.** `diaCorto('2026-11-03')` da «03/11». `fechaHoraBA(iso)` da «09/11 10:42» en hora argentina.
- **Pestañas.** `rotuloPestana(nombre, n)` da «Para revisar · 9», o el nombre solo con 0. «Última consulta» no lleva número.
- **`plegarTarjetas(nCuits, cuitElegido)`** da `true` con 4 o más CUIT y «Todos» (decisión 8).

**Estados (sin dibujo de «Cargando», como `Control`).** En la primera carga se ven la cabecera, el mes y los chips, sin tarjetas. Al cambiar de mes o de CUIT quedan los datos anteriores hasta que llega la respuesta. Un 400 muestra un `AvisoGestion` rojo con el `mensaje` del backend, el desplegable en error «✕ Elegí un mes», sin tarjetas y con el botón del paquete deshabilitado. Otro error, o sin conexión, muestra «✕ No se pudo cargar la conciliación.» con «Reintentar». Si falla el paquete, aparece el aviso rojo «No se pudo descargar el paquete.» con ✕ y los datos quedan. El 403 lo maneja `alSinPermiso`, como hoy.

`data-testid`:
- `conciliacion-mes`, `conciliacion-cuits` (los `Chips` dan `-todos` y `-<cuit>`), `boton-paquete` y `conciliacion-aviso`;
- por tarjeta: `tarjeta-cuit` (`data-cuit`), `cuit-insignia`, `cuit-facturado`, `cuit-nc`, `cuit-facturado-c`, `cuit-cobrado`, `cuit-tope` y `cuit-csv`;
- pestañas: `pestana-revisar`, `-otro-mes`, `-nc`, `-devoluciones` y `-cuentas`;
- filas: `fila-inconsistencia` (`data-tipo`), `accion-<accion>`, `fila-otro-mes`, `fila-nc`, `fila-devolucion` (`dev-estado`) y `fila-cuenta` (`cuenta-estado`).

**Vitest (fallan primero):**
- `src/lib/conciliacionVista.test.ts` (HU-12 @PC-5, RF-89, CP-68):
  - **mes por defecto:** 2026-12-10 23:59 de BA (`2026-12-11T02:59Z`) da 2026-11; 2026-12-11 00:00 de BA da 2026-12; 2027-01-05 da 2026-12; 2026-03-01 da 2026-02;
  - `opcionesMes` da 24 meses en orden, y un elegido viejo queda incluido;
  - la tabla de `tipo` × `notaCredito`, incluidos los dos de T-PC6-13 y el desconocido;
  - el detalle de `monto_distinto` da «Venta 0388 · factura por $9.000»;
  - `destinoAccion` en cada caso de la tabla, incluido HU-12: el cobro de $5.000 da `#/cobros-recibidos/<id>`;
  - `insigniaCuit`, `anchoBarra` (con 9600 da 96, con 12000 da 100 y con `null` no hay barra) y `textoTopeMontos`;
  - `textoNC` da «− $26.000»;
  - `estadoDevolucion`, con los 5 casos;
  - `estadoConsulta`, con los 4;
  - `cuitConGuiones`, `diaCorto`, `fechaHoraBA` (borde a las 03:00Z), `rotuloPestana` y `plegarTarjetas` (3 da no, 4 da sí y con CUIT elegido da no).
- `src/lib/conciliacionApi.test.ts`:
  - el fixture `src/lib/fixtures/conciliacionCP68.json` (CP-68: un CUIT, las cinco inconsistencias con las claves de `inconsistenciaSalida`, una devolución con `nota_credito_estado: null` y `venta_numero`, y `tope` con `porcentaje_pb`) se mapea sin perder campos;
  - sin listas, da `[]`;
  - las URLs piden exactamente `/api/fiscal/conciliacion?mes=2026-11`, `…&cuit=20123456789`, `/api/fiscal/exportacion/comprobantes?mes=2026-11&cuit=…` y `/api/fiscal/exportacion/paquete?mes=2026-11[&cuit=…]`;
  - `descargarPaquete` lee el nombre de `Content-Disposition` y con 500 tira `ErrorApi`.
- `src/lib/gestion.test.ts`: el orden del menú (Conciliación después de Facturación pendiente); el Cajero no la ve y `pantallaPermitida` da `false`; `hashAlVolver('conciliacion', ['2026-11'])` da `'#/'`.

**e2e: `e2e/conciliacion-diseno.spec.ts`** (nuevo). Usa `page.route` sobre `/api/fiscal/conciliacion?*`, con los datos del dibujo, en 1366×768, y saca una captura de cada estado para el comparador:
1. **`Conciliacion`**: dos CUIT y 9 para revisar. Están las insignias y la aclaración del tope. «Facturado con C», no «Pedidas con C». En la fila de `monto_distinto` se ve «Venta 0388 · factura por $9.000».
2. **`ConciliacionCuit`**: con el chip de un CUIT se pide `&cuit=`, se va la columna CUIT y están las dos filas de Nota de Crédito.
3. **`ConciliacionNuevasFilas`** y **`…Todos`**: «Pago con dos facturas» y «Factura de otro CUIT», con «Revisar ›».
4. **`ConciliacionBien`** y **`ConciliacionVacia`**: «Nada para revisar.», pestañas sin número y «✓ Todo bien».
5. **`ConciliacionTope`**: «! 96%», «! 84%» (diferencia 2) y «— Sin tope» con «Falta cargar el tope».
6. **`ConciliacionOtroMes`**, **`ConciliacionNC`**, **`ConciliacionDevoluciones`** y **`ConciliacionCuentas`**, una por pestaña:
   - en NC, «− $4.500»;
   - en Devoluciones, los 4 textos del dibujo, con `trabada` en «! Nota de Crédito trabada»;
   - en Cuentas, los 4 textos aprobados.
7. **`ConciliacionError`**: con 500 se ve el aviso; «Reintentar», ya sin la ruta parchada, muestra las tarjetas.
8. **`ConciliacionMesInvalido`**: `#/conciliacion/2026-13` llega al backend real y su 400 muestra el texto del contrato.
9. **`ConciliacionDescargando`**, **`ConciliacionDescargado`** y **`ConciliacionErrorDescarga`**: el paquete parchado con demora muestra «Descargando…»; después, `download` y «✓ Descargado»; con 500, el aviso rojo.
10. **CP-68** (fixture `conciliacionCP68.json`): se ven **exactamente 5** filas, cada una con su acción, y no hay fila del pago facturado. Durante toda la visita, `page.on('request')` no ve ningún `POST`, `PUT` ni `DELETE`.
11. **HU-12 @PC-5** (fixture del escenario, CUIT B):
    - hay dos filas: $8.000 con «Revisar» y $5.000 con «Facturar» y «No es venta»;
    - Facturado es $13.000 y Cobrado digital $26.000;
    - «Facturar ›» cambia el hash a `#/cobros-recibidos/<id>` sin ningún `POST`.

    «Sin internet» lo cubre Go: el `Conciliador` no tiene cliente de MP ni de ARCA. En la e2e solo se afirma que la pantalla no pide nada fuera de `/api/fiscal/conciliacion` y de los `GET` del marco.
12. **Plegado**: con 4 CUIT, las tarjetas plegadas, que una se despliega al tocarla, y que con un CUIT elegido no se pliegan.

**e2e: `e2e/conciliacion.spec.ts`** (nuevo; backend real, `POS_MP=falso` y `POS_ARCA=falso`):
- **Preparación:** se crean por API, con el helper nuevo `e2e/ayudas-conciliacion.ts`, una cuenta MP con CUIT y `ver_cobros` y el token falso `-recibidos-<n>` (el mismo arnés que `cobros-recibidos-facturacion.spec.ts`, sin tocar esa spec). Después, `POST /api/cobros-recibidos/actualizar`. De los cobros que trae, uno se factura por API (CAE falso) y otro queda «A revisar». El mes es el mes en curso de BA, por hash.
1. **HU-12 con datos reales.** La tarjeta del CUIT muestra el `facturado_centavos` y el `cobrado_digital_centavos` que da `GET /api/fiscal/conciliacion`, formateados. El cobro sin factura aparece con «Facturar ›» y «No es venta ›».
2. **CP-69:**
   - «Descargar CSV» da un archivo `comprobantes-<cuit>-<mes>.csv` que contiene el importe facturado;
   - «Descargar paquete del mes», dos veces, da dos archivos con los mismos bytes, de nombre `paquete-contador-<mes>.zip`;
   - el helper `leerZip` (`node:zlib.inflateRawSync`, sin dependencias) encuentra `comprobantes-<cuit>-<mes>.csv`, `resumen-<mes>.csv` e `inconsistencias-<mes>.csv`, y el resumen tiene el mismo facturado que la pantalla.

   El borde de las 23:50 del 30 lo cubre `TestConciliacion_CP69_PaqueteDelMes`.
3. **Permisos.** Con un Cajero (`operador-cajero.spec.ts` muestra cómo), el menú no tiene «Conciliación» y `#/conciliacion` vuelve a la caja.
4. **Esc** desde la pantalla vuelve a la caja.

### Tanda 2: zona `pantalla-cobros-recibidos` (HU-12: «se abre Cobros recibidos **en ese cobro**»)
- `src/views/CobrosRecibidos.svelte`: con `#/cobros-recibidos/<id>`, pone el filtro de estado en «todos» y la cuenta en «todas». Marca esa fila con `FilaGestion resaltada` y `data-elegida`, y le hace `scrollIntoView({ block: 'center' })` cuando llega la lista. Si el cobro no está entre los 200 que carga el store, abre la lista sin marcar nada y sin aviso. No ejecuta ninguna acción.
- `src/lib/cobrosRecibidosVista.ts`: `cobroPedido(partes)` es puro y da el id o null.
- Vitest: `cobrosRecibidosVista.test.ts` con `cobroPedido`.
- e2e: un paso más en `conciliacion.spec.ts`. «Facturar ›» abre la fila resaltada del cobro real, y su estado no cambia (`GET /api/cobros-recibidos` antes y después). Esc vuelve a la lista de cobros.

### Tanda 3: zona `caja` (espera a T-PC5-01, que la tiene tomada)
RF-89 y el inventario (sección 11) dicen «abre Consultar ventas».
- `src/stores/consultaPedida.svelte.ts` (nuevo): es un pedido de un solo uso, `{ ventaId, dia } | null`, con `pedir(…)` y `tomar()`. La conciliación lo llena y hace `irA('#/')`.
- `src/views/CajaPC.svelte`:
  - cuando el turno está `abierto` o `sin_turno` (las mismas condiciones que `consultar_ventas`) y no hay otro modal, toma el pedido y abre `ModalConsultarVentas` con `ventaInicial`;
  - suma «Conciliación» (`#/conciliacion`) al grupo «Gestión» del menú, después de «Facturación pendiente», salvo para el Cajero.
- `src/components/ModalConsultarVentas.svelte`: con la prop opcional `ventaInicial`, arranca con `desde = hasta = dia` y llama a `seleccionarVenta(ventaId)`. Sin la prop no cambia nada.
- Vitest: `src/stores/consultaPedida.svelte.test.ts`. `tomar` lo vacía, se toma una sola vez y un pedido nuevo pisa al anterior.
- **e2e: `e2e/conciliacion-caja.spec.ts`** (nuevo):
  - se cobra en efectivo una venta real y se parcha la conciliación con una inconsistencia `comprobantes` de esa venta;
  - «Revisar ›» abre la caja con Alt+T y el panel de esa venta (su número), sin `POST`;
  - Esc cierra el modal;
  - con `pantalla: devoluciones`, lo mismo;
  - sin venta (cuenta corriente), se abre Alt+T sin venta elegida;
  - el menú de la caja tiene «Conciliación» para el Dueño y no para el Cajero.
  - la venta pedida no aparece (otro día o inexistente): Alt+T abre sin venta elegida y sin error.
- **Condiciones (Dueño delegado):** sin la prop `ventaInicial` nada cambia y las specs de Alt+T corren sin tocar; si la venta no aparece, Alt+T abre sin selección y sin error; no se agrega ningún elemento visual a la caja salvo el ítem de menú «Conciliación».
- Specs existentes afectadas: `consultar-ventas.spec.ts` y `consultar-ventas-factura.spec.ts` se corren sin cambios, porque sin la prop todo queda igual.

### Diferencias con el dibujo (para el Dueño o el comparador)
1. **Sin dibujo; boceto Almacén del `disenador` al empezar la tanda 1:**
   - las tarjetas plegadas con 4 CUIT o más (decisión 8);
   - «… Nota de Crédito en trámite» (`en_tramite`, NC de menos de 24 h);
   - un CUIT con `tope: null` (CUIT inactivo con movimientos), con «Tope anual —»;
   - los vacíos de las otras cuatro pestañas: «Nada facturado en otro mes.», «No hubo Notas de Crédito en el mes.», «No hubo devoluciones en el mes.» y «Ninguna cuenta mira los cobros recibidos.». Estos textos quedan sujetos a la aprobación.
2. El porcentaje sale de `insigniaTope` de Configuración (`63%`, con decimales si los hay), igual que Configuración › Tope anual. El dibujo dice «63 %». Si el Dueño quiere el espacio, se cambia en las dos pantallas.
3. Una inconsistencia `comprobantes` de un cobro recibido va a Cobros recibidos y no a Alt+T: el cobro no tiene venta y su factura está en esa pantalla.
4. El mes ofrece los últimos 24 meses; el dibujo no dice cuántos.
5. El ítem «Conciliación» en el grupo «Gestión» del menú de la caja (tanda 3) no tiene dibujo: mismo patrón que «Facturación pendiente». Es visible en caja: **lo confirma el Dueño**.
6. La fila resaltada de Cobros recibidos al llegar con `#/cobros-recibidos/<id>` (tanda 2) usa la variante `resaltada` de `FilaGestion`, pero ese estado no está dibujado en `CobrosRecibidos.dc.html`.

### Aprobación del plan
Dueño delegado, 2026-12-17: CAMBIOS (4 menores) aplicados → aprobado sin otra vuelta. (a) `venta_numero` sí; (b) tandas 2 y 3 en alcance (HU-12, RF-89); (c) bocetos Almacén de los estados sin dibujo, los aprueba el delegado; (d) «63%»; (e) cobro recibido → Cobros recibidos; (f) 24 meses.

### Verificación, riesgo y revisores
- **Por tanda:**
  - tanda 0: `go test ./internal/fiscal/...`;
  - tandas 1 a 3: `make test-frontend` y `make test-e2e SPEC="<specs de la tanda>"`;
  - tanda 3: además, `consultar-ventas*.spec.ts`.
- **Al cierre:** `make test`, `make lint` y las specs afectadas (`specs_afectadas.py`). Comparación lado a lado de los 16 dibujos; los pares quedan en `../pos-rediseno/T-PC5-08/`.
- **Riesgo: medio.** La pantalla solo lee y la corrección es un `SELECT` sin migración ni estados. Como el diff toca `internal/fiscal`, por la matriz entran igual `revisor-fiscal` y `revisor-pruebas`.
- **Revisores (F4):** revisor-alcance, revisor-caja (todo `.svelte` y, en la tanda 3, la caja), disenador (trabajo C), revisor-dinero (importes en pantalla y CSV), revisor-fiscal y revisor-datos (tanda 0), revisor-pruebas y verificador.
- **Zonas:**
  - `pantalla-conciliacion` (tomada);
  - `pantalla-cobros-recibidos` (tanda 2; hay que tomarla);
  - `caja` (tanda 3; la tiene T-PC5-01: las tandas 0 a 2 adelantan y la 3 espera).
  - `lib/gestion.ts`, `ruta.svelte.ts` y `App.svelte` son registro: un choque aditivo con otras pantallas se resuelve conservando los dos lados.
  - No toca `config-atajos` ni `pantalla-facturacion-pendiente`.
