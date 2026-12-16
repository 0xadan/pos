# Revisión — prueba intermitente del PIN en la salida (cierre de PC-6)

Revisores: alcance, seguridad

Diff: `git diff main..corregir/pc-6-5` (solo pruebas de `backend/cmd/server`, CHANGELOG y registro).

## Ronda 1 (revisor-seguridad, también alcance)
- Alcance: sin hallazgos; solo pruebas, maestro sin tocar.
- IMPORTANTE: el filtro `raiz[^\s"'<>]*` se comía todo hasta el próximo espacio; `ruta,pin=7391`, `ruta;7391`, `ruta&pin=7391` o `ruta:7391` escondían una fuga. → **Aplicado:** solo segmentos `[A-Za-z0-9._+-]` después de la raíz, con límite (`/` o fin); el carácter que corta la ruta se conserva; casos nuevos con `,`, `;`, `&`, `:`.
- MENOR: raíz relativa (`GOTMPDIR=.`) → **aplicado** (`filepath.IsAbs`). MENOR: raíz sin límite (`/tmpfoo7391`) → **aplicado** (caso en la prueba). MENOR: dejar escrito el costo aceptado → **aplicado** (comentario).

## Ronda 2
- Sin bloqueantes ni importantes. MENOR: el carácter de corte multibyte se conservaba a medias → **aplicado** (grupo de captura `${1}`, caso `→7391`). MENOR: `/tmp/x.7391` o `/tmp/x-7391` siguen ocultos dentro de un nombre temporal: costo aceptado y escrito.

## Mutación
Volver a `strings.Contains(texto, secreto)` deja rojos 4 casos de `TestExponeSecreto_IgnoraRutasTemporales`.
