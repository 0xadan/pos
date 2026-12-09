# Revisión — T-PC2-02 (ronda 1)

| Revisor | Veredicto |
| :--- | :--- |
| datos, alcance, seguridad, pagos | APROBADO (solo menores) |
| caja | CAMBIOS REQUERIDOS |

## Se corrige
- [IMPORTANTE] caja: el diálogo de MP no cierra con `Alt+V`.
- [IMPORTANTE] caja: el foco no entra al diálogo ni vuelve al cerrar; el fondo no queda `inert`.
- [MENOR] seguridad: AAD del token por cuenta (`pagos.mp_token:cuenta=<id>`).
- [MENOR] datos: `cambiarMP` sin control de filas afectadas.
- [MENOR] pagos/caja: mensaje de cobro desactualizado; faltan aserciones y caso tarjeta con cuenta MP.
- [MENOR] caja: aviso del lector, selects sin listas, botones deshabilitados, "Reemplazar" sin foco ni "Cancelar".
- [MENOR] seguridad: poder quitar MP en una cuenta dada de baja.

## Queda anotado
- alcance: la pantalla no permite vaciar solo la caja (se quita Mercado Pago).
- Scripts `.py` de la carpeta de la tarea: quedan fuera del commit.
- `CLAUDE.md`, ADR 0029 y CHANGELOG: F6.

## Correcciones (ronda 1)
Hechas todas las de "Se corrige". Desvíos: el diálogo se monta desde `Configuracion.svelte` (fondo `inert`); en cuentas de baja, "Quitar Mercado Pago" está en la fila. Re-revisión de caja: APROBADO.
