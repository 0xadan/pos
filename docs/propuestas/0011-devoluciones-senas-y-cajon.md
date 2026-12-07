# Propuesta 0011 — Devoluciones de señas/envases sin ticket (`7.2` / `RF-35`) y tecla `G` sin turno abierto (sec. `5`)

- Estado: aprobada por el Dueño (2026-12-07) y aplicada al documento maestro.
- Detectada en: T-PC1-19 (análisis y diseño, `01-analisis.md` y ADR `0020`)
- Sección del documento maestro: `RF-35` (2.1), `DEVOLUCION` (7.2) y tecla `G` (sección 5 / `RN-21`)

## Motivo
1. **Devoluciones de señas y envases sin ticket (`RF-35` y `7.2`).** `RF-35` establece que la seña o el depósito de envase es un ingreso de caja y su devolución un egreso que impacta el arqueo (`RN-22`) sin afectar estadísticas de venta. En la práctica, el cliente puede volver días después sin conservar el ticket; sin embargo, el diagrama `7.2` define `DEVOLUCION` con `int venta_id FK` sin campo `tipo` ni aclaración de que `venta_id` puede ser nulo para devoluciones directas de `SENA` o `ENVASE`.
2. **Tecla `G` sin exigir turno abierto (sección `5`).** La sección `5` describe `G` como `"Abrir cajón sin venta (PIN del Dueño; auditado, RN-21)"` sin precisar si requiere turno abierto. En la operatoria del local puede necesitarse abrir el cajón antes de `F` o después del `Z` (con PIN del Dueño y registro en `LOG_AUDITORIA`).

## Texto actual
En sección **2.1 Caja y Ventas (`RF-35`)**:
> | **RF-35** | Señas y envases retornables como botones rápidos que no afectan estadísticas de venta pero sí el arqueo: la seña o el depósito del envase es un ingreso de caja y su devolución, un egreso. | Could | PC-1 | OBJ-01 |

En sección **5. Mapa de Atajos de Teclado (`G`)**:
> | `G` | Abrir cajón sin venta (PIN del Dueño; auditado, RN-21) | StarPOS |

En sección **7.2 Modelo de datos (`DEVOLUCION`)**:
> DEVOLUCION {
>     int id PK
>     int venta_id FK
>     int usuario_id FK
>     int autorizado_por FK
>     string motivo
>     boolean total
>     int monto_centavos
>     datetime fecha_hora
> }

## Texto propuesto
En sección **2.1 Caja y Ventas (`RF-35`)**, agregar al final de la descripción:
> | **RF-35** | Señas y envases retornables como botones rápidos que no afectan estadísticas de venta pero sí el arqueo: la seña o el depósito del envase es un ingreso de caja y su devolución, un egreso (también puede registrarse sin ticket previo, con motivo y PIN del Dueño). | Could | PC-1 | OBJ-01 |

En sección **5. Mapa de Atajos de Teclado (`G`)**:
> | `G` | Abrir cajón sin venta, con o sin turno abierto (PIN del Dueño; auditado, RN-21) | StarPOS |

En sección **7.2 Modelo de datos (`DEVOLUCION`)**:
> DEVOLUCION {
>     int id PK
>     int venta_id FK "NULL solo si tipo es SENA o ENVASE sin ticket"
>     string tipo "VENTA | SENA | ENVASE"
>     int usuario_id FK
>     int autorizado_por FK
>     string motivo
>     boolean total
>     int monto_centavos
>     datetime fecha_hora
> }

## Impacto
- Requisitos / CP: `RF-35`, `RN-21`, `RN-22`, `HU-17`, secciones `5` y `7.2`.
- Tareas del plan: `T-PC1-19` ya implementa este comportamiento; `T-PC1-22` (`Alt+Z`) y `T-PC1-23` (arqueo por cuenta) lo mantienen contemplado en el cálculo `RN-22`.
- Código ya hecho: `backend/migrations/0009_devoluciones.sql`, `backend/internal/pos/servicio/{devolucion,cajon}.go` y `frontend/src/teclado/caja.ts`.

## Alternativas
- Crear una tabla aparte para devoluciones de señas/envases o exigir siempre la búsqueda de una venta previa. Descartada (ADR `0020`): fragmenta el registro de devoluciones de solo agregado o traba devoluciones legítimas cuando el cliente no trae ticket.
- Restringir `G` únicamente a turno abierto. Descartada: obliga a abrir un turno ficticio para retirar o revisar algo del cajón fuera de horario de atención.
