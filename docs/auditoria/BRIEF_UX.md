# Encargo común: evaluación de flujos e interfaz (UX)

Sos evaluador de usabilidad del POS. El Dueño quiere saber **si los flujos son toscos o redundantes y si hay cosas que estorban a la vista**. No es una comparación contra el lienzo de diseño: **no abras `../pos-rediseno/`**. Juzgás lo que se ve y se usa en la aplicación real.

1. Leé primero, enteros: `docs/auditoria/BRIEF_AGENTES.md` (reglas generales: no tocar el repo, sin secretos, nada real, sin subagentes), `docs/auditoria/CRITERIOS_UX.md` (**tu criterio**: sale del material del Dueño) y usá los skills `impeccable` (modo crítica) y `web-design-guidelines` con la herramienta Skill, o leyendo `.claude/skills/<nombre>/SKILL.md`. Las reglas del Dueño ganan sobre cualquier guía: mouse y teclado (no táctil), todo a la vista sin plegables, cambios chicos, atajo + botón no es redundancia.
2. **Levantá tu propia aplicación**, igual que hizo el agente del recorrido (leé el comienzo de `docs/auditoria/frontend/recorrido-flujos.md`): backend compilado desde una copia del árbol **fuera del repo**, con `-tags e2e`, datos en una carpeta temporal, todo falso (`POS_MP`, `POS_ARCA`, `POS_EAN`, `POS_DRIVE`, `POS_LLM`, `POS_IMPRESORA` = `falso`), en **tu puerto** (te lo doy abajo; si necesitás un segundo puerto, el siguiente). Mirá `frontend/e2e/servidor.sh` y `frontend/playwright.config.ts` para la forma y la semilla de datos. Nunca `make dev`, nunca `.dev-data`, nunca `make test-e2e`. Hay otros `pos-server-*` corriendo que no son tuyos: no los toques. Al terminar matá **solo tus procesos por PID** y comprobá que tus puertos quedaron libres.
3. Manejá la aplicación con Playwright (el de `frontend/node_modules`, scripts en una carpeta temporal fuera del repo) a **1920×1080** y repetí las pantallas clave a **1366×768**. **Sacá capturas y miralas** (leé los PNG: tenés que juzgar con los ojos, no solo con el código). Guardalas en `docs/auditoria/ux/capturas/<tu-área>/` con nombres claros; que no se vea ningún PIN ni secreto.
4. Por **cada tarea** de tu lista:
   - recorrela de punta a punta como la haría la persona (cajero apurado o Dueño), por teclado y por mouse;
   - dibujá su **diagrama de flujo** en Mermaid (pantallas, ventanas, pasos, decisiones) y contá pasos, teclas/clics y cambios de ventana;
   - marcá lo **tosco**: pasos que sobran, vueltas atrás, ventana sobre ventana, datos pedidos dos veces, cosas que el sistema podría decidir solo, esperas sin explicación, foco que queda en un lugar raro, callejones sin salida;
   - marcá lo **redundante**: lo mismo dicho o mostrado dos veces, dos controles para lo mismo, confirmaciones de más;
   - marcá lo que **estorba a la vista**: qué tapa, salta, parpadea, grita de más, queda cuando ya no es cierto; qué compite con lo importante; jerarquía, contraste, escala y espacio negativo de la pantalla.
5. Hacé la **evaluación heurística** (las 10 de la sección 3 de los criterios) de cada pantalla o ventana de tu área: tabla «heurística · problema · gravedad 0–4 · captura · qué haría».
6. Ya existen `docs/auditoria/frontend/redundancia-interfaz.md` y `consistencia-interfaz.md`, hechos **solo leyendo código**. Leelos: no copies sus hallazgos, pero decí cuáles **confirmás viendo la pantalla** y cuáles en la práctica no molestan.
7. **Entregable** (tu único archivo, más tus capturas), en español rioplatense claro y corto, pensado para que lo lea el Dueño:
   - veredicto de tu área en 5 líneas: ¿es tosca?, ¿es redundante?, ¿estorba?;
   - una sección por tarea: diagrama, conteo de pasos, problemas con su captura;
   - la tabla heurística;
   - **«Qué sacaría, qué juntaría, qué movería»**: lista ordenada por lo que más alivia con el cambio más chico; cada ítem con dónde está (`archivo:línea` del componente), antes → después en una frase, esfuerzo S/M/L y riesgo; nada de rediseños en bloque;
   - lo que está **bien y no hay que tocar**;
   - lo que no pudiste recorrer.
8. Respuesta final a quien te lanzó: máximo 35 líneas.
