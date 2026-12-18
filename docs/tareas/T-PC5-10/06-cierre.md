# Cierre — T-PC5-10

## Qué se hizo
- Documentación de la tanda 7: ADR 0058 (ubicación, puertos, límites, catálogo de 11 funciones, tablas, costos, cupo, respuesta síncrona y contrato de la API) y ADR 0059 (Gemini con function calling en Interactions stateless). Ambos en el índice de `docs/decisiones/README.md`.
- `CLAUDE.md`: línea del asistente en Stack (backend) y en Red (Gemini recibe la consulta y los resultados de lista blanca solo cuando el Dueño pregunta). Regenerado con `scripts/agentes/generar.py`.
- Skill `hexagonal-puertos`: fila del puerto `Conversador` (ADR 0058/0059).
- `CHANGELOG.md`: entrada para el Dueño en «Sin publicar», con el aviso de que viene apagado y de que los costos salen a Google.
- `docs/tareas/FRONTEND-PENDIENTE.md`: entrada de la pantalla «Asistente» (rutas, teclas, pruebas en pantalla `@PC-5` HU-23 y CP-55, notas de diseño).
- Este cierre. El plan no se tildó (lo hace el orquestador con la aprobación del Dueño).

## Qué quedó fuera
- Pantalla «Asistente» (va a `FRONTEND-PENDIENTE.md`).
- Borradores y boletas (T-PC6-09), `ASISTENTE_ADJUNTO`, columnas `origen` y `asistente_paso_id`, CP-54, `reposicion_sugerida`, listas de corredores y celular (T-AND1-03).
- Formato de Interactions contra un servidor real: no se pudo comprobar (ADR 0059). Se verifica con la primera consulta real del Dueño.

## Entrada de CHANGELOG
```markdown
- T-PC5-10: **asistente IA de consultas** (solo por dentro; la pantalla llega después). Preguntás en lenguaje natural y responde con datos del sistema (ventas, más vendidos, rentabilidad, compras, precios y costos, cobros recibidos, ofertas y caja), mostrando qué datos usó. Solo el Dueño; no cambia nada; viene apagado; límites de 6 pasos, 90 s y cupo diario de 30. Los costos salen a Google. Ver `docs/decisiones/0058-asistente-ia-consultas.md` y `0059-gemini-function-calling.md`.
```

## Mensaje de commit propuesto
```text
T-PC5-10: asistente IA de consultas (backend)
```

## Pasos [Persona]
- Ninguno obligatorio para cerrar la tarea (backend; la pantalla va después).
- Decidir si los costos y márgenes pueden salir a Gemini en las consultas del asistente (ADR 0058, punto 5). Si dice que no, se agrega la llave en `config/ia.json` y se apagan cuatro funciones.
- Confirmar los ADR 0058 y 0059 como aceptados por el Dueño (ahora figuran «Dueño delegado»).

## Aprobación
- Dueño aprobó: pendiente · Commit: pendiente

## Pantalla
- «Asistente» en «Caja y cierres» › Otros (solo Dueño): modal de dos columnas, 24 estados del diseño aprobado, `cabeceraExtra` en `MarcoModal`, bandera `asistente` en `modalesCaja`, e2e `asistente.spec.ts` y spec de capturas `asistente-diseno.spec.ts`. Backend: instrucción en texto plano y falso legible (tanda 0).
- Tilde en el plan; `FRONTEND-PENDIENTE.md` con «Programada»; CHANGELOG.
- Para el Dueño: lista de diferencias con el lienzo en `ESTADO.md` y la casilla del asistente en Configuración (idea en `docs/ideas.md`).

## Aprobación (pantalla)
VEREDICTO: APROBADO (Dueño delegado, 2026-12-17). Pendiente del Dueño real: diferencias con el lienzo (ESTADO.md) y confirmar que los costos puedan salir a Gemini (ADR 0058).
