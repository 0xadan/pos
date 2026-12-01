# Cierre — T-PC1-07 Categorización con IA

Estado: lista para cerrar (F6 completa; pendiente la parada de aprobación del Dueño para los desvíos visibles). **No** tildada en `docs/PLAN_IMPLEMENTACION.md`.

## Qué se hizo
- **Puerto y adaptadores de la IA (`compras_ia`):** puerto `LLM` con adaptador real de Google Gemini (Interactions API, `store:false`, clave solo en la cabecera `x-goog-api-key`, sin redirecciones ni reintentos, respuesta de hasta 1 MiB, errores clasificados por código HTTP y sin cuerpos ni cabeceras en logs) y adaptador falso (`POS_LLM=falso`, por defecto en `make dev`).
- **Clave cifrada:** migración `0004_secreto.sql` con la tabla `secreto` (`STRICT`, sin `deleted_at`, `DELETE` permitido porque es configuración), cifrada con AES-256-GCM y atada al propósito `llm.clave_api` por AAD. Se carga y se borra por `PUT /api/ia/clave`, `POST /api/ia/clave/borrar` o `pos-server llm-clave [borrar]` (`make dev-ia-clave`); pide PIN del Dueño, audita `CONFIGURACION_CAMBIADA` (origen `api` o `terminal`) y nunca vuelve a mostrar la clave.
- **Sugerir y aplicar (RF-62, HU-05 `@PC-1`):** `POST /api/ia/categorizacion/sugerir` no escribe nada, pide hasta 100 productos de a tandas y valida toda la salida del modelo (ids del lote, rubros existentes, largos, sin repetidos). `POST /api/catalogo/categorizacion/aplicar` confirma solo los ítems enviados, en una transacción; si la categoría o la marca cambiaron mientras se revisaba, rechaza ese ítem con «El producto cambió mientras revisabas…». Las categorías nuevas se crean una sola vez por confirmación, con margen provisorio de 3000 pb.
- **Configuración:** `config/ia.json` (carga estricta, valores por defecto si no existe) y `POS_LLM` (`gemini|falso`; otro valor no arranca).
- **Documentación:** entrada en `CHANGELOG.md` (sección «Sin publicar»), ADR `docs/decisiones/0009-ia-categorizacion-clave.md` (con fila en `docs/decisiones/README.md`). `CLAUDE.md` sin cambios: la decisión no toca el stack, las reglas ni las versiones fijadas, así que no hizo falta regenerar adaptadores.

## Qué quedó fuera
- **Pantalla «Sugerir categorías» y grilla de revisión:** llegan con el frontend (`T-PC1-08`).
- **Cambiar el interruptor de la IA desde Configuración:** `T-PC1-24` (hoy el flag `ia_module_enabled` está en `config/features.json`).
- **Alta por EAN, fotos, boletas, listas, textos de ofertas, `CUIT_RUBRO`, multimodal, sugerencias guardadas y reintentos:** fuera de alcance del plan.
- **Prueba con la clave real de Gemini:** no se hizo; el adaptador real solo se probó contra `httptest`.

## Evidencia resumida
*(Detalle en `docs/tareas/T-PC1-07/05-verificacion.md`)*
- `make test`: en verde; `go test -count=1 -v ./...` sin fallas ni saltos.
- `make lint`: en verde (`go vet`, staticcheck, build sin CGO, gofmt).
- `make test-e2e`: N/A (sin frontend hasta `T-PC1-08`; la tarea no toca la caja).
- `guardarrailes.py --base f292794…`: 0 errores; 1 aviso previo en `cmd/server/inicio.go` (log que muestra la carpeta de secretos).
- `trazabilidad.py --tarea T-PC1-07`: RF-62 cubierto (9 archivos).
- Revisión F4 (`04-revision.md`): ronda 1 con dos correcciones obligatorias (logger con filtro de secretos; tope de aplicar en 100 por el límite de 64 KiB) y ronda 2 aprobada por revisor-seguridad y revisor-datos.

## Desvíos del plan (para aprobación del Dueño)
| Desvío | Motivo | Riesgo |
| :--- | :--- | :--- |
| La CLI `llm-clave` pide la clave antes que el PIN, una sola vez | Una clave mal pegada no gasta un intento de PIN (igual que la API) | Bajo |
| Aplicar acepta de 1 a **100** ítems (el plan decía 200) | 200 ítems con nombres largos superan los 64 KiB de `LeerJSON` (peor caso medido: 63 011 bytes con 100) | Bajo |
| `marca: ""` en aplicar es inválida (ítem `invalido` «Falta la marca.»); `null` = no cambia | Una marca vacía no debe borrar la marca cargada | Bajo |
| Producto repetido en aplicar → 400 `datos_invalidos` (todo el pedido, nada se aplica) | Evita aplicar dos cambios sobre un mismo producto | Bajo |
| `limite` de sugerir: 1–100; 0 o 101 → 400 | Mismo tope que aplicar | Bajo |
| `ValidarSugerencias` sin el parámetro `actuales` | Lo actual ya viaja en cada `ProductoCatalogo` | Ninguno |
| `compras_ia/dominio` importa `catalogo/dominio` (nombres y largos) | Un solo criterio de nombre igual y de largos | Bajo |
| Riesgo aceptado (ADR 0009): `endpoint` solo exige `https://` | La configuración está en `/var/lib/pos/config/`, con permisos del Dueño | Medio, residual |

## Mensaje de commit propuesto
```text
T-PC1-07: categorización con IA (Gemini) y clave cifrada

Agrega el puerto LLM con adaptador real de Gemini (Interactions, clave
solo en la cabecera, sin reintentos ni redirecciones) y el falso.
La clave se guarda cifrada (AES-256-GCM con AAD por propósito) en la
tabla secreto (migración 0004); se carga con PIN y auditoría por API o
con pos-server llm-clave. Sugerir no escribe; aplicar confirma solo los
ítems enviados. Config en config/ia.json y ADR 0009.
```

## Archivos para el commit
- Incluir: `backend/` (todo lo de T-PC1-07, incluidas las pruebas), `config/ia.json`, `Makefile`, `CHANGELOG.md`, `docs/decisiones/0009-ia-categorizacion-clave.md`, `docs/decisiones/README.md`, `docs/tareas/T-PC1-07/`.
- **No** incluir: `testdata/starpos/VENTAS_*` (sin trackear, no son de esta tarea).

## Pasos [Persona]
- **Aprobar los desvíos** de la tabla de arriba (parada de cierre). Si alguno no se acepta, vuelve a F3.
- **Prueba manual opcional, fuera de `make test`:** con una clave real de Gemini (no la cargues en el repositorio ni en el chat), arrancar el servidor sin `POS_LLM=falso` (`make dev` lo fuerza, así que hay que correr `go run ./cmd/server` a mano) y pedir una sugerencia de 3 productos. Revisar que la respuesta tenga sentido y que nada se haya guardado. Preferir una clave paga (el nivel gratuito puede usar los datos enviados).

## Aprobación
- Dueño aprobó: 2026-12-01 · Commit: ver `git log`
