# Análisis — T-PC4-02 Usuarios Cajero, roles y cambio de operador

> Modo backend (`.agents/ORQUESTADOR.md` §12.2). La tarea tiene parte de backend y toca varios módulos.

## Tarea (del plan)
> Permisos de Cajero, bloqueo tras 5 PIN fallidos, `U` (RF-26 parte PC-4, RF-32). *Acepta:* CP-20 y los escenarios `@PC-4` de HU-03.

Marcas: ninguna. De ella dependen T-PC4-08 (notas de turno) y T-PC5-10 (roles del asistente IA).

## En alcance (Backend)
| ID | Qué pide (resumen) | Parte de esta tarea |
| :--- | :--- | :--- |
| RF-26 | PC-4: usuarios Cajero con permisos restringidos y bloqueo tras 5 PIN fallidos. | Solo la parte PC-4 |
| RF-32 | Cambio de operador con PIN (`U`) sin perder el ticket activo. | Verificar el PIN y fijar el operador |
| RN-21 | Acciones sensibles con usuario, autorizante, dispositivo y detalle; desde PC-4 no piden PIN si el operador ya es el Dueño. | El criterio de «pedir PIN» pasa a depender del rol del operador |
| Sección 3 (roles) | El Cajero opera la caja; sin costos, márgenes ni configuración fiscal. | Hacerlo cumplir en la API |
| RF-77, RF-53 y RN-21 | Confirmar a mano un cobro digital o tarjeta manual pide PIN **solo si el operador es Cajero**. | Activarlo (ADR 0024 lo dejó para PC-4) |
| RN-21 (usuarios) | «Cambio de configuración, feature flags o usuarios» pide PIN del Dueño y se audita. | Alta, baja y cambio de PIN de Cajeros |
| 7.2 `USUARIO` | `rol`, `pin_hash`, `intentos_fallidos`, `bloqueado_hasta`, `activo`. | Ya están en `0001_inicial.sql` |

### Escenarios `@PC-4` de HU-03
- «Cambiar operador sin perder el ticket»: ticket de 4 ítems en espera, cambio de operador con PIN válido de Cajero, el nuevo operador lo ve. Backend: prueba de API (el ticket pausado es de la caja). La tecla `U` y `Q` son pantalla.
- «Acción sensible bloqueada para Cajero»: con Cajero activo, anular, `D` o `G` exigen PIN del Dueño; auditoría con el Cajero como usuario y el Dueño como autorizante. Backend: prueba de API.

### Casos de prueba
- CP-20 «Cajero sin permiso (PC-4)»: con sesión Cajero, `D`, `G` o anulación piden PIN del Dueño y quedan auditados con usuario y autorizante.

## Pantalla diferida (`docs/tareas/FRONTEND-PENDIENTE.md`)
- Tecla `U` y su modal de PIN, indicador del operador activo, pantalla de usuarios en Configuración, fila de la ayuda `H`, y que los modales de PIN no aparezcan cuando opera el Dueño.

## Reglas de CLAUDE.md que aplican
- Auditoría RN-21 y PIN del Dueño; tablas de registro de solo agregado.
- Argon2id con pepper (ADR 0006); el PIN nunca va a logs, auditoría ni respuestas (`registro.Secreto`).
- Offline primero: el bloqueo se calcula con el reloj local (puerto Reloj).
- Hexagonal: los puertos `VerificarDueno` de pos, catálogo, fiscal y pagos pasan por `shared/usuarios`.
- Toda función expuesta por API. Fechas en UTC. Migraciones solo hacia adelante, número con `reservar.py`.
- Mensajes en rioplatense.

## Lo que ya existe
- `backend/migrations/0001_inicial.sql`: tabla `usuario` con `rol DUENO|CAJERO`, `pin_hash`, `intentos_fallidos`, `bloqueado_hasta`, `activo`, `deleted_at`. No hace falta migración para el bloqueo.
- `backend/internal/shared/usuarios/servicio.go`: `RequierePIN(Solicitud{Accion, OperadorID, DispositivoID, PIN})` verifica solo el PIN del Dueño; `Dueno`, `AsegurarDueno`, `FijarPINDueno`, `CambiarPINDueno`; audita `PIN_RECHAZADO`. Comentario: «No toca intentos_fallidos ni bloqueado_hasta (el bloqueo es de PC-4)».
- ADR 0006 y 0010: PIN de 4 a 8 dígitos; «PIN corto sin bloqueo hasta PC-4 (T-PC4-02)» como riesgo aceptado (también al emparejar).
- Adaptadores `VerificarDueno`: `pos/adaptadores/usuarios/adaptador.go`, `catalogo/adaptadores/usuarios/pin.go`, `fiscal/adaptadores/usuarios/adaptador.go`, `pagos/adaptadores/usuarios/adaptador.go`.
- `shared/sesion/servicio.go`: sesión por dispositivo (cookie `pos_sesion`), sin operador. El operador sale de `venta.usuario_id` (`pos/servicio/ajustes.go`).
- `contabilidad` (turno, cierres, movimientos, clientes) y `pos/servicio/cajon.go` atribuyen todo al Dueño (`DuenoConPIN`).
- `config/atajos.json` ya define `"cambiar_usuario": "U"` (deshabilitada hasta PC-4).
- ADR 0024: `COBRO_DIGITAL_MANUAL` auditado sin PIN en PC-1; PC-4 activa el PIN para el Cajero.
- El trigger de `0006_ventas.sql` impide cambiar `venta.usuario_id`.

**Falta para PC-4:** alta, baja y cambio de PIN de Cajero; verificar el PIN de cualquier usuario; contador y bloqueo; operador activo de la caja; cambio de operador; «el Dueño no repite PIN»; PIN del Dueño en el cobro manual de un Cajero; dejar de atribuir todo al Dueño.

## Fuera de alcance (y quién lo hace)
- Notas de turno (RF-91) → T-PC4-08. Asistente IA con roles → T-PC5-10. Tablero de auditoría (RF-46) → PC-6.
- Informe de aperturas de cajón y anulaciones (RF-76) → T-PC4-05.
- Recuperación de un PIN del Dueño olvidado → ya resuelto con `pos-server dueno-pin` (ADR 0006).

## Huecos y preguntas
Resolución de cada uno en `ESTADO.md` → «Decisiones tomadas en la tarea».

| # | Pregunta | Opciones | Recomendación (conservadora) | ¿Bloquea? |
| :--- | :--- | :--- | :--- | :--- |
| 1 | ¿Quién da de alta Cajeros y cómo? | a) API con PIN del Dueño (RN-21). b) Solo subcomando. | a) alta, baja lógica y cambio de PIN por API, auditado. | No |
| 2 | ¿Qué permisos exactos tiene el Cajero? La sección 3 es genérica. | a) RN-21 + «sin costos, márgenes ni configuración fiscal», mapa rol→acción centralizado. b) Lista por endpoint aprobada por el Dueño. | a), con la lista de rutas vedadas escrita en el plan para que el Dueño la vea. | Sí |
| 3 | ¿Cuánto dura el bloqueo tras 5 PIN fallidos? Hay `bloqueado_hasta` sin duración. | a) Temporal fijo. b) Hasta que el Dueño lo levante. | a) temporal fijo en código; el contador vuelve a 0 con un acierto. | Sí |
| 4 | ¿El bloqueo aplica al Dueño? | a) Solo Cajeros. b) Todos. | b) todos, siempre temporal (un Dueño trabado para siempre deja la caja sin acciones sensibles). | Sí |
| 5 | ¿Cómo se desbloquea un Cajero? | a) El Dueño por API. b) Solo vence. | Vence solo y el Dueño puede levantarlo antes (auditado). | No |
| 6 | ¿El cambio de operador exige cierre de turno? | a) No. b) Sí. | a) el turno es de la caja (RF-32: sin perder el ticket). | No |
| 7 | ¿Qué usuario queda en la venta en curso o en espera al cambiar de operador? | a) La venta conserva al que la abrió; las acciones nuevas auditan al operador del momento. b) La venta pasa al nuevo operador (hay que levantar el trigger). | A decidir: a) no toca el trigger ni la tabla de registro. | Sí |
| 8 | ¿Dónde vive el operador activo? | a) Persistido por dispositivo. b) En memoria. | A decidir en el plan; sin operador explícito, opera el Dueño. | No |
| 9 | ¿Operador por defecto al abrir la caja? | a) El Dueño (como hoy). b) Pedir PIN al abrir. | a) | No |
| 10 | Con operador Dueño, ¿alguna acción conserva el PIN? RN-21: «no lo piden si el operador ya es el Dueño». | a) Ninguna. b) Algunas (emparejar, restaurar, actualizar, usuarios, cambio de PIN). | A decidir. | Sí |
| 11 | ¿Los intentos cuentan por usuario o global? | a) Por usuario cuyo PIN se verifica. b) Global. | a) | No |
| 12 | ¿Cómo se identifica al usuario en el cambio de operador: PIN solo o usuario + PIN? | a) Usuario elegido + PIN. b) PIN solo (obliga a PIN únicos y a probar el hash contra todos). | A decidir; error único «PIN incorrecto» en cualquier caso. | Sí |

## Riesgos
- Cambiar la atribución fija al Dueño toca muchos servicios y pruebas: conviene un solo puerto de «operador vigente».
- El contador de intentos escribe en `usuario` durante la verificación (una sola conexión de escritura; la auditoría no se anida, ADR 0006).
- Cambiar una ruta o permiso que ya existía obliga a correr `make test-e2e` entera en F5.
