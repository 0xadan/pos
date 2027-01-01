# Revisión — T-NUE-161

Revisores: alcance y dinero, datos, pagos, seguridad, pruebas, caja. Ronda 1.

| # | Revisor | Severidad | Hallazgo | Estado |
|---|---|---|---|---|
| 1 | pagos | IMPORTANTE | Con recargo de tarjeta y descuento por monto perdido, la devolución anulaba un número de más (A $20.000 + B $10.000, −10 %, recargo $2.700: quedaba 1 número en vez de 2). | Corregido: lo devuelto resta solo el recargo de la cantidad devuelta. `TestSorteoDevuelto_DescuentoPerdidoSinEscalar_RN32`, `TestSorteo_DescuentoPerdidoConRecargo_RN32`. |
| 2 | datos | MENOR | Con descuento general y envase, la base y lo devuelto usaban repartos distintos y el cliente podía perder un número. | Corregido: mismo reparto (RN-08). `TestSorteoBase_DescuentoGlobalConEnvase_RN32`. |
| 3 | seguridad | MENOR (subido a decisión 81) | El servidor dejaba reimprimir un cupón ya impreso sin PIN ni auditoría. | Corregido: PIN del Dueño siempre y `SORTEO_CUPON_REIMPRESO`. `TestSorteo_ReimprimirImpresoPidePIN_Decision81`. |
| 4 | datos | MENOR | La base aceptaba un retiro sobre un ganador reemplazado. | Corregido: trigger `sorteo_retiro_del_vigente` en la 0151. |
| 5 | alcance | MENOR | Toda devolución pasaba por el código del sorteo aunque la venta no tuviera cupón. | Corregido: `TieneCuponTx` primero. `TestSorteo_DevolucionSinCuponNoHaceNada_RN32`. |
| 6 | e2e | — | El PIN errado no informaba los intentos que quedan. | Corregido: `intentos_restantes`. `TestSorteo_PINErradoDiceCuantosQuedan_RN21`. |
| 7 | caja | IMPORTANTE | Premio con dos productos del mismo nombre rompía la vista del Cajero (`each_key_duplicate`). | Corregido: clave por índice (por lectura). |
| 8 | caja | MENOR | Monto sin miles; el error de PIN no se iba al escribir; lector mudo; páginas vacías sin fin en cupones; filtro «En marcha». | Corregidos (`lib/sorteosRev.test.ts` para los dos de lógica; el resto por lectura). |
| 9 | alcance | IMPORTANTE | Sin prueba: venta sin sistema no da números; cobro, factura y Cierre Z iguales con y sin sorteo; RN-30 por la API. | `sorteo_sin_cambios_test.go`. |
| 10 | pruebas | BLOQUEANTE/IMPORTANTE | 17 de 25 mutaciones sobrevivieron (3 equivalentes): fechas, llave apagada al devolver, fiado con cobro integrado, tope de gratis simultáneo, reimpresión fuera de marcha y tras el ganador, clave repetida en otro sorteo o cupón, doble envío del manejador, respuesta al Cajero, tope 101, `sin_imprimir`, `ErrSavepointRoto`. | Pruebas `SorteoRev` (11 en `cmd/server`, más `hardware/servicio`, `ofertas/dominio`, `pos/servicio`, Vitest): todas en verde, sin defectos. La mutación no se repitió. |
| 11 | pagos | MENOR | Con la impresora mal y muchos cupones pendientes, un ticket que ya falló una vez queda detrás de los cupones viejos. | Riesgo aceptado; en `docs/ideas.md` y para el Dueño. |

Sin cubrir: la suma de fiado en `cobro_parcial.go` es inalcanzable (sus tramos son siempre integrados; QR + fiado entra por `cobro.go`, que sí tiene prueba); que la pantalla repita la misma `clave_solicitud` al reintentar vive en dos componentes y solo se probó la función que decide conservarla; en la e2e, ganador y retiro van con rutas simuladas (la API los prueba con reloj y azar inyectados).

Sin hallazgos: seguridad (permisos de las 13 rutas, `crypto/rand` sin sesgo, tope de gratis, datos del ganador fuera de logs), datos (números consecutivos sin huecos, 20.000 cupones en milisegundos), alcance (maestro, `CLAUDE.md`, `.claude/`, atajos y dependencias sin cambios).
