# Revisión — T-PC2-03

## Ronda 1
Veredictos: seguridad APROBADO; alcance APROBADO; dinero, datos, pagos y caja CAMBIOS REQUERIDOS. Sin bloqueantes.

| # | Sev. | Hallazgo (quién) | Corrección |
| :-- | :-- | :-- | :-- |
| H1 | IMP | Aviso "pago sin venta" solo por WS, se pierde (dinero, pagos, caja, alcance) | En el GET hasta "Entendido" |
| H2 | IMP | Monto distinto / ID usado: Cancelar y Verificar mudos, mensaje pisado, solo en memoria, sin auditar (dinero, caja) | Motivo persistido, mensaje propio, auditoría |
| H3 | IMP | Envío incierto y luego 4xx/409 → Rechazado final (pagos) | Timeout si algún envío quedó sin respuesta |
| H4 | IMP | Timeout sin orden → Cancelado mudo (pagos) | Auditar y avisar "revisá en Mercado Pago" |
| H5 | IMP | Reintento tardío puede cargar orden vieja en la caja (pagos) | Pasado `vence_en`, cancelar en la misma vuelta |
| H6 | IMP | Avisos sin sonido y tapados por el modal (caja) | Sonido y por encima del modal |
| H7 | IMP | La espera se cierra sin avisar que no se cobró (caja) | Sonido de error y "No se cobró: motivo" |
| H8 | IMP | `CHECK (medio='QR')` más angosto que 7.2 (datos) | Los 4 medios |
| H9 | IMP | Columna `imprimir` sin ADR (datos) | ADR 0030 en F6 |
| M1 | MEN | "Generar otro QR" pierde imprimir | Corregir |
| M2 | MEN | Índice único `pago.intento_cobro_id` | Corregir |
| M3 | MEN | `muQR` tomado durante llamadas de todos los intentos | Lock por intento si es simple; si no, T-PC2-04 |
| M4 | MEN | "Venta  cobrada" sin número; falta cita CU-01 | Corregir |
| M5 | MEN | Botón "Cobrar (Espacio)", preselección de cuenta, ruta de EsperaQR | Informar en el cierre |

## Ronda 2
Pagos, dinero, datos y caja: APROBADO. H1-H8, M1, M2 y M4 resueltos. H9 (ADR 0030 con `imprimir` y `visto_en`) y M5 (informar desvíos) van a F6.

Diferido a T-PC2-04 (anotado en ESTADO.md):
- M3: lock por intento en el seguidor (riesgo de tomar un intento recién creado).
- R2-1: `Timeout` sin orden con token rechazado o sin conexión pasado `vence_en` no se cierra solo (sale por Manual).
- F-D1: índice "un abierto por cuenta" para todos los medios; Point/Payway necesitan reemplazarlo con migración nueva.
- Menores de caja: `entenderPagoQR` con error puede quedar tapado por el modal.
