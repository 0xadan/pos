# Estado — T-DIS-16 Asistente configurable desde la pantalla

| Campo | Valor |
| :--- | :--- |
| Fase actual | F3 hecha, falta verificación final |
| Próximo paso | Suites completas (`make test`, `make lint`, `make test-e2e` con `e2e/configuracion-asistente.spec.ts`, sin correr) y revisión F4 (seguridad, caja, alcance) |
| Plan aprobado | sí (el Dueño la aprobó al sumarla al plan: «Asistente no puedo configurar»; sin parada de plan ni de diseño) |
| Etapa | DIS |
| Modo | frontend + pruebas de backend; riesgo alto (secretos) |
| Motor | claude |

## Hecho
- Configuración › Asistente e IA: casilla «Asistente de consultas» (`asistente_enabled`) con el mismo «Guardar · PIN» y aviso de reinicio que «Ayuda con IA»; nota cuando la IA está desmarcada (RF-82: necesita las dos llaves).
- Tarjeta «Clave de la IA», solo con el Dueño: «✓ Clave cargada» / «✕ Sin clave» / «! No se puede leer», y Cargar / Cambiar / Borrar con el PIN del Dueño. Campo password que se vacía al enviar; nada en stores ni `localStorage` (`ClaveIA.svelte`, `lib/iaApi.ts`).
- Backend sin cambios de código: usa `GET /api/ia/estado`, `PUT /api/ia/clave` y `POST /api/ia/clave/borrar` de T-PC1-07, que llaman a las mismas `GuardarClave`/`BorrarClave` que `pos-server llm-clave` (mismo cifrado, AAD `llm.clave_api`, `ValidarClave` y auditoría `CONFIGURACION_CAMBIADA` con `ajuste: ia_clave`, `origen: api`). La clave se lee de la base en cada uso: rige en caliente.
- Pruebas Go nuevas con el autorizador real (`clave_pantalla_test.go`): sin PIN, PIN mal, clave en la URL, carga, cambio, borrado, auditoría, sin sesión, y la clave fuera de respuestas, log y auditoría.
- «Lector y búsqueda» y «Cobro con Mercado Pago» quedan debajo del contenido de su sección (título arriba).
- ADR 0079.

## Diferencias deliberadas
- Sin endpoints nuevos: los de T-PC1-07 ya cumplen todo el contrato pedido.
- Sin «Probar clave»: sería una consulta nueva a Gemini fuera de las de CLAUDE.md (Red).
- Sin ventana modal para la clave: el campo va dentro de la tarjeta (como los campos de las demás secciones); el PIN sí va en la ventanita de siempre.

## Bitácora
| Fecha | Herramienta | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-18 | Claude Code | F3 | Pantalla, pruebas Go y Vitest, e2e nueva sin correr, ADR 0079; `make test-frontend` y `go test` de `compras_ia` en verde |
