# 0013 — Atajos por modo, ayuda `H` y detección del lector

- Estado: aceptada (2026-12-03)
- Tarea: T-PC1-11
- Requisitos: RF-27, RF-31, RF-63, RF-67, RN-15, RNF-16, documento maestro sección 5 (teclas), 10.5 (`lector_umbral_ms`, `config/atajos.json`) y 11 (HU-01); `CP-25`, `CP-37`, `CP-38`

## Contexto
`T-PC1-10` dejó la caja con teclas fijas en el código. RN-15 pide que en Escaneo las letras sean comandos, que en Búsqueda y en los modales no lo sean, y que una lectura del lector (ráfaga a menos de `lector_umbral_ms`, terminada en `Enter`) vaya a un destino según el foco. La sección 5 pide que el mapa viva en `config/atajos.json`, que `H` muestre la ayuda, que las teclas de etapas posteriores aparezcan deshabilitadas y que `F5`, `Ctrl+R` y `F12` se bloqueen.

Hubo que decidir dónde vive el catálogo de acciones, cómo se valida el archivo, cómo distinguir el lector de un tecleo humano sin demorar ninguna tecla y qué pasa con una lectura que empieza con letra.

## Opciones
| Tema | Opción A (elegida) | Opción B (descartada) | Por qué |
| :--- | :--- | :--- | :--- |
| Catálogo de acciones | En Go (`backend/internal/shared/atajos/catalogo.go`), con `config/atajos.json` como mapa acción → tecla. Un vector compartido (`testdata/teclado/catalogo.json`) lo leen Go y Vitest | Catálogo solo en el frontend, o JSON libre sin catálogo | El backend es la fuente de la API, que reutiliza la fase Android (CLAUDE.md). El vector evita que Go y el frontend se desfasen |
| Archivo faltante o inválido | Faltante: usa las teclas por defecto y deja un aviso en el registro. Inválido: el programa **no arranca** y nombra la acción | Ignorar el error y seguir con lo que se pueda | Una tecla mal configurada no puede quedar muda en silencio en la caja |
| Detección del lector | Ráfaga por `event.timeStamp`: un carácter a menos de `lector_umbral_ms` del anterior suma a la ráfaga; un `Enter` a menos del umbral con al menos 4 caracteres es una lectura. El umbral es estricto: una diferencia de exactamente 50 ms no suma | Demorar todas las teclas para decidir | No demora ninguna tecla: el tecleo humano sigue en tiempo real |
| Letras dentro de una ráfaga | Una letra a menos del umbral del carácter anterior **no** ejecuta comando (aprobado en la Parada 1 del plan) | Ejecutar todos los comandos de letra | Un código como `1H23456` no puede disparar `H` |
| Lectura que empieza con letra | La primera letra se ejecuta como comando (límite conocido, abajo) | Demorar la primera letra o deshacer el comando | Demorar rompe "no demora teclas"; deshacer un comando (cerrar una búsqueda, una ayuda) es frágil |
| Cambio de modo a mitad de una ráfaga | La ráfaga **no** se corta. El destino lo fija el modo en que empezó, y el detector restaura los campos que la ráfaga tocó | Cortar la ráfaga al cambiar de modo | Cortarla mandaba el resto del código al ticket (hallazgo 1 de la revisión, ronda 1) |
| Mapa no cargado | Solo teclas fijas (dígitos, `Enter`, `Esc`) y modales; umbral de 50 ms | Bloquear la caja | Offline primero: las lecturas siguen andando aunque falle `GET /api/caja/teclado` |

## Decisión
1. **Catálogo fijo** en `shared/atajos`: 44 acciones, cada una con id, modo (`escaneo`, `busqueda`, `cobro`, `global`), descripción, etapa y tecla por defecto. Teclas fijas: dígitos, `*`, `,`, `.`, `Enter`, `Esc`. Eliminadas: `N`, `L`, `F9`, `F4`, `F12`, `I`. Reservada: `K`.
2. **`config/atajos.json`**: `{"version":1,"teclas":{acción: tecla}}`. Gramática: `A`–`Z`, `F1`–`F11`, `Alt+A`–`Alt+Z`, `Alt+1`–`Alt+9`, `Espacio`, `Supr`, `↑`, `↓`. Validación estricta: sin campos desconocidos ni faltantes, `version` 1, las acciones exactas del catálogo, sin duplicados por modo (`global` choca con todos los modos), en `busqueda` y `global` no vale una letra sola, y ninguna tecla puede ser fija, eliminada, reservada o bloqueada.
3. **`lector_umbral_ms`** entre 1 y 500 (`atajos.ValidarUmbral` antes de cargar el resto). Por defecto, 50 (RN-15).
4. **`GET /api/caja/teclado`**, detrás de `ProtegerOrigen` y `sesion.Exigir`, solo lectura. Responde `lector_umbral_ms`, `atajos`, `fijas`, `eliminadas`, `reservadas` y `bloqueadas`.
5. **Frontend** (`frontend/src/teclado/` y `lib/`): `mapa.ts` resuelve tecla → acción por modo; `modos.ts` fija el modo (modal > búsqueda > escaneo) y el destino de la lectura; `lector.ts` es el detector puro (tiempos inyectados); `lectorDom.ts` escucha en captura sobre `window`, guarda el campo al empezar la ráfaga, corta el `Enter` de la lectura y restaura el campo; `lib/colaSerial.ts` ordena las lecturas (tope 20) para no perderlas mientras un envío está en vuelo.
6. **Destino de la lectura** (RN-15):

   | Situación | Destino | Aviso y sonido |
   | :--- | :--- | :--- |
   | Escaneo o Búsqueda, con turno | Ticket | No |
   | Sin turno | Se ignora | «Abrí la caja con F antes de escanear.» |
   | Modal con campo de código («Crear producto ahora») | Campo Código (no confirma) | No |
   | Modal de cobro | Se ignora | «Terminá el cobro antes de escanear» |
   | Otro modal (pesable, fondo fijo, genérico, ayuda) | Se ignora | «Cerrá esta ventana antes de escanear.» |

7. **Ayuda `H`** generada desde el mapa. `ETAPA_ACTUAL = 'PC-1'`. `ACCIONES_IMPLEMENTADAS` marca lo que ya funciona. Lo no implementado de la etapa actual se muestra «Próximamente» y lo de otra etapa «Desde PC-x». Una tecla no implementada en Escaneo avisa «Todavía no está disponible.».
8. **`Bloqueadas()`** = `F12`, `Alt`, `Ctrl+R/W/Q/P/F/+/-/Tab/0…9/L/T/N/U`, `Ctrl+Shift+Supr` y `Shift+F10`. Es la misma lista que `frontend/src/teclado/teclasVerificar.ts`. **No incluye `F5`** (ver límites).
9. **Pruebas:** en Playwright, lector = 5 ms entre teclas + `Enter`; humano = 120 ms. En Vitest los tiempos se inyectan. Un test de Go y otro de Vitest comparan `config/atajos.json` con el vector.

## Límites conocidos
- **Lectura que empieza con letra.** La primera letra se ejecuta como comando y la lectura entera va al destino de ese comando. En Escaneo, un código que empieza con `A`, `M` o `B` abre la Búsqueda; la lectura entera llega al ticket, que la rechaza con «Ingresá un código válido.» (sin pedido al backend). Con `H`, la ayuda se abre y la lectura se ignora con sonido. Con `F` sin turno, queda abierto el fondo fijo. **Ningún código truncado entra al ticket**, pero tampoco se carga ese código. El riesgo viene de los códigos Code 128 con letras; se acepta.
- **`F5` no está en `Bloqueadas()`.** `F5` es el billete de $1.000 del cobro (RF-67) y ninguna tecla por defecto puede figurar como bloqueada. La recarga del navegador sigue bloqueada (`teclado/bloqueo.ts`), como pide la sección 5; solo no aparece en la lista de bloqueadas de la ayuda.
- **Multiplicador con lecturas encoladas** (para T-PC1-12). Una lectura sin `N*` puede tomar el multiplicador vigente al enviarse, durante unos milisegundos con el backend local. Lo correcto es encolar `{codigo, multiplicador}` y consumir el multiplicador solo si la cola aceptó la lectura.
- **Foco al tocar el ticket** (para T-PC1-12). Tocar zonas del ticket que no son filas (ítem destacado, total, encabezados) deja el foco fuera del campo. El lector sigue andando.
- **Mapa no cargado.** El detector usa 50 ms y los comandos de letra no están disponibles. Las lecturas, los modales y las teclas fijas siguen andando.
- **Precisión de `event.timeStamp`** en WebKitGTK (Tauri en Mint): no medida. Pendiente de la prueba manual con lector real.
- **Hallazgo 13 de la revisión** (para T-PC1-19, seguridad): cuando haya campos de contraseña o PIN en la caja, el detector debe excluir `type="password"`. Hoy no hay ninguno.

## Consecuencias
- Cambiar una tecla es editar `config/atajos.json` y reiniciar el programa. No hay edición desde la pantalla (queda fuera de la etapa PC-1).
  - **Nota (T-PC1-24, 2026-12-08):** esta línea queda reemplazada por ADR 0025. Desde la pantalla Configuración se editan las teclas, con validación de las mismas reglas de arranque y botón **Restaurar**; el cambio rige al reiniciar. El resto de este ADR sigue vigente.
  - **Nota (T-NUE-115, 2026-12-25):** al arrancar, una acción que falta en el archivo ya no es un error: se completa (ADR 0116).
  - **Nota (T-NUE-119, 2026-12-25):** los medios del cobro son cinco acciones más del catálogo (`medio_efectivo`, `medio_transferencia`, `medio_qr`, `medio_tarjeta`, `medio_fiado`; `Alt+1`…`Alt+5` de fábrica), que ahora tiene 49, y se cambian desde Configuración. Una letra sola no cambia el medio mientras se escribe la marca, el lote o el cupón. Un medio no acepta `↑` ni `↓` (ya recorren los medios) ni la tecla de `asignar_cliente`, que en el fiado sin cliente también anda dentro del cobro. Un `atajos.json` instalado antes no las trae: se completan al arrancar (ADR 0116).
- Sumar una acción nueva exige tocar cuatro lugares: el catálogo en Go, el vector `testdata/teclado/catalogo.json`, el mapa por defecto y `ACCIONES_IMPLEMENTADAS` cuando la acción ya funcione.
- Sin dependencias nuevas, sin migración, sin estados nuevos, sin outbox, sin cambios en el dinero ni en la auditoría.
- Cambios en `CLAUDE.md`: ninguno. La regla «el mapa vive en `config/atajos.json`» ya lo cubre.

## Cómo se revierte
Quitar `backend/internal/shared/atajos/` y la ruta `GET /api/caja/teclado` de `cmd/server/main.go`. En el frontend, volver a las teclas fijas de `caja.ts` (estado de T-PC1-10) y quitar `teclado/` y `lib/colaSerial.ts`. El archivo `config/atajos.json` puede borrarse: sin él, el programa usa las teclas por defecto. No hay migraciones que deshacer; los datos no cambian.
