# Análisis — T-PC5-02 Diseñador de imagen

## Tarea (del plan)
> Plantillas de posteo y de Estado, copiar imagen y texto, abrir WhatsApp Web (RF-57, RF-73).
> Acepta: escenario "Publicar una oferta desde la PC" (HU-11) y HU-22 "Oferta en formato Estado".

Marcas: ninguna ([Persona] / [Bloquea] no figuran). Modo `backend`: hay parte de backend chica y casi todo es pantalla.

## En alcance
| ID | Qué pide (resumen) | Parte de esta tarea |
| :--- | :--- | :--- |
| RF-57 | Publicar una oferta: imagen (plantillas 1080×1350) y texto; en PC copiar imagen, copiar texto y abrir WhatsApp Web (PC-5). Compartir en celular es AND-3. | Solo la parte PC |
| RF-73 | Plantilla Estado 1080×1920 además del posteo (PC-5). | Total |
| CU-04 p.2 | Plantillas: oferta única, combo, grilla, fin de semana. El **frontend** dibuja con logo, foto sin fondo, precio y vigencia. | Dibujo = pantalla |
| CU-04 p.3 | La IA propone el texto; el Dueño lo edita. | Ver hueco 1 |
| CU-04 p.4 | PC: "Copiar imagen" + "Copiar texto" + abrir WhatsApp Web. | Pantalla |
| CU-04 p.5 | "Se registra la publicación" (`OFERTA.publicada_en`). | Backend |
| CU-04 excep. | Producto sin foto → plantilla sin foto (o "Tomar foto ahora"). | Plantilla sin foto sí; foto = T-PC5-04 |

Modelo (7.2): `OFERTA.publicada_en` (datetime) e `imagen_path` (string); `OFERTA_ITEM` (producto, cantidad, rol).
No hay RF/RN/CP propio: CP-27 (compartir en celular) es AND-3. Sin CP de PC-5 para esta tarea.

### Escenarios de la etapa en curso
- `@PC-5` HU-11 "Publicar una oferta desde la PC": con la oferta creada, clic en "Copiar imagen", "Copiar texto" y "Abrir WhatsApp Web"; imagen y texto quedan en el portapapeles **en ese orden** y se abre WhatsApp Web. Solo se prueba en pantalla.
- `@PC-5` HU-22 "Oferta en formato Estado": al elegir "Estado" se genera imagen 1080×1920 con foto, precio y vigencia. Solo en pantalla (foto depende de T-PC5-04).
- Fuera de etapa: `@AND-3` HU-11 "Crear y compartir una oferta" (Web Share) y CP-27; `@PC-5` "La oferta se aplica en caja" es T-PC5-01.

## Backend vs. pantalla diferida
**Backend (chico):**
1. Datos para dibujar: lectura de la oferta con sus ítems, nombres de producto, precios (en centavos), vigencia y si hay foto. Es una lectura de lo de T-PC5-01.
2. Texto propuesto: función determinística del dominio (título, precio, vigencia en America/Argentina/Buenos_Aires, `$` con formato argentino), sin IA. El Dueño lo edita en pantalla.
3. Registrar publicación: marcar `publicada_en` (idempotente: repetir no falla; guardar la última fecha o la primera, ver hueco 3). Sin PIN (no es acción RN-21).
Rutas posibles (el arquitecto las fija): `GET /api/ofertas/{id}/publicacion` (datos + texto) y `POST /api/ofertas/{id}/publicada`.

**Pantalla diferida (`FRONTEND-PENDIENTE.md`):** dibujo en canvas de las plantillas (posteo 1080×1350, Estado 1080×1920, variantes única/combo/grilla/fin de semana), logo, selector de plantilla, botones "Copiar imagen" / "Copiar texto" / "Abrir WhatsApp Web" (portapapeles del navegador o Tauri; orden imagen y después texto), edición del texto, estados de error (sin portapapeles, sin internet para abrir WhatsApp Web). Debe ser operable con mouse/táctil (ADR 0028). Teclas: ninguna prevista.

## Fuera de alcance
- Tabla `oferta`, dominio, caja, simulador, piso de margen → T-PC5-01.
- Fotos de productos y quitar fondo → T-PC5-04 (RF-56). Sin foto: plantilla sin foto.
- Carteles A4/PDF (RF-16) → T-PC5-03.
- Texto con IA y borrador del asistente (RF-83, RN-24) → T-PC6-09 (depende de T-PC5-01 a 03). El plan de esta tarea no menciona IA.
- Compartir con Web Share y celular (RF-57 celular, CP-27) → AND-3.
- Envío automático por WhatsApp: no existe (S9), la publicación la pega el Dueño.

## Reglas de CLAUDE.md que aplican
- Dinero en centavos `int64`; el formato `$` es solo de presentación. Fechas en UTC guardadas, mostradas en Buenos Aires.
- Offline primero: dibujar y copiar funcionan sin internet; solo "Abrir WhatsApp Web" lo necesita.
- Red: el backend no consulta nada nuevo; abrir WhatsApp Web lo hace el navegador/Tauri, no el backend.
- Toda función de la PC expuesta por API (la fase Android la reutiliza); interfaz operable con controles gráficos (ADR 0028), capa visual separada de la lógica.
- Backend primero: contrato en `02-plan.md`, anotar pantalla en `docs/tareas/FRONTEND-PENDIENTE.md`; no editar el maestro.
- Mensajes al usuario en español rioplatense. Pruebas citan IDs (`// RF-57`, `// RF-73`).
- No aplican RN-21/PIN, RN-15 (sin modal con campo de código), 11.1 (no imprime), outbox ni hardware.

## Dependencias
- **¿La parte de backend necesita el código de T-PC5-01 (tabla `oferta`, repositorio)? SÍ.** Las dos rutas leen y escriben una oferta real (`publicada_en`, ítems, vigencia, precio), y esos campos y su migración los define T-PC5-01; hoy no hay tabla ni dominio (`backend/internal/ofertas` solo tiene `doc.go`). Inventar un esquema propio chocaría con la migración de T-PC5-01 (números reservados, editar una aplicada está prohibido).
- Solo se puede adelantar, sin dependencia, la función pura del texto propuesto (y sus pruebas de tabla) con una estructura de entrada propia. Aporta poco y se rehace al integrar: conviene esperar a T-PC5-01 y hacerlo todo junto.
- Usa de T-PC5-04 (después) la foto; hasta entonces `tiene_foto=false`.
- Deja preparado: la pantalla del diseñador y la fecha de publicación para el resultado de la oferta (RF-85 b) y T-PC6-09.

## Huecos y preguntas
| # | Pregunta | Opciones | Recomendación | ¿Bloquea? |
| :--- | :--- | :--- | :--- | :--- |
| 1 | ¿El texto propuesto lo arma la IA (CU-04 p.3) en esta tarea? | a) plantilla determinística editable; b) IA vía LLM ahora | a) conservadora; IA llega con T-PC6-09 | no |
| 2 | ¿Se guarda la imagen en el servidor (`imagen_path`)? El maestro dice que el frontend la dibuja y no define subida. | a) no guardar, se dibuja al momento y `imagen_path` queda NULL; b) subir el PNG por API | a) | no |
| 3 | ¿Cuándo se registra la publicación? No hay evento "copiar" en el maestro. | a) al tocar "Abrir WhatsApp Web" o copiar, la pantalla llama al POST; b) botón "Marcar como publicada" | a), con la fecha de la última vez | no |
| 4 | ¿Publicar una oferta en BORRADOR o FINALIZADA? El escenario dice "creada". | a) permitir cualquier estado; b) solo ACTIVA | a) (no hay regla que lo impida) | no |
| 5 | Plantillas "grilla" y "fin de semana": ¿qué muestran? CU-04 las nombra sin definirlas. | a) grilla = oferta con varios ítems, fin de semana = vigencia vie-dom destacada; b) dejarlas para después | a) como variantes del dibujo, a definir en el diseño | no |
| 6 | Logo y datos del comercio en la imagen: ¿de dónde sale el logo? | a) de `config/comercio.json` si existe, sin logo si falta (un dato faltante no imprime su línea) | a) | no |
| 7 | Formato del texto de vigencia ("viernes a domingo") y WhatsApp Web (`https://web.whatsapp.com`). | a) fechas "dd/mm" y "Válido hasta…"; b) días de la semana | a) | no |

## Riesgos
- El orden "imagen y después texto" en el portapapeles depende del navegador/Tauri: se verifica solo en pantalla.
- Cambia el esquema de T-PC5-01 (por ejemplo, el nombre de `publicada_en`): coordinar para no duplicar migración.
