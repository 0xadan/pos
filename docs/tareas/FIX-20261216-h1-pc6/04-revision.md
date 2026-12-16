# Revisión — H1 de AUDITORIA-PC-6

Revisores: alcance, datos

- **datos:** 0 BLOQUEANTE / 0 IMPORTANTE. Arreglo correcto (`CategoriaEn` con `ejecutorLectura`); sin otras lecturas anidadas en el camino de `ProductosParaOferta` ni en los `EnLectura` de `ofertas/servicio`. Mutación en copia (volver a `Categoria`): los 3 casos fallan con `context deadline exceeded` (10,4 s); con el arreglo pasa (5,8 s). MENOR: el combo de la prueba no afirma que sus productos no tienen margen propio (el caso `yogures` sí lo cubre en los tres pedidos) → no se toma.
- **alcance:** 0 BLOQUEANTE / 0 IMPORTANTE. Mínimo, sin funciones nuevas, maestro y plan sin tocar. MENOR: la auditoría pedía 5 llamadas concurrentes; ocupar 3 lectoras prueba lo mismo de forma determinista → no se toma. MENOR: «Verificación» del ESTADO sin completar → tomado. MENOR: prefijo del CHANGELOG → tomado («Auditoría PC-6 (H1)»).
