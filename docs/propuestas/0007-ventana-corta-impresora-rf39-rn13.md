# Propuesta 0007 — Ventana corta ante falla de la impresora (RF-39 y RN-13)

- Estado: aprobada por el Dueño (2026-12-07) y aplicada al documento maestro.
- Detectada en: T-PC1-17 (análisis, huecos 2; plan, diseño y decisiones; ESTADO, decisiones tomadas: ventana corta)
- Sección del documento maestro: RF-39 (pulso al cajón), RN-13 (impresión y entrega). Relacionado: RF-47 (reimpresión con `P`), RNF-08 (outbox) y CP-04 / HU-04.

## Motivo
1. **El maestro no dice qué pasa si la impresora falla.** RF-39 pide que la impresora esté encendida para abrir el cajón, pero no dice cuánto se espera ni qué se hace si no responde. RN-13 dice que imprimir es opcional y cómo se entrega un comprobante `PendienteCAE`, pero no qué pasa con un ticket que no sale. El análisis lo marcó como hueco (pregunta 2 al Dueño).
2. **El Dueño eligió ventana corta (2026-12-05).** El pulso se descarta si no sale en ~60 s; el ticket se reintenta ~2 min; la caja avisa; la venta no se toca; `P` reimprime. Sin el cambio, el maestro no respalda el comportamiento que el código ya tiene (ADR 0018).
3. Sin este texto, un cajero o un revisor no sabe si un ticket que no salió es un error de la venta o un comportamiento esperado.

## Texto actual
> RF-39 | Pulso al cajón RJ11 solo cuando el cobro incluye efectivo (la impresora debe estar encendida aunque no se imprima). | Should | PC-1 | OBJ-01 |

> RN-13 (Impresión y entrega): Imprimir es opcional por venta. En ventas facturadas se registra cómo se entregó cada comprobante. Si el comprobante todavía está `PendienteCAE` cuando el cliente se va, se entrega el ticket con la leyenda "Comprobante en trámite" y, al obtener el CAE, se ofrece reimprimirlo (`Alt+T`) o enviarlo por `wa.me`.

## Texto propuesto
> RF-39 | Pulso al cajón RJ11 solo cuando el cobro incluye efectivo (la impresora debe estar encendida aunque no se imprima). Si la impresora no recibe el pulso, se descarta a los 60 s de la confirmación: la venta no se toca y la caja avisa «No se pudo abrir el cajón. Revisá la impresora.». Se reintenta solo si no llegó ningún byte. | Should | PC-1 | OBJ-01 |

> RN-13 (Impresión y entrega): Imprimir es opcional por venta. Si la impresora no imprime el ticket, se reintenta hasta 120 s desde la confirmación; después se descarta, la venta queda igual y la caja avisa «No se imprimió el ticket Nº …. Revisá la impresora y apretá P para reimprimir.». La reimpresión con `P` (RF-47) la reemplaza. En ventas facturadas se registra cómo se entregó cada comprobante. Si el comprobante todavía está `PendienteCAE` cuando el cliente se va, se entrega el ticket con la leyenda "Comprobante en trámite" y, al obtener el CAE, se ofrece reimprimirlo (`Alt+T`) o enviarlo por `wa.me`.

## Impacto
- Requisitos / CP: RF-39, RN-13. CP-04 y HU-04 no cambian (su caso feliz no tiene falla). RF-47 queda referido desde RN-13.
- Tareas del plan: T-PC1-17 cumple el texto. PC-3 (factura) debe respetar la misma ventana para los comprobantes que no son ticket, o documentar otra; lo decide su ADR.
- Código ya hecho: `hardware/servicio/manejadores.go` (ventanas 60 s y 120 s, mensajes de aviso), `pos/servicio/eventos.go` (`VentanaCajon`, `VentanaTicket`).
- Documento maestro: no se edita en esta tarea; la aplicación va en un commit aparte con la aprobación del Dueño.

## Alternativas
- Reintentos largos (17 min, valor por defecto del outbox). Descartada por el Dueño: un cajón que abre minutos después del cobro no sirve.
- Dejar el texto sin ventana y resolverlo en un ADR. Descartada: el comportamiento lo ve el cajero y tiene que estar en el maestro.
