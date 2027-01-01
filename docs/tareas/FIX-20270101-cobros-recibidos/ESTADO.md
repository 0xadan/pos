# FIX-20270101-cobros-recibidos — Estado

| | |
| :--- | :--- |
| Fase | HECHA |
| Próximo paso | Ninguno |
| Commit base | `e270fbf3` |

## Qué se hizo
- **Importe a facturar (D20):** la lista trae `monto_a_facturar_centavos` cuando hubo una devolución.
- **Duda antes de confirmar (U-141):** `GET /api/cobros-recibidos/{id}/dudas`, solo del Dueño, sin PIN ni Mercado Pago. La
  pantalla nunca confirma una duda que no mostró. Los controles al facturar son los mismos.
- **Cobro unido a un cobro de deuda:** el texto nombra la venta y el cobro de deuda.
- **`pago_id` en el comprobante (F-041):** el backend ya lo mandaba desde `d7f77228`. Solo se agregaron pruebas.

## Revisión
- `pos:revisor-pagos`: en la caja, tocar otro cobro durante la lectura mezclaba dudas. Corregido.
- `pos:revisor-fiscal`: corregidos «¿Facturar $0?», el texto de un cobro vinculado y una prueba.
- Sin tocar, por alcance: con una devolución parcial, la pantalla compara el tope con el monto entero. Ya era así, está
  en el flujo y falla para el lado seguro.

## Verificación
- `make test` y `make lint`: en verde.
- `make test-e2e` entera (`specs_afectadas.py` dijo `TODAS`): 1219 pasaron, 1 falló y 1 no corrió, las dos en
  `cierre-cobros.spec.ts`. `cierreCobros_CP82` esperaba la confirmación antes de la duda; se ajustó al recorrido nuevo. Esa
  spec sola, después: 3 de 3. Entre una corrida y otra solo cambió ese archivo de prueba.
