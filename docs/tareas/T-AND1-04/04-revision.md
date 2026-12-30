# Revisión — T-AND1-04

Revisores: alcance, seguridad, datos, dinero, pruebas, caja, disenador (comparación)

Datos y dinero los miró `revisor-datos` en una sola pasada; las pruebas, `revisor-alcance`, con 18 mutaciones, todas detectadas (seguridad hizo otras 9, también detectadas). Sin bloqueantes.

| Hallazgo | Severidad | Resolución |
| :--- | :--- | :--- |
| La vista simple tapaba Faltantes, Notas del turno e Instalar | IMPORTANTE | Corregido, con e2e |
| Volver durante «Guardando…» podía mostrar un dato que no se guardó | IMPORTANTE | Corregido |
| Al cambiar de producto en una oferta quedaba el precio del anterior | IMPORTANTE | Corregido, con prueba |
| Rubros sin cargar: paso vacío, sin reintento | IMPORTANTE | Corregido, con prueba |
| Aclaración pegada al nombre en «Llevando varios» | IMPORTANTE | Corregido |
| Falta ADR 0147 y documentación | IMPORTANTE | Hecho en F6 |
| El margen mínimo podía subir entre leer y guardar | MENOR | Corregido, con prueba |
| El encargado descartaba carteles que no puede imprimir | MENOR | Corregido, con prueba |
| Volver desde un fallo, doble toque en proveedor, datos del alta al cambiar de persona, reintento de impuestos | MENOR | Corregido |
| `bajo_minimo` deja deducir el margen mínimo; un pedido ajeno enviado da 409 | MENOR | Aceptados (ADR 0147) |
| Diferencias chicas con las láminas | MENOR | `03-implementacion.md`, «Comparación con las láminas» |

Después de estas correcciones no hubo una segunda ronda de revisores: las cubren las suites completas de `05-verificacion.md`.
