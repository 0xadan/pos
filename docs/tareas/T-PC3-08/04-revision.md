# Revisión — T-PC3-08 (ronda 1, base f142f2a)

| # | Revisor | Sev. | Hallazgo | Estado |
| :-- | :-- | :-- | :-- | :-- |
| 1 | fiscal | BLOQUEANTE | Destrabe de una NC no carga `Asociado`: `MismoContenido` saltea `CbtesAsoc` → adopta CAE ajeno | corrección ronda 1 |
| 2 | fiscal | IMPORTANTE | Espera de 10 min usa `updated_at`, no escrito antes de `SolicitarCAE` en el reenvío | corrección ronda 1 |
| 3 | fiscal | MENOR | `puntoVentaActual` convierte error en PV 0; `PagoID` de omitidos siempre nil; `DestrabeFacturado` repite `facturar` | corrección (los dos primeros) |
| 4 | datos | IMPORTANTE | `ListarPendientes` sin índice por estado | índice en 0027 |
| 5 | datos | IMPORTANTE | `EmisionesAbiertas` lee todos los cierres | acotar |
| 6 | datos | IMPORTANTE | `REENCOLADO` sin control de estado/evento abierto en la tx | corrección |
| 7 | datos | MENOR | `TopeDeComprobante` (cobro de cuenta) recorre outbox PROCESADO; test EXPLAIN con literales | EXPLAIN igual; lo otro al ADR |
| 8 | pagos | IMPORTANTE | Factura descartada de un cobro recibido + reproceso de `VentaFacturacionPedida` crea otra | corrección |
| 9 | pagos | IMPORTANTE | Faltan pruebas de idempotencia (destrabar x2, evento viejo+nuevo, descartar y reprocesar) | pruebas |
| 10 | pagos | MENOR | Código de cierre viejo se muestra tras reencolar | corrección |
| 11 | seguridad | IMPORTANTE | `GET /pendientes` sin rol | documentado en ADR 0045 (T-PC4-02) |
| 12 | seguridad | IMPORTANTE | `Enmascarar` no cubre separadores | corrección |
| 13 | seguridad | MENOR | `Cache-Control: no-store` en receptor; motivo sin enmascarar; lectura del receptor sin auditoría | los dos primeros; el tercero al ADR |
| 14 | caja | IMPORTANTE | Sin Vitest del store; sin e2e de lector en modales; modales no cierran con `volver` | corrección frontend |
| 15 | caja | MENOR | enlace con `enviando`; texto de espera; sin hint si falla la carga | corrección frontend |
| 16 | alcance | MAYOR | Faltaban ADR 0045 y propuesta 0033 (+ CHANGELOG) | documentador F6 |
| 17 | pruebas | IMPORTANTE x3 | 38 mutantes, 5 vivos: ventana de 30 días de omitidos, estado dentro de la tx en REENCOLADO, `Descartar`/`VolverAPendiente` sobre estado ya cambiado (+ `LiberarNumero` con CAE y monto 0 en `Omitidos`, menores) | pruebas nuevas (qa) |

## Ronda 2 (solo diff de la corrección, 68a3af3..25370ff)
- fiscal (incl. pagos): APROBADO. Menor aceptado: `MismoContenido` no compara asociado si ARCA devuelve una NC sin `CbtesAsoc` (anterior a la tarea; WSFEv1 los informa). Anotado en ADR.
- seguridad: resuelto. Menor aceptado: `Enmascarar` con separadores también tapa un `0001-00001234` o una fecha en el mensaje de ARCA (lado seguro).
- datos: resuelto (0028 nueva porque el guardarraíl no deja editar la 0027 ya commiteada; solo hacia adelante). Menor: `usa()` del test de plan es laxo.
- caja: resuelto. La ronda 1 cierra sin bloqueantes ni importantes.
- Ronda 1 queda cerrada; no hay ronda 3.
