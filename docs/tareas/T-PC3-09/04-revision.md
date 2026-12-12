# Revisión — T-PC3-09 (ronda 1)

Revisores: alcance, fiscal, dinero, datos, pruebas (41 mutantes, 3 vivos), seguridad, caja. 0 bloqueantes.

| # | Rev. | Sev. | Hallazgo | Resolución |
| :-- | :-- | :-- | :-- | :-- |
| 1 | datos | IMPORTANTE | Índice `comprobante_fiscal_tope` no sirve a la consulta real; EXPLAIN de la prueba usaba otra consulta | Corrección ronda 1 (backend): EXPLAIN de la consulta exacta + índice ajustado |
| 2 | datos/fiscal | IMPORTANTE/MENOR | `created_at` UTC−3 fijo vs `fecha_cbte` BA; sin prueba en el borde | Prueba a las 02:30Z + suposición escrita (ADR 0046) |
| 3 | caja | IMPORTANTE | `C` preseleccionada en el sugerido sin mirar rubros | Corrección frontend: solo si cubre los rubros |
| 4 | pruebas | IMPORTANTE | `avisoNivelCuit` sin pruebas (3 mutantes vivos) | Prueba de tabla |
| 5 | caja | IMPORTANTE | El sugerido gana a la integrada de otro CUIT | Sin cambio: lo aprobó el plan (RN-16, Dueño delegado); va al CHANGELOG |
| 6 | dinero/caja | MENOR | `textoPorcentajePB` con pb negativo; AvisoTope clave sin turno; razón social | Corrección frontend |
| 7 | datos/dinero/fiscal | MENOR | Reloj unificado, CHECK de vigencia, comentarios de 128 bits, desborde en `porcentajeAlMenos` | Corrección backend |
| 8 | seguridad | MENOR | Validar datos antes del PIN; bloqueo por PIN solo en PC-4 | Sin cambio (aceptado) |
| 9 | alcance | MENOR | `03-implementacion.md` sin algunos desvíos; falta F5/F6 | F5/F6 |
| 10 | fiscal | MENOR | Preselección por rubro del sugerido | `docs/ideas.md` |

## Ronda 2
- datos: APROBADO (índice + consulta UNION ALL equivalentes, sin doble conteo, 0030 solo hacia adelante; el desplazamiento −3 h pasó al ADR 0046).
- caja y pruebas: APROBADO. Menores aceptados sin cambio: `AvisoTope` fija la clave una vez (se remonta al cambiar de turno); sin prueba para `cuentas[].cuit` ausente (el backend siempre lo manda); `comprobante_fiscal_tope_sin_fecha` se recorre, no se busca por rango (índice parcial chico).
- 0 bloqueantes, 0 importantes abiertos. Mutación a mano de la ronda 2 no se pudo ejecutar (permiso denegado en /tmp): quedó verificada por lectura; la ronda 1 hizo 41 mutantes.
