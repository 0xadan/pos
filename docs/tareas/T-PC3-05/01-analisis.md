# Análisis — T-PC3-05 Validaciones al abrir el cobro

## Tarea (del plan)
> Filtro de cuentas por `CUIT_RUBRO`, aviso si se elige otra, DNI/CUIT/CUIL desde el tope de RN-09, condición IVA del receptor (RF-54, RN-09, RN-11, RN-16). *Acepta:* CP-08 y CP-28.

Marcas: ninguna. (Aviso del plan: T-PC2-08 sin tildar; es [Persona] y no aporta a esta tarea.)

## En alcance
| ID | Qué pide (resumen) | Parte de esta tarea |
| :--- | :--- | :--- |
| RF-54 | Rubros y tabla `CUIT_RUBRO`; al abrir el cobro el modal solo preselecciona cuentas cuyo CUIT habilite todos los rubros del ticket y avisa si se elige otra | total (tabla, filtro, aviso) |
| RN-09 | Comprobante >= tope (config, hoy $10.000.000) exige DNI/CUIT/CUIL al abrir el cobro; tope 0 = sin tope; el worker solo verifica | total |
| RN-11 | Receptor identificado: el operador elige condición IVA entre valores de `FEParamGetCondicionIvaReceptor`; por defecto 5 | total (captura al abrir el cobro) |
| RN-16 | CUIT emisor = dueño de la cuenta; preselecciona CUIT sugerido con rubros habilitados; aviso antes de cobrar si se elige otro; en `C` con efectivo, mismo criterio, modificable | total (validación) |

### Escenarios de la etapa en curso
- `@PC-3` HU-08 "Rubro no habilitado se detecta al abrir el cobro" (l.~697) — no preselecciona cuenta del CUIT A; aviso si se elige a mano.
- `@PC-3` HU-08 escenarios de cobro QR/mixto: ya cubiertos por T-PC3-04; no deben romperse (CUIT B habilitado para ambos rubros).
- Verificar en doc si hay escenario @PC-3 de DNI por tope (CU-01 paso 3, l.1004 lo describe): confirmar al planificar.

### Casos de prueba del criterio *Acepta*
- CP-08 — exactamente $10.000.000 pide DNI/CUIT/CUIL; $9.999.999,99 no; tope 0 nunca.
- CP-28 — CUIT A sin Fiambrería, venta con fiambres: no se preselecciona la cuenta de A; elegida a mano, aviso antes de crear el cobro.

### Reglas de CLAUDE.md que aplican
- Validaciones fiscales al abrir el cobro, no en el worker (igual o superior al tope).
- Dinero en centavos int64; tope en `arca_tope_consumidor_final_centavos` (ya en `config/features.json`, 1000000000).
- Teclado RN-15: campos de DNI/condición en el modal de cobro; el lector se ignora con sonido de error.
- Interfaz gráfica ADR 0028: selector y aviso operables con mouse/táctil; lógica separada de lo visual.
- Todo por API (reutiliza Android); backend valida igual que el frontend.
- Migración nueva (no editar aplicadas); sin ARCA real en pruebas (`POS_ARCA=falso`).
- Idempotencia/outbox: el receptor viaja en el evento; el worker solo verifica.
- Auditoría RN-21: no aplica salvo que se agregue una acción sensible (ver hueco 7).
- CHANGELOG y ayuda `H`.

## Qué existe y qué falta (revisado en el código)
- Existe: `cuit_monotributo` y `cuenta_cobro` (migr. 0013), `rubro` (0002) y `rubro_id` por ítem de venta (0006); `arca_tope_consumidor_final_centavos` en flags (etapa PC-3); `fiscal/dominio.Receptor{DocTipo,DocNro,CondicionIVA}` y `ComprobanteAPedir.Receptor` (T-PC3-04, hoy siempre 99/"0"/5, el arranque falla si el default no es 5); `comprobante_fiscal` guarda `doc_tipo/doc_nro/condicion_iva_receptor`; `FEParamGetCondicionIvaReceptor` en el cliente WSFE (T-PC3-02); `ModalCobro` con selector de cuenta, `cuentasParaMedio`, `necesitaCuitFactura`, `cuitsFacturables` (T-PC3-04).
- NO existe: tabla `CUIT_RUBRO` (ninguna migración; solo está en el diagrama l.1499); cuenta con rubro (l.396 dice que cada cuenta tiene un rubro, pero `cuenta_cobro` no tiene la columna); datos del receptor en el cobro/venta (ni columnas ni API); lógica de tope RN-09; UI de DNI/condición IVA; endpoint de condiciones IVA; "CUIT sugerido" por margen del tope anual (T-PC3-09 aún no existe).
- Parcial: T-PC3-04 ya filtra CUIT para `C`, sin criterio de rubros.

## Fuera de alcance (y quién lo hace)
- Tope anual, margen y CUIT sugerido por tope → T-PC3-09 (aquí solo "CUIT sugerido" con lo disponible).
- Factura impresa/entrega digital → T-PC3-06; NC → T-PC3-07; estados, "A revisar" por falta de DNI y contingencia → T-PC3-08.
- Cobros recibidos sin venta → T-PC3-11.
- Dato definitivo de actividades de cada CUIT (con el contador, punto 2092) → carga manual del Dueño.

## Dependencias
- Usa: T-PC3-01 (CUITs), T-PC3-02 (condiciones IVA), T-PC3-04 (Receptor, `C`, selector de CUIT), T-PC2-04/07 (cuentas, tramos).
- Deja preparado para: T-PC3-06 (datos del receptor en el comprobante), T-PC3-08, T-PC3-09.

## Huecos y preguntas
| # | Pregunta | Opciones | Recomendación | ¿Bloquea? |
| :--- | :--- | :--- | :--- | :--- |
| 1 | ¿Cómo se asigna el rubro de cada cuenta (l.396) si `cuenta_cobro` no lo tiene? RF-54 y CP-28 hablan de rubros del ticket vs rubros del CUIT. | a) La regla compara rubros de los ítems del ticket con `CUIT_RUBRO` del CUIT de la cuenta; no hace falta rubro en la cuenta. b) Agregar rubro a la cuenta. | a (el ER no pone rubro en cuenta) | no |
| 2 | Alta/edición de `CUIT_RUBRO`: ¿ABM en Configuración (API + UI) o solo API/migración de datos? ¿Valor por defecto de un CUIT sin filas? | a) ABM en la ficha del CUIT; sin filas = ninguno habilitado (bloquea todo). b) sin filas = todos habilitados (compatibilidad). | b hasta que el Dueño cargue datos, con aviso en config | sí (afecta T-PC3-04 y e2e existentes) |
| 3 | Ítems sin rubro (genéricos 01-09, señas, envases, ajustes): ¿entran en la validación? | a) se ignoran los sin rubro. b) tratarlos como rubro Almacén. | a | no |
| 4 | Aviso al elegir cuenta sin rubro: ¿solo aviso con confirmación o bloquea? Doc dice "aviso antes de cobrar". | a) aviso con confirmación (Enter/botón). b) bloqueo. | a; backend acepta con bandera `confirmo_rubro` | no |
| 5 | ¿Contra qué monto se compara el tope: total del comprobante (por pago digital, RN-04) o total de la venta? RN-09 dice "monto de un comprobante". | a) por comprobante (monto de cada pago/`C`). b) total venta. | a | sí (CP-08) |
| 6 | Ventas solo en efectivo/fiado sin `C` (no se factura): ¿igual pide DNI al llegar al tope? | a) no, solo si habrá comprobante. b) siempre. | a | no |
| 7 | Condición IVA: ¿se pide siempre o solo con receptor identificado? ¿Lista fija (1, 4, 5, 6) o cacheada de `FEParamGetCondicionIvaReceptor` (offline)? DNI de 7/8 dígitos vs CUIT/CUIL de 11: ¿qué `DocTipo` (96 DNI, 80 CUIT, 86 CUIL) y validación del dígito verificador (hay `shared/cuit`)? | a) Opcional salvo tope; lista cacheada con respaldo fija. b) lista online. | a; DocTipo según longitud/elección | sí |
| 8 | Receptor ¿se guarda en la venta/pago (migración) o en el evento del outbox? ¿Se reutiliza el cliente asignado (`doc_nro`) como precarga? | a) columnas en la venta + precarga del cliente. b) solo evento. | a | no |
| 9 | El arranque falla si `arca_condicion_iva_receptor_default` != 5 (ADR 0040): ¿se relaja para permitir el valor elegido por venta? | a) se mantiene el default 5 y el valor por venta lo pisa. | a (ADR nueva si cambia) | no |
| 10 | Textos y teclas de los campos nuevos y del aviso (no definidos en el doc). | Proponer en el plan | arquitecto + Dueño | no |
| 11 | CUIT sugerido hasta T-PC3-09: ¿cuál se preselecciona si varias cuentas son aptas? | a) la primera apta / ya elegida. b) la de más margen (no hay datos). | a | no |

## Riesgos
- Sin datos en `CUIT_RUBRO` el filtro puede vaciar el selector y romper e2e de T-PC2/T-PC3-04 (hueco 2).
- Exigir DNI al abrir el cobro no debe romper cobros offline ni el lector bloqueado (RN-15).
- Receptor distinto de 99/0/5: el flujo de ADR 0040 asumía Consumidor Final; revisar `ComprobanteAPedir` y el worker.
