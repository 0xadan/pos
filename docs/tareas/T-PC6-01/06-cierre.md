# Cierre — T-PC6-01 IA de listas de corredores

Modo backend (§12.2): backend y API cerrados; la pantalla queda en `docs/tareas/FRONTEND-PENDIENTE.md`. Estado: `cerrada salvo [Frontend]`. Riesgo alto (revisión en dos rondas, F4).

## Qué se hizo
- Migración `0049_listas_proveedores` (provisoria): `lectura_lista`, `lectura_lista_resultado`, `lista_proveedor_carga` y `lista_proveedor_item`, STRICT y solo agregado (triggers `sin_update`, `sin_delete`, `sin_reemplazo`).
- Dominio de `catalogo`: cotizaciones por `vigencia_desde`, costo unitario y diferencia porcentual en `shared/dinero` (rechazo de costo unitario menor a un centavo).
- Lectura con IA en `compras_ia`: PDF como `document`, JPG y PNG como `image` (Gemini `store:false`, sin reintento, ≤ 10 MiB, tope `lista_lecturas_por_dia`), validación hostil (esquema de strings, máximo 500 líneas, sin `cantidad`), cruce con el catálogo y motivos de dudosa.
- Confirmación idempotente (`clave_solicitud` + hash; 409 `clave_repetida`), proveedor tomado de la lectura, `vigencia_desde` no futura, cero escrituras en costos, precios, historial, etiquetas o auditoría (RN-17).
- Comparación por producto (`GET /api/compras/listas/comparar`) sin IA ni internet, con `hay_mas` y planes de consulta sin escaneo de cotizaciones.
- Archivos en `listas/pendientes/` (0600/0700), movidos al confirmar, purga de 24 h, fuera del backup.
- 3 rutas solo Dueño en `permisos.Vedadas` (Cajero → 403 `sin_permiso`), sin PIN.
- Sin dependencias nuevas en `go.mod`.
- Config: `lista_confianza_minima` (80) y `lista_lecturas_por_dia` (30) en `config/ia.json`.
- Documentación (F6): entrada de CHANGELOG, ADR 0067, propuesta 0042 (pendiente del Dueño), `CLAUDE.md` (Stack y Red), `FRONTEND-PENDIENTE.md` (sección Listas de corredores), `docs/ideas.md` (anulación de cargas y antigüedad máxima), índices de ADR y propuestas.

## Qué quedó fuera
- Pantalla «Listas de corredores» y sus Playwright (CP-17, CP-54 con `POS_LLM=falso`). Ver `FRONTEND-PENDIENTE.md`.
- Historial de cargas (`GET /api/compras/listas`): quitado en la Parada 1.
- Anulación de cargas y antigüedad máxima en la comparación: `docs/ideas.md`.
- Lista de reposición (T-PC6-02, ya cerrada), agenda, stock, vencimientos, borradores IA: otras tareas de PC-6.

## Verificación
- `make test` y `make lint` en verde (F3); las pruebas nuevas pasan con `-race -count=3` (F4).
- Revisión (F4) en dos rondas: sin bloqueantes ni importantes abiertos. El MENOR de rendimiento (filtro sin `producto`) se mide en la validación final (T-PC6-08).
- Sin pruebas `[Persona]` en esta tarea.

## Entrada de CHANGELOG
Ver `CHANGELOG.md` → T-PC6-01.

## Pasos [Persona]
- Aprobar o pedir cambios en la propuesta `docs/propuestas/0042-listas-corredores.md` (CU-03 sin `cantidad` en listas, paso 5 que no corre para listas, tablas en 7.2 y tope en RN-24). Hasta entonces el maestro queda detrás del código en esos puntos.
- Cuando el Dueño diga, el diseño de la pantalla (`modo: diseno`) y después `modo: frontend` según `FRONTEND-PENDIENTE.md`.

## Mensaje de commit propuesto
```text
T-PC6-01: IA de listas de corredores

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
```

## Pantalla (2026-12-18)
Mensaje de commit: `T-PC6-01: pantalla «Listas de corredores» (cierre)`. Compras › Proveedores › «Listas de corredores»: comparación de costos por proveedor (anda sin internet ni IA), subir y leer una lista, revisar con las dudosas sin tildar y guardar como cotización (no cambia costos ni precios). Diferencias menores con el dibujo anotadas en `03-implementacion.md`.
