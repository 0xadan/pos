# Estado — T-PC3-01 CUITs, certificados y WSAA

| Campo | Valor |
| :--- | :--- |
| Fase actual | cerrada (F7, Dueño delegado APROBADO; mergeada a main) |
| Próximo paso | ninguno; sigue T-PC3-02 (leer notas arriba) |
| Plan aprobado | sí (Dueño delegado, consulta 3) |
| Commit base | ea07a317161e9e707e4d5aeb75832a6b51977f63 |
| Etapa | PC-3 |
| Marcas | ninguna (T-PC2-08 cerrada salvo [Persona]; cuenta como hecha, no se necesita su resultado) |
| Revisores previstos | revisor-alcance, verificador, revisor-fiscal, revisor-seguridad, revisor-datos, revisor-pruebas (riesgo alto: cripto/migraciones) |

## Preguntas abiertas
- (ninguna)

## Decisiones tomadas en la tarea
- (Dueño delegado) Se adoptan las 12 recomendaciones de 01-analisis.md (modo autónomo). Riesgo: alto (cripto, migración).

## Notas para otras tareas
- `InvalidarTA(cuit)` no existe en el puerto `WSAA` (`dominio/puertos.go` tiene solo `LoginCms`). Es una necesidad futura de T-PC3-02: invalidar el TA guardado ante hora desfasada.
- Menores diferidos para T-PC3-02 (de la ronda 2 de `04-revision.md`, sin cambio en esta tarea):
  1. TA de respaldo en memoria sin comparar la huella tras reemplazar el certificado con ARCA caída.
  2. Un error de lectura SQL de `LeerTA` se toma como TA ilegible.
  3. `ErrCertificadoVencido` en `ObtenerTA` sale como 400 `datos_invalidos`; debería ser un 409 propio.
- Riesgo a confirmar en T-PC3-10 (homologación real): la firma CMS del TRA no incluye `signingTime` (solo `contentType` y `messageDigest`). Si WSAA la rechaza, se reabre ADR 0037.
- Tope con vigencia RF-09 → T-PC3-09.

## Bitácora
| Fecha | Herramienta / agente | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-11 | Claude Code (autónomo) | F0 | Rama tarea/T-PC3-01 creada desde main. Límite efectivo T-PC3-10 (AUTONOMO.md). |
| 2026-12-11 | Claude Code (autónomo) | F1-F2 | 01-analisis.md y 02-plan.md escritos; Parada 1 lanzada |
| 2026-12-11 | Claude Code (autónomo) | F2 | Dueño delegado: CAMBIOS (vuelta 1): TA atado al entorno, TestFirmaCMS sin skip en CI, tope RF-09 → T-PC3-09. Incorporados en 02-plan.md. Falta veredicto del abogado del diablo |
| 2026-12-11 | Claude Code (autónomo) | F2 | Abogado del diablo: CAMBIOS (8 puntos), incorporados al plan. Se reconsulta al Dueño delegado (vuelta 2) |
| 2026-12-11 | Claude Code (autónomo) | F2 | Dueño delegado: APROBADO en la 3.ª consulta (tras 2 CAMBIOS y el abogado del diablo). Riesgo alto |
| 2026-12-11 | Claude Code (autónomo) | F3 | Tanda 3 verde: DatosFiscalesCuit.svelte + Cuits/Configuracion; se corrigió el spec e2e (doble clic en el enlace Configuración). Falta F4 |
| 2026-12-11 | Claude Code (autónomo) | F4-F5 | Revisión en 2 rondas (0 bloqueantes, 0 importantes); verificación verde (make test, lint, test-e2e 179/179) |
| 2026-12-11 | Claude Code (autónomo) | F6 | ADR 0037, CLAUDE.md (Stack, Red, `POS_ARCA`), CHANGELOG, 03-implementacion.md (tanda 4), 06-cierre.md. Sin commit |
