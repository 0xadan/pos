# Revisión — T-PC1-17

Commit base: 3689851. Revisores: alcance, dinero, datos, pagos, seguridad, caja.

## Ronda 1
| Revisor | Veredicto | Hallazgos |
| :--- | :--- | :--- |
| revisor-alcance | CAMBIOS | IMPORTANTE: faltan ADR 0018, `CHANGELOG`/`CLAUDE.md` y propuestas al documento maestro (son de F6). IMPORTANTE: desvíos visibles sin aprobar (se presentan en el cierre). MENOR: título de `ESTADO.md` |
| revisor-dinero | APROBADO | MENOR: pesable con precio extremo recorta la columna izquierda; formato de cantidad duplicado con el frontend (anotado para T-PC1-18/22) |
| revisor-datos | APROBADO | MENOR: repartidor con `Politica{}` (PC-3 debe pasarlo a `SinTope` y decidir qué hacer con eventos viejos, incluido `facturar_manual`); MENOR: `vence_en` sin truncar a milisegundos |
| revisor-pagos | CAMBIOS | IMPORTANTE: `descartar` no marca el evento como resuelto; si falla la Tx2 el pulso incierto se reenvía y abre el cajón dos veces. IMPORTANTE: pulso enviado + reinicio antes de `PROCESADO` puede abrir dos veces (a documentar como riesgo aceptado). MENOR: usar `s.ahora()` en la reimpresión |
| revisor-seguridad | APROBADO | IMPORTANTE (decide el Dueño): `prueba-impresora cajon` abre el cajón sin PIN ni auditoría (RN-21). MENOR: aceptar solo dispositivo de caracteres o FIFO en usblp; `paquete.sh` sin `POS_IMPRESORA=falso`; el drenaje no corta con el contexto; `backend/server` sin seguimiento |
| revisor-caja | CAMBIOS | IMPORTANTE: el aviso de falla no suena. IMPORTANTE: un solo lugar para el aviso, el del cajón pisa al del ticket. MENOR: `P` ignorada con pedido en curso, aviso antes de tener `dispositivo`, nombre del test en el plan |

## Qué se corrige ahora
- Pagos 1: `descartar` marca el evento como resuelto y no avisa dos veces (con prueba).
- Caja 1 y 2: sonido de error al llegar un aviso "descartado"; un aviso por objeto (ticket y cajón), con prueba.
- Menores baratos: `s.ahora()` y `vence_en` en milisegundos; usblp solo acepta dispositivo de caracteres o FIFO; `POS_IMPRESORA=falso` en `paquete.sh`.

## Para F6 o para el cierre
- ADR 0018 con: reinicio con pulso ya enviado (riesgo aceptado), `SinTope` y eventos viejos en PC-3, drenaje sin corte por contexto, formato de cantidad duplicado.
- `CHANGELOG`, `CLAUDE.md` y propuestas al documento maestro.
- Decisión del Dueño: `prueba-impresora cajon` sin PIN.
- Desvíos visibles para aprobar en el cierre.

## Ronda 2
- revisor-caja: APROBADO (sonido de falla y un aviso por objeto corregidos, sin regresiones).
- revisor-pagos: APROBADO (`descartar` marca el evento como resuelto; `s.ahora()` en la reimpresión). MENOR nuevo, para el ADR 0018: `podar` borra la marca al vencer `vence_en`, y si la Tx2 falla tras un envío correcto y la espera del outbox pasa la ventana, puede salir un aviso "descartado" falso del ticket (sin efecto físico).
- Resto de menores y decisión sobre `prueba-impresora cajon`: se presentan en el cierre.
