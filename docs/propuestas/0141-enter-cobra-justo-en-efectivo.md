# Propuesta 0141 — Enter cobra justo en efectivo

- Estado: aprobada por el Dueño (2026-12-26); aplicada al maestro (v3.30); se programa con la ventana de cobro
- Tarea: T-NUE-143
- Sección del documento maestro: sección 5 (`Espacio`), RF-06, CP-31

## Motivo

El cobro ya abre en Efectivo, pero `Enter` sin escribir lo recibido avisa «Ingresá el efectivo recibido.». Hay que tocar `J` o escribir el monto en cada venta, aunque el cliente pague justo o el cajero no necesite el vuelto.

## Texto propuesto

1. En la sección 5, fila `Espacio`, después de «`J` justo»: «`Enter` con lo recibido vacío cobra justo: toma el total a pagar en efectivo, con vuelto $0. `P` hace lo mismo e imprime.»

2. En CP-31, un caso más: «Venta de $7.300 en efectivo, sin escribir lo recibido: `Enter` cierra con recibido $7.300 y vuelto $0.»

## Reglas

- Vale solo con el campo vacío. Un monto escrito que no alcanza o no se entiende sigue avisando y no cobra.
- La pantalla lo muestra antes: con el campo vacío dice «Enter: pagó justo».
- La lectura del lector en el cobro se sigue ignorando: su `Enter` nunca cobra (RN-15).
- Un `Enter` repetido no cobra dos veces.
- En un pago con varios medios, vale para la parte en efectivo.

## Impacto

Solo la pantalla: se manda como recibido el monto en efectivo. La API no cambia. Cambia la e2e que hoy exige el aviso con el campo vacío.
