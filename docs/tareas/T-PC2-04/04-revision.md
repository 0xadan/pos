# Revisión — T-PC2-04

Revisores (ronda 1): alcance, pagos, datos, caja, seguridad. Dinero no aplica (el diff no calcula importes). Sin BLOQUEANTE.

## IMPORTANTE
| # | Origen | Hallazgo | Resolución |
| :-- | :--- | :--- | :--- |
| I1 | pagos | Cada 429 nuevo agranda `proxima` y no se publica: el modal puede mostrar «0 s» hasta 30 s | Corregir: publicar `cobro_qr` cuando cambia `proxima` (solo en cada 429 nuevo) |
| I2 | pagos | `wg.Wait()` en `SeguirCobrosQR`: una cuenta lenta frena a las demás | Aceptado y documentado en ADR 0031: el timeout de MP acota la demora y hoy hay un solo intento abierto por cuenta (índice 0015). Se revisa con T-PC2-06 |
| I3 | alcance | Faltan ADR 0031, CLAUDE.md (regla Red) + generar.py y CHANGELOG | F6 |

## MENOR a corregir ahora
- M1 (datos, pagos, alcance): `avisarCruceManual` usa `context.Background()`; pasar el `ctx` de la vuelta.
- M2 (datos, pagos): fuga de locks de intentos nunca vistos abiertos (rollback de Iniciar / rechazo rápido): borrarlos.
- M3 (seguridad): `err.(*dominio.Error)` en `seguidor_qr.go:160` → `errors.As`.
- M4 (pagos): el texto de los 60 s no se ve si ya hay otro mensaje (`cobro_qr.go:359`).
- M5 (caja): texto fijo de respaldo si `limitado` sin `reintentoEn`.
- M6 (caja): e2e de `cobro_visor` puede pasar sin probar nada; e2e `poll(...).toBe(0)` frágil.

## MENOR sin cambio (anotados)
- «0 s» al llegar a cero y `role=status` que se reescribe cada segundo: aceptable en caja; no se toca.
- Cancelar en espera sin orden devuelve «MP no responde» por una carrera improbable; racha no se corta con caída de red (cosmético); intento `Creado` con 429 sostenido sale por Manual a los 60 s (coherente; se nota en el ADR).
- `Retry-After` se recorta a 24 h en el adaptador y a 2–120 s en el servicio: se nota en el ADR.
- Los `.py` de `docs/tareas/T-PC2-02/` son de otra tarea: no entran en el commit.
