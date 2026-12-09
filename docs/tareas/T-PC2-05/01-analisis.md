# Análisis — T-PC2-05 Transferencias automáticas

## Tarea (del plan)
> Según ADR 0002: búsqueda por monto exacto, ventana de RN-03, `UNIQUE` del pago (RN-12). *Acepta:* CP-06 y CP-21. La PoC dio positivo (ADR 0002, Opción A), la tarea sigue.

Marcas: ninguna (sin [Persona] ni [Bloquea]).

## En alcance
| ID | Qué pide (resumen) | Parte de esta tarea |
| :--- | :--- | :--- |
| RF-08 | Detección de transferencias por polling con pago de uso único | Solo la parte "transferencias" (el QR estático ya está en T-PC2-03/04) |
| RF-07 | Cuenta MP con token | Se usa el token ya cifrado (T-PC2-02); sin cambios |
| RF-77 | Modo Manual de Transferencia, respaldo permanente | No se toca; sigue como salida (sin internet / MP no responde) |
| RN-03 | Transferencia: pagos aprobados, monto exacto, de `antes_min` antes de abrir el cobro a `despues_min` después (config: 3 y 5); descarta los ya usados; nombre del pagador solo si MP lo informa; 2+ coincidencias = selección manual | Total |
| RN-12 | `UNIQUE` sobre ID externo del pago (`pago.id_externo`, índice `pago_id_externo` ya existe, 0007) | Total para transferencia: guardar `mp:<id>` |
| 7.4 | Intento: `EsperandoPago -> Aprobado` por "transferencia elegida"; venta `EsperandoPago -> Confirmada` | Usar las transiciones existentes; sin estados nuevos |
| CU-01 Alt. B | `2`: muestra alias/CVU y monto; poller busca; 1 coincidencia no usada: ofrece confirmar; 2+: pide elegir | Total |
| ADR 0002 | Filtros: `range=date_created`, `status=approved`, `sort=date_created desc`, `limit=30`; defensivos `status_detail=accredited`, `payment_type_id=bank_transfer`, `payment_method_id` cvu (EqualFold), `operation_type=account_fund`; monto con `json.Number` + `dinero.ParsearCentavos`; fechas RFC3339 a UTC; `id` int64 guardado como `mp:<id>`; nunca mostrar `payer`; desempate por monto, hora al segundo (Buenos Aires), últimos caracteres de `e2e_id` e ID de operación | Total |
| ADR 0029/0030/0031 | Puerto por adaptador real/falso (`POS_MP`), token solo en `Authorization`, sin redirecciones, timeout 5 s; poller por cuenta cada 2 s solo con intento abierto; 429 con espera por cuenta; salida de red acotada | Se reutiliza `pollerQR`; ADR 0031 ya anticipa "T-PC2-05 usa el mismo poller por cuenta" |

### Escenarios de la etapa en curso
- No hay escenarios Gherkin `@PC-2` en el maestro (la búsqueda `@PC-2` no devuelve resultados): se verifica con CP-06 y CP-21 (propuesta: confirmar con el Dueño si hace falta agregar escenarios, sin editar el maestro).
- Los `@PC-1` de HU-16 (transferencia manual) deben seguir verdes.

### Casos de prueba del criterio *Acepta*
- CP-06 — 2 pagos iguales en la ventana: exige elegir; no cierra solo.
- CP-21 — Transferencia ya usada: la segunda venta no la ofrece.

### Reglas de CLAUDE.md que aplican
- Centavos `int64`, nada de `float` (el monto de MP llega como número JSON: `UseNumber`).
- Un pago externo, una venta: `UNIQUE` sobre el ID; `mp:<id>`.
- Idempotencia: confirmación en una transacción (venta, pago, intento, outbox); manejador idempotente.
- Pruebas: `POS_MP=falso` / `httptest`; nunca MP real. Citar `// RN-03`, `// RN-12`, `// CP-06`, `// CP-21`.
- Secretos: el token nunca en logs ni errores; Red: la consulta sale solo con intento abierto, respetando el 429 (actualizar CLAUDE.md si cambia lo que sale a la red).
- Offline: sin internet cae a Manual (RF-77) sin trabar la venta.
- Interfaz: elegir entre coincidencias con controles visibles, no solo teclado; el lector se ignora en el modal de cobro (RN-15).
- Auditoría RN-21: confirmar a mano sigue pidiendo PIN al Cajero (no cambia).

## Fuera de alcance (y quién lo hace)
- Cobros recibidos sin venta, panel y consulta cada 30 s, "A revisar", facturar solos (RN-23, RF-80) -> T-PC2-09.
- "Aprobar manualmente" y vínculo posterior del pago real al `PAGO` manual (CU-01 Alt. D, RN-23.3 parte manual), pagos mixtos digitales -> T-PC2-07.
- Point -> T-PC2-06. Facturación del pago (RN-04) -> PC-3.
- Transferencia MP->MP (`money_transfer`): ADR 0002 pide verificarla antes de fijar el filtro; ver hueco 7.
- Aviso de pago tardío / `PAGO_QR_SIN_VENTA` para transferencias: ver hueco 8.

## Dependencias
- Previas que se usan: T-PC2-02 (token/cuenta, `CuentasMP`), T-PC2-03 (`INTENTO_COBRO` con `medio` ya admite `TRANSFERENCIA`, ver `0015`), T-PC2-04 (`pollerQR`, `limite_mp.go`, WS `cobro_qr`/`cobro_visor`), T-PC1-23 (medio manual).
- Hoy NO existe: puerto de búsqueda de pagos (solo `CuentasMP` y `OrdenesMP` en `pagos/dominio`), ni adaptador real/falso de `payments/search`, ni lectura de `transferencia_ventana` en el código de cobro (solo está en `config/features.json`).
- Deja preparado para T-PC2-09 (mismo puerto de búsqueda, otro filtro) y T-PC2-07 (vínculo `mp:<id>` a pago manual; el trigger de 0007 ya permite vincular `id_externo` desde `aprobado_manual`).

## Huecos y preguntas
| # | Pregunta | Opciones | Recomendación | ¿Bloquea? |
| :--- | :--- | :--- | :--- | :--- |
| 1 | Ventana: ¿se mide contra la apertura del cobro (modal `2`) o contra cada consulta? | a) fija: `abrió-3 min` a `abrió+5 min`; b) la parte "después" se desliza hasta ahora mientras dure el cobro | a (RN-03 literal). Si vence la ventana el cobro sigue abierto: ¿qué se muestra? | no |
| 2 | Pasados los 5 min sin pago, ¿qué pasa con el intento? ¿vence, o espera hasta que el cajero cancele? ¿hay botón "Buscar de nuevo"? | a) intento `Vencido` a los `despues_min`; b) sigue `EsperandoPago` sin buscar más, el cajero cancela o pasa a Manual; c) b) + botón "Revisar ahora" | c: no hay `expiration_time` en transferencia | sí (define estados y UI) |
| 3 | Dos coincidencias (CP-06): ¿qué datos ve el cajero y se puede cerrar con una sola elegida? | a) lista con monto, hora al segundo, últimos 6-8 del `e2e_id`, ID operación (ADR 0002); b) además pedir al cliente el comprobante | a. ¿Cuántos caracteres del `e2e_id`? (propongo 6) | no |
| 4 | Con 1 coincidencia no usada: ¿se confirma sola o se "ofrece confirmar"? | a) ofrece, el cajero toca Confirmar (CU-01 literal); b) cierra sola | a (CP-06 dice "no cierra solo" solo para 2+, pero CU-01 dice ofrece) | sí |
| 5 | Dos ventas abiertas/pausadas por el mismo monto: ¿el pago ya elegido en una desaparece de la otra? Con una sola caja el intento abierto es único por cuenta, pero hay ticket pausado y varias cuentas | a) exclusión por `pago.id_externo` al listar y `UNIQUE` al confirmar (carrera: el segundo falla con mensaje "ya se usó, elegí otro"); b) además reservar el pago al elegir | a | no |
| 6 | Índice `intento_abierto_cuenta` (0015): un intento abierto por cuenta sirve para QR, pero una transferencia con la misma cuenta que un QR abierto choca. ¿Se permite un cobro QR y otro transferencia a la vez? | a) no, un solo intento abierto por cuenta (ya es así; F-D1 de ADR 0031); b) migración nueva | a. Las ventas de la caja son una por vez | no |
| 7 | ADR 0002 pide probar 1 transferencia MP->MP antes de fijar el filtro. ¿Se hace ahora o queda fuera? RN-23.1 cuenta el envío desde otra cuenta MP como transferencia recibida | a) el Dueño la prueba ([Persona]) y va un ADR complementario; b) queda solo `account_fund`, MP->MP se confirma a mano | b para esta tarea, a como pendiente de T-PC2-09 | sí (define el filtro) |
| 8 | Si la transferencia aparece cuando la venta ya pasó a Manual o se canceló, ¿hay aviso de pago tardío como el QR (D1/D6, `PAGO_QR_SIN_VENTA`)? | a) no, lo cubre T-PC2-09/T-PC2-07; b) aviso igual que el QR | a | no |
| 9 | `mp_integracion_enabled` está `false` por defecto: ¿`2` en el modal usa automático solo con la cuenta `MP` y la bandera prendida? Cuenta sin token cae a Manual | a) automático solo si bandera + cuenta `MP`; si no, Manual como hoy | a | no |
| 10 | Cuenta MP sin caja elegida (`mp_external_pos_id` nulo): la transferencia no la necesita, ¿se permite? | a) sí (solo token y `mp_user_id`); b) exige caja | a | no |
| 11 | Monto exacto: ¿se implementa "centavos aleatorios" (RN-03 opcional)? | a) no; b) sí | a (opcional, cambiaría el monto cobrado) | no |
| 12 | `limit=30` sin paginar: con >30 pagos en la ventana se pierde alguno. ¿Aceptable? | a) sí, ventana de 8 min; b) paginar | a (anotar el supuesto) | no |
| 13 | ¿Qué nombre ve el cajero del pagador? ADR 0002 prohíbe `payer`; RN-03 dice "solo si MP lo informa" | a) nunca mostrar nombre en esta etapa; b) solo `bank_info.payer` si no está vacío | b | no |
| 14 | Intento `TRANSFERENCIA`: ¿lleva `idempotency_key` y `external_reference` (campos NOT NULL y UNIQUE) aunque no haya orden en MP? | a) se generan igual por ser internos; no se envían a MP | a | no |

## Riesgos
- La PoC se hizo con 2 transferencias; el ID de `payments/search` es el que viaja a `mp:<id>`, y el QR usa `mp:PAY...` (ADR 0030 supone que puede no coincidir): al vincular en T-PC2-07/T-PC2-09 los formatos deben ser compatibles.
- `payments/search` es un endpoint legacy que MP puede cambiar; la reversión es apagar `mp_integracion_enabled` (ADR 0002).
- Carrera entre dos cajas/ventas sobre el mismo pago: la defensa es el `UNIQUE` y el trigger de 0007.
- La hora de la PC mal ajustada desplaza la ventana (la instalación configura NTP, T-PC1-26).
