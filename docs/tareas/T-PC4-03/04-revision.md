# Revisión — T-PC4-03 parte (b) pantalla (commits a8c6c1a5, 7305a047)

Revisores: alcance, caja, seguridad, comparación de diseño (disenador, fable; detalle en `04b-comparacion.md`). Ronda 1. Sin BLOQUEANTES.

| # | Sev. | Revisor | Hallazgo | Estado |
| :-- | :-- | :-- | :-- | :-- |
| b1 | IMPORTANTE | caja | `datos_invalidos` mostraba «Pegá el client_id y el client_secret de Google.» (jerga), en los dos caminos (bajo los campos y en el aviso) | corregido (ronda 1) |
| b2 | MENOR | seguridad | El secreto quedaba en el campo si `conectar` fallaba o se cancelaba el PIN; falta prueba de conectar con datos guardados | corregido (ronda 1) |
| b3 | CORREGIR | diseño | ID de cliente sin «…»; relleno de campos 16→14 px; campo inválido 401×54→399×52; «Cancelar» 110→108 px; «Reintentar» del aviso NoCarga a 4 px del borde | corregido (ronda 1) |
| b4 | MENOR | alcance | La e2e manda la frase en el pedido del Z (`frase_backup`, ADR 0063 punto 5) en vez de cargarla antes: anotar el desvío | corregido (ronda 1, en `03-implementacion.md`) |
| b5 | MENOR | caja | Si falla el sondeo local del código, el modal no avisa (sigue «Esperando…» hasta vencer) | aceptado: API local |
| b6 | PARA EL DUEÑO | diseño/alcance | Fila `SIN_FRASE` («✕ Sin backup» + «Turno N») y aviso de código vencido sin dibujo propio; «PIN incorrecto.» sin «✕» e ícono de borrar del teclado de PIN relleno (ModalPIN compartido, no de esta tarea); letra 1–3 % más ancha que el dibujo (Inter embebida vs. «Adwaita Sans» del dibujo); en `BackupDatosRechazados` el secreto queda vacío tras el rechazo (por b2) y el dibujo muestra los puntos | listado para el Dueño |

# Revisión — T-PC4-03 parte (a) (commit 453ca2e)

Revisores: alcance, seguridad, datos, pruebas (mutación: 21 mutaciones, 19 muertas, 2 sobrevivieron). Ronda 1. Sin BLOQUEANTES.

| # | Sev. | Revisor | Hallazgo | Estado |
| :-- | :-- | :-- | :-- | :-- |
| 1 | IMPORTANTE | datos | `completar` limpia IDs de filas SUBIENDO mientras se sube: la fila queda trabada (CHECK de `SUBIDO`) | corregido (ronda 1) |
| 2 | IMPORTANTE | datos | UPDATE de cierre sin verificar filas afectadas (`MarcarSubido`, `ProgramarReintento`, `MarcarError`, `SoltarSinGastar`, `GuardarDriveFileID`) | corregido (ronda 1) |
| 3 | IMPORTANTE | datos | Falla de base en `resolver` deja SUBIENDO sin recuperación en proceso | corregido (ronda 1) |
| 4 | IMPORTANTE | pruebas | Sin guarda `Recibido <= desde` no hay prueba: bucle infinito si Drive no avanza | corregido (ronda 1) |
| 5 | IMPORTANTE | seguridad | Secretos como `string` plano en `ClienteOAuth`, `TokensDrive`, `AccesoDrive`, `enCurso` | corregido (ronda 1) |
| 6 | IMPORTANTE | seguridad | PIN validado al iniciar `Conectar`, usado hasta ~30 min después | a documentar en ADR 0051 (parte b) |
| 7 | MENOR | datos/alcance | Limpiar `s.sesiones` y token al cambiar de `client_id`; trigger `drive_file_id` solo vuelve a NULL en PENDIENTE/ERROR | corregido (ronda 1) |
| 8 | MENOR | datos | `errInterno` antes que `context.Canceled`; falta prueba de REPLACE en `backup_subida` | corregido (ronda 1) |
| 9 | MENOR | seguridad | Validar `verification_url` (https, host google); loguear `motivo(err)` en `rutas.go` default | corregido (ronda 1) |
| 10 | MENOR | alcance | Compactar `03-implementacion.md`; actualizar `ESTADO.md`; nota para T-PC4-04 («sin Drive» vs «pendiente»); `docs/ideas.md` retención | corregido (ronda 1) |
| — | MENOR | varios | `time.Now()` en `Retry-After` fecha; carpeta tras reconectar bloquea con subida larga; backup CREADO con Drive desconectada no se reencola al reconectar (decisión a documentar en ADR 0051) | diferido |
