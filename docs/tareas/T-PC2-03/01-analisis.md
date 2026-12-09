# Análisis — T-PC2-03 Intentos de cobro y QR dinámico

*Acepta:* CP-05 y CP-36 con el adaptador falso de MP. Marcas: ninguna.

## En alcance
- RF-08, RN-03 (viñetas intento y QR), CU-01 pasos 1-5 y Alt. C (solo QR).
- RF-06/07 (PAGO y cuenta MP con caja), RF-31 (sonido), RN-12 (ID externo único), RN-15 (lector ignorado esperando).
- RF-77/RNF-03: Manual sigue como respaldo. RNF-04/08/13. 7.2/7.4: tabla `intento_cobro`, estados, `EsperandoPago`.
- 10.5: `mp_qr_vencimiento` (PT10M), `mp_integracion_enabled`.
- Sin escenarios `@PC-2`; HU-16 (`@PC-1`) sigue en verde.
- CP-05: orden `processed` → venta Confirmada, intento Aprobado, sonido.
- CP-36: intento vencido → el 2 usa `venta-{id}-2` y clave nueva; nunca dos pagos.

## Reglas de CLAUDE.md
Centavos; clave = UUID del intento; guardar intento antes de llamar a MP; llamadas fuera de la transacción; PAGO + intento + venta + outbox juntos;
solo agregado; migración nueva; rechazar cambios al ticket con cobro abierto; todo por API; ADR 0028; solo `POS_MP=falso`/httptest.
Actualizar regla **Red** y ADR 0029 (órdenes). El QR no abre el cajón.

## Fuera de alcance
Poller/429 (04), transferencias (05, 09), Point (06), Aprobar manualmente y mixtos digitales (07), medición (08), visor (PC-5), fiscal (PC-3).

## Dependencias
T-PC2-02 (puerto, token, caja), ADR 0017/0024 (`pago.intento_cobro_id`), `/ws`, `EsperandoPago` en `pos/dominio/estados.go`.

## Preguntas (1-6 bloquean) y recomendación
1. Detección de `processed` sin poller: consulta simple por intento cada 2 s en el backend, que 04 centraliza.
2. 7.4 sin salida de `Creado` ante rechazo/falta de respuesta: consultar/repetir con misma clave y proponer `Creado → Rechazado/Cancelado`.
3. Sin internet al cancelar/vencer, venta trabada: adelantar salida a Manual (parte de 07) o dejar "Reintentar consulta".
4. Librería para dibujar el QR: generar en el backend (Go).
5. Mixtos con QR integrado: acá solo por el total.
6. Integrado vs Manual: integrado si flag y cuenta con caja, con "Confirmar a mano"; habilitar flag y vencimiento en Configuración.
No bloquean: 7 imprimir se elige al generar; 8 "Cancelar cobro" (Esc), "Cambiar medio", "Verificar ahora"; 9 aviso + "Generar otro QR";
10 al arrancar consultar y retomar; 11 guardar `mp:<id de pago>`; 12 no auditar cancelación.

## Riesgos
Pago al vencer/cancelar; `venta-{id}-{n}` repetida tras restaurar backup; API de Orders sin probar en real; caja/sucursal real pendiente [Persona].
