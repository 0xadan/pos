# Análisis — T-AND3-03

## En alcance
- **RF-79, Dueño:** ventas del día por medio contra ayer a la misma hora, diferencia de caja, % de tope por CUIT, avisos de salud, cobros para revisar, etiquetas pendientes y deudores.
- **RF-79, Cajero:** en Inicio, la nota del turno anterior, etiquetas, vencimientos y anotar un faltante. Falta solo lo que vence.
- **CP-105:** el Cajero no recibe ventas en plata, costos ni ganancias.
- *Acepta:* los totales del día coinciden con el Cierre X.
- Láminas: `04-pantallas.html` («Inicio del Dueño») y `04b` («El día, por medio de pago», «Inicio del cajero»); flujo en `02-app-flow.md` §9.

## Ya existe
- Cierre X (`ResumenTurno`), último cierre, topes por CUIT (`FuenteFiscal`), avisos, cobros, etiquetas, clientes y la ganancia del día.
- Notas, etiquetas y faltantes en el Inicio del celular.

## Huecos, decididos por delegación
1. **«Hoy» y el Cierre X suman distinto:** uno es por día y el otro por turno. El día se suma con la misma regla del X (pagos aprobados de ventas); si el turno no coincide con el día, se muestra también el total del turno, que es el del X.
2. **«Efectivo en la caja»** (lámina 04b): no va. Verlo se audita y rompe el arqueo ciego; RF-79 pide la diferencia, que es la del último cierre.
3. **«Elegir otro día»** (lámina 04b): no va. RF-79 dice «del día»; lo demás está en Informes de la PC.
4. **«Compra de Marta, terminada»** (lámina 04): no está en RF-79. Queda en la PC.
5. **Sin conexión:** se ve lo último mientras la app sigue abierta, con su hora. No se guarda en el teléfono.
