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
