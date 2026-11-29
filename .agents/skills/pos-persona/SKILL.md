---
name: pos-persona
description: "Prepara la guía paso a paso para la parte [Persona] de una tarea, lo que solo puede hacer el Dueño (medir RAM, imprimir en la TM-T20 real, transferencias reales, instalar en la PC del local, restaurar en otra PC), y registra el resultado que informa. Se invoca a pedido: /pos-persona (Antigravity), $pos-persona (Codex)."
---
<!-- GENERADO por scripts/agentes/generar.py desde .agents/flujos/persona.md. No editar a mano: editá la fuente y regenerá. -->

> **Argumento:** <ID de la tarea>. Es lo que el usuario escribió al invocar esta skill; donde dice `<argumento>`, usá ese valor. Si falta y hace falta, preguntalo (o usá `pos-siguiente`).

# Parte [Persona] de <argumento>

1. Leé la tarea en el plan y su registro. Identificá exactamente qué tiene que hacer el Dueño.
2. Escribí `docs/tareas/<argumento>/persona.md` con `.agents/plantillas/persona.md`:
   - Qué necesita (hardware, cuenta, archivos), cuánto tarda.
   - Pasos numerados, con los comandos exactos para copiar y pegar.
   - Qué debería ver si sale bien y qué hacer si no.
   - Qué datos anotar y devolverte (números, capturas, salida de comandos).
   - **Nunca** pidas que pegue credenciales, tokens o certificados en el chat ni en el repositorio.
3. Mostrale la guía resumida.
4. Cuando el Dueño traiga el resultado: anotalo en `persona.md` (sin secretos), actualizá lo que dependa (por ejemplo `docs/decisiones/0001-interfaz-pc.md` en T-PC1-08) y seguí con el cierre.
