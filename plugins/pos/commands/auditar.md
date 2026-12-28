---
description: "Audita una parte del POS (un módulo del backend, un flujo, una pantalla, una sección o la consistencia visual entre pantallas) con los especialistas que corresponden, sin tocar código, y devuelve una lista corta y comprobada de hallazgos para que el Dueño elija qué corregir."
argument-hint: "<parte: cobros | fiscal | caja | backend | pantalla Productos | visual …>"
---
<!-- GENERADO por scripts/agentes/generar.py desde .agents/flujos/auditar.md. No editar a mano: editá la fuente y regenerá. -->

> En Claude Code vos sos el **orquestador** (`.agents/roles/orquestador.md`). Delegá en los subagentes del plugin `pos` (analista-requisitos, arquitecto, qa-pruebas, dev-backend, dev-frontend, revisores, verificador, documentador) con la herramienta de subagentes; los revisores de F4 pueden ir en paralelo.

# Auditar: $ARGUMENTS

Solo lectura: no se corrige nada acá. Una parte por chat.

## 1. Acotar
- Si la parte es enorme («todo el backend», «todo el frontend»), no la hagas de una vez: proponé las tandas (un módulo de `backend/internal/` o una sección del menú por tanda), decí cuál va primero y por qué, y hacé solo esa.
- Sin argumento, preguntá qué parte.
- Buscá la parte con `grep` en `docs/auditoria/AVANCE.md` y `docs/tareas/BACKEND-PENDIENTE.md`: lo ya decidido, descartado o pendiente no se informa como nuevo. Los informes de `docs/auditoria/` son fotos viejas: un dato de ahí se comprueba en el código antes de usarlo.

## 2. Elegir especialistas (los mínimos: de 1 a 3)
| Parte | Roles |
| :--- | :--- |
| Cobros, cuenta corriente, outbox | `revisor-pagos`, `revisor-dinero` |
| Facturas, notas de crédito, ARCA | `revisor-fiscal` |
| Base, migraciones, consultas | `revisor-datos`; lentitud, `revisor-rendimiento` |
| PIN, permisos, claves, instalación | `revisor-seguridad` |
| Orden del código, repetido o sin uso | `auditor-etapa` |
| Una pantalla o una sección | `disenador` (trabajo B) y `revisor-caja` |
| Consistencia visual entre pantallas | `disenador`, con la lista del punto 3 |
| Cómo se usa la caja | `cajero-simulado` |

El encargo de cada uno: la parte exacta (rutas o pantallas), «auditás lo que hay, no un diff», solo lectura, `.agents/plantillas/hallazgos.md` y como máximo 15 hallazgos, los más graves primero.

## 3. Si es algo visible: mirar, no leer
Una auditoría visual hecha solo leyendo código **no vale**.
1. Capturas: `make capturas-diseno CAPTURAS=<carpeta temporal>` (todas las pantallas que cubre; usa el candado de la e2e). Las que no cubre, con un script de Playwright temporal fuera del repo.
2. La misma pantalla del lienzo: `docs/diseno/desde-cero/preview/<Lámina>.png` o `make lienzo PANTALLAS="…" SALIDA=<carpeta temporal>`.
3. Compará a la misma resolución (1920×1080): cada pantalla **contra su lámina** y **contra las otras secciones**. Lista fija: encabezado y título, pestañas, filtros y buscador, tablas (encabezado, alto de fila, números a la derecha), tarjetas, botones (lugar, orden, color, nombre), ventanas, estados vacío, cargando y error, fechas, plata y kilos, espacios y letra.
4. Una diferencia que salió de una decisión posterior a la lámina se marca «decidida» con su número; no es un error.

## 4. Comprobar
Volvé a mirar vos cada hallazgo en el código o en la captura antes de informarlo. Lo que no se pudo comprobar va aparte, como sospecha.

## 5. Informar
- Guardá `docs/auditoria/<AAAA-MM-DD>-<parte>.md` (≤ 120 líneas): qué se miró, hallazgos con prueba (`archivo:línea` o captura), qué está bien y **qué no se revisó**.
- Al Dueño, en palabras simples: los más importantes primero, qué nota el cajero o el Dueño en cada uno y tu recomendación. Plata, facturas o seguridad: avisá enseguida, sin esperar al final.

## 🛑 Parada
El Dueño elige qué se corrige. Un error va con `corregir`; un cambio de diseño, con `disenar` (primero la lámina); un cambio de comportamiento, con `proponer-cambio`. En el informe se anota qué eligió.
