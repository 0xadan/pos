# Análisis — T-PC3-10 Homologación completa y paso a producción

## Tarea (del plan)
> 100 comprobantes en homologación con cortes de red simulados; certificados de producción. *Acepta:* criterio de PC-3 (sección 9): «100 comprobantes en homologación con cortes de red simulados y cero duplicados; luego una semana en producción».

Marcas: [Persona] implícito. Decisión del Dueño real 2026-12-12 (AUTONOMO.md): se hace todo lo automatizable y cierra `cerrada salvo [Persona]`, sin tildar. Nunca ARCA producción ni credenciales reales en pruebas.

## En alcance
| ID | Qué pide (resumen) | Parte de esta tarea |
| :--- | :--- | :--- |
| RF-10 / CU-02 | Factura C por pago digital; número guardado antes de `FECAESolicitar`; respuesta perdida -> `FECompConsultar` antes de reintentar | Prueba de 100 con cortes + guion real |
| RF-09 | CUIT, certificado, PV; WSAA | Solo verificación real (signingTime, TA) y pasos de certificados de producción |
| RN-11 / CP-23 | `CondicionIVAReceptorId` en todo CAE (5 por defecto) | Falso/httptest ya cubre; real = chequeo del Dueño |
| RN-04, RN-10, RN-16, RN-19 | Una factura por pago; cola por CUIT+PV; CUIT de la cuenta; fecha nueva tras liberar | Se ejercitan en la corrida de 100 |
| RF-38 (ADR 0044) | NC con `CbtesAsoc` | Incluir algunas NC en la corrida; orden XML = chequeo real |
| Criterio PC-3 (sec. 9) | 100 comprobantes, cortes simulados, cero duplicados; una semana en producción | 100 con falso: automático. Homologación real y semana en producción: [Persona] |

### Escenarios de la etapa en curso
- `@PC-3` HU-08 (8 escenarios, cobro QR/mixto/rubro/identificación): ya cumplidos por T-PC3-04/05/12; acá solo se reusan en la corrida. No hay escenario Gherkin propio de «100 comprobantes»: lo verifica la prueba nueva.

### Casos de prueba del criterio *Acepta*
- CP-23 — falso/`httptest`: ya hecho (T-PC3-02). Real: guion.
- Nuevo (sin CP en el maestro): 100 comprobantes, cortes simulados, cero duplicados (ver Huecos 5).

### Reglas de CLAUDE.md que aplican
- Idempotencia ARCA: número y fecha guardados antes de enviar; `FECompConsultar` antes de reintentar; nunca reintentar a ciegas; una cola por CUIT+PV (ADR 0039).
- Incierto por defecto; `R` siempre rechazo (ADR 0038); plazos 8 s / 9 s (ADR 0043).
- Secretos: certificado/clave/TA cifrados con la clave de datos; nunca en repo ni logs; el guion no imprime tokens, TA ni clave.
- Pruebas: nunca ARCA producción ni credenciales reales; `POS_ARCA=falso` en `make test`.
- Red: WSAA/WSFE solo al probar conexión, facturar o consultar (ADR 0037/0038).
- ARCA nunca dentro de la transacción de la venta; el outbox entrega al menos una vez.
- Sin migraciones ni cambios de maestro; ADR nuevo solo si se agrega subcomando público.

## Arrastres «a confirmar en T-PC3-10» (clasificación)
| Arrastre (origen) | Automático (falso/httptest) | Chequeo del Dueño en el guion |
| :--- | :--- | :--- |
| Firma CMS sin `signingTime` (T-PC3-01, ADR 0037) | Ya verificada con `asn1` y `openssl` | `LoginCms` real en homologación; si falla, reabrir ADR 0037 |
| CP-23 real (T-PC3-02) | Falso y httptest ya | Un CAE real con `CondicionIVAReceptorId`=5 |
| Ids 5/6 de condición IVA y 10245 (T-PC3-02) | El falso devuelve solo el 5 | `FEParamGetCondicionIvaReceptor` real: imprimir ids; ¿10245 es el código sin condición? |
| `FECompConsultar` de número inexistente y reenvío con último = N−1 (T-PC3-03, ADR 0039) | Falso con `ok=false`; ya probado | Consultar N+1 real; ver si responde error o «no existe»; ver el reenvío |
| PV exclusivo del POS (T-PC3-03/05) | Nada | Alta del PV en ARCA y aviso en el guion; si es compartido, `NUMERO_AJENO` |
| Condiciones 1/4/6 exigen CUIT; CUIL tipo 80 (T-PC3-05, ADR 0041 #12) | Dominio ya lo valida | Un CAE por cada combinación; cambiar el ADR si ARCA dice otra cosa |
| Liberar número con conflicto (T-PC3-08) | Ya probado con falso (`EmitirPorFuera`) | Una vez en homologación antes de instalar |
| Orden de `CbtesAsoc` y QR vigente (ADR 0044/0043) | Golden del XML | NC real; escaneo del QR en la TM-T20II |
| `alreadyAuthenticated` (ADR 0038) | `httptest` ya | Observar: pedir TA dos veces |
| Certificado de producción y `POS_ARCA=produccion` | Arranque con valor inválido corta (ya) | Lista de pasos (doc) y [Persona] |

## Fuera de alcance (y quién lo hace)
- Una semana en producción, certificado de producción, alta del PV, instalar con `POS_ARCA=produccion` -> [Persona].
- Corrida real contra homologación -> [Persona] con el guion.
- Tope anual (T-PC3-09), cobros recibidos (T-PC3-11), conciliación (T-PC5-08), instalación (PC-6), PC-4 en adelante.

## Dependencias
- Usa: T-PC3-01 (WSAA), 02 (WSFE), 03 (emisor/cola), 04, 05, 06, 07 (NC), 08 (contingencia), 11.
- `fiscal/servicio.Emitir`, `adaptadores/falso.WSFE` (perillas `PerderRespuestaVeces`, `Err`, `Rechazar`, `EmitirPorFuera`), `fiscaltest`, `certprueba`.
- Falta: no hay subcomando de homologación en `cmd/server` (solo dueno-pin, prueba-impresora, etc.); el falso no corta por probabilidad ni por plazo.
- Prepara: `cierre-etapa` de PC-3 y el tag `etapa-pc-3`.

## Huecos y preguntas
| # | Pregunta | Opciones | Recomendación | ¿Bloquea? |
| :--- | :--- | :--- | :--- | :--- |
| 1 | Forma del guion real | a) subcomando `pos-server homologacion` b) script shell c) `go test` con tag | a) usa el mismo código de producción, lee secretos de la base/clave de datos y pide PIN; ADR corto | no |
| 2 | ¿La corrida de 100 usa outbox completo o `Emitir` directo? | a) outbox + `VentaConfirmada` (falso, automática) b) `Emitir` directo | Automática con outbox completo y el falso (prueba el camino real); el guion real usa `Emitir` sobre comprobantes sembrados, con un CUIT de homologación | no |
| 3 | Cómo se simulan los cortes en homologación real | a) decorador sobre `dominio.WSFE` que llama a ARCA y descarta la respuesta (`ErrResultadoIncierto`); b) cortar antes del envío; c) proxy/iptables | a) y b) mezclados con semilla fija; c) no | no |
| 4 | Mezcla de cortes en la prueba de 100 | a) 1/3 sin cortes, resto: perder respuesta, error antes de enviar, rechazo `R`, TA rechazado, plazo vencido b) aleatoria | a) con semilla fija, para que sea reproducible | no |
| 5 | «Cero duplicados» ¿cómo se mide? | a) 100 números consecutivos sin huecos ni repetidos, un CAE por comprobante, `FECompConsultar` coincide, 0 incidentes b) solo cuenta | a) en el falso; en el guion, el mismo informe contra ARCA | no |
| 6 | ¿Cuántos comprobantes sale a producir el guion real? ¿incluye NC y casos 1/4/6/CUIL? | a) 100 + NC + condiciones b) solo 100 | a) 100 con parámetro `--cantidad`; las NC y condiciones son pasos aparte | no |
| 7 | ¿El guion real cuenta como «corrida de homologación» con el CUIT y PV del Dueño en la base real o con base temporal? | a) base temporal + certificado indicado por ruta b) base real | a) base temporal; no toca la base de ventas ni el contador real | no |
| 8 | Entregable de producción | a) `docs/runbooks/` con la lista de pasos (certificado, CSR, delegación del servicio WSFE, PV «RECE para aplicación y web services», `POS_ARCA=produccion`, semana de prueba) b) dentro de `docs/decisiones` | a) pero el ADR es opcional; no toca el maestro | no |
| 9 | Si el guion falla con la firma CMS, ¿qué hace la tarea? | a) solo informa y deja la reapertura del ADR 0037 b) corregir | a); sin certificados no se puede reproducir | no |
| 10 | El criterio PC-3 pide «una semana en producción»: ¿qué ve el Dueño que cumple? | a) informe del guion + 7 días con 0 incidentes; b) criterio sin informe | a) lista de chequeo en el runbook | no |

## Riesgos
- Que el falso tenga reglas más laxas que ARCA (ver arrastres): la prueba de 100 no reemplaza la homologación real.
- Que el guion imprima o guarde secretos (certificado, clave, TA): filtro de `slog` y revisión de seguridad.
- Que un subcomando de homologación conecte por error a producción: debe rechazar `POS_ARCA=produccion` y `falso`.
- Tiempo del 100 con el reloj real si se simulan plazos: usar reloj falso.
