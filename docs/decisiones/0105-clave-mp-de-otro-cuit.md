# 0105 — La clave de Mercado Pago de otro CUIT se rechaza

- Estado: aceptada (2026-12-23) por delegación del Dueño. Cambia el punto del ADR 0029 por el que un CUIT distinto solo avisaba al conectar.
- Tarea: T-NUE-85. Requisitos: RF-07, RN-16.

## Decisión
`POST /api/cuentas-cobro/{id}/mp` responde `409 cuit_distinto` y no guarda nada si Mercado Pago informa un CUIT distinto del de la cuenta. Se compara solo si lo informa: sin dato, se conecta como antes. Verificar una cuenta ya conectada (`/mp/verificar`) sigue avisando sin desconectarla.

## Por qué
La factura de un cobro sale con el CUIT de la cuenta (RN-16): con la clave de otro, se facturaría a nombre de quien no cobró.

## Cómo se revierte
Quitar la comparación en `ConectarMP`; el aviso vuelve a ser lo único.
