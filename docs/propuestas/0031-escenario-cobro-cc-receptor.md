# Propuesta 0031 — Escenario `@PC-3` para el cobro de cuenta con receptor (`Alt+W`)

- Estado: **aprobada por el Dueño y aplicada al documento maestro (2026-12-11, v3.6)**
- Detectada en: T-PC3-12 (plan aprobado por el Dueño delegado, 2026-12-11; decisión en ADR 0042)
- Sección del documento maestro: HU-08 (Facturación con CUIT de la cuenta que cobra, ~l.676–710) y RN-09 (~l.342); CP-08 y CP-47 (tabla de pruebas).

## Motivo
RN-09 dice que el receptor se exige «al abrir el cobro» por comprobante desde el tope. HU-08 solo tiene un escenario `@PC-3` y está escrito para una venta de $10.000.000 con transferencia. No dice nada del cobro de deuda de cuenta corriente (`Alt+W`), que también genera comprobantes digitales (RN-01, ADR 0040). Sin ese escenario, el comportamiento que ya se implementó en T-PC3-12 (ADR 0042) solo está cubierto por pruebas propias y no por el documento.

Es una aclaración de una regla ya escrita (RN-09 vale para cualquier cobro), no una función nueva. El escenario no cambia ninguna regla: solo la deja a la vista.

## Texto actual
> **HU-08 — Facturación con CUIT de la cuenta que cobra** (escenario `@PC-3`):
> ```
>   Escenario: Identificación del Consumidor Final al abrir el cobro
>     Dado que el tope de identificación es $10.000.000
>     Cuando abro el cobro de una venta de $10.000.000 con transferencia
>     Entonces el modal pide DNI/CUIT/CUIL y condición IVA antes de cobrar
> ```

> **CP-08:** «Pide DNI/CUIT/CUIL al abrir el cobro (igual o superior); con $9.999.999,99 no pide; con tope 0 no pide nunca.» (la fila habla de un comprobante, sin distinguir venta de cobro de cuenta).

## Texto propuesto
Agregar a HU-08, después del escenario anterior:
> ```
>   @PC-3
>   Escenario: Identificación al cobrar una deuda de cuenta corriente desde el tope
>     Dado que el tope de identificación es $10.000.000
>     Y que el cliente tiene cargos sin facturar por $12.000.000
>     Cuando cobro $10.000.000 con transferencia en modo Manual con `Alt+W`
>     Entonces el cobro pide DNI/CUIT/CUIL y condición IVA antes de cobrar
>     Y si no los cargo, el cobro no se registra
>
>   @PC-3
>   Escenario: Cobro de deuda bajo el tope no pide identificación
>     Dado que el tope de identificación es $10.000.000
>     Y que el cliente tiene cargos sin facturar por $8.000
>     Cuando cobro $5.000 con QR en modo Manual con `Alt+W`
>     Entonces el cobro no pide documento
>     Y la factura sale como Consumidor Final por $5.000 con el CUIT de la cuenta
> ```

Y en RN-09, una frase al final del primer párrafo:
> El monto que se compara es el facturable imputado (lo que cubre cargos no facturados), y también aplica al cobro de deuda de cuenta corriente (`Alt+W`).

## Impacto
- Requisitos / CP: RN-09, HU-08, CP-08 (se amplía el caso de borde a `Alt+W`), CP-47 (sin cambio: ya es el escenario por debajo del tope).
- Tareas del plan: T-PC3-12 (ya implementada, F5 con e2e de `Alt+W`); T-PC3-08 (aviso de comprobante omitido por falta de receptor).
- Código ya hecho: ADR 0042; `contabilidad/servicio/clientes.go` (POST de cobro CC), `fiscal/dominio/politica.go` (`DecidirCC`), `ModalCobroCC.svelte`, pruebas `cobro_cc_receptor_test.go` y `cobro-cc-receptor.spec.ts`.

## Alternativas
- No agregar escenario y dejar el comportamiento solo en el ADR 0042 y las pruebas. Menos trabajo, pero el documento maestro (que manda, CLAUDE.md) queda sin el caso.
- Escribir una regla nueva RN-09.bis. Más formal, pero agrega un ID para algo que la RN-09 ya dice.
