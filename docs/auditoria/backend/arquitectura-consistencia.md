# Auditoría backend: arquitectura y consistencia entre módulos (ARQ)

Fecha: 2026-12-26. Base: rama `frontend/desde-cero` (`ecad1889`) con los cambios sin commitear del árbol. Solo lectura.
Rutas relativas a `backend/`. Los otros agentes revisan cada módulo; acá está lo que se ve comparándolos.

**Resultado:** 13 hallazgos, todos de gravedad Baja. No apareció ninguno crítico, alto ni medio en este tema.
El esqueleto hexagonal está sano. El problema es el costo de cambio: reglas y motores escritos dos veces, medios de pago
como texto suelto y dependencias opcionales que el compilador no controla.

## Hallazgos

### ARQ-01 — Pagos y Fiscal dicen que el PIN tiene «entre 4 y 6 números», pero se aceptan hasta 8
- Gravedad: Bajo
- Módulo y archivos: `internal/pagos/adaptadores/usuarios/adaptador.go:39`, `internal/fiscal/dominio/errores.go:72`; regla real en `internal/shared/usuarios/pin.go:29-44`
- Regla que rompe: mensajes al usuario claros; una regla, un solo lugar.
- Qué pasa: con un PIN mal escrito, Catálogo, Caja y Ofertas dicen «de 4 a 8» y Cuentas de cobro y Facturación «entre 4 y 6». Un Dueño con PIN de 7 u 8 números puede creer que el suyo no sirve. También varían «PIN incorrecto.» / «El PIN del Dueño no coincide.» y el aviso de PIN sin configurar.
- Cómo se comprobó: lectura de las constantes y de los cinco adaptadores `internal/{catalogo,pos,pagos,fiscal,ofertas}/adaptadores/usuarios`.
- Arreglo sugerido: que los cinco usen `shared/usuarios.TraducirErrorPIN` (`error_pin.go:18`), que ya existe y hoy solo usan backups y contabilidad.
- Esfuerzo: S

### ARQ-02 — Un PIN mal formado queda auditado en todos los módulos menos en Ofertas, y el PIN vacío da dos códigos
- Gravedad: Bajo
- Módulo y archivos: `internal/ofertas/adaptadores/usuarios/adaptador.go:29-34`; auditoría en `internal/shared/usuarios/bloqueo.go:124`; PIN vacío en `internal/catalogo/servicio/genericos.go:72` e `impuestos_compra.go:205`
- Regla que rompe: RN-21, un mismo criterio de auditoría.
- Qué pasa: Ofertas valida el formato antes de `RequierePIN`, así que ese rechazo no deja rastro; en los demás, sí. Con PIN vacío, pos, pagos, fiscal, ofertas y contabilidad responden 409 `pin_requerido`; catálogo, compras_ia, hardware, backups y configuración responden 400 `pin_formato` y auditan un rechazo que nadie intentó. La pantalla acepta los dos códigos (`frontend/src/lib/ventanaPin.ts:11`).
- Cómo se comprobó: cadena leída completa. El comentario de Ofertas muestra que ahí es a propósito.
- Arreglo sugerido: elegir un criterio (vacío = `pin_requerido` sin auditar; mal formado = auditado) y ponerlo en `shared/usuarios`.
- Esfuerzo: S

### ARQ-03 — Hay llaves de `features.json` que se pueden editar en el archivo y no cambian nada
- Gravedad: Bajo
- Módulo y archivos: `internal/shared/flags/flags.go:78,89,100,103,104`; valores fijos en `fiscal/dominio/tope.go:69-82`, `shared/usuarios/bloqueo.go:17`, `fiscal/dominio/conciliacion.go:16`, `fiscal/dominio/contingencia.go:16`, `fiscal/dominio/alerta.go:21`, `contabilidad/dominio/salud.go:42`
- Regla que rompe: documento maestro 10.5, que las lista como configurables.
- Qué pasa: `monotributo_alerta_pct`, `pin_intentos_max`, `pendiente_cae_alerta_horas`, `cert_arca_alerta_dias` y `multi_cuit_enabled` se cargan y nadie las lee. Poner el aviso de certificado en 60 días no tiene efecto: sigue en 30. `balanza_serie_enabled`, `listas_precios_enabled` y `reparto_enabled` tampoco se leen, pero son reservas de funciones futuras.
- Cómo se comprobó: búsqueda de cada campo en `internal` y `cmd`, sin pruebas y fuera de `shared/flags`. Ninguna se ofrece en Configuración, así que la pantalla no engaña.
- Arreglo sugerido: conectar las cuatro primeras o sacarlas; si se sacan, proponer el cambio de 10.5 al Dueño.
- Esfuerzo: S

### ARQ-04 — El Mercado Pago falso tiene una carrera de datos al devolver una orden
- Gravedad: Bajo (solo desarrollo y e2e; producción no usa el falso)
- Módulo y archivos: `internal/pagos/adaptadores/falso/ordenes.go:145-151`; lo llama `pagos/servicio/intentos.go:481`
- Regla que rompe: `entrar` pide «Con f.mu tomado».
- Qué pasa: `DevolverOrden` llama a `entrar`, que escribe un mapa, antes de tomar el candado. Si coincide con el poller, puede cortar el servidor de desarrollo o una parte de la e2e: una falla intermitente difícil de explicar.
- Cómo se comprobó: prueba propia con `-race` en una copia fuera del repo: `WARNING: DATA RACE` en `entrar`, llamado desde `DevolverOrden`. No se reprodujo con el servidor entero.
- Arreglo sugerido: tomar el candado antes de `entrar`, como los demás métodos, y dejar la prueba.
- Esfuerzo: S

### ARQ-05 — Los adaptadores falsos aceptan cosas que el servicio real rechaza
- Gravedad: Bajo
- Módulo y archivos: `internal/pagos/adaptadores/falso/{ordenes,point}.go`, `internal/fiscal/adaptadores/falso/wsfe.go:190-197`, armado de fuentes de fotos en `cmd/server/main.go`
- Regla que rompe: skill hexagonal-puertos (el falso cumple el mismo contrato que el real).
- Qué pasa:
  - QR falso: devuelve sin error una orden que nunca se pagó y la deja `refunded`.
  - Point falso: devuelve una orden inexistente, una devolución parcial marca toda la orden devuelta, y no exige monto mayor que cero.
  - ARCA falsa: informa solo la condición IVA 5. Después de la primera factura, `Disparar` reemplaza la caché (`fiscal/servicio/condiciones.go`, `refrescar`) y `validarReceptor` (`pos/servicio/validacion_fiscal.go:258`) rechaza Responsable Inscripto, Monotributo y Exento. Con la caché vacía se aceptan 1, 4, 5 y 6. En `make dev` el comportamiento cambia después de facturar.
  - Carrefour y Jumbo no tienen falso: con `POS_EAN=falso` «Buscar fotos que faltan» no se puede probar en desarrollo.
- Cómo se comprobó: la devolución sin pago, con una prueba propia en la copia (`created` pasó a `refunded`); lo demás, leyendo falso y real. La condición IVA es una cadena leída, no ejecutada.
- Arreglo sugerido: una misma batería de pruebas de contrato corrida contra el falso y contra el real con `httptest`; que ARCA falsa informe 1, 4, 5 y 6.
- Esfuerzo: M

### ARQ-06 — `clave_solicitud` se valida de tres maneras y la repetición tiene dos códigos
- Gravedad: Bajo
- Módulo y archivos: `pos/dominio/clave_solicitud.go:7` y `contabilidad/dominio/clientes.go:513` (iguales), `fiscal/servicio/nota_credito_cuenta.go:51`, `catalogo/servicio/{stock.go:315,agenda.go:209,listas.go:90}`; códigos en `catalogo/dominio/errores.go:49` y `lista_proveedor.go:34`
- Regla que rompe: idempotencia con un solo criterio.
- Qué pasa: la plata exige de 1 a 100 caracteres visibles. Catálogo no controla largo ni caracteres, y sus tablas solo piden que no esté vacía. Repetir con otros datos da `clave_repetida` en casi todos lados y `solicitud_repetida` en stock y pagos pendientes, incluso dentro de catálogo. La idempotencia funciona en todos.
- Cómo se comprobó: lectura de validadores y migraciones (0011, 0049, 0051, 0054 frente a 0046, 0067, 0082, 0103, 0115, 0119).
- Arreglo sugerido: un tipo `ClaveSolicitud` en `shared` y un solo código, cambiando a la vez las dos pantallas que miran `solicitud_repetida`.
- Esfuerzo: S

### ARQ-07 — El motor de cobro con Mercado Pago está escrito dos veces
- Gravedad: Bajo hoy (deuda); es el principal riesgo de cambio en la parte de plata
- Módulo y archivos: `pos/servicio/{cobro_qr,seguidor_qr,poller_qr}.go` y `contabilidad/servicio/cobro_integrado.go` (1261 líneas)
- Regla que rompe: una regla, un solo lugar.
- Qué pasa: `avanzar`, `aplicar`, `cobrado`, `cancelarYConsultar`, `enviarOrden`, `sinConfirmar`, `cerrarPendiente` y `cerrarSinToken` tienen su par terminado en `CC`. Un arreglo en cómo se trata un pago tardío o una cancelación hay que acordarse de hacerlo en la venta y en la deuda.
- Cómo se comprobó: comparación por nombre y función. No se compararon línea a línea, así que no se afirma que hoy difieran.
- Arreglo sugerido: primero, una tabla de casos común (pagada, vencida, cancelada, sin respuesta, 429, token rechazado) corrida contra los dos. Después, extraer la decisión pura («dado este estado y esta respuesta, qué sigue») y dejar en cada módulo solo el guardado.
- Esfuerzo: L (la tabla común sola: M)

### ARQ-08 — Reglas de negocio copiadas entre módulos sin una prueba que avise si se separan
- Gravedad: Bajo
- Módulo y archivos:
  - Receptor de la factura: `pos/servicio/validacion_fiscal.go:238` y `fiscal/dominio/receptor.go:30`. Contabilidad, en cambio, recibe la de fiscal (`cmd/server/main.go:583-601`).
  - Tarifa vigente (RN-26): `pagos/dominio/comision.go:75-99` y `pos/dominio/rentabilidad.go:214`.
  - Espera ante 429: `pagos/servicio/limite_mp.go` y `pos/servicio/limite_mp.go`. La de pos no corre en producción, porque `main.go:515` siempre conecta el coordinador: es un segundo camino que solo ejercitan las pruebas (`poller_qr.go`, `esperaCuenta`, `exigirSinEspera`, `anotarMP`).
  - Aviso de certificado a 30 días: `fiscal/dominio/alerta.go:21` y `contabilidad/dominio/salud.go:42`.
- Regla que rompe: una regla, un solo lugar.
- Qué pasa: hoy dan lo mismo. Si se cambia una sola, la caja aceptaría un receptor que el worker fiscal rechaza después, ya sin el cliente presente.
- Cómo se comprobó: lectura de los pares. El plazo de 5 días de RN-23 también está copiado, pero tiene prueba de contrato (`fiscal/servicio/rn23_contrato_test.go:119`): es el modelo a copiar.
- Arreglo sugerido: inyectar en pos la validación de fiscal como ya hace contabilidad; hacer obligatorio el coordinador y borrar la racha propia de pos; prueba de contrato para la tarifa.
- Esfuerzo: M

### ARQ-09 — El límite entre módulos se respeta en Go, pero no en la base
- Gravedad: Bajo (sigue B12 de 2026-12-22)
- Módulo y archivos: SQL dentro de `fiscal/servicio/{facturacion,facturacion_cobro,rubros,condiciones,nota_credito,homologacion}.go`; `facturacion_cobro.go:186` (`UPDATE cobro_recibido`, tabla de pagos); `fiscal/adaptadores/sqlite/contingencia.go:121` (`outbox` directo); `contabilidad/adaptadores/sqlite/{clientes.go:475,cobro_integrado.go:192}` y `pagos/adaptadores/sqlite/{intentos.go:177,cobros_recibidos.go:506}` (los dos escriben `pago`)
- Regla que rompe: el servicio no conoce la base; cada tabla tiene un dueño.
- Qué pasa: el estado del cobro recibido lo cambian dos módulos, con la condición repetida en cada SQL. Un estado nuevo en pagos no avisa en fiscal.
- Cómo se comprobó: script que cruza tablas escritas y leídas por módulo, y lectura de los casos citados.
- Arreglo sugerido: pasar esos SQL a `adaptadores/sqlite`; que pagos ofrezca la transición por un puerto que reciba la transacción; una prueba con la lista de «quién escribe cada tabla», hermana de `modulos_test.go`.
- Esfuerzo: M

### ARQ-10 — Código y rutas sin uso
- Gravedad: Bajo (sigue B13)
- Módulo y archivos:
  - Funciones que el binario no alcanza: `cmd/server/combos.go:10`, `cmd/server/rentabilidad.go:10`, `catalogo/adaptadores/http/rutas.go:33`, `catalogo/dominio/busqueda.go:111`, `catalogo/dominio/importador.go:275`, `contabilidad/adaptadores/sqlite/ventas.go:22`, `fiscal/dominio/{conciliacion.go:82,entrega.go:48,politica.go:195,rubros.go:5,wsfe.go:92,wsfe.go:101}`, `pagos/dominio/{facturacion_cobro.go:57,transferencias.go:57}`, `pos/dominio/cobro.go:123`, `backups/dominio/subida.go:78,80`, `shared/dinero/parseo.go:145`.
  - Rutas que ninguna pantalla llama: `GET /api/caja/turno/mas-usados`, `GET /api/productos/{id}/resumen-ventas`, `GET /api/catalogo/importar/starpos/config` y las tres de `/api/ofertas/publicacion/disenos`.
- Regla que rompe: sin código muerto.
- Qué pasa: `HabilitaRubros` o `ValidarCobro` parecen la regla vigente y no lo son; se las puede corregir creyendo que cambian algo.
- Cómo se comprobó: `deadcode ./cmd/server` y búsqueda de cada ruta en `frontend/src`. No se confirmó una por una si las usan pruebas. `mas-usados` sí la usan dos e2e.
- Arreglo sugerido: borrar las funciones con sus pruebas. Las rutas, **preguntarlas antes**: `docs/tareas/BACKEND-PENDIENTE.md` las tiene como contrato y la fase Android usa la misma API.
- Esfuerzo: S

### ARQ-11 — `main.go` traduce entre módulos y las dependencias opcionales no se controlan
- Gravedad: Bajo
- Módulo y archivos: `cmd/server/main.go:204` (`run`, 677 líneas) y los métodos `Con*`/`Fijar*` de los servicios
- Regla que rompe: `cmd/server` solo arma.
- Qué pasa: `ConReceptorCC`, `ConDescuentoMerma`, `ConProyeccionTope`, `ConFacturasCobros` y `ConCuitsFactura` llevan la traducción escrita dentro de `run`; en el resto del proyecto eso es un adaptador con pruebas. Hay cerca de cien dependencias opcionales (contabilidad 28, catálogo 22, pos 19, pagos 13): olvidar una compila igual y la función queda apagada o falla recién al usarla. Los tres bucles `seguirCobrosQR`, `cadaTickMP` y `seguirCobrosRecibidos` son casi iguales.
- Cómo se comprobó: medido con `go/ast`; conteo de métodos. Un caso revisado falla cerrado (`errSinReceptorCC`, `contabilidad/servicio/servicio.go:356`); los demás no se revisaron.
- Arreglo sugerido: mover las traducciones a `adaptadores/<módulo>`; partir `run` por módulo; un `Completo() error` por servicio que `run` llame al arrancar y nombre lo que falta.
- Esfuerzo: M

### ARQ-12 — La zona horaria tiene copias fuera de su «única fuente»
- Gravedad: Bajo
- Módulo y archivos: `shared/reloj/zona.go` frente a `shared/auditoria/consulta.go:34`, `catalogo/dominio/textos_etiqueta.go:45`, `catalogo/dominio/pago_pendiente.go:199`, `shared/diagnostico/informe.go:11` y el `-3 hours` de `fiscal/adaptadores/sqlite/tope.go:89-110`
- Regla que rompe: una regla, un solo lugar.
- Qué pasa: hoy coinciden. Si Argentina volviera al horario de verano, las dos con desplazamiento fijo quedarían corridas una hora.
- Cómo se comprobó: búsqueda de `LoadLocation`, `FixedZone` y `-3 hours`. La de `tope.go` está documentada como suposición.
- Arreglo sugerido: usar `reloj` en las cuatro de Go.
- Esfuerzo: S

### ARQ-13 — Diferencias chicas de API y un comentario que contradice un ADR
- Gravedad: Bajo
- Módulo y archivos:
  - `sin_foto` da 409 en `compras_ia/adaptadores/http/fondo.go:66` y 404 en `catalogo/adaptadores/http/fotos.go:48`.
  - `ofertas/adaptadores/http/carteles.go:232` acepta campos desconocidos y datos de más; el resto usa `servidor.LeerJSON`, que es estricto.
  - `cmd/server/combos.go` y `cmd/server/rentabilidad.go` dicen que un archivo inválido «corta el arranque»; ADR 0075 y el código usan los valores por defecto.
  - `pos/servicio/validacion_fiscal.go:31` dice «leído en vivo», pero `main.go:559` pasa los valores del arranque.
- Regla que rompe: contrato de API uniforme; documentación igual al código.
- Qué pasa: un cliente nuevo (Android) tiene que tratar el mismo error de dos formas; un campo mal escrito en los carteles se ignora en silencio.
- Cómo se comprobó: lectura.
- Arreglo sugerido: unificar en 404, usar el lector estricto con su propio tope de tamaño y corregir los comentarios.
- Esfuerzo: S

## Reutilizar, agregar o quitar sin romper

| Si querés… | Hoy hay que tocar | Qué lo haría fácil |
|---|---|---|
| Agregar un medio de pago | El texto `"TARJETA"`, `"TRANSFERENCIA"`… suelto en pos, pagos, fiscal, contabilidad y hardware, y el nombre visible en 6 funciones (`hardware/dominio/ticket.go:234`, `hardware/dominio/cobro_cc.go:25`, `contabilidad/dominio/salud.go:412`, `pos/dominio/informe_vista.go:27`, `pos/dominio/rentabilidad.go:190`, `fiscal/dominio/nota_credito.go:95`) | Un `shared/medios` con el tipo, el nombre y si es digital; una prueba que recorra todos los medios |
| Cambiar cómo se cobra con Mercado Pago | Dos motores (ARQ-07) | La decisión pura compartida |
| Cambiar un texto o regla del PIN | 5 adaptadores y 4 servicios (ARQ-01, ARQ-02) | `shared/usuarios.TraducirErrorPIN` en todos |
| Cambiar un proveedor externo (IA, fotos, Drive) | Un adaptador | Ya está bien: es un puerto |
| Apagar una función | Una llave en Configuración | Ya está bien para las llaves que se ofrecen en pantalla |
| Quitar un módulo entero | Sus lecturas SQL de tablas ajenas no las avisa el compilador (ARQ-09) | Prueba de dueños de tablas |

## Arreglos propuestos, en orden

1. ARQ-04: carrera del falso (chico).
2. ARQ-01, ARQ-02 y ARQ-06: PIN y `clave_solicitud` en `shared` (chico).
3. ARQ-08: validación del receptor única y sacar el 429 duplicado de pos (mediano).
4. ARQ-07, primera parte: tabla de casos común a los dos motores (mediano).
5. ARQ-11: `Completo()` al arrancar y traducciones fuera de `run` (mediano).
6. ARQ-05 y ARQ-09: contratos de falsos y dueños de tablas (mediano).
7. ARQ-03, ARQ-10, ARQ-12 y ARQ-13: limpieza (chico).
8. ARQ-07, segunda parte: unir los motores, con los puntos 3 y 4 ya en verde (grande).

## Revisado y bien

- **Dominio sin infraestructura:** `go list` no muestra ningún dominio que importe adaptadores, SQL ni HTTP.
- **Módulos entre sí:** ningún servicio importa otro módulo; los cruces van por `adaptadores/<módulo>`. La excepción es `compras_ia` → `catalogo/dominio`, consciente y justificada en la auditoría anterior. `shared` no importa módulos. `modulos_test.go` cubre los 9 módulos (B14 corregido).
- **Puertos:** todo sistema externo tiene interfaz; todos tienen falso menos Carrefour y Jumbo (ARQ-05).
- **Códigos HTTP:** las tablas de cada módulo coinciden en lo principal (400, 403, 404, 409 y 429 por bloqueo) y un error inesperado da 500 genérico con registro.
- **Permisos del Cajero:** las 427 rutas detectadas figuran todas en `shared/permisos/rutas.go`, como vedadas o permitidas.
- **Reloj:** los servicios de negocio usan el puerto `Reloj`; `time.Now()` queda en `cmd/server`, mediciones, adaptadores reales y `backups/paquete.go:199`.
- **Dinero:** no se encontró `float64` para importes.
- **Llaves en caliente:** todas las editables están conectadas; las congeladas al arrancar no se ofrecen en pantalla.
- **`limite` en las consultas:** los siete lectores vistos rechazan un texto no numérico con 400. No se comparó qué hace cada servicio por encima del tope.
- **Pendientes en el código:** ningún `TODO` ni `FIXME`; los `t.Skip` están justificados.

## Observaciones

- Archivos por partir, por responsabilidad y no por líneas: `catalogo/dominio/importador.go` (1649; `PlanificarImportacion` sola tiene 921), `contabilidad/servicio/clientes.go` (1384; `cobrarEnTx` 323), `contabilidad/servicio/cobro_integrado.go` (1261), `pos/servicio/ticket.go` (1023), `pos/servicio/cobro.go` (`CobrarTicket` 406).
- Interfaces `Repositorio` muy grandes: catálogo 159 métodos, contabilidad 97, pagos 75, pos 50. Conviene partirlas por caso de uso al tocar cada parte, no de una vez.
- «Solo Dueño» sin operador en el contexto: algunos servicios niegan (`catalogo/servicio/stock.go:311`) y otros dejan pasar (`stock.go:54`, `productos.go:654`). En HTTP no tiene efecto, porque `shared/permisos/permisos.go:37-49` siempre pone el operador; en `grupos_precio.go:497` está documentado como intencional.
- Utilitarios repetidos: `soloDigitos` en 7 lugares, `textoNulo`, `enteroNulo`, `boolInt`, `DuenoConPIN` en 3 repositorios.
- El largo máximo de un motivo cambia por módulo (120 en contabilidad, 500 en pos y fiscal); cada uno coincide con su tabla.

## Sospechas sin comprobar

- `compra_pedido_cambio`, `lectura_boleta_resultado` y `lectura_lista_resultado`: no se encontró ninguna lectura en Go y en SQL solo aparecen en la migración que las crea. Pueden ser registro a propósito.
- `PagosMP` falso no filtra por ventana de fechas ni simula una lectura cortada; no se siguió qué pruebas dependen de eso.
- Alguna de las dependencias `Con*` podría fallar abierta si se la olvida; solo se revisó una.

## Seguimiento de 2026-12-22

B12 sigue (ARQ-09). B13 sigue (ARQ-10). B14 corregido. A4 (tomar el puerto antes que nada) corregido en `main.go:225-233`.

## Para otros

- Mercado Pago: comparar línea a línea los dos motores de ARQ-07, sobre todo pago tardío y cancelación.
- ARCA: ARQ-05 (condiciones IVA del falso) y ARQ-08 (receptor).
- Datos: confirmar si las tres tablas de resultados son solo registro.

## No revisado

- No se corrió ninguna suite ni prueba del repo; solo pruebas propias sobre los falsos, en una copia.
- La corrección interna de cada módulo, que es de los otros agentes.
- Tiempos de las suites y si el frontend repite reglas del backend.
