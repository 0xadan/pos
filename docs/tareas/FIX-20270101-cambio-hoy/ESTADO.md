# FIX-20270101-cambio-hoy — La lista no marca lo que cambió por la importación

| Campo | Valor |
| :--- | :--- |
| Fase actual | HECHA |
| Próximo paso | Ninguno; el push lo hace el Dueño |
| Commit base | 82cb62a1 |

Pendiente U-014, delegado por el Dueño. `GET /api/productos` suma `precio_origen` (último cambio de precio del historial, sin contar el costo; `null` si no cambió desde el alta) y la lista no dice «Cambió…» si es `IMPORTACION`. Sin migración, sin cambios en cómo se guarda el historial y sin tocar el documento maestro.

Medición en la PC de desarrollo, 4.000 productos con 20 movimientos cada uno (80.000 filas), mediana de 30 vueltas de las consultas de la lista:

| Caso | Página de 500, antes → después (promedio) | Los 4.000 en 8 páginas |
| :--- | :--- | :--- |
| Sin cambios desde el alta | 4,2 → 4,7 ms | 33,8 → 37,4 ms |
| Precio y costo cambiando juntos | 4,4 → 6,0 ms | 34,9 → 48,0 ms |
| Peor caso: el de precio es el movimiento más viejo | 4,3 → 11,5 ms | 34,6 → 92,2 ms |

Usa el índice `historial_precio_producto`; una prueba cuida el plan de la consulta. No se midió en la PC del local.

Verificación (2027-01-01): `make test` y `make lint` en verde. E2E entera: 1.214 pasaron, 1 falló y 6 de la misma spec no corrieron por esa falla (`caja-espera.spec.ts:215`, retomar un ticket tardó 314 ms con tope de 300). La spec, repetida sola tres veces, pasó las tres (7 de 7).

Afuera: la ficha del producto no recibe `precio_origen` y sigue diciendo «Cambió hoy» después de importar; el pendiente era solo de la lista.
