# Revisión — T-PC1-20 (ronda 1)

Revisores: alcance, dinero, datos, caja, seguridad. Sin BLOQUEANTES.

| # | Rev. | Sev. | Hallazgo | Resolución |
| :-- | :-- | :-- | :-- | :-- |
| 1 | caja | IMPORTANTE | Consulta EAN sin corte propio en el frontend (`api.ts`, `ModalProductoRapido`): una respuesta tardía mueve el foco a Costo | Corregir: `AbortSignal.timeout(~4 s)` → `sin_conexion`; foco a Costo solo si sigue en Nombre/Marca |
| 2 | caja | IMPORTANTE | `existe_producto` se ignora en el alta rápida de la caja | Corregir: avisar "Ese código ya existe" |
| 3 | seguridad | IMPORTANTE | OFF: Marca/Cantidad/Nombre sin tope por campo; la caché (16 KiB) puede fallar y reconsultar siempre | Corregir: recortar a 100 runas + prueba con campo de 200 KiB |
| 4 | seguridad | IMPORTANTE | OFF: no se limpian controles ni UTF-8 inválido | Corregir en el mismo lugar |
| 5 | datos | MENOR | Filas con antes = después cuentan como cambiadas; todas iguales → no da `nada_para_aumentar` | Corregir: `calcularLote` salta filas sin cambio |
| 6 | caja | MENOR | Catch de red del modal sin aviso | Corregir (aviso de sin conexión) |
| 7 | dinero | MENOR | Aviso "redondeado a $0" con múltiplo 0 (`FormProducto.svelte`) | Corregir |
| 8 | dinero | MENOR | `$` sin tope propio en `validarValor` | Corregir: tope `MaxImporteCentavos` con mensaje propio |
| 9 | seguridad | MENOR | Redirecciones por defecto del cliente OFF | Corregir: solo https y mismo host |
| 10 | datos | MENOR | Comentario de 0010 inexacto (recursive_triggers) | Aclarar en el ADR 0021 (F6); migración no se edita |
| 11 | datos | MENOR | Filtro marca/texto de la lista: minúsculas solo ASCII (Ñ/acentos); aumento usa EqualFold | Aceptado como deuda: el aumento nunca incluye menos; se anota en el ADR |
| 12 | caja | MENOR | Atribución OFF solo texto en el modal de la caja; sin e2e | Aceptado (la ODbL pide atribución; hay prueba unitaria) |
| 13 | alcance | MENOR | Desvíos visibles al Dueño sin ver | Se listan en la parada de cierre |

Ronda 1 cerrada: caja y seguridad re-revisaron OK; menores 14 y 15 de seguridad corregidos. Pendiente para F6: ADR 0021 (aclarar comentario 0010, deuda minúsculas ASCII en filtro de lista).
