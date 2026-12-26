# Propuesta 0140 — Lote y cupón opcionales en la tarjeta a mano

- Estado: **pendiente** del OK del Dueño (pidió prepararla el 2026-12-26)
- Tarea: T-NUE-142
- Sección del documento maestro: RF-53, RF-75, RN-12, RN-21, RN-22, 7.2, CU-05, CP-93, sección 11
- Decisión técnica: complementa el ADR 0130

## Motivo

El Dueño no mira los lotes: la terminal los cierra sola. Hoy cada cobro con tarjeta a mano exige lote y cupón, y Hoy avisa por lotes sin controlar. Es trabajo en cada venta para un control que no usa.

## Texto propuesto

1. En RF-53: «En modo Manual, el lote y el cupón se piden solo si está prendido **Controlar lotes de tarjeta** (`controlar_lotes`, apagado por defecto; el Dueño lo cambia en Configuración, con PIN y auditado). Apagado, se cobra con marca y cuotas.»

2. En RN-12: «En tarjeta Manual la clave única es (cuenta de cobro, lote, cupón) **cuando se cargaron**; sin lote y cupón el sistema no puede detectar un pago cargado dos veces.»

3. En RN-22 y RF-75: «Con **Controlar lotes de tarjeta** apagado, el Cierre Z no pide el monto por lote, muestra la tarjeta como un total por cuenta, y no aparecen la lista **Lotes de tarjeta** ni su aviso en Hoy. Lo ya guardado no se borra y vuelve a verse al prenderlo. Los pagos sin lote no entran en la lista.»

4. En RN-21, una fila: cambiar **Controlar lotes de tarjeta**, con PIN y auditoría.

5. En CU-05, flujo Manual: «el cajero carga marca y cuotas, y también cupón y lote si se controlan».

6. Prueba nueva: con la opción apagada, dos cobros con tarjeta de igual monto se confirman sin lote ni cupón y cada uno saca su factura; al prenderla, vuelve a exigirlos y un cupón repetido se rechaza.

## Qué no cambia

La factura de cada pago con tarjeta, los recargos por cuotas, el cobro con Point y los totales del Cierre Z.

## Impacto

Llave nueva en `config/features.json` y su control en Configuración; validación del cobro de venta y de cuenta corriente (Go y pantalla); Cierre Z, Hoy y Cobros. La base ya admite pagos sin lote ni cupón en su índice único: se confirma al programar si hace falta una migración.

## Lo que se pierde

- No avisa si el mismo pago con tarjeta se carga dos veces.
- No se puede controlar lote por lote si la liquidación paga de menos.
