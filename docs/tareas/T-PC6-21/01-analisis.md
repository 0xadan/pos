# Análisis — T-PC6-21 Modelos de etiqueta del Dueño

## Tarea (del plan)
> Subir, probar, elegir y eliminar modelos SVG de etiqueta, impresos como imagen (RF-15, propuesta 0051). Necesita ADR propio y migración nueva. Va antes de T-PC6-08. *Acepta:* CP-76.

Marcas: ninguna. Modo `frontend` (backend + pantalla en la misma tarea).

## En alcance
| ID | Qué pide (resumen) | Parte de esta tarea |
| :--- | :--- | :--- |
| RF-15 (v3.14) | Modelos SVG de 576 pt, B/N, marcas `{{nombre}}`, `{{precio}}`, `{{precio_kilo}}`, `{{precio_100g}}`, `{{antes}}`, `{{fecha}}` y recuadro `codigo_barras`; vista previa con producto real; prueba impresa; rechazo sin `{{nombre}}`/`{{precio}}`; pesables exigen las dos de kilo y 100 g; eliminar salvo la clásica; elegir modelo al imprimir | solo la parte «modelos» (PC-6); etiqueta clásica de PC-1 no cambia |
| 7.2 MODELO_ETIQUETA | id, nombre, svg (NULL = clásica), alto_px, para_pesables, predeterminado, activo, timestamps | total (migración 0059 en adelante; reservar con `reservar.py`) |
| ADR 0068 | Mismo camino que carteles: pantalla completa el SVG, 1 bit, `GS v 0`, cola propia | se reutiliza `hardware/dominio/imagen.go` (`ImpresoImagen`) |
| ADR 0021 / RF-15 PC-1 | Cola `cola_etiqueta` (PENDIENTE→IMPRESA/DESCARTADA), `Alt+E`, sin ventana corta, un corte por etiqueta | se extiende, no se reescribe |
| RN-21 | Acciones sensibles | ver hueco 4 |

### Escenarios de la etapa en curso
- No hay Gherkin `@PC-6` propio de modelos (verificado: solo CP-76). Verificación por CP.

### Casos de prueba del criterio *Acepta*
- CP-76: SVG válido se guarda e imprime con datos del producto (adaptador falso); sin `{{precio}}` y con enlace externo se rechazan con motivo; sin `{{precio_kilo}}`/`{{precio_100g}}` no se ofrece para pesables; la clásica no se elimina.

### Reglas de CLAUDE.md que aplican
- Dinero en centavos: los textos de precio los arma Go con `shared/dinero` (`{{precio_kilo}}`, `{{precio_100g}}`, `{{antes}}`); la pantalla no calcula plata.
- Seguridad: SVG con lista blanca (sin script, enlaces, imágenes ni fuentes externas), tope de tamaño; CSP del frontend no permite `<style>` en línea (ADR 0068).
- Offline primero; sin dependencias nuevas en Go (`image/png`, estándar); pruebas con impresora falsa y golden en `testdata/escpos/`.
- Tablas de registro de solo agregado: `cola_*` no se borra; ver hueco 5 para «eliminar» un modelo.
- Toda función por API (reutilizable por Android); ayuda `H`/`Alt+E` y CHANGELOG; ADR nuevo y CLAUDE.md si cambia el stack.
- Etiqueta clásica en texto = respaldo si un modelo falla.

## Backend vs. pantalla
**Backend:** migración `modelo_etiqueta` (fila clásica sembrada, svg NULL, no borrable); validador SVG (lista blanca de elementos/atributos, tope, ancho 576, marcas obligatorias; deriva `alto_px` y `para_pesables`); rutas solo Dueño: listar, subir, ver, predeterminar, eliminar (baja), datos de etiqueta para un producto (textos ya calculados), imprimir con `modelo_id`; cola de imágenes para etiqueta con modelo (reuso del patrón `cola_cartel`: PNG ≤1 MiB, ancho exacto 576, huella, 1 `Enviar` por copia, inmutabilidad); fallback a clásica; permisos en `shared/permisos/rutas.go`.
**Pantalla:** quién rasteriza = la pantalla (ADR 0068/propuesta): reemplaza marcas, dibuja `codigo_barras` (EAN-13), pasa a PNG 1 bit 576 px, aplana alfa a blanco, ajusta nombre largo (achica/2 renglones, nunca corta el precio). Subir archivo, vista previa con producto real, «Imprimir prueba», selector de modelo en `ModalEtiquetas`, eliminar, marcar predeterminado. Requiere diseño (disenador, estilo Almacén).

## Fuera de alcance
- Editor/armador de modelos dentro del sistema (descartado) → nadie.
- Etiquetas desde celular → T-AND1-02.
- Prueba de impresión real en papel → [Persona] del Dueño (no marcada en el plan; avisar).
- Carteles de ofertas → ya hechos (T-PC6-18, T-PC5-03).

## Dependencias
- Usa: T-PC1-20 (cola de etiquetas), T-PC6-18/T-PC5-03 (GS v 0, PNG, moldes, CodigoBarras, FontFace), T-PC6-?? etiqueta producto nuevo (0057).
- Prepara: T-PC6-08 (revisión final).

## Huecos y preguntas
| # | Pregunta | Opciones | Recomendación | ¿Bloquea? |
| :--- | :--- | :--- | :--- | :--- |
| 1 | ¿Cola: reusar `cola_etiqueta` o tabla nueva con imagen? Hoy guarda producto_id y reimprime desde datos | a) `cola_etiqueta` + columnas modelo_id/imagen_png/huella (migración) b) tabla `cola_etiqueta_imagen` | a) conservador; la fila sigue por producto, `Alt+E` no cambia; el PNG se genera al imprimir y no se guarda hasta encolar | no |
| 2 | Cómo imprime una etiqueta ya PENDIENTE de la cola (sin PNG): la pantalla debe rasterizar al imprimir | a) la pantalla rasteriza al imprimir y manda PNG (b) el backend guarda sólo el modelo y reintenta con la clásica | a) con respaldo clásico si falla | no |
| 3 | Fuentes en SVG (propias del Dueño) | a) solo Liberation incluida/ genéricas b) cualquiera | a) y avisar; texto fuera de lista cae a Liberation Sans | no |
| 4 | ¿Subir/eliminar modelo pide PIN/auditoría (RN-21)? ADR 0068 dijo no para carteles | a) sin PIN, solo Dueño b) PIN | a) sin PIN, consistente con carteles; registrar en el ADR | no |
| 5 | «Eliminar» con tabla de datos propia | a) baja lógica `activo=false` b) DELETE | a) baja lógica; la clásica `activo` fijo | no |
| 6 | Tope de SVG y de modelos | a) 256 KiB y 20 modelos activos b) otros | a) | no |
| 7 | Alto del modelo | a) deriva del `viewBox` (1..4000 px) b) fijo | a) | no |
| 8 | Texto de `{{fecha}}`, `{{antes}}` sin dato (producto sin precio anterior) | a) la marca queda vacía (renglón en blanco) b) se rechaza imprimir | a) | no |
| 9 | Predeterminado: ¿uno solo y puede ser la clásica? Pesable con modelo sin kilo/100 g | a) uno solo; pesable cae a clásica o al predeterminado de pesables b) error | a) con aviso | no |
| 10 | `Alt+E`/mixed: un lote puede mezclar modelos | a) un modelo por impresión (elige al imprimir) b) por fila | a) | no |

## Riesgos
- Rasterización del navegador (Tauri en Mint; luego celular) distinta: probar con golden de PNG y la [Persona] de papel.
- SVG malicioso/pesado (entidades, `<use>` externo, `style`, `foreignObject`): lista blanca estricta y rechazar todo lo desconocido.
- Pantalla es lo más grande de la tarea y exige diseño aprobado (`/pos:disenar`) antes de programar.
- Cola de etiquetas duplicada por reimpresión: idempotencia por huella como en carteles.
