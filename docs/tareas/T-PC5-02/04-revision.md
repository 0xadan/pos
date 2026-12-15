# Revisión — T-PC5-02 Diseñador de imagen

Ronda 1 (diff `91ca488..94c8752`). Revisores: revisor-alcance, revisor-datos, revisor-dinero, revisor-seguridad.

| Revisor | Bloqueantes | Importantes | Menores |
| :--- | :--- | :--- | :--- |
| alcance | 0 | 0 | 5 |
| datos | 0 | 0 | 4 |
| dinero | 0 | 0 | 4 |
| seguridad | 0 | 0 | 3 |

## Menores y qué se hizo
| # | Revisor | Hallazgo | Resolución |
| :--- | :--- | :--- | :--- |
| 1 | alcance | CHANGELOG y FRONTEND-PENDIENTE sin cambios | Se hacen en F6/F7 (FRONTEND-PENDIENTE ya agregada). |
| 2 | datos | `MarcarPublicada` devolvía `ahora` con más precisión que lo guardado | Corregido: se trunca a milisegundos en UTC antes de guardar y devolver. |
| 3 | datos, seguridad | El UPDATE no verificaba filas afectadas | Corregido: exige `RowsAffected == 1`. |
| 4 | datos, seguridad | `FotosDe` hace una consulta por ítem (N+1) | Se acepta: pocos ítems por oferta, pool de lectura. |
| 5 | alcance, datos | `Publicacion` ignora el `ok` de `LeerPublicada` | Se acepta: la oferta ya se leyó en la misma lectura. |
| 6 | dinero | Texto de PRECIO/CANTIDAD sin «/kg» para pesables | Se acepta: el texto es una propuesta editable por el Dueño (CU-04 p.3); no se agrega regla que el maestro no define. |
| 7 | dinero | `nulable` convierte 0 en `null` | Se acepta: igual que `GET /api/ofertas/{id}`; la validación de la oferta exige precio > 0 (CHECK de 0039). |
| 8 | dinero | CRUZADA con descuento 0 o cantidades ≤ 0 | Imposible: los CHECK de 0039 lo impiden. |
| 9 | alcance | Primer ítem en CANTIDAD sin mirar el rol | Se acepta: CANTIDAD tiene un solo ítem con rol ITEM (dominio de T-PC5-01). |
| 10 | seguridad | `errSinPublicacion` → 500 genérico; validar ruta de foto | `m.fallo` responde 500 genérico; la ruta de foto no cambió en esta tarea. |

Sin pendientes abiertos. No hace falta ronda 2.
