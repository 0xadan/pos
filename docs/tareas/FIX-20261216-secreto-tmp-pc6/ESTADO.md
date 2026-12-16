# Estado — prueba intermitente del PIN en la salida (cierre de PC-6)

Fase actual: F5 — verificación · rama `corregir/pc-6-5` · carril c1 · motor claude

## Qué era
En el `make test` final del cierre de PC-6 (main `3066454f`) fallaron juntas `TestActualizarGuardia_ExitoYRechazos` (FIFO estado) y `TestCierreZ_FraseCargadaUnaVez` (log del servidor) con «expuso un secreto ("7391")». Repetidas solas, pasan. Causa: `verificarSinSecretosEnSalida` (`backend/cmd/server/actualizacion_test.go`) busca el PIN de prueba `7391` como subcadena en todo el texto, y ese texto trae rutas de la carpeta temporal (`LISTO <ruta del backup>`, rutas en el log). Los nombres temporales son al azar (`mktemp pos-test.XXXXXX` de `tmp-rapido.sh`, `t.TempDir()`) y a veces traen esos 4 dígitos. No es una fuga: es la prueba.

## Prueba (roja primero)
Con `TMPDIR=GOTMPDIR=$TMPDIR/rojo-x7391x` las dos pruebas fallan siempre, con el mismo mensaje que en `make test`. Con el arreglo, verdes. Prueba de tabla nueva `TestExponeSecreto_IgnoraRutasTemporales` (`secretos_salida_test.go`): ruta temporal con los dígitos → no es fuga; PIN suelto, PIN después de la ruta o en otra ruta → sí. Mutación (volver a `strings.Contains` sin filtro): la prueba nueva queda roja.

## Arreglo (solo pruebas, 2 archivos)
`exponeSecreto` saca primero las rutas que cuelgan de `os.TempDir()` y `GOTMPDIR` (hasta un espacio, comilla o `<>`) y recién después busca el secreto. El código del programa no cambia.
