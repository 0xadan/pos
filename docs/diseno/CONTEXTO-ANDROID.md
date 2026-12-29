# Diseño del frontend Android (PWA) — Contexto y traspaso entre chats

> **Cómo usar este archivo en cualquier chat nuevo (Claude Code u otra herramienta):**
> Leé este archivo completo antes de empezar. Contiene el objetivo, las reglas de diseño, los skills obligatorios, el marco de UX/UI y el **estado vivo del avance** en la sección 9.
> **Al terminar cada sesión**, actualizá la sección **9. Estado del avance y decisiones tomadas** para que el próximo chat retome desde donde quedó sin empezar de cero.

---

## 1. Objetivo, libertad creativa y regla `[Backend futuro]`

Diseñar el **frontend Android (PWA instalable desde Chrome)** del POS para un almacén, verdulería y fiambrería en Argentina.

- **Libertad creativa total y permiso amplio:** no te limites a achicar la interfaz de PC ni te ates únicamente a los endpoints que hoy existen. Podés proponer pantallas, flujos, gestos, vistas rápidas, atajos táctiles y funcionalidades nuevas que le resuelvan la operación real al Dueño y al equipo desde el celular (en la góndola, en el depósito, comprando en el mayorista o desde afuera del local).
- **Regla de trazabilidad para lo nuevo:** toda función, dato o acción que hoy **no exista** en el backend debe quedar etiquetada explícitamente como **`[Backend futuro]`**, indicando:
  1. Qué problema resuelve en el celular.
  2. Dónde encaja en la navegación.
  3. Qué dato o endpoint mínimo necesitaría en el backend cuando se decida implementarlo.
- **Límite de alcance de esta fase de diseño:** no edites `docs/analisis-funcional.md` ni modifiques código de `backend/`. Los artefactos visuales, bocetos y prototipos de diseño se guardan bajo `docs/diseno/android/` (salvo que el Dueño pida explícitamente pasar a implementación en `frontend/`).

---

## 2. Documentos del repositorio a consultar

Antes de diseñar (si no está resumido todavía en la sección 9), consultá:

- `docs/PLAN_IMPLEMENTACION.md` — sección **Fase Android (PWA)** (`T-AND1-01` a `T-AND3-03`).
- `docs/analisis-funcional.md` — secciones de Fase Android / móvil y requisitos `RF-15`, `RF-23`, `RF-24`, `RF-42`, `RF-56`, `RF-57`, `RF-78`, `RF-79`, `RF-82`, `RNF-04`.
- `docs/diseno/desde-cero/SISTEMA.md` — referencia de identidad visual, tono y lenguaje del POS (se puede adaptar a Android sin copiar el layout de escritorio).
- `docs/diseno/CONTEXTO-CLAUDE-DESIGN.md` — contexto de negocio y restricciones generales del local.
- `backend/internal/` — rutas HTTP y modelos reales para distinguir qué ya existe hoy vs. qué va marcado como `[Backend futuro]`.

---

## 3. Skills externos obligatorios

Cargar y aplicar los dos skills externos instalados en el repositorio:

### 3.1 `impeccable` (`.claude/skills/impeccable/SKILL.md`, v4.13.16)
- Ejecutar el paso de contexto del skill al inicio de sesión y leer `.claude/skills/impeccable/reference/craft-floor.md` antes de cualquier pieza visual o código UI.
- Trabajar en modo **`Operate`** (`.claude/skills/impeccable/reference/operate.md`): app operativa real — prioriza escaneabilidad, precisión, consistencia y velocidad de tarea.
- Aplicar específicamente:
  - `.claude/skills/impeccable/reference/android.md` (convenciones Android / Material 3).
  - `.claude/skills/impeccable/reference/adapt.md` (adaptación móvil y breakpoints).
  - `.claude/skills/impeccable/reference/shape.md` (planificación UX/UI antes de dibujar o programar).
- En la revisión y refinamiento de cada entrega, usar los playbooks: `critique`, `audit`, `clarify`, `layout`, `typeset`, `colorize`, `animate`, `harden` y `polish`.

### 3.2 `web-design-guidelines` (`.claude/skills/web-design-guidelines/SKILL.md` y `references/command.md`, v1.1.0)
- Usarlo como checklist de construcción y como auditoría final en formato `archivo:línea` sobre todo HTML/CSS/Svelte que se genere.
- Puntos críticos para PWA móvil:
  - Accesibilidad: HTML semántico (`<button>`, `<a>`, `<label>`), `aria-label` en botones de solo ícono, `aria-live="polite"` en avisos/estados asíncronos, jerarquía de encabezados.
  - Foco y formularios: `:focus-visible`, `type` e `inputmode` correctos (`decimal`/`numeric`), nunca bloquear `paste`, labels clickeables, errores en línea.
  - Táctil e interacción: `touch-action: manipulation`, `overscroll-behavior: contain` en modales/bottom sheets, `-webkit-tap-highlight-color` intencional, alternativas por toque para cualquier gesto de arrastre/swipe.
  - Safe areas y layout: `env(safe-area-inset-*)`, sin scroll horizontal no deseado, `min-w-0` en hijos flex para truncar sin romper layout.
  - Animación y rendimiento: `prefers-reduced-motion`, solo `transform` y `opacity`, nunca `transition: all`, virtualización o `content-visibility: auto` en listas >50 ítems, imágenes con `width`/`height`.
  - Tipografía y formato: `font-variant-numeric: tabular-nums` para precios y cantidades, `…` en estados de carga, `Intl.NumberFormat`/`Intl.DateTimeFormat`, texto en español rioplatense con verbos específicos.
  - Anti-patrones prohibidos: `user-scalable=no`, `maximum-scale=1`, `<div>` clickeable en vez de `<button>`, `outline-none` sin reemplazo, `autoFocus` invasivo en móvil.

---

## 4. Marco de UX/UI (referencia de `~/Documents/Diseño de Interface y UX/`)

Aplicar estos criterios de forma práctica y justificable en las pantallas:

1. **DCU (Diseño Centrado en el Usuario) y Usabilidad:**
   - Validar que el *modelo conceptual* coincida con el *modelo mental* del almacenero/cajero/dueño.
   - Optimizar los 4 atributos de usabilidad: **facilidad de aprendizaje**, **eficiencia** (mínimos toques), **eficacia** (evitar errores y permitir deshacer fácil) y **recordabilidad** (volver a usar tras días/semanas sin reaprender).
2. **Las 5 dimensiones del diseño de interacción:**
   - *Palabras:* español rioplatense claro, sin jerga técnica, acciones concretas («Guardar precio», «Sumar a lista»).
   - *Representaciones visuales:* íconos reconocibles que complementen las palabras en botones y llamadas a la acción.
   - *Objetos físicos y espacio:* celular Android sostenido con una mano, de pie en góndola/depósito/mayorista, con luz intensa/reflejos y conectividad variable (Tailscale/Wi-Fi/modo avión).
   - *Tiempos:* microinteracciones rápidas e interrumpibles, feedback visual/sonoro/háptico instantáneo.
   - *Comportamiento:* cero frustración; deshacer fácil, confirmaciones solo para acciones destructivas, persistencia local ante cortes de señal.
3. **Los 7 principios de diseño UX/UI:**
   - *Legibilidad*, *Consistencia* (**funcional** y **visual**), *Jerarquía* (definida antes de diseñar), *Contraste* (alto, legible bajo luz de local), *Espacio negativo* (agrupar por proximidad sin sobrecargar), *Escala* (importes y acción principal con peso visual claro) y *Forma*.
4. **Visualización de datos — HUD vs. GUI y tipos de elementos:**
   - **HUD operativo liviano:** mostrar solo lo crítico sin tapar la acción ni distraer (ej. estado online/offline + cola de sync, modo escáner activo, total o cuenta en curso).
   - Clasificar en cada pantalla:
     - *Elementos informativos pasivos:* totales, estado de conexión, alertas, badges (sin interacción).
     - *Elementos informativos activos:* filtros, acordeones, bottom sheets, historiales desplegables.
     - *Elementos interactivos:* botones (estados normal, hover/focus, pressed, disabled), chips, switches, sliders, inputs numéricos.
5. **Feedback multisensorial, contextual e interfaces espaciales:**
   - Feedback dinámico en tiempo real (color + ícono + texto, nunca depender solo del color).
   - Sonido y vibración opcionales para confirmar escaneo, éxito o error sin mirar todo el tiempo la pantalla.
   - **Contextualización:** mostrar controles y datos solo cuando aplican al momento.
   - En la cámara (escáner de códigos, calculadora de pack, foto rápida de producto), aplicar ideas de **interfaz espacial/contextual**: superponer guías, precio detectado o resultado directamente sobre el visor sin llenar la pantalla de ruido.
6. **Las 10 heurísticas de Nielsen** (revisión obligatoria de cada flujo):
   1. Feedback / visibilidad del estado del sistema.
   2. Coincidencia entre el mundo real y el sistema.
   3. Control del usuario y libertad (deshacer / volver atrás).
   4. Consistencia y estándares.
   5. Prevención de errores.
   6. Reconocimiento mejor que memorización.
   7. Flexibilidad y eficiencia de uso (novatos + atajos rápidos para uso diario).
   8. Estética y diseño minimalista.
   9. Ayudar a reconocer, diagnosticar y recuperarse de errores (mensaje simple + solución).
   10. Ayuda y documentación breve, buscable y orientada a la tarea.
7. **Progresión por niveles de fidelidad:**
   - **Diagrama de flujo (*App Flow*)** → **Wireframes / estructura** (sin distracción estética) → **Mockups / prototipo de alta fidelidad** (colores, tipografía, estados reales).

---

## 5. Criterios obligatorios de plataforma Android (PWA)

Diseñar como una **app Android genuina** (no una web de escritorio encogida ni un clon de iOS):

- **Navegación y estructura Android / Material 3:**
  - *Bottom Navigation Bar* (3 a 5 destinos principales en zona de pulgar) en teléfono; *Navigation Rail* en tablet/horizontal.
  - Respetar el gesto y botón **Back** del sistema (cerrar bottom sheets, modales y subpantallas siguiendo el historial).
  - Un solo **FAB** (o acción primaria dominante) por pantalla cuando corresponda (ej. abrir escáner en 1 toque), nunca FABs apilados.
  - **Bottom sheets** para edición rápida, filtros y acciones contextuales; **Snackbars** con «Deshacer» para confirmaciones transitorias; diálogos solo para interrupciones necesarias.
- **Ergonomía táctil y layout:**
  - Objetivos táctiles mínimos de **48×48 dp/px** con al menos **8 px** de separación.
  - Edge-to-edge con `env(safe-area-inset-*)` (status bar, cutout/cámara, barra de gestos) y manejo limpio del teclado virtual (IME).
  - Escala tipográfica tolerante a texto grande del sistema (sin recortes ni solapamientos).
  - **Tema claro y tema oscuro** pensados de primera clase (sin inversiones crudas), con alto contraste para góndola iluminada y uso nocturno.
- **Capacidades clave en el local:**
  - **Offline-first visible y confiable** (IndexedDB + sincronización por diferencias, indicador claro de última sync y cambios pendientes).
  - **Cámara en 1 toque** (escáner WASM, calculadora de pack/costo unitario en el mayorista, foto rápida con recorte de fondo).
  - **Compartir nativo** (Web Share API para ofertas a WhatsApp / Estados).
  - **Dinero y números:** formato argentino `$1.250,50`, `tabular-nums`, sin abreviar importes, teclados numéricos cómodos (`inputmode="decimal"` / `"numeric"`).
  - **Seguridad y permisos:** dispositivo autenticado por token (Tailscale/HTTPS) y verificación de PIN del Dueño cuando una acción sensible lo requiera.

---

## 6. Alcance base del plan (AND-1 a AND-3) y espacio `[Backend futuro]`

### Base del plan actual
- **AND-1:** PWA instalable por Tailscale/HTTPS + token por dispositivo (`T-AND1-01`); consulta/edición de productos, cobro y etiquetas (`T-AND1-02`); asistente IA desde el celular (`T-AND1-03`).
- **AND-2:** Snapshot offline en IndexedDB con sync diferencial (`T-AND2-01`); escáner con cámara + calculadora de pack (`T-AND2-02`); lista de compras con tildes persistentes offline (`T-AND2-03`).
- **AND-3:** Foto rápida de productos — escanear → foto → quitar fondo (`T-AND3-01`); publicar ofertas con Compartir (`T-AND3-02`); tablero del Dueño en el celular (`T-AND3-03`).

### Ideas disparadoras `[Backend futuro]` (el agente puede proponer, mejorar o reemplazar libremente)
- Auditoría rápida de precios en góndola por cámara (comparar precio en estante vs. POS y mandar a imprimir etiqueta en 1 toque).
- Control rápido de vencimientos desde pasillo (escanear + fecha + alerta).
- Recepción rápida de mercadería / remito con foto.
- Alertas o pulso en vivo de caja / transferencias recibidas / cobros pendientes.
- Modo repositor con permisos acotados (solo stock, fotos, vencimientos y etiquetas, sin costos ni tablero).
- Comparador rápido de precios de proveedores/mayorista junto a la calculadora de pack.
- Notas rápidas de faltantes o tareas por voz.

---

## 7. Secuencia de entregables

1. **Mapa de alcance y propuestas `[Backend futuro]`** + 2 direcciones estéticas breves a elegir (si todavía no se definió una).
2. **Diagrama de flujo completo (*App Flow*)** de pantallas, hubs, bottom sheets, cámara, botón Back y flujo offline.
3. **Sistema de diseño Android (Design System móvil):** tokens claro/oscuro, tipografía, espaciado, elevación tonal, componentes base, HUD de estado y reglas de feedback.
4. **Pantallas por niveles de fidelidad:** primero estructura/wireframe (HUD + pasivo/activo/interactivo + zona de pulgar) y después mockups/prototipo interactivo de alta fidelidad en `docs/diseno/android/` (viewports `390×844` y `360×800`, claro y oscuro, con estados vacío, cargando, offline y error).
5. **Auditoría final cruzada:** `impeccable` (`critique` + `audit`) + `web-design-guidelines` (`archivo:línea`) + 10 heurísticas de Nielsen, con correcciones aplicadas.

---

## 8. Reglas de traspaso entre chats

Al finalizar cada ronda de trabajo o antes de cerrar sesión, el agente **debe actualizar la sección 9** con:
- En qué paso de la sección 7 estamos.
- Qué decisiones aprobó o descartó el Dueño.
- Qué propuestas `[Backend futuro]` quedaron aprobadas (con sus contratos sugeridos).
- Qué archivos de diseño/prototipo se crearon o modificaron en `docs/diseno/android/`.
- Cuál es exactamente el **próximo paso** para que un chat nuevo continúe sin re-preguntar ni repetir trabajo.

---

## 9. Estado del avance y decisiones tomadas *(actualizar al cerrar cada sesión)*

*Última actualización: 2026-12-29 (T-AND1-01 hecha en código: acceso desde celulares y app instalable; falta probar en un celular real).*

- **Estado actual:** Pasos 1 a 4 **entregados**; Paso 5 (auditoría) **hecho sobre las láminas**, con correcciones aplicadas (`05-auditoria.md`). **El Dueño aprobó el diseño el 2026-12-27.** Nada se probó en un Android real.
- **Dirección estética elegida:** **A · Mostrador de bolsillo, con préstamos de B** (aprobada 2026-12-26).
- **Decisiones aprobadas por el Dueño:**
  - (2026-12-26) Dirección A con préstamos de B. Usan el celular el Dueño, el cajero y el empleado que compra en el mayorista. Aprobadas las recomendaciones de la compra del empleado (`01-alcance.md` §8). Vender desde el celular va a ser raro (está en «Más»). Lo que más quiere es imprimir desde el celular (etiquetas y carteles). Ideas a dibujar: N1, N2, N3, N6, N8, N10 a N14.
  - (2026-12-27) «Seguí como vos creas»: la tanda 2 se dibujó sin esperar comentarios de la tanda 1. Pidió confirmar que estén **cargar una compra con IA** y **el asistente**: están dibujados (ya existen en el backend).
  - (2026-12-27) Pidió analizar **cómo vender solo con el celular si se corta la luz**; su idea era usar el backup de Drive. Respuesta en `01-alcance.md` §10: no el backup, sino la copia de productos y precios (P3) más ventas guardadas en el celular que después se pasan a la caja (**N15**).
  - (2026-12-27) **En una venta sin sistema se puede cobrar con el Point suelto** (tiene batería y datos): entra como tarjeta a mano.
  - (2026-12-27) **Aprobado N15 «Vender sin sistema»** (`01-alcance.md` §10), **Imprimir en la barra de abajo** y **las pantallas de las dos tandas** (respondió «sí» a los comentarios: se tomó como aprobación sin cambios).
- **Barra de abajo vigente: Inicio · Productos · Compras · Imprimir · Más.**
- **Sin decidir todavía:**
  - N9 (no abrir el cajón desde el celular). N4, N5, N7: no elegidas, no se dibujan.
- **Decisiones de diseño tomadas por el agente (a confirmar al ver las pantallas):**
  - **Una sola cámara con modos: Consultar · Etiqueta · Mayorista · Foto · Control.** No se cierra entre lecturas; el resultado sube en una hoja baja. El modo Etiqueta suma una etiqueta por lectura y deja fijo «Imprimir N etiquetas».
  - «Imprimir etiqueta» es de **un toque**, sin preguntas, desde la ficha y desde la hoja del escáner. El alta rápida pide solo nombre, precio y rubro, con la llave «Imprimir la etiqueta ahora» prendida.
  - **Cambiar un precio pide conexión**; las anotaciones (respuestas de la compra, faltantes, costos vistos, fotos, etiquetas pedidas) se guardan para después. Las ventas sin sistema se guardan solo si se aprueba N15, y entran a la caja con revisión.
  - Vender: un medio por venta (efectivo, transferencia, QR o fiado); Point y pagos mixtos quedan en la PC.
  - El celular se vincula con un **código que muestra la PC** (PIN del Dueño para pedirlo, en la PC; y en el celular para entrar; ADR 0143).
  - **Franja de estado** debajo de la barra de arriba: 28 px al día; 48 px y tocable cuando hay algo para mirar.
  - Claro por defecto, oscuro de primera clase, arranca con el tema del sistema.
  - «Todo a la vista» en el celular = en la misma pantalla bajando con el dedo; sin «Ver más».
- **Propuestas `[Backend futuro]`** (contratos en `01-alcance.md` §3 y §8.4):
  - *Del plan, sin programar:* P1 acceso por Tailscale/HTTPS (hecho en T-AND1-01, ADR 0142; sin probar en celular real) · P2 vincular varios dispositivos (hoy emparejar un celular desconectaría la caja) · P3 copia de productos por diferencias · ~~P4~~ reemplazada por N11 · P5 tablero en una llamada · P6 WebSocket filtrado y eventos nuevos · P7 cambiar solo el precio.
  - *Nuevas aprobadas:* N1, N2, N3, N6, N8, N10 (permiso «Hace las compras»), N11 (mandar el pedido a una persona y responder cada renglón), N12 (motivo del renglón), N13 (tope de gasto y rendición), N14 («Queda poco»).
  - *Aprobada 2026-12-27:* **N15** (ventas de contingencia: `POST /api/contingencia/ventas`, en lote, con clave única; contrato en `01-alcance.md` §10). *Sin respuesta:* N9. *No elegidas:* N4, N5, N7.
  - Imprimir etiquetas y carteles desde el celular **no necesita backend nuevo** (`/api/etiquetas`, `/api/carteles/imprimir`); sí necesita P1 y P2 para poder entrar.
  - La IA en el celular **no necesita backend nuevo**: leer boleta (`/api/compras/boleta/leer` y `/confirmar`, 30 lecturas por día) y asistente (`/api/asistente/*`, solo Dueño, 30 consultas por día).
- **Pantallas / archivos generados** (`docs/diseno/android/`):
  - `01-alcance.md` — alcance, backend existente, propuestas, inventario; §8 compra del empleado; §9 segunda respuesta; **§10 sin luz o sin sistema (N15)**.
  - `01-direcciones.html` — las dos direcciones (registro de la elección).
  - `02-app-flow.md` — flujo en Mermaid, 16 secciones (**16: vender sin sistema**; corrige el final de la 15). Mermaid sin validar en un visor.
  - `03-sistema.md`, `03-sistema.html`, `sistema.css`, `iconos.js`, `letras/` — sistema y piezas.
  - `04-pantallas.html` — tanda 1 (15 pantallas): inicios, cámara Consultar y Etiqueta, Imprimir, ficha, alta rápida, compra del empleado, estados.
  - **`04b-pantallas.html` — tanda 2 (25 pantallas):** leer boleta con IA (foto, renglones dudosos, un renglón, compra cargada con precios sugeridos) · asistente (consulta y «cargala») · cambiar precio · calculadora de pack · lista sugerida con motivos · mandar la compra · carteles · publicar oferta · control de góndola · conteo · recepción · **vender sin sistema, cobrar sin sistema, pasar a la caja** · inicio del cajero · el día · pantalla ancha con riel · vincular · ¿quién sos? · Más · sumar precios · datos en el celular. Mismos botones de tema y tamaño (`?tema=oscuro&tam=390x844`).
  - **`05-auditoria.md`** — Paso 5: correcciones hechas, reglas web con `archivo:línea`, 10 heurísticas y lo que queda abierto.
- **Lienzo en Claude Design (2026-12-27):** «POS en el celular», https://claude.ai/artifact/LYwNswK4xCi2xxbmEfDXcy (slug `9e5333da-bde7-47e9-bc59-c584ecea96be`), privado del Dueño. 41 pantallas en 13 secciones, 390×844, con el ajuste «tema» (claro u oscuro) en cada una. Se genera desde las láminas con `docs/diseno/android/lienzo/generar.py` (los archivos quedan en `lienzo/project/`); para actualizarlo: volcar las láminas con `chromium --headless --dump-dom`, correr el generador y volver a subir los archivos. No se pudo ver el lienzo dibujado desde la sesión: falta que el Dueño confirme que se ve bien.
- **Notas de contexto que cambian lo escrito arriba:**
  - Las pantallas se dibujaron directo en alta fidelidad; la lectura de estructura va debajo de cada una.
  - `PRODUCT.md` dice «Solo tema claro. Android queda fuera por ahora»: falta su sección Android (con aprobación). No hay `DESIGN.md`.
  - `impeccable` está en v4.13.21 (hooks en `.claude/settings.local.json`, agentes en `.claude/agents/`). Inter está anotada como excepción del detector (ADR 0076).
  - Las piezas de la tanda 2 (`.caja-aviso`, `.globo`, `.escribir`, `.contador`, `.cartel-prev`) ya están en `sistema.css` y en `03-sistema.md`.
  - Las láminas se capturan con `chromium --headless --screenshot`; no hay emulador de Android.
- **Hallazgos de auditoría pendientes** (detalle en `05-auditoria.md`): prueba en celular real (teclado sobre las hojas, sol, una mano); rueda de «Guardando…» con «reducir movimiento»; fichas de 32 px; ayuda de primera vez en la cámara; «Vincular» contra «Emparejar»; etiqueta ya impresa al deshacer un precio.
- **Propuestas al documento maestro redactadas, aprobadas y aplicadas (2026-12-27, maestro v3.39, sin commit):** `docs/propuestas/0152` (base: entrar, varios dispositivos, imprimir, secciones) · `0153` (compra del empleado) · `0154` (vender sin sistema) · `0155` (costo visto, anotar sin conexión, góndola, conteo, recepción). Números definitivos: RF-94 a RF-98, RN-27 a RN-29, HU-24, CP-103 a CP-118.
- **Desvíos de las láminas con lo construido (T-AND1-01):** la lámina 04c muestra «Pasaron 15 minutos sin usar la app.» también al abrir la app cerrada; en el código no sale en ese caso. «Cajero» siempre, sin «Cajera», porque no hay dato. «Vinculado» sale de lo guardado en el celular. «Hay una versión nueva.» y «Probar de nuevo» ya tienen su lámina. El código de 10 minutos de 04c coincide con el código.
- **Próximo paso exacto:** el diseño y los requisitos de Android están cerrados. Falta commitear (el documento maestro tenía cambios sin commit de otras sesiones: no se commiteó para no mezclarlos; cuando el Dueño lo pida, `POS_DOC_APROBADO=1 git commit` con «Docs: maestro v3.39 con las propuestas 0152 a 0155»). T-AND1-01 hecha en código (ADR 0142 y 0143; falta la prueba en celular real). Las tareas nuevas son T-AND2-03 (compra encargada), T-AND2-04 (vender sin sistema), T-AND2-05 (anotar sin conexión) y T-AND3-04 a T-AND3-06. Pendiente aparte: sección Android de `PRODUCT.md`, la prueba en un celular real (`05-auditoria.md`) y el cambio de la regla de red de `CLAUDE.md` (hoy «solo 127.0.0.1»), que va con ADR en T-AND1-01.
