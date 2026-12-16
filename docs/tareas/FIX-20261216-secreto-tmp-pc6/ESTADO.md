# Estado — prueba intermitente del PIN en la salida (cierre de PC-6)

Fase actual: cerrada — Dueño delegado APROBADO (flujo corregir) · rama `corregir/pc-6-5` · carril c1 · motor claude

## Qué era
En el `make test` final del cierre de PC-6 (main `3066454f`) fallaron juntas `TestActualizarGuardia_ExitoYRechazos` (FIFO estado) y `TestCierreZ_FraseCargadaUnaVez` (log del servidor) con «expuso un secreto ("7391")». Repetidas solas, pasan. Causa: `verificarSinSecretosEnSalida` (`backend/cmd/server/actualizacion_test.go`) busca el PIN de prueba `7391` como subcadena en todo el texto, y ese texto trae rutas de la carpeta temporal (`LISTO <ruta del backup>`, rutas en el log). Los nombres temporales son al azar (`mktemp pos-test.XXXXXX` de `tmp-rapido.sh`, `t.TempDir()`) y a veces traen esos 4 dígitos. No es una fuga: es la prueba.

## Prueba (roja primero)
Con `TMPDIR=GOTMPDIR=$TMPDIR/rojo-x7391x` las dos pruebas fallan siempre, con el mismo mensaje que en `make test`. Con el arreglo, verdes. Prueba de tabla nueva `TestExponeSecreto_IgnoraRutasTemporales` (`secretos_salida_test.go`): ruta temporal con los dígitos → no es fuga; PIN suelto, PIN después de la ruta o en otra ruta → sí. Mutación (volver a `strings.Contains` sin filtro): la prueba nueva queda roja.

## Arreglo (solo pruebas, 2 archivos)
`exponeSecreto` saca primero las rutas que cuelgan de `os.TempDir()` y `GOTMPDIR` (hasta un espacio, comilla o `<>`) y recién después busca el secreto. El código del programa no cambia.

## Verificación (sobre `07b7cead`)
- `make test` ✅ 5 min 21 s: Go 105 paquetes `ok`, 0 FAIL; Vitest 122 archivos / 3669; medir-ram, instalación y kit ok.
- `make lint` ✅ (vet, staticcheck, eslint, svelte-check 0/0).
- Con `TMPDIR=GOTMPDIR=…/rojo-x7391x`: las dos pruebas que fallaban, verdes. Guardarraíles: 0 errores (1 aviso de CHANGELOG en el commit de la ronda, ya cubierto por el primero).

## Revisión
`04-revision.md`: seguridad (con alcance), 2 rondas; el IMPORTANTE de la ronda 1 y los menores, aplicados.

## Dueño delegado
APROBADO: reprodujo el rojo con una copia de `main` y `TMPDIR=…/x7391x` («FIFO estado» y «log del servidor» expusieron «7391») y el verde en la rama; leyó la expresión regular. Costo aceptado: un secreto como segmento de una ruta dentro de la carpeta temporal no se vería (solo la prueba; el programa no arma rutas con el PIN ni la frase).
