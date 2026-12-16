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

## Tanda B (dev-backend) — en verde
- `cmd/server/diagnostico.go`: `runDiagnostico` (uso/config inválidos → 2; `imprimir` agrega el renglón «Página de prueba»; 0/1 por `Informe.Codigo`) y `cargaSintetica.Medir`: carpeta `.diagnostico-*` en `DirDatos` (restos previos borrados; `defer RemoveAll`), `config/*.json` copiados, entorno propio con las cuatro `POS_DIR_*` adentro y todo falso (sin heredar `POS_*`), `inicializar` + `FijarPINDueno` con PIN aleatorio en memoria, `run` en el mismo proceso (`127.0.0.1:0`), emparejar, import StarPOS real (CSV de 4.000 EAN-13 válidos), apertura, 50 escaneos, búsquedas `articulo` (exacto y prefijo), `nombre` (palabra y con error de tipeo) y `referencia` (1 calentamiento + 10, peor), RSS(self), apagado y `AbrirExistenteSinMigrar` sobre la base temporal con 20 × `BuscarActivoPorCodigoBarra`. `Productos` sale de `count(codigo_barra)`; si no son 4.000 o el ticket no tiene 50 → error de carga. Plazo total 2 min.
- `pruebaimpresora.go`: extraída `enviarPaginaPrueba(ctx, cfg, stderr)` (mismos mensajes y comportamiento); `prueba-impresora` y su rama `cajon` siguen igual.
- `main.go`: `case subcomandoDiagnostico` (Sistema `linux`, `cargaSintetica`, `reloj.Sistema`; sale con el código) y `txtUso`.
- Desvíos: ninguno. `internal/shared/diagnostico` sin cambios. Pruebas sin tocar.
- Tiempos: carga real ≈ 10 s (init de base 1,2 s, import 2,3 s, apertura + 50 escaneos 0,8 s, búsquedas 1,4 s); `CargaReal` + `SoloLee` ≈ 21 s en total, en el borde del umbral de ~20 s; no se bajaron repeticiones (las búsquedas son solo 1,4 s de los 10).
- Verde: `go test ./cmd/server/` (ok, 236 s) y `./internal/shared/diagnostico/...`, `go vet ./...`, `staticcheck`, `gofmt -l` limpios. Una corrida previa del paquete completo falló una vez (sin identificar la prueba; tenía carga de otras corridas) y la repetición pasó: posible prueba sensible a tiempos ajena a esta tanda.

## Ronda 1 de F4 (dev-backend)
- `adaptadores/linux/sistema_test.go` (`TestSistemaLinux`, `Raiz` en `t.TempDir()`): Stat, PuedeLeer/Escribir, Leer a 64 KiB, Listar, Espacio, EscribirPrueba sin restos, RSS, Ejecutar (fuera de lista, `ErrSinComando`, sin PATH ni `POS_*` heredados).
- `chequeos_test.go`: filas nuevas (impresora sin ruta y con Stat sin permiso, `/proc/modules` ilegible, ruta de datos que no es carpeta, carpeta de backups ilegible). `TestInforme_SinSecretos` ya sembraba `Environment=POS_ARCA=homologacion POS_MP_TOKEN=MARCA-MP-TOKEN` y comprobaba la marca: sin cambios.
- `ChequearModoARCA` vs `arcaDe`: `TestDiagnostico_ModoARCAIgualQueArcaDe` (cmd/server) recorre homologacion, produccion, falso, vacío y otros; el dominio sigue sin importar cmd/server.
- `sistema.go`: los comandos se buscan solo en `DirsBin` (por defecto `/usr/bin`, `/bin`, `/usr/sbin`, `/sbin`), con `Env = PATH seguro + LC_ALL=C`.
- `cmd/server/diagnostico.go`: si el contexto se cancela antes de «listo», se para el servidor y se espera `fin` (15 s) antes del `RemoveAll`. Restos `.diagnostico-*`: `limpiarRestosDiagnostico` borra solo directorios (Lstat, sin enlaces ni archivos) con más de 10 min (los más nuevos pueden ser de otra corrida en curso; evita un candado permanente en DirDatos). `TestDiagnostico_CargaReal` ahora envejece su resto sembrado.
- Desvíos justificados del plan: umbrales en `puertos.go` (no `umbrales.go`: son constantes del puerto, usadas por chequeos e informe); la carga sintética en `cmd/server/diagnostico.go` (no `diagnostico_carga.go`: comparte `run`/helpers del paquete main y el archivo del subcomando).
- Ronda posterior a F5: motivo de la falla de la carga (`ErrConfigCarga`, plazo) en RAM y búsqueda; prueba en `TestRAMYBusqueda`.
