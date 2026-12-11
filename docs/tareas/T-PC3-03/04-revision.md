# Revisión — T-PC3-03

## Ronda 1 (6 revisores: fiscal, datos, pagos, seguridad, alcance, pruebas)
| # | Sev. | Revisor | Hallazgo | Estado |
| :-- | :-- | :-- | :-- | :-- |
| 1 | IMPORTANTE | fiscal, pagos | `Intentos>0` no basta como señal de envío previo (corte durante `SolicitarCAE` con intentos=0): un rechazo en el reenvío liberaría el número sin consultar | corrigiendo (flag numeroPrevio) |
| 2 | IMPORTANTE | fiscal, datos | trigger 0019 deja cambiar monto/doc/condición IVA/cbte_asociado con número en vuelo o CAE; número NULL→N en cualquier estado; RechazadaARCA con número | corrigiendo (migración 0019, no mergeada) |
| 3 | IMPORTANTE | pruebas | mutante vivo: existe+CAE vacío sin guarda en `consultar` | corrigiendo (prueba) |
| 4 | MENOR | seguridad | `Manejar` devuelve error de transporte crudo a `ultimo_error` | corrigiendo (error fijo) |
| 5 | MENOR | alcance, fiscal | `ErrNumeroAjeno` sin uso; sin prueba de `Resultado.Cierre`; sin caso RN-19; `ErrNoImplementado` borrado sin anotar | corrigiendo |
| 6 | MENOR | datos | `afectar` detecta UNIQUE por texto del driver | aceptado: lo cubre `UnNumeroEnVueloPorSerie`/`DosEmisoresMismaBase` |
| 7 | MENOR | pagos | PV cambiado/conflicto cierran el evento y nada lo re-emite; evento reintenta cada 10 min sin CUIT/PV | anotado en ADR 0039 (T-PC3-04/08) |

## Ronda 2 (fiscal, pruebas)
- Fiscal: filas 1, 2 y 5 cerradas, sin regresión para T-PC3-08 (menor 8: prueba del camino rechazo→corregir→PendienteCAE, agregada).
- Pruebas: 7 mutantes, 6 muertos (M11, numeroPrevio ×2, inmutabilidad, NULL→N solo PendienteCAE, COALESCE); sobrevivió el CHECK `RechazadaARCA ⇒ numero NULL` → prueba agregada (menor).
- Pendiente de F4: nada bloqueante. Total: 2 rondas.
