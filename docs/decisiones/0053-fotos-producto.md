# 0053 — Fotos de productos y quitar fondo con IA

- Estado: aceptada (2026-12-15); backend en T-PC5-04, pantalla programada (T-PC5-04, 2026-12-17; ver `docs/tareas/historial/FRONTEND-PENDIENTE-2026-12.md`)
- Tarea: T-PC5-04
- Requisitos: RF-56, RF-63 (foto opcional en el botón de pesables)

## Contexto
RF-56 pide fotos de producto desde la PC (archivo o webcam) y quitar el fondo con IA. El modelo de datos 7.2 ya define `producto.foto_path`.

## Decisión
1. **Almacenamiento:** archivos en `<POS_DIR_DATOS>/fotos/` (carpeta 0700, archivos 0600, creada al guardar la primera), nombre `p<id>-<sha256[:16]>.<jpg|png>` elegido por el servidor; `foto_path` guarda el nombre (migración 0038, con CHECK del patrón). Escritura atómica: temporal, `fsync`, `rename`, `fsync` de la carpeta, antes del `UPDATE`.
2. **Límites y limpieza:** solo JPEG y PNG por firma (el `Content-Type` se ignora), 5 MiB, lado ≤ 4096 (`DecodeConfig` antes de `Decode`, un semáforo de decodificación). Se aplica la orientación EXIF y se **recodifica** (JPEG calidad 90 o PNG): salen EXIF y GPS. Sin redimensionar.
3. **No se borran archivos** (reemplazar, quitar o fallar la transacción dejan el anterior en disco): una restauración en la misma PC encuentra sus fotos y una re-subida idéntica nunca borra la vigente. La limpieza de huérfanos queda en `docs/ideas.md`. Comparar y fijar `foto_path` es atómico (CAS en la transacción).
4. **Fuera del backup:** ADR 0026 no cambia. Al restaurar en otra PC, `GET …/foto` da `sin_foto`. Limitación aceptada.
5. **Quitar fondo:** acción explícita, `compras_ia` orquesta y habla con el catálogo por un puente. Puerto `LLM.QuitarFondo` (Gemini Interactions, `store:false`, clave solo en `x-goog-api-key`, `modelo_imagen` opcional en `ia.json`, validado `^[a-z0-9.-]{1,64}$`). Sin reintentos; plazo 45 s sin heredar la cancelación del cliente; una llamada por producto a la vez (`quitando_fondo`); si la foto ya es PNG con transparencia no llama (`ya_sin_fondo`); la salida se valida (PNG, ≤ 4096, con alfa) y solo reemplaza si la foto vigente no cambió (`foto_cambio`).
6. **Permisos:** Dueño y Cajero, sin PIN ni auditoría (no es RN-21). Riesgo aceptado: un Cajero puede gastar IA (~USD 0,034 por imagen); el tope diario sería un requisito nuevo.
7. **Volver a la anterior** (T-NUE-119, 2026-12-25): `POST /api/productos/{id}/foto/volver` con `{"actual","anterior"}` (los `?v=` de cada foto) vuelve a fijar el archivo anterior, que sigue en disco (punto 3), sin recodificarlo y con su atribución. Solo el Dueño, como «Quitar fondo». Si la foto vigente ya no es `actual`, 409 `foto_cambio`; sin el archivo, 404 `sin_foto`.

## Consecuencias
- `CLAUDE.md` («Red» y Stack): Gemini recibe la foto solo al pedir «Quitar fondo» (`POS_LLM=falso` en desarrollo y pruebas).
- Sin dependencias nuevas (`image`, `image/jpeg`, `image/png`).
- Respuesta real del modelo de imagen no probada contra Gemini (solo `httptest`); la original se conserva ante cualquier falla.
