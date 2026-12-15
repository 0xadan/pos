# 0059 — Gemini con function calling para el asistente: Interactions stateless, modelo y costo

- Estado: aceptada (2026-12-15, Dueño delegado; backend). **Nota:** el formato no se pudo comprobar contra un servidor real: se comprobó contra la documentación de la API (sección «Stateless function calling», consultada 2026-12-15) y con `httptest`. La primera consulta real del Dueño puede revelar diferencias; en ese caso se corrige el adaptador y se anota acá.
- Tarea: T-PC5-10
- Requisitos: RF-82, RN-24, RNF-04; CP-55, CP-57.

## Contexto
El asistente (ADR 0058) necesita que el modelo pida funciones del catálogo, reciba sus resultados y responda. El módulo de IA ya usa la API **Interactions** (`/v1beta/interactions`) con el modelo `gemini-3.5-flash-lite` y la clave en `x-goog-api-key` (ADR 0009, `config/ia.json`). El maestro no fija cómo se hace el function calling, ni si la conversación se guarda del lado de Google.

## Opciones
| Opción | A favor | En contra |
| :--- | :--- | :--- |
| A. Interactions con function calling stateless (`store:false`) | no suma endpoint; mismo cliente y clave; la historia la manda el backend y sale de la base local | cada turno reenvía los pasos del modelo (más bytes); hay que reenviar las firmas de pensamiento tal cual |
| B. Interactions con estado en el servidor (`previous_interaction_id`) | menos bytes por turno | Google guarda la conversación y eso choca con la retención que el Dueño espera (`store:false` en el resto del módulo) |
| C. `generateContent` con `functionDeclarations` | es el endpoint más documentado | es otro endpoint que el módulo no usa; más código y más superficie de errores |

## Decisión
1. **API Interactions, stateless, `store:false`.** Cada turno manda el historial completo (hasta 6 mensajes previos de la conversación, solo textos, más el pedido actual). Los pasos que devuelve el modelo (`function_call {id, name, arguments}`) se reenvían tal cual en el turno siguiente, incluidas las firmas de pensamiento. Cada resultado se manda como `function_result {name, call_id, result:[{type:"text", text}]}` con el `call_id` de la llamada.
2. **Declaraciones:** `tools:[{type:"function", name, description, parameters}]`, con las 11 funciones del catálogo (ADR 0058). El esquema sale del catálogo de ADR 0058.
3. **Modelo:** `gemini-3.5-flash-lite`, el mismo de `config/ia.json` (campo `modelo`). Cambiarlo no requiere código.
4. **Estado de la interacción:** se acepta la respuesta con pasos `function_call` aunque el `status` no sea `completed` (un turno con llamadas pendientes puede no decirlo). El adaptador lo fija con un ejemplo de la documentación. Una respuesta sin texto ni llamadas se toma como inválida (`RESPUESTA_INVALIDA`).
5. **Reglas del cliente** (las mismas de `gemini.go`): la clave solo viaja en `x-goog-api-key`, nunca en la URL ni en los logs; sin redirecciones ni reintentos automáticos; respuesta máxima de 1 MiB; errores sentinela (clave rechazada, sin conexión, respuesta inválida) que el servicio convierte en estados del mensaje. El nombre de una función que devuelve el modelo se trata como dato: se valida contra el catálogo y no se ejecuta si no está.
6. **Costo:** cada consulta cuesta tokens de entrada y de salida, sin cargo fijo. Un pedido puede hacer hasta 7 llamadas al modelo (6 pasos más la respuesta final), y el historial de hasta 6 mensajes suma tokens en cada turno. Con el nivel gratuito de la cuenta puede no haber cobro; con nivel pago el costo es marginal por consulta. El Dueño revisa el nivel de su cuenta de Google antes de usarlo mucho; el cupo diario (30 por defecto, ADR 0058) acota el gasto.

## Consecuencias
- Sin endpoint nuevo ni retención nueva: la conversación queda en la base local (`asistente_*`), no en Google.
- Más bytes por turno que con estado en el servidor; el tope de 1 MiB y el historial de 6 mensajes lo acotan.
- Si el formato real de Interactions difiere de la documentación, el error aparece en el primer uso real: se corrige el adaptador (`adaptadores/gemini/conversador.go`) y este ADR se reemplaza por otro, sin cambiar el contrato del servicio.
- Cambios en `CLAUDE.md`: Stack (asistente con Interactions y function calling) y Red (ver ADR 0058).

## Cómo se revierte
1. Apagar `asistente_enabled` (ADR 0058, cómo se revierte).
2. Si el function calling no sirve, pasar el adaptador a otra forma de llamada (opción C) sin tocar el dominio, porque el puerto `Conversador` no conoce el formato HTTP.
