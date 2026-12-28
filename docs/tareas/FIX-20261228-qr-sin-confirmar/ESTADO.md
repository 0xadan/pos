# Estado — un QR o Point sin confirmar decía «No se cobró»

Fase actual: cerrada, pedida por el Dueño (2026-12-28) · rama `agentes/auditar` · motor claude.
Origen: `docs/sistema/HALLAZGOS.md` (tandas 5 y 13). Requisito: RF-08, RF-53, RN-03.

## Qué pasaba
Si Mercado Pago no contesta nunca, el cobro se cierra `Cancelado` sin saber si el cliente pagó. La caja mostraba el aviso
correcto («revisá en Mercado Pago») y además «No se cobró: …», que usa para cualquier cancelación. Se podía cobrar dos veces.

## Plan
- Servidor: `sinConfirmar` guarda la marca y `vistaQR` la publica como `sin_confirmar`. Sin estados nuevos ni migración.
- Pantalla: `accionCobro` devuelve `cancelado-sin-confirmar`; la caja cierra la espera y deja solo el aviso que ya existía.
- Sin diseño nuevo: se saca un aviso. El seguimiento de 24 horas (ADR 0139) sigue aparte y sin programar.

## Hecho
- Pruebas en rojo primero: Go (QR con 3 fallas distintas y Point), 2 de Vitest y una e2e que mostró los dos avisos juntos.
- Verificación: Go, Vitest (7.384), `make lint` y la suite e2e entera (1.090), en verde.
- Revisión: `revisor-pagos`, sin hallazgos.
