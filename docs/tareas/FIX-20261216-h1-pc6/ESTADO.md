# Estado — H1 de AUDITORIA-PC-6 (pool de lectura anidado)

Fase actual: cerrada — Dueño delegado APROBADO (flujo corregir) · rama `corregir/pc-6-1` · carril c1 · motor claude

## Qué era
`ofertas/adaptadores/catalogo.ProductosParaOferta` recibe la `q` de un `EnLectura` y, para un producto sin `margen_estimado_pb`, leía la categoría con `catservicio.Categoria`, que pide **otra** conexión del pool de lectura (4). Con 4 pedidos a la vez (Activar, PartesCartel, CartelesPorIDs, ofertas vigentes de la caja) todos esperaban la quinta conexión hasta vencer el contexto, y con eso se frenaba la búsqueda de la caja (RNF-01).

## Prueba (roja primero)
`backend/internal/ofertas/servicio/pool_lectura_test.go` → `TestOfertas_UnaSolaConexionDeLectura_H1`: ocupa 3 de las 4 lectoras y corre PartesCartel, CartelesPorIDs y Activar con plazo de 3 s sobre productos sin margen propio. Con el código de main: los 3 con `context deadline exceeded`. Con el arreglo: verde.

## Arreglo (2 archivos, interno)
- `catalogo/servicio/rubros.go`: `CategoriaEn(ctx, q, id)` (q nil = pool de lectura, con `ejecutorLectura`); `Categoria` la usa.
- `ofertas/adaptadores/catalogo/adaptador.go`: lee la categoría con la `q` recibida.

## Verificación
- `make test` ✅ (5 min 45 s; Go 105 paquetes ok, 0 FAIL; Vitest 122/3669; kit 71 OK; instalación ok).
- `make lint` ✅ (svelte-check 924, 0/0; antes, gofmt de la prueba nueva). La prueba sola: 3,3 s en verde.
- Revisión (`04-revision.md`): alcance y datos, 0 bloqueantes / 0 importantes; mutación repetida por `revisor-datos`.
- CHANGELOG «Corregido» (Auditoría PC-6 H1); `docs/ideas.md` (pool de lectura) marcada hecha.

## Dueño delegado
APROBADO (reprodujo el rojo en una copia y corrió la prueba: 3,6 s). H2 de la auditoría: ACEPTO MENOR, con `ideas.md` al día (endurecer al entrar a `modo: frontend`; puerto tomado por una e2e cortada como idea aparte).
