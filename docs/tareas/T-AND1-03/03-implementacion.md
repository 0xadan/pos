# Implementación — T-AND1-03

## Qué se hizo
- **Backend:** seis rutas abiertas al celular solo para el Dueño (`permisos.Celular`), registradas en la entrada de celulares
  (`cmd/server/main.go`). `GET /api/asistente/estado` suma `conversacion_id`. La foto tiene 75 s para subir. Lo que es solo
  del Dueño sale con `no-store`.
- **Celular:** `vistas/Asistente.svelte` y sus componentes, sobre el controlador de la PC (`src/lib/asistenteVista.ts`).
- **IA falsa:** entiende «hoy» como un solo día (`falso/conversador.go`), con la hora argentina (`llmclave.go`).

## Desvíos del plan
- No estaban en la lista: `main.go`, `llmclave.go`, `celular.css`, `iconos.ts`, `e2e/ayudas-asistente.ts` (sale de
  `asistente-borradores.spec.ts`), `servicio/asistente.go`, `adaptadores/http/asistente.go`, `apiCelular.ts`.
- **También cambia la PC:** al reabrir una conversación se ven los datos usados. La API los manda en la pregunta y la pantalla los
  buscaba en la respuesta; el fixture los tenía mal puestos y lo tapaba.
- CP-55 (sin internet) lo cubren las pruebas del backend y de la PC: es el mismo camino. La e2e del celular corta la conexión con el
  local.
- Miniatura de la foto: lleva el ícono de cámara, no la palabra «Foto» de la lámina.
- Las sugeridas siguen a la vista con la conversación empezada, como en la consulta de `04b`; las láminas no coinciden entre sí.
