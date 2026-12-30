# Implementación — T-NUE-155

- **Rojo:** con el servidor entero (`cmd/server/transferencia_deuda_test.go`), una venta de $3.000 a mano y después una deuda de
  $3.000 a mano daban 201: la misma transferencia pagaba las dos.
- **Backend:** `contabilidad/servicio/transferencia_repetida.go`, con el mismo criterio que `pos`. Se mira primero la clave de la
  solicitud, y el control se repite dentro de la transacción.
- **PC:** `flujoCobroCC` (a mano) y `esperaCC` (la espera) preguntan. La ventana también se dibuja en la ficha del cliente.
- **Celular:** `cobroDeuda` y `deuda.svelte`, con el diálogo y la hoja del PIN de las ventas.
- **Prueba vieja que cambió:** `TestCelular_DeudaAManoConPIN` cobraba dos transferencias iguales; ahora declara «es otra». Lo que
  comprobaba (que el PIN no queda guardado) no cambió.
- Capturas de la caja, la ficha y el celular miradas contra `K-Transferencia-repetida-1920` y `04e`: iguales.
