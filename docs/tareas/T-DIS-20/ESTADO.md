# Estado — T-DIS-20 Búsqueda de Productos completa

| Campo | Valor |
| :--- | :--- |
| Fase actual | F3 hecha, falta verificación final |
| Próximo paso | Correr `make test`, `make lint` y las e2e afectadas (`e2e/productos-busqueda-caja.spec.ts`, `e2e/gestion-diseno-a.spec.ts`); anotar en `CHANGELOG.md` |
| Plan aprobado | sí (el Dueño aprobó la tarea) |
| Etapa | DIS |
| Modo | completo (backend chico + frontend, zona `pantalla-gestion`) |
| Motor | claude |

## Hecho
- `GET /api/productos` y `GET /api/productos/total` aceptan `buscar=<texto>`: decide qué productos coinciden y en qué orden con el motor de la caja (RF-87, tipo artículo: palabras en nombre y marca con errores de tipeo y sinónimos si `busqueda.tolerante` está prendida; con solo dígitos, referencia o código de barras igual o por prefijo; orden por coincidencia, más vendidos, nombre e id). Se combina con `tipo`, `categoria_id`, `rubro_id`, `marca`, `proveedor_id` e `incluir_bajas`, devuelve las mismas columnas de siempre y pagina con `limite` y `desde_id` (con `buscar`, `desde_id` es el id de la última fila recibida). Sin migraciones.
- Backend en `catalogo` (el motor ya vive ahí, no hizo falta un puerto entre módulos): `servicio/productos_busqueda.go` (reusa `dominio.Palabras`, `CoincidenciaNombrePorPalabras`, `OrdenarYRecortar`, los sinónimos y los más vendidos), dos lecturas nuevas en el repositorio (`ListarCandidatosLista`, `ProductosPorPrefijoBarra`) y `FiltroProductos.Buscar` / `IDs`.
- Frontend: Productos vuelve a pedir una sola ruta. El buscador manda `buscar` con cualquier chip y filtro; vuelven «Mostrar más» y el contador; se borraron `lib/productosBusqueda.ts`, su prueba, el aviso «escribí más letras» y `busquedaApi` de `views/Productos.svelte`.
- Capturas: el paso «03b caja vacía con vuelto» estaba mal (no era un error de la app); corregido y corrido solo ese paso (pasa).
- e2e ajustadas sin correr: `productos-busqueda-caja` (filtros, «Dados de baja», «Precio cambiado» y contador) y `gestion-diseno-a` (el contador vuelve a compararse con `/api/productos/total`).

## Diferencias deliberadas
- Parámetro nuevo `buscar` en vez de cambiar `texto`: `texto` lo usan compras, pedidos, ofertas y el lector (código exacto), que tienen que seguir igual. El código leído por el lector en Productos sigue yendo por `texto`.
- Con `buscar`, `desde_id` es un cursor (la última fila recibida) y no «ids mayores que»: el orden es el de la búsqueda. Si esa fila ya no está en el resultado, la página vuelve vacía.
- La búsqueda de la lista mira también los dados de baja y los productos con categoría o rubro de baja cuando el filtro los incluye (la caja solo ve vendibles), y no tiene el tope de 50.
- Como en la caja, la referencia solo se busca con texto de solo dígitos (igual o por prefijo); la búsqueda vieja la buscaba como «contiene».
- No se tocó `BuscarProductos` de la caja ni el consultor: la lista arma sus candidatos aparte con las mismas funciones del dominio.

## Captura 03b
- Fallaba esperando `boton-confirmar-cobro` porque el modal de cobro no se abría: tras recargar la página, la lectura del lector no entraba al ticket (quedaba Total $0 y el aviso «Agregá al menos un producto antes de cobrar.»). El paso no enfocaba «Código» ni esperaba el ítem, y además apretaba `1`, que desde T-DIS-05 escribe el monto (el cobro ya abre con Efectivo).
- Corrección en `frontend/diseno/capturas.spec.ts`: enfocar «Código», esperar Total `$1.500`, Espacio y `F8` (billete de $20.000).

## Bitácora
| Fecha | Herramienta | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-18 | Claude Code | F3 | `go test ./internal/catalogo/... ./internal/pos/...`, `gofmt -l` y `make test-frontend` verdes; capturas 02 y 03b (1366) pasan; e2e sin correr |
