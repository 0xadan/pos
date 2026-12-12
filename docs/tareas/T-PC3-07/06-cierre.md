# Cierre — T-PC3-07 Nota de Crédito total y parcial

## Qué se hizo
- **Devolver una venta facturada emite la NC C sola** (RF-38, CU-02). La NC se crea en la transacción de la devolución; ARCA corre por outbox.
- **Total:** una NC por factura, por su saldo. **Parcial:** la NC va contra la factura del pago devuelto; si hay varias del mismo medio, el operador elige.
- **Saldo por factura** en `Alt+T`: monto, NC con CAE, saldo y estado. Solo las NC con CAE descuentan.
- **Bloqueos con mensaje:** factura o NC en trámite o rechazada, NC pendiente y falta de punto de venta.
- **Impresión:** la NC sale desde `Alt+T`, sin cajón, con título «NOTA DE CRÉDITO C» (golden nuevo).
- **Fiado:** el ajuste de la devolución se imputa al cargo de su propia venta (V1; precisa ADR 0040).
- **Docs:** migraciones `0025` y `0026` (la 0026 trae los ajustes de la revisión), ADR 0044, propuesta 0032 (pendiente), CHANGELOG y skills.

## Qué quedó fuera
- Corregir o reencolar una NC rechazada, y destrabar series (T-PC3-08).
- Tope anual y acumulado por CUIT (T-PC3-09); NC de `Alt+W` y de cobros recibidos (T-PC3-11).
- Reembolso por Mercado Pago y NC suelta (`docs/ideas.md`).
- Verificar el orden de `CbtesAsoc` contra el WSDL real (T-PC3-10).

## Entrada de CHANGELOG
Ya está en «Sin publicar», sección Agregado: `T-PC3-07: nota de crédito al devolver una venta facturada`.

## Pasos para probar a mano (criterio *Acepta*, CP-11)
1. `make dev` (adaptadores falsos, `POS_ARCA=falso`), con un CUIT que tenga certificado y punto de venta.
2. Vender $10.000: $6.000 con QR en modo Manual y $4.000 en efectivo, tocando `C`.
3. Confirmar. Las dos facturas salen con CAE (el WSFE falso responde de inmediato).
4. En `Alt+T`, devolver $2.000 del pago QR con PIN. Esperado: «Nota de crédito C Nº …» con CAE; la factura QR muestra NC $2.000, saldo $4.000 y «Con NC parcial».
5. Devolver el resto del QR ($4.000). Esperado: esa factura queda «Anulada con NC», saldo $0.
6. Imprimir la NC desde su tarjeta. No abre el cajón; la salida queda en `<POS_DIR_DATOS>/impresora-falsa.bin`.
7. Automático: `make test-e2e SPEC="e2e/nota-credito.spec.ts"` y `TestCP11NCTotal` / `TestCP11NCParcial`.

## Pruebas
| Comando | Resultado |
| :--- | :--- |
| `make test` | 80 paquetes Go ok + 1858 pruebas Vitest (61 archivos) |
| `make lint` | go vet, staticcheck, eslint y svelte-check (683 archivos) sin errores |
| `make test-e2e` | 205/205 en 3 partes (`nota-credito.spec.ts`: 5 specs) |
| CP-11 | `TestCP11NCTotal`, `TestCP11NCParcial`, `nota-credito.spec.ts`; trazabilidad RF-38 y CP-11 2/2; F4: 2 rondas, 36 mutantes probados, 0 vivos al final |

## Pasos [Persona]
- Ninguno. La homologación real con ARCA es de T-PC3-10.

## Aprobación
- Dueño aprobó: pendiente · Commit: pendiente (lo hace el orquestador tras la aprobación)
## Mensaje de commit propuesto
```text
T-PC3-07: nota de crédito total y parcial

Devolver una venta facturada emite la NC C contra la factura del pago devuelto: una por factura en la total, y en la parcial la del medio. La NC reserva su saldo en la transacción de la devolución y sale por outbox; la factura cambia de estado solo con el CAE de la NC. Migraciones 0025 y 0026, ADR 0044, propuesta 0032.

Co-Authored-By: Claude Fable 5.2 <noreply@anthropic.com>
```
