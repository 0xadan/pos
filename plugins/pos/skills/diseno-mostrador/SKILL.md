---
name: diseno-mostrador
description: Diseño «Mostrador» de Claude Design en el frontend del POS — tokens de @theme en frontend/src/app.css, componentes ya rediseñados, lienzo en ../pos-rediseno/lienzo con make lienzo, comparación lado a lado con un comparador aparte, pantallas sin artboard, reglas del diseño (táctil 44/56 px, sin depender del color, liviano, 1280×720 a 1920×1080) y diferencias deliberadas para el Dueño. Usala en toda tarea que cree o cambie algo visible en frontend/, no solo en las T-DIS.
---

# Diseño «Mostrador» (Claude Design)

Fuentes: ADR 0028, `docs/diseno/CONTEXTO-CLAUDE-DESIGN.md` (§4, reglas que el diseño no puede romper), el lienzo en `../pos-rediseno/lienzo/` (fuera del repositorio) y los registros de T-DIS-02, T-DIS-03 y T-DIS-05.

**Estilo vigente: «Almacén» (Dueño, 2026-12-16).** Leé primero `docs/diseno/GUIA-ALMACEN.md`: manda en colores, letra y caja. Los dibujos a comparar están en `../pos-rediseno/almacen/` (`make lienzo LIENZO=../pos-rediseno/almacen`), no en `lienzo/`; donde abajo dice «Mostrador», las formas siguen y los colores son los de Almacén.

**Decisión del Dueño (2026-12-13): la implementación respeta el lienzo, no solo el estilo.** «Parecido» no alcanza: se compara lado a lado y cada diferencia se corrige o se lista para que la decida el Dueño.

## 1. Siempre (toda pantalla, con o sin artboard)
- **Solo tokens.** Colores, tipografía y tamaños salen de `@theme` en `frontend/src/app.css` (`bg-superficie`, `text-tinta-2`, `border-borde`, `bg-cobrar`, `text-importe-xl`, `font-caja`…). Prohibido: hex sueltos, valores arbitrarios (`bg-[#…]`, `text-[13px]`) y la paleta cruda de Tailwind (`bg-blue-500`, `text-gray-600`). Si falta un token, se agrega a `@theme` con un nombre del sistema y se anota en el registro.
- **Reusar antes de crear.** Marco de cobro y modales: `components/cobro/MarcoCobro.svelte`; caja: `components/caja/`. Un componente nuevo copia la forma de uno existente (radios, sombras, padding, estados) en vez de inventar.
- **Reglas del §4 del CONTEXTO:** todo se hace tocando (mínimo 44×44 px y 56 px en la caja); atajos como aceleradores, visibles con `Alt` o «Teclas», no siempre; foco del teclado siempre visible; ningún estado se distingue solo por el color (texto o ícono además); sin fuentes web, CDN ni imágenes remotas; liviano (sin `backdrop-blur`, transiciones ≤ 150 ms); importes grandes y sin abreviar.
- **Adaptable:** de 1280×720 a 1920×1080. Se diseña para 1366×768 primero. En la caja el total y Cobrar siempre visibles; en los modales los botones de confirmar y cancelar fijos y solo se desplaza el contenido.
- **Textos** en rioplatense, cortos; si el lienzo trae un texto, se usa ese.

## 2. Si la pantalla o el estado tiene artboard en el lienzo
**Pantallas con boceto aprobado (`../pos-rediseno/bocetos/<ID>/`):** se compara contra el dibujo del mismo nombre en `../pos-rediseno/almacen/project/` (el mismo estado ya en Almacén), no contra el boceto de Mostrador; el boceto solo vale si no hay dibujo en `almacen/` (`.agents/ORQUESTADOR.md` §12.3).
1. Ver qué hay: `make lienzo` lista los artboards (`Configuracion`, `Informe`, `Clientes`, `CobrosRecibidos`, `Cobro*`, `Caja*`…).
2. Renderizarlos: `make lienzo PANTALLAS="Configuracion Informe" SALIDA=<scratchpad>/lienzo`.
3. Capturar la app **en el mismo estado y resolución** (Playwright contra el backend e2e o `make capturas-diseno`; las dos con el candado e2e).
4. **Comparador aparte:** el rol `disenador` (modelo `fable`), trabajo C, recibe solo los dos PNG de cada par y devuelve la lista de diferencias (posición, tamaño, color, texto, orden, íconos, qué aparece y cuándo). No recibe el razonamiento de quien programó.
5. Cada diferencia: se corrige («como el diseño» es la recomendación por defecto) o queda como **diferencia deliberada** en `ESTADO.md` → «Diferencias con el lienzo», con el motivo (cambia el comportamiento, rompe una regla de `CLAUDE.md`, el Dueño ya decidió otra cosa). Ejemplo de decisión del Dueño: el ticket se llena de arriba hacia abajo aunque el lienzo use `column-reverse`.
6. Guardar los pares en `../pos-rediseno/<id-tarea>/` para que el Dueño los mire.

## 3. Si no hay artboard: boceto del diseñador
**Todo se ve Mostrador**, tenga artboard o no (decisión del Dueño, 2026-12-14: «que todo sea acorde»). Nunca se copia el estilo viejo de una pantalla.
1. En F2, el rol `disenador` (modelo `fable`), trabajo B, dibuja el boceto en el formato del lienzo, en `../pos-rediseno/bocetos/<ID>/`, a partir de `docs/diseno/GUIA-MOSTRADOR.md` y del artboard más parecido.
2. El boceto se muestra en la Parada 1 con el plan; para las pantallas de `docs/tareas/FRONTEND-PENDIENTE.md` va antes, por el flujo `disenar`. **Caja, cobro, ofertas y cierre los aprueba solo el Dueño**; las demás, también el Dueño delegado (`.agents/ORQUESTADOR.md` §12.3). Aprobado, vale como artboard: la sección 2 se aplica igual (`make lienzo LIENZO=../pos-rediseno/bocetos/<ID>`).
3. Si la sección nueva cae dentro de una pantalla de gestión que todavía tiene el estilo viejo, la sección va en Mostrador igual y se anota en «Para el Dueño» que esa pantalla espera su rediseño.

## 4. Revisión (F4) y cierre
- `revisor-caja` revisa la sección 1 en todo diff visible de `frontend/src/` (no solo la caja); `disenador` (trabajo C) hace la comparación final contra el artboard o el boceto.
- El Dueño delegado no aprueba un plan con pantallas sin artboard ni boceto, ni un cierre con cambios visibles sin la comparación lado a lado.
