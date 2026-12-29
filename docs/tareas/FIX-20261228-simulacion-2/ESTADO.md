# Estado — segunda tanda de errores de la simulación (SIM-20261228)

Fase actual: cerrada, con el OK del Dueño (2026-12-29) · rama `agentes/auditar` · motor claude.
Origen: `docs/tareas/SIM-20261228/ERRORES.md`. Pedido por el Dueño (2026-12-28): M10, M8 y M7, en ese orden.

## Qué pasaba y qué se hizo
- **M10** (RF-34, RN-21): el servidor no miraba quién cambiaba el precio de un pack. Ahora `auditarPack`
  (`catalogo/servicio/codigos.go`), por donde pasa todo cambio de ese precio, rechaza al Cajero con `sin_permiso`:
  ponerlo, cambiarlo, sacarlo, cambiar las unidades, mover o quitar el código. Sin precio de pack, el Cajero sigue
  manejando los códigos.
- **M8** (RF-72): la columna «Margen» mostraba siempre el objetivo de la categoría. Ahora sale del precio escrito
  (`margenConPrecio`, `lib/costoVista.ts`). No frena ni avisa nada nuevo: no hay regla que lo pida.
- **M7** (RF-20): el servidor no mandaba las deudas cobradas sin efectivo. Ahora van en `cobros_cc_digitales`
  (`cobrosDigitales`, `contabilidad/adaptadores/sqlite/cierres.go`) y la pantalla las muestra en un bloque «Deudas
  cobradas». Decisión del Dueño (2026-12-28): bloque aparte, solo si hubo alguna, sin tocar el total vendido. Láminas
  `Z-Cierre-X` y `Z-Cierre-Z` actualizadas. Lo anulado sigue en su propio bloque.

## Revisión
- `revisor-seguridad` (M10): sin hallazgos; no hay otro camino para que un Cajero cambie ese precio.
- `revisor-dinero` (M8): con el sugerido redondeado, el margen decía el objetivo y no el real. Corregido con su prueba.

## Comprobado
- `make test` (7.471 de Vitest y todo Go) y `make lint`, en verde (2026-12-29).
- Suite e2e entera: 3 fallas y 11 sin correr. Repetidos solos esos tres archivos, los 28 casos pasaron.
  - `gestion-diseno-d`: falla si corre apenas pasada la medianoche (espera «Hoy» en un cobro que quedó con fecha de ayer).
  - `cobros-recibidos-facturacion` y `conectar-pantallas`: no apareció el campo del PIN del Dueño. Intermitentes, causa sin
    confirmar; no tocan lo que cambió acá.
- `revisor-caja` (M7): aprobado. Menor: «Deudas cobradas» figura también como renglón de «Efectivo»; decide el Dueño.

## Queda anotado, sin corregir
- Lote de tarjeta y devolución de una parte: propuesta 0169, espera al Dueño.
- Cierre X y Z en pantalla: las ventas por medio van sin restar lo devuelto por medios que no son efectivo; el papel, por
  cuenta, sí lo resta. Ya estaba anotado en `docs/ideas.md` (menores del cajero PC-3).
- Al volver a una compra con precios ya aplicados, el campo y el margen muestran el sugerido, no el precio que se aplicó
  (ya pasaba con el campo): solo se recuerda qué productos se aplicaron.
