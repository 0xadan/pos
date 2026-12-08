# Plan: Antigravity CLI (`agy`) como respaldo de la IA

- Estado: **fase 0 aprobada por el Dueño y ejecutada el 2026-12-03; resultado en la sección 13.** Las fases 1 a 4 siguen sin aprobar. No cambia código, configuración ni el plan de implementación.
- Fecha: 2026-12-03.
- Tipo: plan de trabajo. No es una propuesta de cambio al documento maestro, por eso no lleva número ni figura en el índice de `README.md`.
- Relacionado: RF-62 (categorización), RF-41 y RF-72 (boletas), RF-56 (fotos), RNF-04, RNF-06, RNF-07, RNF-08, S7, `docs/decisiones/0009-ia-categorizacion-clave.md`.

## 1. Objetivo

Poder usar la IA del POS con la suscripción Google AI Pro, a través de `agy`, si la API de Gemini deja de convenir. La API sigue siendo el camino principal.

## 2. Situación actual

- La categorización (T-PC1-07) usa la API de Gemini con clave, modelo `gemini-3.5-flash-lite` (`config/ia.json`).
- La IA está detrás del puerto `LLM` (`backend/internal/compras_ia/dominio/llm.go`), con dos adaptadores: `gemini` y `falso`.
- El adaptador se elige con `POS_LLM` (`gemini` por defecto; `make dev` usa `falso`).
- El adaptador `gemini` todavía no se probó contra el servicio real.
- La suscripción Pro incluye USD 10 por mes de créditos para la API. Cada entrega vence a los 12 meses. Para usarlos hace falta saldo prepago mayor que cero.

## 3. Cuándo sirve este respaldo

| Situación | ¿Sirve `agy`? | Alternativa sin programar |
| :--- | :--- | :--- |
| Google termina o recorta los créditos y se mantiene Pro | Sí | Nivel gratuito de la API |
| Se cancela Pro | No con el cupo Pro (queda solo el plan gratuito de Antigravity) | Nivel gratuito de la API o API paga |
| Saldo prepago en cero (la API responde HTTP 402) | Sí, mientras tanto | Cargar saldo |
| Sin internet | No | Ninguna; la caja funciona igual (S7) |

El nivel gratuito de `gemini-3.5-flash-lite` tiene límites de uso y Google usa el contenido para mejorar sus productos.

## 4. Condiciones de uso

Según la [FAQ](https://antigravity.google/docs/faq/) y los [términos](https://antigravity.google/terms) de Antigravity, leídos el 2026-12-03 (interpretación propia, no es asesoramiento legal):

- **Permitido:** ejecutar el CLI sin modificar en modo sin interfaz (`agy -p`), incluso llamado desde otro programa.
- **Prohibido:** usar el token o las credenciales fuera del programa oficial; modificarlo o saltear sus controles; usarlo como simple intermediario del modelo para otro sistema; compartir o revender la suscripción entre usuarios.
- **Datos:** Google registra las interacciones, puede usarlas para mejorar sus productos y puede revisarlas personal suyo. Hay una opción para cambiarlo en la configuración.

**Punto a confirmar:** que una llamada puntual desde el backend para tareas del Dueño no se considere "intermediario del modelo". Los términos cambiaron hace poco, así que hay que releerlos antes de la fase 1.

## 5. Alcance

**Incluye:** categorización (RF-62) con `agy`, elección manual del proveedor, errores claros e instalación en la PC del local.

**No incluye:** salto automático entre proveedores, uso de la IA en el cobro (S7), pantalla nueva para elegir proveedor, ni boletas, listas, textos o fotos (ver sección 9).

## 6. Fases

### Fase 0 — Prueba de viabilidad (fuera del proyecto)

En una carpeta temporal, sin tocar el repositorio ni la base. Antes de empezar, desactivar el uso de datos en la configuración de Antigravity.

1. Preparar 50 productos de prueba y los rubros posibles.
2. Pedir la categorización con `agy -p`, con salida estructurada (`--json-schema`, `--output-format`) y un modelo Gemini de `agy models`.
3. Repetir al menos 5 veces.
4. Comparar con la API sobre los mismos productos.
5. Anotar `agy usage` antes y después.

| Pregunta | Criterio para seguir |
| :--- | :--- |
| ¿Devuelve el formato pedido? | 5 de 5 respuestas válidas contra el esquema |
| ¿Cuánto tarda? | Menos de 60 s por lote (`timeout_segundos` actual) |
| ¿Cuánto cupo gasta? | Categorizar unos 4.000 productos entra en el límite semanal sin dejarlo en cero |
| ¿Se puede impedir que use herramientas? | Funciona sin `--dangerously-skip-permissions` y sin leer ni escribir archivos ni ejecutar comandos |
| ¿Acierta? | El Dueño considera la calidad comparable a la de la API |
| ¿Cómo falla? | Se distinguen sesión vencida, cupo agotado y falta de internet |

**Si no se cumple alguno de los criterios, el plan se detiene** y queda la API (paga o gratuita).

### Fase 1 — Decisión

- ADR nueva en `docs/decisiones/` que agregue `agy` como segundo proveedor y reemplace en parte la 0009, con los resultados de la fase 0, los riesgos y la versión de `agy` probada.
- Revisar si el documento maestro necesita cambios. Si los necesita, hacer una propuesta numerada y esperar la aprobación.
- Agregar la tarea a `docs/PLAN_IMPLEMENTACION.md`.
- Anotar en `CLAUDE.md` la dependencia externa y su versión.

**Salida:** aprobación del Dueño.

### Fase 2 — Adaptador (pruebas primero)

- Nuevo `backend/internal/compras_ia/adaptadores/antigravity/`, que cumple el puerto `LLM`.
- `POS_LLM=antigravity` en `backend/internal/shared/config/config.go` y en `armarIA` (`backend/cmd/server/llmclave.go`).
- Configuración propia (ruta del programa, modelo, plazo). La carga de `config/ia.json` es estricta: hay que ampliar el cargador y sus pruebas.
- Errores del puerto: `ErrLLMClaveRechazada` (o uno nuevo para sesión vencida), `ErrLLMNoDisponible` y `ErrLLMRespuestaInvalida`.
- La respuesta pasa por la misma validación que hoy. Nada se guarda sin confirmación.
- Pruebas con un ejecutable simulado: respuesta correcta, JSON inválido, plazo vencido, programa ausente, sesión vencida y cupo agotado. `make test` nunca llama al `agy` real.

**Salida:** `make test` y `make lint` en verde.

### Fase 3 — Estado y mensajes

- El servicio hoy exige una clave de API antes de llamar al LLM (`ErrSinClave`). Con `agy` no hay clave: el estado tiene que reflejar si el programa está instalado y con sesión.
- Definir qué hacen `llm-clave` y las rutas de la clave cuando el proveedor es `agy`.
- Mensajes en español rioplatense, cortos. Por ejemplo: «La IA no tiene la sesión iniciada.» o «Se agotó el cupo de la IA. Probá más tarde.»
- Los logs no guardan la salida del programa, credenciales ni datos enviados.

**Salida:** cada falla se informa y la caja sigue funcionando.

### Fase 4 — PC del local ([Persona])

1. Instalar `agy` en Linux Mint.
2. Iniciar sesión con el usuario del sistema que corre el POS. Confirmar que la sesión funciona para un servicio sin pantalla.
3. Desactivar el uso de datos.
4. Probar un lote real y medir tiempo y memoria (PC de 8 GB y disco rígido).
5. Definir cómo se controlan las actualizaciones del programa.
6. Cambiar `POS_LLM`, reiniciar y verificar que se puede volver a `gemini`.

**Salida:** categoriza desde la PC del local y el regreso a la API está probado.

## 7. Reglas de seguridad del adaptador

`agy` es un agente que puede leer archivos y ejecutar comandos. Los datos que recibe (nombres de productos, boletas) pueden traer instrucciones escondidas.

- Nunca `--dangerously-skip-permissions`.
- Ejecutarlo en una carpeta temporal vacía, sin agregar carpetas con `--add-dir`.
- Sin acceso a la base, a la clave de datos ni a los backups. La carpeta temporal sola no lo garantiza: evaluar `--sandbox` y permisos del sistema operativo.
- Sin servidores MCP ni extensiones para ese usuario.
- Ejecutar el programa con argumentos separados, sin pasar por una shell.
- Entorno mínimo, plazo máximo, tope de tamaño de salida y cierre de los procesos hijos al vencer.
- Una sola llamada a la vez.

## 8. Riesgos

| Riesgo | Consecuencia | Mitigación |
| :--- | :--- | :--- |
| Cambian los términos | El uso deja de estar permitido | Releerlos antes de cada fase; mantener la API |
| El programa se actualiza y cambia su salida | La IA deja de responder | Validación estricta y versión probada anotada |
| Vence la sesión | Hay que volver a iniciar sesión en la PC | Mensaje claro y guía [Persona] |
| Cupo compartido con el uso personal (límite semanal y cada 5 horas) | Falla en medio de un lote | Lotes chicos e informar cuando se agota |
| Instrucciones escondidas en los datos | Acciones no deseadas en la PC | Sección 7 |
| Datos del comercio en una cuenta personal | Google puede usarlos o revisarlos | Desactivar el uso de datos; no enviar datos de clientes |

## 9. Boletas y otras funciones (PC-5 y PC-6)

Las boletas y listas son fotos o PDF, y quitar el fondo de una foto devuelve una imagen. El puerto actual solo categoriza texto. Cada función se evalúa por separado, con su propia prueba de viabilidad, junto con T-PC5-09 (boletas), T-PC5-04 (fotos) y la tarea de listas de corredores.

## 10. Volver atrás

Poner `POS_LLM=gemini` y reiniciar. La clave de la API guardada no se borra al usar `agy`.

## 11. Orden recomendado

1. Seguir con las tareas de PC-1 usando la API.
2. Hacer la fase 0 pronto: es corta y dice si el respaldo existe.
3. Hacer las fases 1 a 4 solo si hacen falta, como tarea aparte.

## 12. Decisiones pendientes del Dueño

- [x] Aprobar la fase 0 (2026-12-03).
- [ ] Aceptar las condiciones de privacidad y de uso de las secciones 4 y 8.
- [x] Decidir en qué momento se encaran las fases 1 a 4: **por ahora no** (2026-12-03). La API sigue como camino principal.

## 13. Resultado de la fase 0 (2026-12-03)

Entorno: `agy` 1.5.23 en la PC de desarrollo (no la del local), modelo `gemini-4-hydrogen-medium`. 50 productos del catálogo exportado de StarPOS (solo nombre, marca y categoría), los 4 rubros iniciales, con la misma instrucción y el mismo esquema que el adaptador `gemini`, más la frase «No uses herramientas».

| Criterio | Resultado | Estado |
| :--- | :--- | :--- |
| Formato | 5 de 5 respuestas válidas (50 filas, ids y topes correctos). Otras 2 con las restricciones puestas devolvieron las 50 filas | Cumple |
| Tiempo | 27 a 39 s por lote, medido en la PC de desarrollo | Cumple |
| Cupo | Unos 26.000 a 30.000 tokens por lote. En toda la prueba el límite semanal bajó de 64 % a 63 % y el de 5 horas de 34 % a 31 %, con otra sesión de `agy` abierta | Cumple, estimación gruesa |
| Sin herramientas | Solo con las restricciones de abajo | Cumple con condiciones |
| Calidad | Mismo rubro en las 5 corridas: 48 de 50. Misma categoría: 20 de 50. No se comparó con la API | Falta la revisión del Dueño y la comparación |
| Fallas | Se distinguen modelo inválido y plazo vencido (código de salida 3). Sin red, los mensajes son confusos («plan model not specified» o modelo no reconocido). Sesión vencida y cupo agotado no se probaron | Cumple en parte |

### Herramientas: hallazgo principal

Con `--sandbox` y sin `--dangerously-skip-permissions`, `agy -p` **escribió un archivo, leyó otro fuera de su carpeta y ejecutó un comando**.

Lo que lo bloqueó en las pruebas:

1. `--settings` con `"toolPermission":"strict"` y `permissions.deny` para `read_file(*)`, `write_file(*)`, `command(*)`, `read_url(*)`, `execute_url(*)`, `download_url(*)` y `mcp(*)`. Bloqueó escritura, lectura y comando. **No bloqueó la búsqueda web.**
2. Un hook `PreToolUse` en `.agents/hooks.json` de la carpeta de trabajo que deniega todo salvo `finish` (necesaria para la salida estructurada). Bloqueó la búsqueda web y el lote siguió respondiendo.

El adaptador necesitaría las dos cosas, con una prueba que verifique el bloqueo en cada versión de `agy`. No se probaron una por una las 60 herramientas que el programa declara, ni qué pasa si el hook falla.

### Conclusión

Es **viable para categorizar**, con las dos restricciones. No está probado en la PC del local ni con boletas. Antes de la fase 1 faltan la revisión de calidad del Dueño y decidir cómo detectar sin red, sesión vencida y cupo agotado.
