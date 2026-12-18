# Plan — T-PC5-11 Búsqueda tolerante y sinónimos (RF-87)

Modo backend. Sin subagentes (ver `ESTADO.md`). Dueño delegado: decisiones conservadoras anotadas abajo.

## Qué se hace
- `catalogo/dominio/busqueda.go`: `ErroresPermitidos` (1–3 letras o con número: 0; 4–7: 1; 8+: 2), `DistanciaTipeo` (Damerau con inversión adyacente), `CoincidenciaNombrePorPalabras` (exacta < prefijo < contenida < tipeo/sinónimo; gana la peor palabra), `Candidato.Vendidos` y orden por coincidencia → más vendidos → nombre → id.
- `catalogo/dominio/sinonimo.go`: `Sinonimo`, `DatosSinonimo.Validar` (una palabra por lado, normalizada), `ArmarSinonimos` (expande los dos sentidos).
- Migración **0042** `sinonimo` (7.2 SINONIMO + `created_at`/`updated_at`), índice único por (término, tipo, equivalente, categoría).
- `servicio`: `CrearSinonimo`, `FijarSinonimoActivo`, `Sinonimos`, `FijarBusqueda`; los más vendidos (tickets distintos Confirmada/DevueltaParcial de los últimos `dias_mas_vendidos`) se cachean y se recalculan cuando cambia el turno (= al abrir la caja).
- `features.json` → `busqueda {tolerante, dias_mas_vendidos}`; opcional (si falta: `true` y 30), editable, aplica al reiniciar.
- Con tolerancia, el prefiltro SQL trae todos los vendibles (los errores y sinónimos no se prefiltran con LIKE) y el filtro fino corre en Go.

## Contrato de la API (solo Dueño: rutas vedadas al Cajero)
- `GET /api/sinonimos?solo_activos=true|false` → `[{id, termino, tipo, equivalente|null, categoria_id|null, categoria_nombre|null, ambos_sentidos, activo, created_at, updated_at}]`.
- `POST /api/sinonimos` cuerpo completo `{termino, tipo: "PALABRA"|"CATEGORIA", equivalente|null, categoria_id|null, ambos_sentidos}` → 201 con el sinónimo. 400 `datos_invalidos`, 409 `sinonimo_repetido`, 409 `padre_inactivo`, 404 `no_existe` (categoría).
- `POST /api/sinonimos/{id}/activar` y `/desactivar` → 200 con el sinónimo; 404 `no_existe`.
- La búsqueda (`GET /api/caja/busqueda`, consultor) conserva su forma.

## Decisiones (Dueño delegado, conservadoras)
- Sin edición (PUT) de sinónimos: se crea y se activa/desactiva. Sin auditoría RN-21 (no figura en la lista).
- Con `tolerante: false` todo lo de nombre cae en un solo grupo (como RF-01) y solo se suma el orden por más vendidos.
- Un sinónimo de palabra coincide con la palabra equivalente exacta, por prefijo o contenida; el de categoría con los productos de esa categoría.
- Pantalla diferida: `docs/tareas/FRONTEND-PENDIENTE.md`.

## Pruebas
`dominio/busqueda_tolerante_test.go`, `servicio/busqueda_tolerante_test.go` (CP-64, CP-65, HU-01 @PC-5, apagada, un sentido, validaciones, recálculo por turno, 4.000 productos < 50 ms), `adaptadores/http/sinonimos_test.go`, `flags_test.go`.

---

# Plan de pantalla (modo frontend, 2026-12-17, carril c2)

Estado: **para aprobar (Dueño delegado)**. Commit base: `79da1fff`.

## Resumen (lo que ve el Dueño)
- Productos › «Más» › **Sinónimos de búsqueda**: lista (palabra, sentido ↔/→, equivale a, estado, Activar/Desactivar) y alta en el pie («Otra palabra | Una categoría», «En los dos sentidos», «Agregar sinónimo»). Solo Dueño.
- Configuración › Opciones: campo «Búsqueda: más vendidos (días)» y casilla «Búsqueda tolerante» (se aplica al reiniciar, aviso que ya existe).
- La caja no cambia de pantalla; los resultados de `M` llegan mejor ordenados (ya lo hace el backend).
- Corrección de backend aprobada por el Dueño: «Va una sola palabra.», «Esa categoría está dada de baja.», «Esa categoría ya no existe.».
- Riesgo: **bajo-medio** (sin dinero, sin migración, sin teclas nuevas). Referencia visual: `../pos-rediseno/almacen/project/<Nombre>.dc.html` (estilo Almacén, mismo nombre que los bocetos aprobados).

## Tandas
| Tanda | Zona | Archivos | Pruebas |
| :--- | :--- | :--- | :--- |
| 0. Backend (mensajes) | — | `catalogo/dominio/sinonimo.go` («Va una sola palabra.» en los dos campos), `catalogo/dominio/errores.go` (dos errores nuevos con los códigos de siempre: `padre_inactivo` «Esa categoría está dada de baja.» y `no_existe` «Esa categoría ya no existe.»), `catalogo/servicio/sinonimos.go` (en `CrearSinonimo`, categoría inexistente o dada de baja → esos errores; activar/desactivar un sinónimo inexistente sigue con «Eso no existe.») | Go: los tests de dominio/servicio/http de sinónimos verifican los textos y códigos exactos |
| 1. Lógica y sección | ninguna (carpeta nueva `components/sinonimos/`) | `lib/sinonimosApi.ts` (cliente: listar, crear, activar, desactivar; mapeo snake→camel), `lib/sinonimosVista.ts` (normalizar como el backend: minúsculas, sin tildes, espacios colapsados; validación local «Falta la palabra.»/«Va una sola palabra.» con el campo culpable; «Elegí la categoría.»; armar el cuerpo completo del POST con `null`/`false` en lo que no aplica; símbolo y nombre accesible del sentido; mapeo de error → campo: `datos_invalidos` local → su campo, `padre_inactivo`/`no_existe` → desplegable, `sinonimo_repetido` → sin borde rojo como el dibujo), `components/sinonimos/Sinonimos.svelte` (lista + pie de alta + aviso ámbar si `busqueda.tolerante` es false + error de carga con «Reintentar» como `OfertasError` + vacío «Todavía no hay sinónimos.») | Vitest: `sinonimosVista.test.ts` (tabla: normalización, una palabra, cuerpos PALABRA/CATEGORIA, ↔/→), `sinonimosApi.test.ts` (rutas, métodos, cuerpo y errores), `Sinonimos.test.ts` (estados con API falsa: lista, vacía, inactivo, error de carga, apagada, cada error del alta con su campo, activar/desactivar refresca la fila) |
| 2. Productos | `pantalla-productos` (hoy de T-PC5-04: se espera) | `views/Productos.svelte`: vista `sinonimos` (`#/productos/sinonimos`), entrada «Sinónimos de búsqueda» en `MenuMas` al lado de «Categorías y rubros» (solo Dueño, como Categorías), «Volver a la lista» | e2e nueva `e2e/sinonimos.spec.ts` (abajo) |
| 3. Opciones | `pantalla-configuracion` (hoy de T-PC5-06: se espera) | `components/configuracion/Flags.svelte` (+ `lib/configuracionVista.ts` si hace falta): campo «Búsqueda: más vendidos (días)» en la celda libre junto al plazo del fiado, casilla «Búsqueda tolerante» con las otras; validación «Tiene que estar entre 1 y 365 días.»; se manda `busqueda: {tolerante, dias_mas_vendidos}` en el `PUT` con PIN que ya existe; al guardar, `AvisoReinicio` existente; nombre en `NOMBRES` | `Flags.test.ts` (valores, rango, cuerpo), e2e en `e2e/sinonimos.spec.ts` (Opciones) |

## e2e `e2e/sinonimos.spec.ts` (`make dev`/falsos, Dueño)
1. `@PC-5` HU-01 «Búsqueda por sinónimo» + CP-65: Productos › Más › Sinónimos; alta «cloro» ↔ «lavandina» (con un producto «Lavandina …» asegurado por API); en caja `M` + «cloro» muestra la lavandina; Desactivar → `M` + «cloro» ya no la muestra; Activar → vuelve.
2. `@PC-5` HU-01 «Búsqueda con un error de tipeo» + CP-64: `M` + «yerva playadito» muestra Playadito primero en < 300 ms desde la última tecla (medido con `performance.now()` entre la última tecla y la fila visible, como `caracterizacion-latencia`).
3. Alta de categoría «fiambre» → Fiambrería (siempre →, insignia «Categoría»); errores: dos palabras (local, campo «Equivale a» en rojo), repetido (409), categoría dada de baja (409; categoría de prueba creada y dada de baja por API).
4. Opciones: los dos campos con sus valores; 0 días → «Tiene que estar entre 1 y 365 días.»; guardar con PIN → «Se aplica al reiniciar el programa.»; se deja como estaba (tolerante true, 30) para no ensuciar otras specs.
- Estados sin e2e (cubiertos por Vitest con API falsa): vacía, error de carga, apagada, `no_existe`.
- Nombres únicos por corrida (sufijo) para no chocar con otras specs en la misma base.

## Reglas
- Sin teclas nuevas (`config/atajos.json` no cambia). Modal no: es una subpágina; el lector en la subpágina sigue la regla de la vista (sin campo de código: no hace nada, igual que Categorías).
- ADR 0028: todo con botones visibles ≥ 44 px. Capa visual separada de la lógica (`lib/sinonimosVista.ts`).
- Sin PIN en sinónimos (el contrato no lo pide); Opciones mantiene el PIN y la auditoría existentes.
- Mensajes del backend se muestran tal cual (español rioplatense, ya aprobados).
- Comparación lado a lado con `disenador` contra los 15 dibujos de `almacen/` (12 Sinonimos* + 3 ConfigOpcionesBusqueda*).

## Revisores (F4)
alcance, caja (visible en frontend), pruebas; disenador (comparación). Sin datos (no hay migración), sin dinero/pagos/fiscal/seguridad (el backend solo cambia textos).
