# Cierre — T-NUE-155 Una transferencia no paga una venta y una deuda

Estado (2026-12-30): **cerrada**, aprobada por delegación del Dueño (`docs/tareas/DELEGADO-20261230.md`).

- Al cobrar una deuda por transferencia, a mano o en la espera, si hay otro cobro igual (misma cuenta y monto, 12 horas), la caja, la
  ficha y el celular preguntan. El control se repite dentro de la transacción. «Es otra» queda en la auditoría, sobre el pago.
- Si la transferencia puede ser de un pago que espera que el Dueño elija, pide su PIN.
- De paso: con la confirmación en viaje, Esc no cierra el cobro.
- Sin migraciones ni dependencias nuevas. ADR 0146 ampliado, propuesta 0176 (maestro v3.52).
- [Persona]: probarlo con transferencias reales (`docs/tareas/PARA-EL-DUENO.md`).
