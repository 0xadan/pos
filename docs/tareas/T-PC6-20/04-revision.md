# T-PC6-20 — Revisión (F4)

Revisores: alcance, dinero, datos, caja, pruebas, seguridad. Una ronda (riesgo alto: `revisor-pruebas` con 5 mutaciones a mano; todas murieron).

## Ronda 1
| Revisor | Hallazgo | Nivel | Estado |
| :--- | :--- | :--- | :--- |
| alcance | CHANGELOG decía «servidor… pantallas después» | IMPORTANTE | corregido |
| alcance | Alta rápida sin anotar en `FRONTEND-PENDIENTE.md` | IMPORTANTE | corregido |
| alcance | `ESTADO.md` desactualizado y falta `05-verificacion.md` | IMPORTANTE | corregido |
| alcance | `03-implementacion.md` sin desvíos de archivos | MENOR | corregido |
| caja | `ModalImpuestosBoleta`: Esc sin captura podía cerrar el modal de abajo | IMPORTANTE | corregido (captura + stopImmediatePropagation, prueba) |
| caja | `ModalProveedor`: error de impuestos por regex sobre el texto | IMPORTANTE | corregido (por origen, prueba con error de CUIT) |
| caja | `.boton-modal-52` con `#fff` sueltos | MENOR | corregido (token) |
| caja | Medidas arbitrarias de los dibujos | MENOR | anotadas en `03-implementacion.md` |
| dinero | `precioProveedorDe` caía al costo final si faltaba el precio del proveedor | MENOR | corregido (no recalcula; prueba) |
| dinero | Mensaje de línea con `minuscula(...)` | MENOR | sin cambio: estético |
| datos | `PUT` sin `impuestos` conserva la preferencia | IMPORTANTE (a confirmar) | sin cambio: es el contrato aprobado; la pantalla manda `PUT …/impuestos` |
| seguridad | `GuardarImpuestosProveedor` no audita; rutas vedadas al Cajero, entrada validada | MENOR | sin cambio: igual que `PUT /api/proveedores/{id}`; sin acción nueva en RN-21 |
| pruebas | 5 mutaciones (redondeo encadenado, mitad hacia abajo, tope, 100 %, frontend desde el final) | — | las 5 atrapadas |
