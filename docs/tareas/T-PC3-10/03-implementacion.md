# Implementación — T-PC3-10

## Tanda A (decorador `cortes`, siembra, verificadores)
- Pruebas rojas (qa): `cortes/wsfe_test.go`, `sqlite/homologacion_test.go`, `servicio/homologacion_test.go`. Rojo por símbolos sin definir de la tanda.
- Desvíos: la condición IVA (CP-23) se verifica desde el registro del decorador (`Llamada.CondicionIVA`), no desde `request_xml` (el falso no lo guarda); sin caso «dos CAE por un pago» (inalcanzable por el `UNIQUE` de 0031); mutantes de CAE/monto/receptor/asociado con un WSFE de prueba que altera la consulta.
- Dev (tanda A): `servicio` importa `cortes` (solo `dominio` y `dinero`; sin ciclo; `servicio` ya importaba `adaptadores/usuarios`; el módulo `fiscal` no está en `modulos_test`). `Llamada` queda en `cortes`, sin mover. La siembra quita y restituye `comprobante_fiscal_nc_alta` dentro de su transacción (exige factura ya con CAE y la siembra deja todo `PendienteCAE`); el tope Σ NC ≤ factura lo verifica la siembra. `Colgar` solo espera si el contexto trae plazo. `CondicionesIVAReceptor` pasa sin sorteo ni registro. Pruebas sin modificar.
