# Análisis — T-PC2-09 Cobros recibidos

## Tarea (del plan)
> Pantalla y API de las transferencias que entran a las cuentas marcadas, sin venta, con consulta periódica mientras la PC está prendida (RF-80, RN-23 punto 1).
> *Acepta:* una transferencia entrante aparece una sola vez; las salidas no aparecen; sin internet se ve lo ya traído y la hora de la última consulta (adaptador falso).

Marcas: ninguna (ADR 0002/0032 recomiendan validar `money_transfer` con 1 transferencia MP→MP real antes de incluirla).

## En alcance
| ID | Qué pide (resumen) | Parte de esta tarea |
| :--- | :--- | :--- |
| RF-80 | Pantalla **Cobros recibidos**, panel en pantalla principal (WS, filtro, cuenta visible, aviso/sonido por cuenta sin interrumpir modal, botón a pantalla completa), offline con última consulta y poller 30–60 s con espera 429 | Total |
| RN-23 | Cobros recibidos: punto 1 (entrantes aprobadas CVU o MP→MP; otros ingresos `ARevisar`; salidas no se muestran) y parte de punto 3 (`mp:<id>` único) | Solo punto 1 y unicidad en captura; vínculo con caja (T-PC2-07) y facturación (T-PC3-11) fuera |
| RF-07 | Múltiples cuentas MP con token cifrado | Marcar cuentas (`ver_cobros`) y preferencia de sonido por cuenta |
| RF-46 / RN-21 | Auditoría y PIN en acciones sensibles | Solo si la config de cuentas/intervalo se edita desde Configuración |
| RNF-01 / RNF-03 | Consultas SQLite < 10 ms; offline funciona sin red | Mostrar persistidos + hora última consulta sin internet |
| RNF-04 / RNF-12 / RNF-15 | Token cifrado y nunca en logs/API; centavos `int64`; fechas UTC→BA | Todo el módulo |

### Escenarios de la etapa en curso
- No hay escenarios Gherkin etiquetados `@PC-2` en el documento maestro (sección 6 solo tiene `@PC-1`, `@PC-3`, `@AND-1`…). Se verifica mediante `CP-51` y el criterio *Acepta* de la tarea.

### Casos de prueba del criterio *Acepta* y relacionados
- *Acepta* T-PC2-09 — transferencia entrante aparece una sola vez; salidas no aparecen; sin internet muestra lo ya traído y hora de la última consulta (adaptador falso).
- CP-51 (Propuesta 0021) — dos cuentas marcadas, una sin sonido: el cobro nuevo aparece 1 vez en el panel con su cuenta; con sonido prendido suena, apagado resalta sin sonar; con modal de cobro abierto no interrumpe.

### Modelo de datos (7.2) y máquina de estados (7.4) en PC-2
- `COBRO_RECIBIDO` (solo agregado, nunca se borra): `id`, `cuenta_cobro_id` FK, `id_externo` UK (`mp:<id>`), `monto_centavos`, `fecha_pago`, `tipo`, `estado`, `pago_id` FK (queda `NULL` en PC-2).
- `CUENTA_COBRO`: sumar `ver_cobros` y preferencia de sonido para el panel (columnas fiscales `facturar_automatico`, `facturar_desde`, `rubro_id` quedan para PC-3).
- Máquina `Cobro recibido` (7.4): en PC-2 aplican `[*] -> Recibido` y `Recibido -> ARevisar` (otros ingresos / no cumple RN-23.1). Transiciones a `AFacturar` y `NoEsVenta` son de PC-3.

### Reglas de CLAUDE.md que aplican
- **Dinero:** `int64` en centavos (`ParsearPuntoExacto`, sin `float64`).
- **Idempotencia y unicidad:** `UNIQUE(id_externo)` formato `mp:<int>` compatible con `T-PC2-05`/`T-PC2-07`.
- **Poller y red:** poller por cuenta cada 30–60 s para cuentas marcadas; espera ante HTTP 429 (ADR 0031); adaptar la regla *Red* de `CLAUDE.md` al cierre. Pruebas siempre con `POS_MP=falso` o `httptest`.
- **Offline / Solo agregado:** sin red muestra lo guardado y hora de última consulta; triggers anti-DELETE en `COBRO_RECIBIDO`.
- **Interfaz y teclado:** controles gráficos visibles (ADR 0028); si se suma atajo para pantalla completa (Propuesta 0021), actualizar `atajos.json`, ayuda `H` y RNF-16.

## Fuera de alcance (y quién lo hace)
- Facturación automática, botón **Pausar**, facturar a mano, "No es venta", Nota de Crédito, `RF-81`, `RN-23` puntos 2, 4, 5, 6, `CP-48` a `CP-50`, `COMPROBANTE_FISCAL.cobro_recibido_id` → `T-PC3-11` (PC-3).
- Vincular cobro recibido con pago de venta en caja (`pago_id`, compatibilidad `mp:PAY…` vs `mp:<int>`) → `T-PC2-07` (PC-2).
- Escenarios `@PC-3` (`HU-08`) → etapa PC-3.

## Dependencias
- Tareas previas que esta usa: `T-PC2-02` (cuentas MP con token cifrado y `mp_user_id`), `T-PC2-04` (WebSocket y manejo de 429 por cuenta), `T-PC2-05` (puerto `PagosMP`, `/v1/payments/search`, filtro `collector_id`).
- Lo que deja preparado para: `T-PC2-07` (registro `COBRO_RECIBIDO` con `id_externo` y `pago_id`) y `T-PC3-11` (pantalla, poller periódico y estados `Recibido`/`ARevisar`).

## Huecos y preguntas
| # | Pregunta | Opciones | Recomendación | ¿Bloquea? |
| :--- | :--- | :--- | :--- | :--- |
| 1 | ¿Cómo tratar MP→MP (`money_transfer`, pendiente ADR 0002/0032)? | a) PoC real antes de incluir b) Aceptar `account_fund` + `money_transfer` con `collector_id` c) Solo `account_fund` y MP→MP a `ARevisar` | b (con verificación real opcional) | No |
| 2 | En `payments/search`, los cobros QR/Orders ya hechos en caja aparecen con `payment.id` numérico distinto de `mp:PAY…`: ¿cómo evitar mostrarlos como `ARevisar` o qué entra en `ARevisar`? | a) Excluir pagos ligados a órdenes QR (`order.id`) / `pago.id_externo` o filtrar por `operation_type` b) Mostrar todo ingreso distinto de transferencia en `ARevisar` | a (evita falsos `ARevisar` de ventas QR) | Sí |
| 3 | Ventana hacia atrás al arrancar / consultar y cantidad de ítems en el panel principal | a) Consultar últimas 24 h (o 5 días por RN-19); mostrar últimos 10 en panel b) Solo desde que se activa `ver_cobros` | a (24 h al iniciar, panel últimos 5–10) | No |
| 4 | ¿Dónde se configuran `ver_cobros`, sonido por cuenta e intervalo (30–60 s) y si requieren PIN (RN-21)? | a) En Cuentas de cobro/Configuración (con PIN) y toggle rápido de sonido en pantalla b) Todo solo en Configuración con PIN | b (respeta RN-21 sin fricción) | No |
| 5 | ¿Se asigna un atajo de teclado para abrir la pantalla completa (Propuesta 0021)? | a) Sin atajo nuevo, solo botón visible (ADR 0028) b) Asignar `Alt+...` en `atajos.json` | a (evita conflictos de teclado) | No |

## Riesgos
- **Doble aparición con QR de caja:** un pago de orden QR (`mp:PAY…` en `PAGO`) también figura en `payments/search` con su `payment.id` numérico; si no se filtra/correlaciona, llenaría `ARevisar` y dispararía avisos falsos.
- **Límite 429 de Mercado Pago:** consultar cada 30 s por cuenta sumado a cobros abiertos de caja; requiere coordinar la espera ante 429 en el mismo servicio por cuenta (ADR 0031).
