# Cierre — T-NUE-154 Una transferencia no confirma dos ventas

Estado (2026-12-30): **cerrada**, aprobada por delegación del Dueño (`docs/tareas/DELEGADO-20261230.md`).

- Al cargar o confirmar una transferencia, si hay otro cobro igual (misma cuenta y monto, 12 horas), la caja y el celular preguntan. El
  control se repite dentro de la transacción. «Es otra» queda en la auditoría.
- Si la transferencia puede ser de un pago que espera que el Dueño elija, pide su PIN.
- Sin migraciones ni dependencias nuevas. ADR 0146, propuesta 0175 (maestro v3.51).
- Queda aparte: T-NUE-155, el mismo control al cobrar una deuda.
