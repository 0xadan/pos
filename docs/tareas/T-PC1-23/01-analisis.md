# Análisis — T-PC1-23 Cuentas de cobro y medios en modo Manual

## Tarea (del plan)
> `CUIT_MONOTRIBUTO` mínimo (CUIT y razón social), `CUENTA_COBRO` tipo `MANUAL`, puerto `TerminalTarjeta` con adaptador Manual (marca, cuotas, cupón, lote; recargo por cuotas), Transferencia y QR confirmados a mano (RF-07 parte PC-1, RF-53, RF-77), pagos mixtos con todos los medios, arqueo por cuenta y conciliación por lote.
> *Acepta:* CP-39, escenarios de HU-16 y una venta con tarjeta que se concilia en el cierre.

Marcas: ninguna (sin [Persona] ni [Bloquea]).

## En alcance
| ID | Qué pide (resumen) | Parte de esta tarea |
| :--- | :--- | :--- |
| RF-06 | Medios Efectivo, Transferencia, QR, Tarjeta, Fiado y mixtos | PC-1: sumar `2`/`3`/`4` manuales y mixtos `1`–`5` |
| RF-07 | Cuentas de cobro asociadas a un CUIT | PC-1: `CUIT_MONOTRIBUTO` mínimo y `CUENTA_COBRO` `MANUAL` |
| RF-53 | Puerto `TerminalTarjeta` (`Cobrar`, `Consultar`, `Cancelar`, `Devolver`) | PC-1: puerto + adaptador Manual (marca, cuotas, cupón, lote, recargo) |
| RF-77 | Cobros digitales en modo Manual | Total PC-1: Transferencia (`2`) y QR (`3`) confirmados a mano por cuenta |
| RF-20 / RN-22 | Arqueo y cierre discriminado por medio y cuenta | Sumar desglose por cuenta de cobro y conciliación por lote |
| RF-46 / RN-21 | Auditoría de acciones sensibles y PIN según rol | Auditar cobro digital manual (sin PIN en PC-1, solo Dueño) |
| RN-04 / RN-08 | Mixtos, recargo por cuotas como `AJUSTE` en `ITEM_VENTA` | Recargo integra pago con tarjeta y línea `AJUSTE` (sin facturar) |
| RN-12 / RNF-13 | Pago de uso único e idempotencia | Unicidad `(cuenta_cobro_id, lote, cupon)` en tarjeta Manual |
| RN-15 / RNF-16 | Modos de teclado y lector de barras | Ignorar ráfaga en subpasos `2`/`3`/`4` de `ModalCobro` |
| RNF-08 / RNF-12 | Hexagonal, outbox, dinero en centavos y pb sin `float` | Módulo `pagos`, recargo en centavos sin redondear cobros |

### Escenarios de la etapa en curso
- `@PC-1` HU-16 "Transferencia confirmada a mano" — `Espacio`, `2`, elige cuenta, confirma → `Confirmada`, `PAGO` manual, sin abrir cajón.
- `@PC-1` HU-16 "Pago mixto efectivo + QR manual" — $7.000 `1` Efectivo + $13.000 `3` QR en cuenta B → dos pagos, abre cajón, arqueo por cuenta.

### Casos de prueba del criterio *Acepta*
- CP-39 — Transferencia y QR confirmados a mano con la cuenta elegida; aparecen en el arqueo por cuenta; no abren cajón.
- Criterio adicional *Acepta* — Venta con tarjeta Manual (marca, cuotas, recargo, cupón, lote) conciliada por lote en el cierre.

### Reglas de CLAUDE.md que aplican
- **Dinero:** `int64` en centavos y `pb`; sin `float`; los cobros no se redondean (RF-40); recargo por cuotas en `shared/dinero` (mitad lejos de cero) como línea `AJUSTE`.
- **Uso único:** `UNIQUE(cuenta_cobro_id, lote, cupon)` en tarjeta Manual (ya existe índice en `0007_clientes_cc_pagos.sql`).
- **Cajón y outbox:** `abrir_cajon = true` solo si algún tramo es `EFECTIVO`; confirmación + pagos + ajuste + auditoría + outbox en una tx.
- **Offline, teclado y API:** funciona 100% sin internet; atajos `2`/`3`/`4` en `ModalCobro` con `lector_umbral_ms`; todo expuesto por HTTP JSON.

## Fuera de alcance (y quién lo hace)
- Pantalla de Configuración UI para ABM de cuentas/CUITs → T-PC1-24.
- `INTENTO_COBRO`, `EsperandoPago`, QR dinámico, polling MP, transferencias automáticas y MP Point → etapa PC-2 (T-PC2-01..07).
- Factura C por pago digital, `CUIT_RUBRO`, tope anual, condición IVA, `C` (HU-08, CP-07/08/28/35/47) → etapa PC-3.
- Rol Cajero y pedido de PIN al confirmar manual (CP-20) → etapa PC-4; adaptador Payway → etapa PC-6.

## Dependencias
- **Previas:** `0007_clientes_cc_pagos.sql` ya creó `pago` (con `cuenta_cobro_id`, `marca_tarjeta`, `ultimos4`, `cuotas`, `lote`, `cupon`, `pago_cupon_manual` y triggers); `pos/dominio/cobro.go` solo acepta `EFECTIVO`/`FIADO`; `cierres.go` suma solo por `medio`; `config/features.json` ya trae `terminales: ["manual"]`.
- **Deja preparado para:** T-PC1-24 (UI de cuentas/CUITs en Configuración), PC-2 (`CUENTA_COBRO` y puerto `TerminalTarjeta`) y PC-3 (`CUIT_MONOTRIBUTO` y `PAGO.cuenta_cobro_id`).

## Huecos y preguntas
| # | Pregunta | Opciones | Recomendación | ¿Bloquea? |
| :--- | :--- | :--- | :--- | :--- |
| 1 | Recargo por cuotas en Tarjeta Manual (`4`): ¿cómo se define (porcentaje editable en el modal, tabla por cuenta/cuotas o importe) y aplica solo sobre el tramo tarjeta? | a) % en pb (o tabla opcional) sobre el tramo tarjeta, 1 cuota = 0%; b) importe fijo en modal | a (% sobre el tramo tarjeta; 1 cuota = 0%) | sí |
| 2 | Conciliación por lote al cierre (`F2`/`Z`, RN-22): ¿agrupa totales por `(cuenta, lote)` con campo "declarado/conciliado" por lote, y una diferencia bloquea `Z` o solo registra/avisa? | a) Detalle por `(cuenta, lote)` con monto declarado + tilde; no bloquea `Z` y queda en resumen/auditoría; b) solo listado informativo; c) bloquea `Z` si falta conciliar | a (conciliación explícita por lote, sin bloquear `Z`) | sí |
| 3 | `CUENTA_COBRO` `MANUAL`: ¿una cuenta se marca por medios admitidos (Transferencia/QR vs. Terminal tarjeta) para filtrar en `2`/`3` vs. `4`? | a) Campo/regla de medios admitidos por cuenta `MANUAL`; b) distinguir solo por `alias`/`cvu` vs. `terminal_id` | a (medios explícitos validados en `MANUAL`) | sí |
| 4 | Alta de CUITs y cuentas antes de T-PC1-24: ¿exponemos API CRUD (con PIN y auditoría RN-21) y seed/CLI mínimo para operar y probar? | a) API CRUD en T-PC1-23 + UI en T-PC1-24; b) solo seed SQL/JSON temporal | a (API completa ahora; UI en T-PC1-24) | no |
| 5 | Devoluciones (`Alt+T`) y cobro CC (`Alt+W`) de ventas con Transferencia/QR/Tarjeta Manual en PC-1: ¿`ValidarDevolucion` sigue solo en efectivo/fiado o admite esos medios? | a) Devolución solo efectivo/fiado en PC-1 y digitales en PC-3 (NC); b) habilitar devolución manual en `ValidarDevolucion` ahora | b para devoluciones (RF-33 "sale por el medio elegido"); `Alt+W` queda efectivo en PC-1 | no |
| 6 | `INTENTO_COBRO` y `TerminalTarjeta`: ¿creamos solo el puerto + adaptador Manual síncrono sin tabla `intento_cobro` (que pide T-PC2-03)? | a) Puerto `TerminalTarjeta` en `pagos` con adaptador Manual síncrono (sin `intento_cobro` ni `EsperandoPago`); b) crear `intento_cobro` ahora | a (alineado con CU-05 y T-PC2-03) | no |
| 7 | Auditoría RN-21 e impresos 11.1: ¿auditar `COBRO_DIGITAL_MANUAL` (sin PIN en PC-1) y mostrar desglose por cuenta/lotes en X/Z? | a) Auditar cobro digital manual (2/3) + imprimir totales por cuenta en X/Z y lotes en Z; b) solo en pantalla | a | no |
| 8 | Campos de Tarjeta Manual (`PAGO`): ¿`marca_tarjeta`, `cuotas`, `lote` y `cupon` obligatorios y `ultimos4` opcional? ¿`marca` libre o catálogo? | a) 4 obligatorios (`marca` lista sugerida + libre) y `ultimos4` opcional; b) los 5 obligatorios | a | no |

## Riesgos
- **Devolución de ventas con recargo por cuotas:** `ValidarDevolucion` prorratea líneas `AJUSTE` entre ítems; verificar que el recargo por cuotas como `AJUSTE` se comporte bien en devoluciones totales y parciales.
- **Duplicar ABM con T-PC1-24:** si la API de CUITs/cuentas queda en `pagos` con contratos limpios, T-PC1-24 solo construye la pantalla encima sin reescribir lógica.
- **Triggers de `pago` (`0007`):** `cuenta_cobro_id` existe sin `REFERENCES`; la nueva migración debe validar FK por trigger o migración segura sin romper `0007`.
