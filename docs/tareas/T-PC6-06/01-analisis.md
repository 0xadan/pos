# Análisis — T-PC6-06 Tablero de auditoría

## Tarea (del plan)
> RF-46. *Acepta:* parte de auditoría de HU-15.
Marcas: ninguna. Modo backend: hay parte de backend (consulta + API); la pantalla se difiere.

## En alcance
| ID | Qué pide (resumen) | Parte de esta tarea |
| :--- | :--- | :--- |
| RF-46 | «Registro de auditoría de las acciones sensibles de RN-21 desde PC-1 (cada tarea registra las suyas); tablero de consulta en PC-6.» (Must, PC-1/PC-6) | solo el «tablero de consulta» (el registro ya existe) |
| RN-21 | Las acciones «quedan en LOG_AUDITORIA con usuario, autorizante, dispositivo y detalle» + tabla de ~27 acciones (PIN sí/no) | el tablero las **muestra**; no agrega ni cambia acciones |
| 7.2 LOG_AUDITORIA | `id, usuario_id, autorizado_por, dispositivo_id, accion ("ver RN-21"), entidad, entidad_id, detalle_json, fecha_hora`; registro de solo agregado, nunca se borra | lectura |
| HU-15 | «Dado que ... un cajero anuló un ítem con PIN / Cuando abro el panel de control / Entonces veo "Arroz 1kg" como precio desactualizado **y la anulación en el tablero de auditoría**» | solo la mitad «anulación en el tablero» |

### Escenarios de la etapa en curso
- `@PC-6` HU-15 «Panel del Dueño»: mitad auditoría. En backend: una anulación hecha por un Cajero con PIN del Dueño aparece en la consulta (usuario=Cajero, autorizante=Dueño). «Abro el panel» y el render = pantalla diferida.
- (HU-17 y HU-03 piden «queda en LOG_AUDITORIA»: son `@PC-1`/`@PC-4`, ya cumplidos; no se rehacen.)

### Casos de prueba del criterio *Acepta*
- Ningún CP del maestro cita el tablero. Cubre CP-20 / CP-41 solo de forma indirecta (ya cerrados). Pruebas nuevas citan RF-46 y RN-21 (`// RF-46`).

### Reglas de CLAUDE.md que aplican
- Auditoría: tablas de registro de solo agregado; el tablero es **solo lectura** (nada de UPDATE/DELETE; ver triggers de 0001).
- Secretos nunca en logs ni salidas: `detalle_json` se guarda ya redactado por `registro.RedactarJSON`, pero la API no debe exponer más de lo necesario.
- Fechas: UTC en base, mostrar/filtrar en America/Argentina/Buenos_Aires (como `zonaControl` del informe de control).
- Dinero en centavos int64 en lo que se muestre; mensajes en español rioplatense.
- Toda función de la PC expuesta por API (la fase Android reutiliza). Ruta nueva obliga a clasificarla en `permisos.Vedadas` o `Permitidas` (`cmd/server/permisos_test.go`).
- Hexagonal: lectura en `adaptadores/sqlite` del módulo, regla en dominio; sin migración salvo que se decida un índice (ver hueco 6). Evitar dependencia nueva.
- Modo backend: contrato en `02-plan.md`, pantalla a `docs/tareas/FRONTEND-PENDIENTE.md`. CHANGELOG.
- Cualquier cambio al maestro (p. ej. definir el tablero) solo con aprobación del Dueño.

## Inventario de lo que ya existe
**Tabla** `log_auditoria` (0001_inicial.sql): `id, usuario_id NOT NULL, autorizado_por NULL, dispositivo_id NOT NULL, accion, entidad NOT NULL, entidad_id NULL, detalle_json NOT NULL (json_valid), fecha_hora, created_at` (UTC ms con Z). Triggers: sin UPDATE, sin DELETE, sin reemplazo. **No hay índices** sobre `fecha_hora`/`accion`/`usuario_id` (revisar migraciones posteriores en F2).
**Escritura**: único camino `shared/auditoria.Servicio.Registrar/RegistrarSolo`: catálogo cerrado de acciones (`accionesAuditoria()` en `cmd/server/inicio.go`, `ErrAccionDesconocida`), entidad obligatoria, detalle redactado (claves token/clave/pin/frase/cert/...). Usuario = operador; autorizante = Dueño que dio PIN (si hubo); dispositivo = `dispositivo_id`.
**Acciones por módulo** (constantes `Accion*`; lista tomada del código, F2 debe confirmarla con el catálogo `Acciones()` de cada módulo):
- pos: ITEM_BORRADO, TICKET_CANCELADO, FIADO_SOBRE_LIMITE, TICKET_REIMPRESO, DESCUENTO_MANUAL, RECARGO_MANUAL, DEVOLUCION_REGISTRADA, CAJON_ABIERTO, COBRO_DIGITAL_MANUAL, COBRO_POINT_MANUAL, PAGO_QR_SIN_VENTA, PAGO_QR_NO_COINCIDE, COBRO_QR_SIN_CONFIRMAR, VINCULO_COBRO_FALLIDO, RUBRO_CONFIRMADO, NOTA_CREDITO_COBRO
- contabilidad: TURNO_ABIERTO, CIERRE_X, CIERRE_Z, CIERRE_REIMPRESO, INGRESO_CAJA, RETIRO_CAJA, PAGO_PROVEEDOR, LIMITE_FIADO_CAMBIADO
- catalogo: PRECIO_CAMBIADO, PRECIO_PACK_CAMBIADO, COSTO_CAMBIADO
- shared/usuarios: PIN_DUENO_CONFIGURADO, PIN_DUENO_CAMBIADO, PIN_RECHAZADO, USUARIO_CREADO, USUARIO_DESACTIVADO, USUARIO_PIN_CAMBIADO, USUARIO_BLOQUEADO
- shared/configuracion: CONFIGURACION_CAMBIADA
- pagos: COBRO_NO_ES_VENTA, COBRO_FACTURADO_MANUAL, FACTURACION_COBROS_CAMBIADA (+ las de comisiones y cuentas MP)
- fiscal: COMPROBANTE_REENVIADO, COMPROBANTE_DESCARTADO, SERIE_DESTRABADA
- ofertas: OFERTA_BAJO_PISO
- cmd/server: restaurar backup, backup creado, actualización del sistema, volver atrás (`AccionRestaurarBackup`, etc.)
- hardware: `Acciones()` (cajón de prueba); backups y compras_ia también escriben (frase, conexión Drive, boletas/listas).
**Informe de control existente** (RF-76, T-PC4-05): `pos/dominio/informe_control.go`, SQL en `pos/adaptadores/sqlite/informe_control.go` (filtra solo CAJON_ABIERTO, DEVOLUCION_REGISTRADA y DESCUENTO_MANUAL con `origen='caja'`), rutas `GET /api/informes/control` y `.csv` (`desde`/`hasta`), ambas en `permisos.Vedadas` (solo Dueño). Resumen por usuario de 3 tipos con montos. **No duplicar**: el tablero es el listado general de **todas** las acciones, sin agregados monetarios; reutiliza el patrón de rango de fechas, zona horaria y CSV (`csvseguro.Celda`, `;`, BOM, CRLF).

## Qué dice el maestro del tablero
Casi nada: RF-46 («tablero de consulta en PC-6»), PC-6 («tablero de auditoría», 2003 `RF ... 46 (tablero)`), tabla de RN-21 y 2239 «Auditoría | Tablero de acciones sensibles | PC-6». No define filtros, columnas, paginación ni rol. RNF: solo RNF-04 (nunca secretos en logs). Permisos Cajero: RF-26 (usuarios Cajero con permisos restringidos). HU-15 habla de «panel de control» del Dueño (abre el panel y ve el tablero).

## Fuera de alcance (y quién lo hace)
- Precios desactualizados y vencimientos (RF-45, RF-36) → T-PC6-05.
- Pantalla del panel/tablero, teclas, ayuda `H` → «Pantalla diferida» (`FRONTEND-PENDIENTE.md`; Mostrador, `/pos:disenar`).
- Registrar acciones nuevas o cambiar las existentes (cada tarea registra las suyas).
- Tablero del Dueño en celular (RF-79, AND-3).

## Backend vs Pantalla diferida
- Backend: consulta de solo lectura de `log_auditoria` con nombres resueltos (usuario, autorizante, dispositivo), filtros, paginación, CSV opcional, permiso, pruebas (incl. el caso HU-15: Cajero anula con PIN y se ve).
- Pantalla diferida: panel de control con tabla/filtros, «abro el panel», mostrar `Arroz 1kg` junto a la anulación.

## Dependencias
- Usa: `log_auditoria` y `auditoria.Servicio` (T-PC1-xx), informe de control (T-PC4-05) como patrón, permisos de T-PC4-02, roles de T-PC4.
- Deja para: pantalla del tablero; T-PC6-05 aporta la otra mitad de HU-15 (el panel las junta en pantalla).
- Previas sin tildar (T-PC4-02..08, T-PC5-xx) según estado.py: verificar contra git/ESTADO.md que el informe de control y permisos estén realmente cerrados.

## Huecos y preguntas (recomendación = la más conservadora, sin ampliar alcance)
| # | Pregunta | Opciones | Recomendación | ¿Bloquea? |
| :--- | :--- | :--- | :--- | :--- |
| 1 | ¿Quién lo ve? | a) solo Dueño b) Cajero ve lo propio | a: ruta en `Vedadas` (como control); sesión Dueño | no |
| 2 | ¿Filtros? | a) solo rango de fechas b) fechas + acción + usuario | b mínimo útil: `desde`/`hasta` (obligatorios, como control), `accion` y `usuario_id` opcionales; sin texto libre ni búsqueda en `detalle` | no |
| 3 | ¿Paginación? | a) ninguna b) `limite` + cursor por `id` | b: orden `id` descendente, `limite` por defecto 100, máximo 500, `antes_de=<id>`; evita traer toda la tabla | no |
| 4 | ¿Qué sale del `detalle_json`? | a) crudo b) lista blanca por acción c) crudo ya redactado | c: se devuelve el JSON tal como se guardó (ya redactado al escribir) más una segunda pasada `registro.RedactarJSON`; no se interpreta por acción (sin ampliar). Riesgo: detalles viejos con datos personales (documento del cliente, etc.): F2 debe revisar los `Detalle:` de cada acción y los de ofertas, clientes y fiscal | no (revisor-seguridad) |
| 5 | ¿Catálogo de acciones para el filtro? | a) lista fija en código b) las que aparecen en la tabla | b `DISTINCT accion` del rango o catálogo `accionesAuditoria()` expuesto; sin etiquetas en español nuevas salvo una tabla corta de rótulos (como `rotulosControl`) con fallback al código | no |
| 6 | ¿Índices? | a) sin migración b) migración con índice por `fecha_hora` | a si el volumen es chico (tabla solo con acciones sensibles); si el plan lo ve necesario, un índice (nunca editar migraciones aplicadas; número vía `reservar.py`) | no |
| 7 | ¿CSV? | a) solo JSON b) JSON + CSV | a: el maestro no lo pide; el CSV es ampliar alcance. Si el Dueño lo quiere, reusar el patrón del control | no |
| 8 | ¿La consulta del tablero queda auditada? | a) no b) sí | a: es lectura; RN-21 no lo lista | no |
| 9 | ¿Qué es «anulación de ítem con PIN»? En el código, borrar ítem (`ITEM_BORRADO`) no pide PIN; anular venta o devolver (`DEVOLUCION_REGISTRADA`) sí. | a) mostrar ambas acciones b) afirmar solo devoluciones | a: el tablero lista todas; el test de HU-15 usa una devolución/anulación con PIN | no |
| 10 | Fechas del filtro: ¿día completo en hora argentina? | a) igual que control b) UTC | a (misma validación y zona que `InformeControl`) | no |
| 11 | ¿Hace falta etiquetar el dispositivo? | a) id b) nombre | b si `dispositivo` tiene nombre en 7.2; si no, id | no |

## Riesgos
- Fuga por `detalle_json`: acciones con datos de cliente/fiscales; hay que auditarlo antes de exponerlo.
- Duplicar el informe de control: mantenerlo separado (3 tipos con montos vs listado general).
- Rutas nuevas sin clasificar rompen `permisos_test.go`.
- Rendimiento de la lista sin índices en HDD (RNF de PC lenta): paginar siempre.
