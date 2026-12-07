# Propuesta 0009 — Apertura del cajón en retiro, ingreso y pago a proveedor (RF-39)

- Estado: aprobada por el Dueño (2026-12-06) y aplicada al documento maestro.
- Detectada en: T-PC1-18 (análisis, hueco 1; decisión del Dueño en `docs/tareas/T-PC1-18/ESTADO.md` el 2026-12-06)
- Sección del documento maestro: RF-39 (pulso al cajón RJ11). Relacionado: RF-50 (retiro `R`), RF-69 (ingreso `Alt+I`), HU-20 (pago a proveedor `Y`), RF-39 / `0007` (ventana corta de 60 s).

## Motivo
1. **El texto actual de RF-39 restringe el cajón al cobro en efectivo.** Sin embargo, al registrar un retiro de caja (`R`), un ingreso de valores (`Alt+I`) o un pago a proveedor (`Y`), el cajero necesita abrir el cajón en ese momento para sacar o guardar el efectivo físico.
2. **Depender de `G` o de la llave traba la caja.** La tecla `G` (apertura manual del cajón sin venta, T-PC1-19) pide el PIN del Dueño y audita `CAJON_ABIERTO`, mientras que `R`, `Alt+I` y `Y` ya son movimientos auditados de efectivo (RN-21).
3. **Decisión del Dueño (2026-12-06).** En el análisis de T-PC1-18 el Dueño eligió que `R`, `Alt+I` y `Y` abran el cajón junto con el ticket interno. Hace falta reflejarlo en RF-39 y, al aprobarse esta propuesta, actualizar la regla de hardware en `CLAUDE.md`.

## Texto actual
> **RF-39** | Pulso al cajón RJ11 solo cuando el cobro incluye efectivo (la impresora debe estar encendida aunque no se imprima). | Should | PC-1 | OBJ-01 |

*(Nota: si se aplica previamente la propuesta `0007`, este texto ya incluirá la ventana corta de 60 s ante falla de la impresora.)*

## Texto propuesto
> **RF-39** | Pulso al cajón RJ11 cuando el cobro incluye efectivo y al registrar un retiro (`R`), ingreso de valores (`Alt+I`) o pago a proveedor (`Y`) (o con la tecla `G` cuando corresponda). La impresora debe estar encendida aunque no se imprima el ticket de venta. | Should | PC-1 | OBJ-01 |

*(Nota: al combinar con la propuesta `0007` si ambas se aprueban, conservar la cláusula de ventana corta de 60 s ante falla de la impresora.)*

## Impacto
- Requisitos / CP: RF-39, RF-50, RF-69, HU-20. No cambia el comportamiento de cobros sin efectivo (fiado puro o medios digitales siguen sin abrir el cajón).
- **`CLAUDE.md` (obligatorio al aprobar esta propuesta):** actualizar la sección **Hardware** donde dice *"El cajón se abre con `ESC p` a través de la impresora, solo cuando el cobro incluye efectivo o con `G`"* para sumar retiro (`R`), ingreso (`Alt+I`) y pago a proveedor (`Y`), y regenerar los adaptadores con `python3 scripts/agentes/generar.py`.
- Tareas del plan: T-PC1-18 ya lo implementa; T-PC1-19 suma `G` con PIN.
- Código ya hecho: `backend/internal/contabilidad/servicio/movimientos.go` (publica `CajonAperturaPedida` con ventana de 60 s junto a `CajaImpresionPedida`) y `backend/internal/hardware/servicio/manejadores.go` (acepta `movimiento_id` en el payload del pulso).
- Documento maestro: no se edita en esta tarea; la aplicación va en un commit aparte con la aprobación del Dueño (`POS_DOC_APROBADO=1`).

## Alternativas
- No abrir el cajón en los movimientos y obligar a usar la llave física o `G` con PIN. Descartada por el Dueño (2026-12-06): frena la operación diaria y duplica pasos.
- Abrir solo en salidas (`R` y `Y`) y no en ingresos (`Alt+I`). Descartada: al ingresar cambio al cajón también hace falta abrirlo.
