# Cierre — T-PC1-19 Ajustes, devoluciones y anulaciones

## Documentación generada / actualizada (F6)
- `CHANGELOG.md`: entrada `T-PC1-19` en "Sin publicar" (recargos `E`, descuentos `D`, devoluciones/anulaciones `Alt+T`, señas/envases y apertura de cajón `G`).
- `docs/decisiones/0020-ajustes-devoluciones-senas-cajon.md` (y `docs/decisiones/README.md`): ADR sobre `devolucion.tipo`/`venta_id` nullable (`0009_devoluciones.sql`), prorrateo acumulativo `Acum(D+Δ)-Acum(D)`, cascada `Supr` sin `DELETE` y tecla `G` con/sin turno.
- `docs/propuestas/0011-devoluciones-senas-y-cajon.md` (y `docs/propuestas/README.md`): propuesta al doc maestro para `DEVOLUCION.tipo`/`venta_id` nullable (`7.2`/`RF-35`) y `G` sin turno abierto (sec. `5`). `docs/analisis-funcional.md` y `CLAUDE.md` quedan intactos.

## Entrada de CHANGELOG
```markdown
- T-PC1-19: ya podés aplicar recargos y descuentos en el ticket (`E` y `D`), registrar señas y envases retornables, consultar ventas y hacer devoluciones o anulaciones (`Alt+T`), y abrir el cajón sin venta (`G`), todo sin internet.
  - **Recargo (`E`) y descuento (`D`):** con la caja abierta y un producto en el ticket, aplicás recargos (`E`, sin PIN) o descuentos (`D`, con PIN del Dueño) por importe (`$`) o porcentaje (`%`), sobre el ítem elegido o sobre todo el ticket. No deja que un ítem ni el ticket queden en `$0` o menos. Si borrás un ítem con `Supr`, también desaparecen los recargos o descuentos aplicados a ese ítem (y los globales si el ticket queda vacío). Todo queda anotado en el registro de auditoría.
  - **Consultar ventas y devolver (`Alt+T`):** en Escaneo (con o sin caja abierta) ves las últimas ventas o buscás por número de ticket, y podés hacer una devolución parcial (por ítem y cantidad) o anular la venta completa, cargando un motivo obligatorio y el PIN del Dueño. Si la venta se cobró en efectivo, el reintegro abre el cajón y descuenta del efectivo esperado del turno abierto actual (aunque la venta sea de un turno anterior); si fue fiado, genera un ajuste a favor en la cuenta corriente del cliente sin mover efectivo. Los medios digitales (`2`, `3`, `4`) y la Nota de Crédito C llegan en etapas posteriores.
  - **Señas y envases retornables:** con los botones **+ Seña** y **+ Envase** los agregás al ticket (solos o junto con productos) para cobrarlos como ingreso de caja. Con **Devolver seña/envase** devolvés en efectivo una seña o envase sin necesidad de tener el ticket original, cargando monto, motivo y PIN del Dueño: abre el cajón y descuenta del arqueo del turno actual.
  - **Abrir el cajón sin venta (`G`):** en Escaneo (con o sin caja abierta), pide el PIN del Dueño, abre el cajón y queda registrado en la auditoría.
  - **Ayuda `H` y lector:** la ayuda `H` ya muestra habilitadas `E`, `D`, `G` y `Alt+T`. Todas estas ventanas ignoran el lector de códigos con sonido de error.
```

## Mensaje de commit propuesto
```text
T-PC1-19: ajustes, devoluciones, señas y auditoría RN-21
```

## Pasos [Persona]
- (ninguno)

## Aprobación
- Dueño aprobó: pendiente · Commit: pendiente
