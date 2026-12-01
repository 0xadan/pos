# Investigación — API de Gemini (2026-12-01, investigador-apis; sin llamadas reales)

- **Endpoint:** `POST https://generativelanguage.googleapis.com/v1beta/interactions` (recomendado; GA desde 06/2026). `generateContent` figura como legacy.
- **Cabeceras:** `x-goog-api-key` (nunca en la URL), `Content-Type: application/json`; los ejemplos suman `Api-Revision: 2026-05-20`.
- **Pedido:** `{model, store:false, system_instruction, input, generation_config:{thinking_level:"minimal", max_output_tokens}, response_format:{type:"text", mime_type:"application/json", schema}}`. No enviar `temperature`/`top_p`/`top_k`. `store` es true por defecto: mandar false.
- **Respuesta:** `{status, steps:[{type:"model_output", content:[{type:"text", text}]}], usage}`. Concatenar los `text` de los `model_output`, ignorar otros pasos. Aceptar solo `status:"completed"`; `incomplete` = truncado.
- **Esquema:** subconjunto de JSON Schema; `minLength`/`maxLength` se ignoran: validar todo (ids completos, sin repetidos ni inventados).
- **Errores:** `{"error":{"code":"texto","message":"..."}}`. 401 clave inválida; 400/402/403 no reintentar; 404 modelo; 429; 500/503/504. Clasificar por HTTP y aceptar `code` texto o número. No loguear cuerpos.
- **Modelo:** `gemini-3.5-flash-lite` (estable, sin baja anunciada; USD 0,30 / 2,50 por millón). Configurable. ~4.000 productos en 80 lotes ≈ USD 0,30–0,40.
- **Claves:** formato no documentado: no validar prefijo ni largo.
- **Datos:** en el nivel gratuito Google usa lo enviado para mejorar productos (con posible revisión humana); en el pago no.
- **No confirmado:** cuerpo exacto de 401/429 y de bloqueos en Interactions; límites de tasa de Flash-Lite.
- **Fuentes:** aistudio.google.com/docs (models, pricing, deprecations, interactions-overview, structured-output, api-errors, api-key, terms) y /api-reference/interactions-api.
