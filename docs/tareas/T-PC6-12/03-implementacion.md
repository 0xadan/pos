# Implementación — T-PC6-12

## Tanda A (dominio) — pruebas en rojo
- Pruebas: `backend/internal/shared/diagnostico/chequeos_test.go` (12 de tabla: Impresora, ReglaUdev, Grupos, CUPS, Permisos, Reloj, EspacioYEscritura, RAMYBusqueda, UltimoBackup, UPS, ModoARCA, ParsearUnidad) e `informe_test.go` (6: dos goldens, Codigo, Diagnosticar_OrdenYUnidad, SinUnidad, SinSecretos). Goldens: `testdata/informe_ok.txt`, `testdata/informe_fallas.txt`.
- Esqueletos no-test: `puertos.go` (puertos, tipos, umbrales), `chequeos.go` e `informe.go` (devuelven vacío), y el `Sistema` falso completo en `adaptadores/falso/sistema.go`.
- Rojo: las 18 pruebas fallan por aserción (etiqueta/marca/detalle vacíos, texto "" distinto del golden). Compila y no hay panics.
- Decisiones de formato que fija el golden: marcas `✅ OK␣␣␣␣␣`, `❌ FALLA␣␣`, `⚠ AVISO␣␣`; resumen `Resultado: N OK, N fallas|falla, N avisos|aviso.` (0 y 2+ en plural) sin línea en blanco; `· sin unidad pos.service` después del usuario del servicio; hora en Buenos Aires (UTC−3 fijo).
- Puerto ampliado respecto del plan: `Sistema.UIDDe(usuario)` (para comparar dueños de carpetas).
- Pendiente: `adaptadores/linux/sistema_test.go` y las de `cmd/server` (tanda B).

## Tanda A (dominio) — en verde
- `chequeos.go` e `informe.go` implementados; `go test ./internal/shared/diagnostico/...` 18/18 en verde, `go vet` y `staticcheck` limpios.
- Adaptador real `adaptadores/linux/sistema.go` (sin dependencias nuevas): `syscall.Access`/`Statfs` de la biblioteca estándar (`x/sys` está en `go.mod` solo como indirecta, no se la promovió). `Raiz` se antepone a todas las rutas de archivos (por defecto `/`), salvo `/proc/<pid>` de `RSS`. `Ejecutar`: lista cerrada (`systemctl`, `timedatectl`, `lpstat`), plazo 5 s, solo stdout, tope 64 KiB. `EscribirPrueba`: `CreateTemp` + `fsync` + `Remove` en `defer`.
- Desvíos: ninguno respecto del plan. `BuenosAires` (UTC-3 fijo, sin tzdata) vive en `informe.go`. Los mensajes de falla no repiten salida de `lpstat`, valores de `POS_ARCA` inválidos, ni la línea `MONITOR`.
- Observación: `gofmt -l` marca `chequeos_test.go` (alineación); no se tocó.
- Pendiente: `adaptadores/linux/sistema_test.go` (tanda B).

## Tanda B (integración, cmd/server) — pruebas en rojo
- `backend/cmd/server/diagnostico_test.go`: `TestDiagnostico_CargaReal` (4.000/50, RSS y tiempos > 0, sin restos, borra `.diagnostico-viejo`, no hereda `POS_DIR_*`/`POS_MP`/`POS_EAN`/`POS_DRIVE` del proceso), `_SoloLee` (4 carpetas separadas idénticas, sin `impresora-falsa.bin`, sin marcas de `clave-datos`/token), `_Imprimir` (golden `pagina-prueba.bin`, sin `ESC p`, renglón ✅), `_Imprimir_Falla` (❌, código 1), `_Uso` (5 casos → 2; `txtUso` menciona `diagnostico`), `_FallaDeCarga` (código 1, `Medir(DirDatos, DirConfig)`).
- Esqueleto `backend/cmd/server/diagnostico.go`: `runDiagnostico` devuelve -1 y `cargaSintetica.Medir` devuelve «sin implementar». `main.go` sin tocar.
- Rojo: todas fallan por aserción (código -1, «sin implementar», `txtUso` sin `diagnostico`). Compila.
- Contrato fijado: `Carga.Medir(ctx, dirTrabajo=DirDatos, dirConfig=DirConfig)`.
- Duración de la carga real: sin medir (esqueleto); `CargaReal` y `SoloLee` la corren las dos (2×). Si pasa de ~20 s, que dev la acote (menos repeticiones por consulta), sin `testing.Short`.
