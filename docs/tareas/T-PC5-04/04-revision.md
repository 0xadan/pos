# Revisión — T-PC5-04 (ronda 1)

Revisores: seguridad, datos, alcance.
- IMPORTANTE (datos): `QuitarFoto` ignoraba el resultado del CAS → corregido.
- IMPORTANTE (seguridad): sin tope de tamaño de lo que va a la IA → corregido (24 MiB).
- MAYOR (alcance): faltaban pruebas HTTP de los errores de quitar-fondo → agregadas (`compras_ia/adaptadores/http/fondo_test.go`).
- Aceptados/anotados: la espera del semáforo de decodificación usa `context.Background()`; `orientar` por píxel es lento a 16 Mpx; sin auditoría de subir/quitar (no es RN-21, H5); `FijarFoto` no toca `updated_at`; `Leer` sin tope (nombre validado por patrón y CHECK).
- Sin bloqueantes abiertos. revisor-pruebas (mutaciones) no se corrió por tiempo: queda para el cierre de etapa.

# Revisión F4 — pantalla (modo frontend, 2026-12-17)

Diff: `git diff main..tarea/T-PC5-04 -- frontend` (tandas 1 y 2). La ficha ya se había comparado en 2 rondas durante la tanda 1.

## Alcance (`pos:revisor-alcance`)
Sin bloqueantes. Hace lo pedido (RF-56, RF-63), sin teclas nuevas, sin tocar backend ni maestro; cada punto de «Falta probar en pantalla» tiene e2e. MENOR: nota «Programada» en FRONTEND-PENDIENTE y CHANGELOG (al cierre); dos capturas versionadas por error en `pos-rediseno/T-PC5-04/app/` dentro del repo.

## Caja (`pos:revisor-caja`)
Sin bloqueantes ni importantes. RN-15 cubierto (`hayOtroDialogo()` ignora la lectura con sonido de error; botones del panel con `tabindex=-1` y `mousedown` sin foco). MENOR: (1) `decoding="async"` en la miniatura; (2) nombre largo puede desbordar con altura fija; (3) `fotoUrlPropia` arrastra el cliente de fotos al panel de caja.

## Pruebas (`pos:revisor-pruebas`)
5 mutaciones, 1 viva: aflojar la regex de `fotoUrlPropia` (IMPORTANTE: faltan casos negativos). MENOR: espera fija de 2,5 s para probar que el 429 no reintenta (aceptada, es prueba negativa); specs en modo serial (confirmado).

## Comparación (`pos:disenador`, tanda 2)
CORREGIR: miniatura 2,25em en 1920; nombre a 1em; hueco sin borde; filas estiradas como el dibujo (7,8em) parejas en la pestaña; cifras tabulares en PLU y precio.

## Ronda 1
Todo lo anterior se manda corregir (salvo la espera de 2,5 s, aceptada).

## Resolución
- Ronda 1 (5cd83910): miniatura 2,5em/2,25em (desde 1600 px), nombre 1em/700, hueco sin borde, filas 7,8em parejas, cifras tabulares, `decoding="async"`, nombre largo contenido (e2e), `fotoUrlPropia` a `lib/fotoUrl.ts` con casos negativos (mutación viva muerta), capturas sacadas del repo.
- Ronda 2 (02844dbf): con fotos las filas son `minmax(6.2em, 7.8em)` parejas y se comprimen con muchos pesables (e2e con 10 pesables en 1366). Comparador: OK.
- Aceptado: espera fija de 2,5 s para probar que el 429 no se reintenta.
- Sin bloqueantes ni importantes abiertos.

Revisores: alcance, caja, pruebas, disenador
