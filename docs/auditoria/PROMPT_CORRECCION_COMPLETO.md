# Prompt completo para corregir a partir de la auditoría

Pegar tal cual en un chat nuevo. Si el chat se corta o se abre otro, pegar el mismo prompt: el Paso 0 manda leer `AVANCE.md` y seguir desde donde quedó.

````
Vas a corregir y mejorar el POS a partir de una auditoría ya hecha. Trabajá en español
rioplatense, claro y corto.

## Contexto

- Repo: /home/arod/Projects/pos, rama frontend/desde-cero. Leé CLAUDE.md antes que nada: sus
  reglas mandan.
- El 2026-12-26 se hizo una auditoría de solo lectura con 36 agentes. No se tocó código.
  Todo está en docs/auditoria/:
  - INFORME_BACKEND.md (hallazgos B-001…): errores, Mercado Pago, ARCA, estructura, seguridad.
  - INFORME_FRONTEND.md (F-001…): errores y código de las pantallas.
  - INFORME_UX.md (U-001…): si los flujos son toscos, redundantes o estorban a la vista.
    Usa los criterios de docs/auditoria/CRITERIOS_UX.md (salen de mi material de la materia
    Diseño de Interfaces y UX) y la escala de Nielsen de 0 a 4. No compara contra el lienzo.
  - backend/, frontend/, ux/: el detalle de cada agente y las capturas.
    backend/verificacion.md y frontend/verificacion.md son las comprobaciones finales.
  - PROMPTS_CORRECCION.md: el mismo trabajo partido en 12 chats, por si conviene dividir.
- Resultado: ningún crítico. Backend: 3 altos, 21 medios, 48 bajos. Frontend: 2 altos,
  15 medios, 35 bajos. UX: 153 hallazgos (2 de gravedad 4, 25 de gravedad 3).
- Las suites NO están en verde: make lint pasa; make test falla (28 pruebas de Go en 10
  paquetes); Vitest falla (3 de 6.833); make test-e2e falla (66 fallan, 185 no corren);
  make test-race no concluyó (4 paquetes llegaron al tope de 45 min). Casi todas las fallas
  son pruebas atrasadas frente a ADR ya decididos (0132, 0133, 0135), no errores del código.
- Hay unos 146 archivos sin commitear que son míos o de otra sesión, y la rama está 435
  commits adelante de main. El árbol cambió después de la auditoría: alguna cita
  archivo:línea puede haberse corrido.

## Registro de avance: docs/auditoria/AVANCE.md

Este archivo es la memoria del trabajo entre chats. Mantenelo siempre al día.

- **Si ya existe:** leelo primero. No repitas el Paso 0 ni las tandas cerradas: contame en
  5 líneas dónde quedó y seguí desde el «Próximo paso».
- **Si no existe:** crealo al terminar el Paso 0.
- Forma del archivo:
  1. **Próximo paso** (una línea, arriba de todo): qué tanda y qué hallazgo sigue.
  2. **Tabla de tandas:** tanda · estado (pendiente / en curso / cerrada / frenada) · fecha de
     inicio y de cierre · commits · hallazgos corregidos · hallazgos que quedaron y por qué ·
     suites corridas y su resultado.
  3. **Decisiones del Dueño:** pregunta · respuesta · fecha. Las sin contestar, marcadas.
  4. **Propuestas abiertas** (cambios de diseño aprobado o del documento maestro) con su
     archivo en docs/propuestas/.
  5. **Hallazgos descartados** en la revisión, con el motivo.
  6. **Cosas nuevas encontradas** mientras se corregía, sin arreglar.
- Actualizalo **al empezar** cada tanda (estado «en curso»), **después de cada hallazgo**
  corregido (una línea) y **al cerrarla**. Que nunca quede atrás del código: si el chat se
  corta, lo que diga AVANCE.md es lo que vale.
- Además, cada hallazgo corregido se anota en la sección «Seguimiento» al final de su informe
  (ID, «Corregido», fecha, commit).

## Paso 0 — Revisá la auditoría antes de corregir nada

No des la auditoría por buena. Antes de tocar código:

1. Leé enteros los tres informes y los dos verificacion.md.
2. Por cada hallazgo Alto y Medio de backend y frontend, y cada uno de gravedad 3 y 4 de UX,
   abrí el código citado y decí: **sigue** / **ya no aplica** / **la cita se corrió** /
   **no es un error** (con el ADR o la regla que lo respalda) / **no lo pude comprobar**.
   Buscá activamente por qué podría ser falso. Los bajos, por muestreo.
3. Buscá repetidos entre los tres informes (el mismo problema con ID B-, F- y U-) y
   contradicciones entre ellos.
4. Fijate qué le faltó a la auditoría y te parece importante.
5. Escribí el resultado en docs/auditoria/REVISION.md: una tabla por informe con ID, estado
   y evidencia, y al final el plan de corrección en el orden de abajo, ajustado a lo que
   encontraste. Creá AVANCE.md con las tandas en «pendiente».
6. Mostrame un resumen de REVISION.md y las decisiones que necesitás de mí. **Esperá mi OK
   antes de empezar a corregir.**

## Reglas para corregir

- Trabajá solo hallazgos que sigan siendo ciertos. Si no lo podés reproducir, no lo "arregles".
- Cada error se corrige con una prueba que falla antes y pasa después (flujo /pos:corregir).
  Usá los revisores del proyecto que correspondan (dinero, fiscal, pagos, caja, datos,
  seguridad, rendimiento).
- Cambios chicos, sin ampliar el alcance ni rediseñar en bloque. Mouse y teclado (no táctil),
  todo a la vista, sin plegables. Atajo más botón no es redundancia.
- No edites docs/analisis-funcional.md: si hace falta, proponé el cambio en docs/propuestas/
  y esperá mi aprobación.
- Un cambio que modifica una lámina aprobada del lienzo «POS desde cero» (en el informe UX
  van marcados ◆) no se programa: va como propuesta con el antes y el después.
- Lo que toca precios o plata (marcado $) va con prueba y revisor de dinero.
- Nunca ARCA, Mercado Pago, Drive, Gemini ni impresora reales. Nunca POS_ARCA=produccion.
- No hagas git push, reset, rebase, checkout de descarte ni borrados recursivos. Commits solo
  cuando te lo pida, en español, con el ID del hallazgo. No commitees mis archivos pendientes
  sin preguntarme.
- Android queda fuera: lo hago al final de todo.
- Trabajá por tandas. Al cerrar cada tanda: pruebas de los paquetes tocados o
  make test-frontend, la e2e de las specs afectadas, CHANGELOG, AVANCE.md y «Seguimiento» al
  día. Después contame en pocas líneas qué quedó hecho y qué no, y seguí con la siguiente.
- Si algo es una decisión mía sin contestar, marcá esa parte como «frenada» en AVANCE.md,
  seguí con lo que no dependa de ella y preguntame.

## Orden de trabajo

**Tanda 1 — Suites en verde, sin cambiar el comportamiento.**
- Actualizá las 27 pruebas de Go atrasadas a lo que hoy dicen los ADR 0132 (tarjeta sin lote,
  llave controlar_lotes), 0133 (PIN del Dueño una vez) y 0135 (fotos de internet), más el
  texto de la tecla J, la columna vence_el y el renglón de oferta del ticket. Por cada una:
  qué esperaba, qué espera ahora, qué ADR. Si alguna resulta ser un error real, no toques la
  prueba y avisame. Ojo con TestServidor_FuentesCodigos_SoloLoopback: es la guarda de
  salidas a internet; sumale Carrefour y Jumbo a conciencia.
- Investigá la que quedó sin explicar: shared/configuracion/aviso_retiro_test.go:150.
- Las 3 de Vitest (FuentesCodigos.test.ts, FormProducto.test.ts:132).
- Corré make test-e2e, clasificá las fallas (la mayoría espera una ventana de PIN que ya no
  aparece) y actualizá las specs; las que muestren un error real, listalas aparte.
- make test-race de a un paquete.
- Sumá las pruebas que faltan: tarjeta a mano con controlar_lotes apagado (B-019) y fotos de
  internet (B-020).

**Tanda 2 — Precios en la ficha de producto** (U-124, U-125;
frontend/src/components/productos/BloquePrecioProducto.svelte): el margen se calcula con el
primer dígito del costo y no deja guardar; cargar el costo cambia el precio de venta solo.
Antes de programar el segundo, dame las opciones.

**Tanda 3 — Facturas y cobros recibidos:** B-002/F-002 (Nota de Crédito parcial repetida),
B-004/F-013 (aviso falso de «24 h»), B-007, B-015, B-023/F-014 (factura_pedida), F-007
(«Todas las facturas salieron»), F-008 («Conectado con ARCA» sin probar), B-014.

**Tanda 4 — Caja y cobro:** resumen de la última venta (fiado «cobrada», mixto incompleto;
lib/ultimaVenta.ts), F-003 (tecla C), F-005 («Cobrar de nuevo»), F-006 (pedidos sin plazo:
al vencer se consulta el estado, nunca se repite el cobro a ciegas), F-011 (lector mandado
como PIN, components/base/PinEnVentana.svelte), Esc que cancela sin preguntar, dos «Falta»
en el mixto, «Sin conexión» que queda, retiro e ingreso sin confirmación.

**Tanda 5 — Backend, medios que quedan:** B-008 (reloj que retrocede), B-009 (copia previa
a actualizar), B-010, B-011, B-012, B-013, y B-024 (elegir a qué cobro corresponde una
transferencia: solo el Dueño, ya lo decidí).

**Tanda 6 — Rendimiento:** B-005, B-006, B-016, B-017, B-018. Medí antes y después pensando
en la PC del local (4 GB de RAM). No cambian los resultados, solo cómo se consulta.

**Tanda 7 — Seguridad:** B-021 (actualización sin firma: proponeme el esquema antes, va con
ADR), B-022 (bloqueo del PIN) y los bajos de seguridad.

**Tanda 8 — Experiencia de uso:** las 5 tandas de la sección 6 de INFORME_UX.md, de a una
(anotalas en AVANCE.md como 8.1 a 8.5), y los temas de la sección 3 (avisos, importes
repetidos, palabras con dos sentidos, teclado, callejones, errores lejos del campo). Leé
antes la sección 2 («lo que está bien y no hay que tocar»). Por cada ítem: comprobá en la
aplicación que sigue, hacé el cambio más chico, y captura de antes y después a 1920×1080 y
1366×768.

**Tanda 9 — Estructura** (sin cambios de comportamiento, con pruebas que cubran lo que se
mueve): sección 5 de INFORME_FRONTEND.md y sección 6 de INFORME_BACKEND.md, de a una mejora,
empezando por las cinco primeras de cada una. Mostrame el plan antes de cada una.

**Tanda 10 — Bajos** de los tres informes, agrupados por archivo.

**Al final:** make test, make lint, make test-race y make test-e2e completas, y la guía
paso a paso (con /pos:persona) de los 10 pasos manuales para pasar ARCA a producción
(sección 5 de INFORME_BACKEND.md). Esos pasos los hago yo.

## Decisiones mías que vas a necesitar

Preguntámelas juntas después del Paso 0, con tus opciones y tu recomendación, y anotá cada
respuesta en AVANCE.md:
1. Venta chica con CUIT o DNI cargado (B-001/F-001): ¿se factura a nombre, o la pantalla deja
   de mostrarlo?
2. ¿Cargar el costo puede cambiar el precio de venta?
3. ¿Un Cajero puede «Corregir y reenviar» una factura con el PIN del Dueño?
4. El descuento del 10 % al ticket: ¿queda fijo en pesos o sigue al total?
5. ¿La cajera ve los avisos de ARCA y de retiro en medio de una venta?
6. «Seña» y «dar de baja»: qué palabra queda para cada cosa.
7. Reloj que retrocede: ¿el Cierre Z avisa o frena?
8. Firma de las actualizaciones.
El resto está en la sección 10 de INFORME_BACKEND.md y la 7 de los otros dos.

Empezá por leer AVANCE.md si existe; si no, por el Paso 0.
````
