# Análisis — T-AND2-01 Snapshot offline

## En alcance
| ID | Parte de esta tarea |
| :--- | :--- |
| RF-24 | La copia (productos, códigos, precios, ofertas vigentes, rubros, proveedores, cuentas de cobro, clientes con el fiado prendido), la actualización por diferencias, de cuándo es, si hay conexión, el aviso de más de 24 h y la consulta sin conexión |
| RF-95 | Solo la frase de los costos sin conexión: se ven si el último que entró con PIN fue el Dueño y nadie eligió otro nombre |
| RN-28 punto 10 | La baja borra la copia (las ventas guardadas son de T-AND2-04) |
| CP-105 | La copia del Cajero no trae costos |
| CP-119 | Abrir la app con la PC apagada (ya cumplido en T-AND1-01; ahora, además, se consulta) |
| HU-10, escenario 1 | Solo el «Dado»: la PWA tiene la copia |

*Acepta:* en modo avión se consulta un producto; uno borrado en la PC desaparece en la próxima sincronización.

## Fuera de alcance
- Vender sin sistema y elegir nombre sin PIN: T-AND2-04. Acá se guardan las cuentas y los clientes, sin pantalla propia.
- Calculadora de pack y costo visto: T-AND2-02. Cola de anotaciones (faltante, etiqueta pedida, «cambios por subir»): T-AND2-05.
- Leer el peso o el importe de una etiqueta de balanza sin conexión: T-AND2-04.

## Reglas que aplican
- El cliente no redondea ni calcula plata; los importes viajan en centavos.
- Lista positiva en cada ruta: nunca CUIT, CVU, terminal, token, documento ni teléfono.
- Rutas del celular cerradas por defecto (`permisos.Celular` y `permisos.Encargado`).
- Pantalla: primero la lámina. Sin dependencias nuevas.

## Huecos resueltos
| Hueco | Decisión |
| :--- | :--- |
| Un código se borra de verdad (ADR 0007) y no deja `deleted_at` | Quitar o mover un código marca `updated_at` del producto de origen |
| El reloj de la PC puede ir para atrás después de un corte | La respuesta trae un control (cantidades y suma de precios); si no da, se baja la copia entera |
| ¿El Encargado ve costos sin conexión? | No. RF-95 nombra solo al Dueño |
| ¿Quién recibe proveedores, cuentas y clientes? | Lo mismo que hoy ve con conexión: proveedores, Dueño y Encargado; cuentas y clientes, Dueño y Cajero |
| Alias de la cuenta | No va: RF-24 dice nombre, medios y rubro. Lo revisa T-AND2-04 |
