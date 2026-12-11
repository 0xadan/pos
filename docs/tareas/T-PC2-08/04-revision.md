# Revisión — T-PC2-08

Diff revisado: `18ad8b9..679c314` + cambios staged · Revisores (según `ESTADO.md`): alcance, pruebas, datos, pagos · Ronda: 1

> Aviso: los veredictos de los revisores no quedaron en archivos. La tabla se reconstruyó desde el diff, `git log` y `docs/ideas.md`. Atribuciones marcadas "(inferido)". Confirmar con los reportes originales.

## Hallazgos consolidados
| # | Sev. | Archivo | Hallazgo | Revisor | Resolución |
| :--- | :--- | :--- | :--- | :--- | :--- |
| 1 | ALTO | `intentos.go`, `cobros_recibidos.go` | `id_externo` numérico en el JSON no coincidía con el texto de pago/cobro | pagos (inferido) | CAST a TEXT en ambas y en 0017 (72342ef); prueba `id_externo_numerico_test.go` (staged) |
| 2 | MEDIO | `0017_indices_intento_cobro.sql` | Índice `(venta_id, created_at)` no aportaba: EXPLAIN usa el UNIQUE de 0015 | datos (inferido) | Sacado de 0017 antes de producción; ADR 0036 corregido (staged) |
| 3 | MEDIO | `serie_qr_test.go` | Aserción débil: "Cancelado o Vencido" | pruebas (inferido) | Aserción exacta "Cancelado" (staged) |
| 4 | MEDIO | `serie_qr_dobles_test.go` | Sin cobertura del 429 en `CancelarOrden` | pruebas (inferido) | `limiteCancel` y `TestSerieQR_CancelarConLimite429_NoConsultaAntes_ADR0031` (staged) |
| 5 | BAJO | `falso/ordenes.go` | Comentario de `consultas` no decía que también cuenta los 429 | pruebas (inferido) | Comentario corregido (staged) |
| 6 | ALCANCE | `docs/ideas.md` | Tres ítems fuera de la ronda 1 (espera 429 no persistida, transferencia duplicada, reintento con misma clave) | alcance/pagos (inferido) | Anotados en `ideas.md`, sin implementar |

## Veredictos
- revisor-alcance, pruebas, datos, pagos: sin reporte archivado. Hallazgos arriba inferidos del diff.
- No hubo ronda 2.

## Pendientes de alcance
- `persona.md`: existe. `CHANGELOG` y checkbox de `PLAN_IMPLEMENTACION.md`: en curso en F6, sin commit.
