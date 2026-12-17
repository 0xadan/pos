# Cierre — T-PC5-02 Diseñador de imagen

## Qué se hizo
- Backend de la publicación de ofertas: `GET /api/ofertas/{id}/publicacion` (título, precio en centavos, vigencia escrita en hora de Buenos Aires, foto o sin foto, texto propuesto por plantilla) y `POST /api/ofertas/{id}/publicada` (guarda `oferta.publicada_en`). Solo Dueño (Cajero, 403).
- Texto y vigencia como funciones puras en `ofertas/dominio/publicacion.go`, con pruebas de tabla.
- Sin migración, sin red nueva, sin IA, sin ADR (no hubo decisión técnica nueva). Documento maestro sin cambios.
- Revisión ronda 1 sin pendientes abiertos; `make test` y `make lint` en verde.
- Plan: casilla sin tildar, marcada «cerrada salvo [Frontend]». Entrada de la pantalla en `docs/tareas/FRONTEND-PENDIENTE.md` (línea 135).

## Qué quedó fuera
- Pantalla «Publicar» dentro de Ofertas: selector de formato y plantilla, vista previa en canvas, «Copiar imagen», «Copiar texto», «Abrir WhatsApp Web» y «Publicada el dd/mm hh:mm». Va en modo frontend, después del diseño aprobado.
- Prueba en pantalla de HU-11 y HU-22 (`@PC-5`), diferida con la pantalla.
- Variantes «grilla» y «fin de semana» y avisos de borrador o no vigente: a definir en el diseño.
- Texto con IA: lo hace T-PC6-09.

## Entrada de CHANGELOG
```markdown
- T-PC5-02: **datos para publicar una oferta** (solo por dentro; la pantalla «Publicar» dentro de Ofertas llega después). …
```
(Entrada completa en `CHANGELOG.md`, sección «Sin publicar», Agregado.)

## Mensaje de commit propuesto
```text
T-PC5-02: datos de publicación de ofertas (backend)

Expone los datos para dibujar una oferta en posteo y Estado, con texto
propuesto por plantilla y registro de publicada_en. La pantalla queda
en FRONTEND-PENDIENTE.md.

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
```

## Pasos [Persona]
- (ninguno)

## Aprobación
- Dueño delegado aprobó el cierre (2026-12-15) · Commit: el de cierre en `tarea/T-PC5-02`, integrado con `carril.sh integrar`

## Pantalla (modo frontend, carril c1, 2026-12-17)
- Botón «Publicar» en Ofertas (filas vigentes y ficha activa) abre `components/publicar/ModalPublicar.svelte`: formato Posteo 1080×1350 o Estado 1080×1920; cuatro plantillas (Oferta única, Combo, Grilla, Fin de semana); vista previa dibujada en el lienzo; texto editable que arranca con `texto_propuesto` («¡Oferta! <título>» y la vigencia); «Copiar imagen», «Copiar texto», «Abrir WhatsApp Web» y «Publicada el dd/mm hh:mm» (hora de Buenos Aires).
- Diferencias deliberadas del Dueño delegado: colores fijos de la pieza en `lib/publicar/paleta.ts` (es la imagen exportada, no la interfaz); nombre en el círculo cuando el producto no tiene foto; combo de 3 o más con el círculo achicado; «No se pudo copiar el texto.» si falla el portapapeles; POST fallido sin aviso ni insignia; «Cargando» sin dibujo.
- Avisos: oferta en borrador o no vigente («Esta oferta no está vigente.»); una oferta terminada no se marca como publicada (409 `oferta_finalizada`); sin internet solo falla «Abrir WhatsApp Web».
- Revisión de la pantalla: 2 rondas (alcance, caja, dinero, seguridad, disenador); 1 bloqueante (lector con el modal de la lista) y 6 importantes corregidos. Detalle en `04-revision.md`.
- Verificación (`05-verificacion.md`): `make test` verde (Go 105 paquetes, kit 77, Vitest 4289); `make lint` verde; `make test-e2e` suite entera 575 pasadas; trazabilidad 4/4 (HU-11 y HU-22 en `e2e/publicar.spec.ts`).
- Sin teclas nuevas. Documento maestro sin cambios.
- Pasos [Persona] (pantalla): al instalar, probar en Tauri que el portapapeles lleva la imagen PNG y que «Abrir WhatsApp Web» abre el navegador. `navigator.onLine` no detecta una LAN sin salida a internet.

### Mensaje de commit
`T-PC5-02: pantalla Publicar de Ofertas (diseñador de imagen)`
