# Plan — T-AND1-02 Productos, cobro, etiquetas y carteles desde el celular

Estado: **aprobado por el Dueño (2026-12-29)** · Riesgo: **alto** (cobros, estados, migración, PIN) · Commit base 94f617a5

## Resumen (lo que ve el Dueño)
Desde el celular se escanea un producto, se ve el precio, se cambia, se carga uno nuevo y se imprime su etiqueta en la caja. El Dueño imprime también carteles. En Más se vende con un medio por venta, sin abrir el cajón ni imprimir solo. Si se corta la señal al cobrar, el celular averigua si la venta quedó hecha antes de dejar reintentar. En la PC, el Cierre Z dice qué celular tiene una venta a medio hacer y deja cancelarla con motivo.
A informar en la Parada 1: Inicio sin plata para todos (P2); Compras solo con Faltantes (P4); rubro y después categoría, que se saltea si hay una sola (P5); «Consultas» es consultar precios (P6).

## Tandas (B = backend, F = frontend; van en paralelo con el contrato de abajo)
| T | Entrega | B | F |
| :-- | :-- | :-- | :-- |
| 1 | Base, y Cierre Z destrabable | Migración, rutas, permisos, R1, R2, R4, R9 | Cierre bloqueado en la PC |
| 2 | Productos, escáner y etiquetas | Precio, alta, `ya_estaba`, CSP | Cámara, ficha, alta, precio, cola |
| 3 | Carteles (Dueño) | Abrir rutas | Lista, modelo, imprimir |
| 4 | Vender | Estado de la venta, cuentas, un medio | Ticket, cobro, espera, corte |
| 5 | Clientes, cobros recibidos, avisos, Faltantes, Inicio | Abrir rutas, deuda sin cajón | Pantallas de Más, Compras e Inicio |

Cada F espera su lámina aprobada (`04d` gestión, `04e` venta y la del cierre en la PC).

## Archivos
Rutas de backend desde `backend/internal/`; de frontend, desde `frontend/src/`. N = nuevo, M = modificado.
| T | Archivo | Qué cambia |
| :-- | :-- | :-- |
| 1 | N `backend/migrations/0134_solicitud_celular.sql` | Tabla de claves (ver Datos) |
| 1 | M `backend/cmd/server/{celulares,main}.go` | El mux del celular recibe los registradores de catálogo, pos, pagos, contabilidad, ofertas y hardware |
| 1 | M `shared/permisos/{celular,rutas}.go`; `backend/cmd/server/{celulares_rutas_test.go,testdata/rutas-sin-celular.txt}` | Lista cerrada, por tanda |
| 1 | M `pos/servicio/{cobro,cobro_qr,cobro_transferencia,visor,seguidor_qr}.go`, `pos/adaptadores/sqlite/repositorio.go` | `EsCelular(dispositivoID)`; sin cajón, impresión ni visor |
| 1 | N `pos/servicio/cancelar_celular.go`; M rutas HTTP de pos | Cancelar desde la PC |
| 1 | M `contabilidad/{dominio/errores,adaptadores/sqlite/cierres,adaptadores/http/rutas}.go` | `ticket_en_curso` con el celular |
| 1 | M `shared/usuarios/{servicio,pin_celular}.go` | R4 |
| 1 | M `components/cierre/ModalCierreBloqueado.svelte`, `components/ModalDeclaracion.svelte` | Lista de celulares y «Cancelar esa venta» |
| 2 | N `catalogo/servicio/celular.go`, `catalogo/adaptadores/{http,sqlite}/celular.go` | Precio, alta y claves |
| 2 | M `catalogo/servicio/etiquetas.go` y su HTTP | `ya_estaba` |
| 2 | M `shared/web/{web,celular}.go`, `celular_test.go` | CSP propia y tipo `application/wasm` |
| 2 | M `frontend/package.json`, `pnpm-lock.yaml` | `zxing-wasm` 3.1.9 exacta |
| 2 | N `celular/lib/{camara,lecturas,productosCelular,foto,solicitud}.ts` | Lógica pura, con Vitest |
| 2 | N `celular/vistas/{Escaner,Productos,Ficha,Alta,Etiquetas}.svelte`, `celular/componentes/{Hoja,CambiarPrecio}.svelte` | Pantallas |
| 3 | N `celular/vistas/Carteles.svelte` | Reusa `lib/cartelesRaster.ts` y los moldes de `components/carteles/moldes/` |
| 4 | N `pos/servicio/venta_celular.go`, `pagos/adaptadores/http/celular.go` | Estado de la venta; cuentas con lista positiva |
| 4 | N `celular/lib/ventaPendiente.ts`, `celular/stores/venta.svelte.ts`, `celular/vistas/{Vender,Cobrar,EsperaCobro,VentaHecha}.svelte` | Vender |
| 5 | M `contabilidad/servicio/clientes.go` | Deuda sin cajón |
| 5 | N `celular/vistas/{Clientes,Cliente,CobrosRecibidos,Avisos,Faltantes,Inicio}.svelte` | Pantallas |
| 1–5 | M `celular/{AppCelular.svelte,secciones.ts}`, `celular/lib/apiCelular.ts`; `docs/sistema/`, `CHANGELOG.md` | Navegación; documentación en el mismo commit |

## Diseño
**Permisos.** El celular registra las rutas completas de cada módulo y `permisos.Celular` cierra por defecto: una ruta nueva no se abre sola. Las rutas propias salen de `RutasCelular` de cada módulo, así la PC no las tiene y no cambia.
**T-AND1-04.** Los permisos se leen del mapa por ruta. El piso de costo ya sirve para el Encargado (RN-30). No se programa el rol ni la vista simple.
**Datos (0134).** `solicitud_celular`: `id`, `clave_solicitud` UNIQUE (1–100), `tipo` (`PRECIO`, `ALTA`), `producto_id`, `huella` (SHA-256 de los datos), `precio_antes_centavos`, `precio_centavos`, `etiqueta_id`, `usuario_id`, `dispositivo_id`, `created_at`. Solo agregado, con disparadores. No está en 7.2: va en el ADR 0144 y en la propuesta 0173.
**Precio.** Una sola transacción, en este orden:
1. Clave repetida con la misma huella: devuelve lo guardado. Con otros datos: `clave_repetida`.
2. El precio actual no es el visto: `precio_cambio`.
3. Producto con grupo: el Cajero recibe `sin_permiso` (RF-93, ADR 0081); el Dueño confirma con `confirmar_grupo`.
4. No es Dueño y el precio queda por debajo del costo cargado: no se guarda. El texto no nombra el costo. En pesables se compara el precio del kilo; con costo 0 no hay piso.
5. `cambiarPreciosTx` con origen manual: historial, auditoría a su nombre y etiqueta. Después del commit, `despertarPLU`.

«Deshacer» es otro cambio de precio, con clave nueva. El Dueño puede quedar por debajo del costo: lo ve en pantalla.
**Cobro con corte.** Antes de cobrar, el celular guarda `venta_id` y total. Sin respuesta, consulta `GET /api/celular/ventas/{id}` y no muestra «Cobrar» hasta saber:
| Estado | Qué hace |
| :-- | :-- |
| `Confirmada` | «Venta hecha», con total y vuelto |
| `EsperandoPago` | Vuelve a la espera del cobro |
| `EnCurso` | Deja cobrar de nuevo, con el mismo `venta_id` y total |
| `Cancelada` | «Esta venta se canceló desde la PC.» |
| Sin señal | «No sabemos si la venta se cobró. Esperá la conexión o miralo en la PC.» |

Si el primer pedido entra después de la consulta, el segundo falla porque esa venta ya no está en curso, y el celular consulta otra vez: no hay doble venta.
**Cancelar desde la PC.** Solo ventas de un dispositivo `PWA`, también dado de baja. Con motivo y sin PIN, como `F11` (RN-21). Auditoría `TICKET_CANCELADO` con el nombre del celular.
| Venta | Resultado |
| :-- | :-- |
| `EnCurso` | Pasa a `Cancelada` |
| `EsperandoPago` | Primero `cobro_en_curso`. Con `cancelar_cobro: true` cancela en Mercado Pago **y consulta** (la lógica de `CancelarCobroQR`, sobre esa venta) |
| … si estaba pagado | La venta queda cobrada: `venta_ya_cobrada` |
| … si no contesta | No se cancela nada |
| Con una parte cobrada o un pago sin cerrar | No se cancela (`cobro_parcial` o el error de pago sin cerrar de hoy) |

Todo se relee dentro de la transacción final. Una transferencia se cierra sin consultar, como hoy: si llega, queda en cobros recibidos. No hay estados nuevos (7.4).
**Outbox.** Sin eventos nuevos. Desde un celular no se publica `CajonAperturaPedida`, ni por venta ni por cobro de deuda.
**Cámara.** `zxing-wasm` con el `.wasm` propio (`locateFile`), sin Web Worker. EAN-13, EAN-8, UPC-A y UPC-E, dos lecturas iguales y dígito verificador. Se apaga al ocultar la app. Sin permiso de cámara: «Escribir el código».
**CSP.** Solo en la entrada de celulares: `script-src 'self' 'wasm-unsafe-eval'`. La caja no cambia. El `.wasm` (~959 KB) entra en la lista del service worker; una prueba lo verifica.
**Espera del cobro.** El celular consulta cada 2 s; no se suman avisos de WebSocket.

## Riesgos del análisis
| R | ¿Real? | Solución |
| :-- | :-- | :-- |
| R1 cajón | Sí; también al cobrar una deuda en efectivo | `EsCelular` en pos; tipo de la sesión en contabilidad |
| R2 Cierre Z trabado | Sí; también con el celular dado de baja | Error con el celular y cancelación desde la PC |
| R3 corte a los 8 s | Sí | Consulta antes de reintentar |
| R4 PIN del Dueño bloquea en la caja | Sí | Cuenta de fallos del celular, separada por persona y propósito «autoriza» |
| R5 «Deshacer» etiqueta | Sí | `ya_estaba`; si es true, no se descarta |
| R6 alta repetida | Sí; el código de barras la frena, sin código nada | `clave_solicitud` |
| R7 fotos | Solo con el Dueño: `<img>` no manda su llave | `fetch` con la llave y `data:`; sin `blob:` ni ruta más abierta |
| R8 plata a la vista | Sí | Lista cerrada, rutas propias con lista positiva y prueba con Cajero |
| R9 visor | Sí; también el QR y la transferencia (`cobro_visor`) | No se publica si la venta es de un celular; en el poller se lee de la venta |

## Contrato de la API
Rutas nuevas. C+D = Cajero y Dueño. Los errores que ya existen no cambian.
| Ruta | Quién | Pide | Devuelve | Errores nuevos |
| :-- | :-- | :-- | :-- | :-- |
| `POST /api/celular/productos/{id}/precio` | C+D | `precio_centavos`, `precio_visto_centavos`, `clave_solicitud`, `confirmar_grupo?` | `producto`, `precio_antes_centavos`, `productos_cambiados`, `etiqueta_id` | E1 a E4 |
| `POST /api/celular/productos` | C+D | `codigo?`, `nombre`, `precio_centavos`, `categoria_id`, `marca?`, `clave_solicitud` | 201 (200 si es repetida) `producto`, `etiqueta_id` | E1 y los del alta |
| `GET /api/celular/ventas/{id}` | C+D, solo de ese celular | — | `venta_id`, `numero_ticket`, `estado`, `total_centavos`, `vuelto_centavos`, `medio` | 404 «No encontramos esa venta.» |
| `GET /api/celular/caja` | C+D | — | `turno_abierto` | — |
| `GET /api/celular/cuentas-cobro` | C+D | — | `id`, `nombre`, `alias`, qué medios admite y si busca sola | — |
| `POST /api/caja/tickets-celular/{venta_id}/cancelar` | **Solo la PC** | `motivo` (1–500), `cancelar_cobro?` | `venta_id`, `numero_ticket`, `estado` | E5 a E7 |

| E | HTTP y código | Mensaje |
| :-- | :-- | :-- |
| E1 | 409 `clave_repetida` | «Ese pedido ya se usó con otros datos. Probá de nuevo.» |
| E2 | 409 `precio_cambio` (+ `precio_actual_centavos`, `usuario`, `cambiado_en`) | «{Marta} lo cambió recién a ${X}.» |
| E3 | 409 `precio_muy_bajo` | «Ese precio es muy bajo para este producto. No se cambió. Consultalo con el Dueño.» |
| E4 | 409 `sin_precio_fijo` | «Este producto no lleva precio fijo.» |
| E5 | 409 `cobro_en_curso` (+ `medio`, `monto_centavos`) | «Ese celular está esperando un cobro. Hay que cancelarlo primero.» |
| E6 | 409 `venta_ya_cobrada` | «El pago llegó: la venta quedó cobrada.» |
| E7 | 404 `venta_no_encontrada` | «Esa venta ya no está abierta en un celular.» |

Rutas cambiadas:
- `POST /api/etiquetas` suma `ya_estaba`.
- El 409 `ticket_en_curso` suma, por ticket, `venta_id`, `dispositivo_nombre`, `es_celular`, `dado_de_baja`, `estado` y `total_centavos`.
- `cobrar` y el inicio de un cobro, desde un celular, exigen `venta_id` y `total_centavos`, ignoran `imprimir` y rechazan más de un medio o un importe parcial: 409 `un_solo_medio`, «Desde el celular se cobra con un solo medio.»

**Rutas existentes que se abren** (lista cerrada; al Cajero se le sacan siempre las claves de `ClavesCosto`):
| T | C+D | Solo Dueño |
| :-- | :-- | :-- |
| 2 | `GET /api/productos`, `/{id}`, `/{id}/codigos`, `/{id}/foto`, `/{id}/historial-precios`; `GET /api/rubros`, `/api/categorias`; `GET /api/caja/consultor/{codigo}`; `GET` y `POST /api/etiquetas`, `GET /datos`, `/modelos`, `/modelos/{id}`, `POST /imprimir`, `/imprimir-modelo`, `/{id}/descartar`; `GET /api/impresora/avisos` | — |
| 3 | — (en la PC el Cajero tampoco entra) | `GET /api/ofertas/carteles`, `/api/ofertas/{id}/cartel`; `GET /api/carteles`, `/modelos`, `/modelos/{id}`, `/modelos-fijos`; `POST /api/carteles/imprimir`, `/{id}/imprimir`, `/{id}/descartar` |
| 4 | `GET /api/caja/busqueda`, `/api/caja/ticket`, `/ticket/aptitud-cobro`, `/ticket/cobro-qr`; `POST /api/caja/ticket/` + `escanear`, `productos`, `pesables`, `items/{id}/{sumar,quitar,supr}`, `cliente`, `cobrar`, `cancelar`, `cobro-qr`, `cobro-qr/{verificar,cancelar,manual,entendido}`, `cobro-transferencia`, `cobro-transferencia/confirmar`, `reimprimir-ultimo` | — |
| 5 | `GET /api/clientes`, `/deudores`, `/{id}`, `/{id}/movimientos`, `/{id}/cobro-previa`, `/{id}/aptitud-cobro-cc`; `POST /api/clientes`, `/{id}/pagos`, `/{id}/pagos/{pago_id}/imprimir`; `/{id}/cobro-integrado` y `/{id}/transferencia` (iniciar, ver, verificar, confirmar, cancelar); `GET /api/cobros-recibidos`, `POST /actualizar`, `/{id}/no-es-venta`, `/{id}/volver-a-revisar`; `GET /api/faltantes`; `POST` y `DELETE /api/productos/{id}/faltante`; `GET` y `POST /api/notas-turno`, `POST /{id}/hecha` | `POST /api/cobros-recibidos/{id}/facturar`; `GET /api/salud/avisos` |

No se abren: panel, turno, cierres, movimientos, informes, `GET /api/ventas`, `resumen-ventas`, `ventas-resumen`, `GET /api/cuentas-cobro`, `PUT /api/productos/{id}`, descuentos, espera, Point ni el cajón.

## Plan de pruebas
En `02b-pruebas.md`: tabla por tanda y lo que solo se prueba en equipos reales.

## Ajustes al plan (revisión de qa-pruebas y láminas; mandan sobre lo de arriba)
1. **El celular no pasa un QR a mano:** no se abren `cobro-qr/manual` ni `cobro-qr/entendido`. Era el único camino a `pago_sin_cerrar` desde un celular, así que el Cierre Z no puede quedar trabado por eso.
2. **Cancelar desde la PC sin internet:** si Mercado Pago no contesta, `cancelar_cobro` devuelve 409 `mp_no_contesta` («Mercado Pago no contesta. No sabemos si pagó.») y no cambia nada. Con `cancelar_igual: true`, en una sola transacción el intento queda `Timeout` pasado a mano y la venta, `Cancelada`; auditado. Un pago que llega después avisa «sin venta», como hoy. Prueba: el cierre sale sin internet y ese pago tardío no se pierde ni se factura dos veces.
3. **Impresión:** `Imprimir` se fija en falso al crear el intento en los tres caminos (efectivo, QR y transferencia), no solo en `cobrar`.
4. **Primera impresión del ticket:** `POST /api/celular/ventas/{id}/imprimir` (C+D, solo de ese celular) sale sin «REIMPRESIÓN» si nunca se imprimió; después, como reimpresión. Reemplaza a `reimprimir-ultimo`, que no se abre.
5. **Visor:** se frena también `avisarVisorVacio` en `publicarResolucion`.
6. **`PRECIO_BAJO_RECHAZADO`** se audita en una transacción aparte, después del rechazo.
7. **`GET /api/clientes` y `/{id}`** se abren en la tanda 4, por el fiado.
8. **Rutas por tanda:** cada una se abre en su tanda; R1, R4 y R9 se prueban en la 1 a nivel de servicio.
9. **Tras un corte,** cualquier error dudoso al cobrar (también `ticket_vacio`) lleva a consultar el estado. 404: «No encontramos esa venta.» y vuelve al ticket.
10. **Precio:** el contrato suma `confirmar_grupo` (409 existente), producto de baja, precio 0 o menor, y precio igual (`productos_cambiados: 0`, `etiqueta_id: null`). El alta es solo por unidad, sin pesables ni PLU.
11. **Imprimir tras un corte:** plazo de 15 s y consultar la cola antes de reintentar.
12. **Deudas:** un cobro de deuda en espera solo lo verifica, confirma o cancela el dispositivo que lo inició; la PC puede siempre.
13. **Cancelar desde la PC** lo puede hacer también un Cajero, como `F11`.
14. **`apiCelular`** expone `pedir` con plazo propio y `alEstado`; las fotos usan ese `fetch`, con la llave.
15. **Solo lo dibujado:** cobros recibidos es de lectura (no se abren `no-es-venta`, `volver-a-revisar` ni `facturar`) y no se crean clientes (no se abre `POST /api/clientes`).
16. **Cancelar la venta desde el celular** usa `POST /api/caja/ticket/cancelar`, con los motivos de la PC.
17. **Cancelar el cobro desde la PC es un solo paso:** la ventana pide el motivo y cancela cobro y venta en la misma transacción. En las láminas son dos pasos; con dos, un pago que llegue en el medio volvería a trabar el cierre. Se corrige `Z-Cierre-celular-cancelar-cobro` y `-sin-respuesta` antes de programar.

## Verificación
Por tanda: pruebas de Go del módulo y `make test-frontend`. Al cierre: `make test`, `make lint` y los e2e que indique `specs_afectadas.py`. Adaptadores falsos siempre.

## Decisiones
- **ADR 0144:** operar desde el celular (rutas, sin cajón ni visor, precio visto y clave, PIN contado aparte, cancelar desde la PC).
- **ADR 0145:** `zxing-wasm` 3.1.9 y `wasm-unsafe-eval` solo en celulares. Actualiza `dependencias.md` y `seguridad.md`.
- **Propuesta 0173 al maestro.** Nada contradice que el Cajero cambie precios: RF-23 no distingue rol y RN-21 no pide PIN. Conviene dejarlo escrito:
  - RF-23, después de «mientras tanto»: «El cajero también puede cambiar el precio desde el celular, sin ver el costo: si queda por debajo, no se guarda y se le dice que lo consulte con el Dueño. El precio de un grupo lo cambia solo el Dueño (RF-93).»
  - RN-21, filas nuevas: «Precio rechazado por quedar debajo del costo, desde un celular (`PRECIO_BAJO_RECHAZADO`) | No | Sí» y «Cancelar desde la PC la venta abierta en un celular (con motivo) | No | Sí».
  - 7.2: tabla `SOLICITUD_CELULAR`.

## Preguntas al Dueño
1. Si un Cajero pone un precio por debajo del costo, ¿no se guarda, o se guarda y te avisa? **Recomendado: no se guarda**, igual que con el Encargado, y queda anotado el intento.

## Revisores previstos
`revisor-alcance`, `verificador`, `disenador`, `revisor-dinero`, `revisor-datos`, `revisor-pagos`, `revisor-fiscal`, `revisor-seguridad`, `revisor-caja`, `revisor-pruebas`. `revisor-rendimiento`, al cierre de la etapa.

## Fuera de alcance
Encargado y vista simple (T-AND1-04), modos Mayorista, Foto y Control, publicar ofertas, tarjeta, pago partido, descuentos, ventas sin conexión y cambiar el costo.

## Riesgos que quedan
- **Tantear el costo:** probando precios, un Cajero puede acercarse al costo. Se mitiga con la auditoría; no se elimina.
- **Factura impresa:** solo sale en papel por `TicketImpresionPedida`, que depende de `Imprimir`; queda cubierta por el ajuste 3 y su prueba.

Descartadas: abrir `PUT /api/productos/{id}` (pisa todo y exige costo); foto sin operador (RF-23: sin PIN no se ven datos); avisos de WebSocket para la espera (más superficie); guardar el precio bajo y avisar (se vende a pérdida hasta que alguien lo mire).
