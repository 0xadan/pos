# 0009 — IA de categorización: clave de Gemini en tabla `secreto`, carga y uso

- Estado: aceptada (2026-12-01)
- Tarea: T-PC1-07
- Requisitos: RF-62, HU-05 (`@PC-1` "Categorización asistida"), RNF-04, RNF-06, RNF-07, RNF-08, RNF-10, RN-21, S7

## Contexto
RF-62 pide sugerir rubro, categoría y marca de los productos con un LLM, con revisión antes de guardar. El documento maestro dice solo "LLM multimodal" y no dice dónde se guarda la clave del proveedor ni cómo se carga (7.2 no tiene entidad para eso). Hacen falta cuatro definiciones:
1. Proveedor y modelo (el documento no lo fija).
2. Dónde guardar la clave cifrada (RNF-04: AES-256-GCM con la clave de datos).
3. Cómo se carga y si pide PIN (RN-21).
4. Si la IA puede crear rubros o solo categorías.

El Dueño decidió el proveedor (Google Gemini), la tabla nueva, la carga por API y por CLI con PIN y auditoría, y que los rubros sean solo los existentes (las categorías nuevas se crean al confirmar). Este ADR registra cómo se implementó eso.

## Opciones
| Opción | A favor | En contra |
| :--- | :--- | :--- |
| A. Tabla `secreto` (migración `0004`, `STRICT`) con propósito `llm.clave_api` | Viaja en el backup junto con la base; se cifra y se descifra con el `cifrado.Cifrador` de siempre; el propósito queda atado al texto cifrado por AAD | Una tabla más; es la primera tabla de configuración cifrada |
| B. Archivo cifrado en `secretos/` | No toca el esquema | Hay que versionar el archivo aparte del backup; otro formato de lectura y escritura; no sigue el patrón de la base |
| C. Carga solo por API | Una sola vía | Sin forma de cargarla sin pantalla (llega en T-PC1-08) |
| D. Carga por API y por `pos-server llm-clave` (A + C) | Se puede cargar antes de tener pantalla; la CLI no deja la clave en el historial del shell ni en la pantalla | Dos caminos a mantener (comparten servicio, así que la lógica es una sola) |

## Decisión
1. **Proveedor:** Google Gemini, Interactions API (`POST …/v1beta/interactions`), modelo `gemini-3.5-flash-lite`. Está en `config/ia.json` (carga estricta; si no hay archivo, toma los valores por defecto).
2. **Tabla `secreto` (`backend/migrations/0004_secreto.sql`, `STRICT`):** `proposito` (clave primaria, 1–128 caracteres ASCII imprimibles), `valor_cifrado` (`v1:…`), `created_at` y `updated_at` con el formato de fecha del resto del esquema.
   - **Sin `deleted_at`:** es configuración, no registro. Se reemplaza con `UPDATE` y se borra con `DELETE`. Las tablas de registro (ventas, pagos, comprobantes, movimientos, historial, outbox, auditoría) siguen siendo de solo agregado; `secreto` no está entre ellas.
   - **AAD:** el texto cifrado se sella con el propósito como datos asociados (`pos-secreto/v1` + propósito). Una fila copiada a otro propósito no se descifra (`ErrSecretoDanado`).
3. **Carga y borrado:** `PUT /api/ia/clave` y `POST /api/ia/clave/borrar`, y `pos-server llm-clave [borrar]` (en desarrollo, `make dev-ia-clave`). Se valida la clave (1–256, ASCII imprimible, sin espacios; no se revisa el prefijo porque Google no lo documenta), se pide el PIN del Dueño y recién después se guarda en una transacción junto con la auditoría (`CONFIGURACION_CAMBIADA`, detalle `{"ajuste":"ia_clave","operacion":"cargada|reemplazada|borrada","origen":"api|terminal"}`). La clave nunca vuelve a mostrarse: el estado solo dice `configurada`, `falta` o `danada`. En la CLI, la clave se pide antes que el PIN, una sola vez y sin eco.
4. **Sugerir:** `POST /api/ia/categorizacion/sugerir` no escribe nada (ni estado, ni sugerencias guardadas). Lo que confirma el Dueño pasa por `POST /api/catalogo/categorizacion/aplicar`, que va en una transacción y solo cambia los ítems que llegan. Tope de lote: 1–100 en sugerir (`Config.Lote` por defecto 50) y 1–100 en aplicar. El tope de aplicar baja de 200 (plan) a 100 porque 200 ítems con nombres largos superan el límite de 64 KiB de `LeerJSON`.
5. **Validación de la salida del modelo:** id fuera del lote se descarta; id repetido descarta todas sus filas; rubro inexistente, categoría vacía o mayor de 100, marca mayor de 60 → inválida; confianza recortada a 0–100 % (`confianza_pb` = % × 100).
6. **Categorías nuevas:** un rubro existente, categoría por nombre igual (sin importar mayúsculas) o nueva. Las nuevas se crean una sola vez por confirmación, con margen provisorio de 3000 pb. Una categoría nueva que ningún ítem aceptado usa no se crea.
7. **Llamadas a Gemini:** la clave va solo en la cabecera `x-goog-api-key`, nunca en la URL. `store: false`; sin temperatura ni `top_p`; esquema JSON; `Api-Revision` fijada; sin redirecciones; sin reintentos; respuesta leída hasta 1 MiB; timeout del `http.Client` y del contexto (`timeout_segundos`, por defecto 60).
8. **Logs:** el cliente recibe el logger con filtro de secretos (`registro.Nuevo`). Se registra solo el estado HTTP (Warn) o `plazo_vencido`. Nunca cuerpos, cabeceras ni el texto de error de red.
9. **Parámetros de `config/ia.json`:** `modelo`, `endpoint` (`https://…`), `api_revision`, `lote` (1–100), `timeout_segundos` (5–300), `max_output_tokens` (256–65536).
10. **Adaptadores:** `gemini` (real), `falso` (por defecto `POS_LLM=falso` en `make dev`; `POS_LLM` desconocido impide arrancar). Las pruebas nunca llegan al endpoint real: usan `httptest` y el falso.
11. **Interruptor:** `ia_module_enabled` de `config/features.json` (ya en `true`). Cambiarlo desde la pantalla es de T-PC1-24.
12. **Sin dependencias nuevas** en `go.mod`.

## Consecuencias
- Hay una tabla de configuración cifrada más (`secreto`); el backup la incluye porque va en la misma base.
- Nada de la caja depende de este módulo (S7 se verifica con una prueba de importaciones).
- La clave no se puede leer después de cargarla. Si se pierde, se carga de nuevo.
- Riesgos aceptados:
  - `endpoint` solo exige `https://`. Quien pueda editar `config/ia.json` puede apuntar la clave a otro host https. Es un riesgo residual: la configuración está en `/var/lib/pos/config/`, con permisos del Dueño.
  - El nivel gratuito de Gemini puede usar los datos enviados (nombre, marca y categoría del producto) para mejorar sus productos. Se recomienda una clave paga.
  - Los cuerpos de error de Interactions no están confirmados en la documentación; se clasifican por código HTTP (401/403, o 400 con `API_KEY_INVALID`, son clave rechazada).
  - El adaptador real no se probó contra el servicio verdadero (solo `httptest`).
  - Sin reintentos: cada sugerencia es un pedido y tiene costo (por ejemplo, unos USD 0,30–0,40 para 4.000 productos según la investigación).
- Cambios en `CLAUDE.md`: ninguno (no cambia el stack ni las reglas del proyecto, y no hace falta regenerar adaptadores).

## Cómo se revierte
- Quitar el módulo: dejar `POS_LLM=falso` (no llama a Gemini) o borrar la clave con `llm-clave borrar`. La tabla `secreto` puede quedar vacía sin afectar la caja.
- Cambiar de proveedor: nuevo ADR con su adaptador; el puerto `LLM` no cambia.
- Esquema: la migración `0004` no se edita. Si hiciera falta retirarla, se hace con una `0005_*.sql` o restaurando un backup previo (RF-74).
- Los topes (lote 100, aplicar 100) se cambian con otro ADR; el de aplicar depende del tope de 64 KiB del cuerpo.
