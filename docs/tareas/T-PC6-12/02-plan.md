# Plan — T-PC6-12 Diagnóstico para la puesta en marcha

Estado: **borrador**

## Resumen (lo que ve el Dueño)
En la PC del local corre `pos-server diagnostico` (como el usuario del servicio) y lee un informe de 13 renglones con ✅/❌/⚠: impresora, udev, grupos, CUPS, carpetas y permisos, reloj, espacio, escritura en disco, RAM del backend y búsqueda con 4.000 productos y un ticket de 50 ítems, último backup, UPS y modo de ARCA. No cambia nada del sistema, no usa internet, no abre la base del local y no imprime salvo `diagnostico imprimir`. Sale 0 si no hay ❌ y 1 si hay alguno. Se prueba con un `Sistema` falso y carpetas temporales: una prueba por cada ❌ posible y una que busca secretos sembrados en el informe.

## Archivos
| Archivo | N/M | Para qué |
| :--- | :--- | :--- |
| `backend/internal/shared/diagnostico/puertos.go` | nuevo | Puertos `Sistema` y `Carga`, tipos `InfoArchivo`, `Unidad`, `Medicion`; `ErrSinComando`. |
| `backend/internal/shared/diagnostico/chequeos.go` | nuevo | Los 13 chequeos puros (entrada: `Sistema`, `Medicion`, rutas, reloj) → `Resultado{Marca, Etiqueta, Detalle}`. |
| `backend/internal/shared/diagnostico/umbrales.go` | nuevo | Constantes: RSS 100 MiB, búsqueda 50 ms, SQLite 10 ms, escritura 250 ms (1 MiB + fsync), libre 5 GiB y 10 %, backup viejo 48 h. |
| `backend/internal/shared/diagnostico/informe.go` | nuevo | Arma el texto (formato abajo) y el código de salida. |
| `backend/internal/shared/diagnostico/adaptadores/linux/sistema.go` | nuevo | `Sistema` real: `os.Stat`, `syscall.Access`, `syscall.Statfs`, `os/user`, lectura acotada (64 KiB) bajo una `raiz` (por defecto `/`), `exec.CommandContext` con lista cerrada (`systemctl`, `timedatectl`, `lpstat`) y 5 s, escritura temporal con fsync y borrado en `defer`. |
| `backend/internal/shared/diagnostico/adaptadores/falso/sistema.go` | nuevo | `Sistema` falso en memoria (archivos, modos, dueños, salidas de comandos, espacio, duración de escritura) para las pruebas. |
| `backend/cmd/server/diagnostico.go` | nuevo | `runDiagnostico(ctx, getenv, args, sis, carga, reloj, stdout, stderr) int`; arma rutas desde `config.Cargar`; `imprimir` reusa la página de prueba. |
| `backend/cmd/server/diagnostico_carga.go` | nuevo | `Carga` real: servidor real en el mismo proceso sobre una carpeta temporal (ver Diseño). |
| `backend/cmd/server/pruebaimpresora.go` | modif. | Extraer `enviarPaginaPrueba(ctx, cfg) (ruta string, columnas int, err error)` de `runPruebaImpresora`, sin cambiar su comportamiento. |
| `backend/cmd/server/main.go` | modif. | `case "diagnostico"` → `os.Exit(runDiagnostico(...))`; `txtUso` suma `diagnostico [imprimir]`. |
| `backend/internal/shared/diagnostico/*_test.go`, `adaptadores/linux/sistema_test.go`, `cmd/server/diagnostico_test.go` | nuevos | Ver «Plan de pruebas». Goldens en `backend/internal/shared/diagnostico/testdata/`. |
| `CHANGELOG.md`, `CLAUDE.md` (1 renglón en «Hardware»), `docs/decisiones/<ADR>-diagnostico-puesta-en-marcha.md` | modif./nuevo | Registro del comando, umbrales y carga sintética. |

## Diseño
- **Módulo:** `shared/diagnostico` (transversal de operación; no es de ningún dominio de negocio). No importa adaptadores ni `cmd/server`.
- **Puerto `Sistema`** (real `linux`, falso `falso`): `Stat(ruta) (InfoArchivo, error)` (existe, dir, dispositivo de caracteres tras seguir enlaces, modo, uid, gid); `PuedeEscribir`/`PuedeLeer(ruta) error` (`access(2)`, nunca abre); `Leer(ruta) ([]byte, error)` relativo a `raiz` y acotado; `Listar(dir)`; `Ejecutar(ctx, cmd, args...) (string, error)` con `ErrSinComando` si no está en el PATH; `Espacio(ruta) (libre, total uint64, err)`; `UsuarioActual()`, `Grupos(usuario) ([]string, error)`; `EscribirPrueba(dir, n) (time.Duration, error)` (`CreateTemp(dir, ".diagnostico-escritura-*")`, write, `fsync`, close, `Remove` en `defer`); `RSS(pid) (bytes, error)` desde `/proc/<pid|self>/status` (`VmRSS`).
- **Puerto `Carga`**: `Medir(ctx, dirTrabajo, dirConfig) (Medicion, error)`; `Medicion{RSSBytes, PeorBusqueda, PeorSQLite time.Duration, Productos, Items int}`. El dominio solo compara contra umbrales: cada ❌ de RAM/búsqueda se prueba con una `Medicion` fija.
- **Unidad del servicio:** una sola llamada `systemctl show pos.service -p LoadState -p User -p SupplementaryGroups -p Environment -p MainPID`; se parsean esas claves. Del `Environment` se toma **solo** `POS_ARCA`. Sin unidad (`LoadState=not-found` o sin `systemctl`): usuario del servicio = usuario actual y `POS_ARCA` del proceso; el encabezado lo dice.
- **Chequeos** (orden fijo; etiqueta → ✅ / ❌ / ⚠):
  1. `Impresora`: `POS_IMPRESORA` existe, es dispositivo de caracteres (siguiendo `/dev/epson-pos`) y `access(W_OK)`. ❌ no existe / no es dispositivo / sin permiso. `falso` → ⚠ «simulada: no imprime en papel».
  2. `Regla udev`: `<raiz>/etc/udev/rules.d/99-epson-pos.rules` existe, legible y contiene `epson-pos`. ❌ falta / ilegible / sin `epson-pos`.
  3. `Grupos`: usuario del servicio en `lp` y `dialout` (por `/etc/group` o por `SupplementaryGroups` de la unidad). ❌ falta cada uno / usuario inexistente.
  4. `CUPS`: misma lógica que `scripts/mint/verificar-cups.sh`, solo lectura: `lpstat -v` sin `usb://`/`epson`/`tm-t20` (salida con error y sin líneas = sin impresoras; sin `lpstat` = ✅ «no hay CUPS»), ningún `blacklist usblp` en `<raiz>/etc/modprobe.d/*`, `usblp` en `/proc/modules`. **Nunca** se ejecuta `modprobe`. Nunca se imprime la salida de `lpstat` (puede traer URI con credenciales).
  5. `Carpetas y permisos`: `DirDatos`, `DirConfig`, `DirBackups`, `DirSecretos` existen, son carpetas del usuario del servicio, sin escritura de grupo/otros; `DirSecretos` sin bits de grupo/otros; `clave-datos` existe, dueño del servicio, modo `0600` exacto (RNF-04); `pos.db` si existe, del usuario del servicio. Solo `stat`: nunca se lee `clave-datos`. `EACCES` → ❌ «no se pudo comprobar: corré el diagnóstico como <usuario>».
  6. `Reloj`: `timedatectl show -p NTPSynchronized -p Timezone`: `NTPSynchronized=yes` y `Timezone=America/Argentina/Buenos_Aires`. ❌ sin sincronizar / otra zona / sin `timedatectl` («no se pudo comprobar»).
  7. `Espacio en disco`: `statfs(DirDatos)`: libre ≥ 5 GiB **y** ≥ 10 %. ❌ debajo / error.
  8. `Escritura en disco`: `EscribirPrueba(DirDatos, 1 MiB)` < 250 ms. ❌ lenta / no se pudo crear.
  9. `RAM del backend` (RNF-02): `Medicion.RSSBytes` ≤ 100 MiB. Si la unidad está activa, se agrega el RSS del servicio (`MainPID`) como dato, sin marca propia. ❌ encima / carga falló.
  10. `Búsqueda` (RNF-01): peor respuesta HTTP < 50 ms y peor consulta SQLite < 10 ms. ❌ cada una / carga falló.
  11. `Último backup` (RN-07, sec. 13.9): el `pos-backup-*.posbkp` más nuevo (por fecha de modificación) en `DirBackups`, legible (`access(R_OK)`) y > 0 bytes; se informa nombre, fecha local y tamaño. Nunca se abre ni se descifra. ❌ carpeta falta / sin backups / vacío / ilegible; ⚠ > 48 h.
  12. `UPS`: misma lógica que `scripts/mint/verificar-ups.sh` (`nut.conf` `MODE` en standalone/netserver/netclient, `upsmon.conf` con `MONITOR` y `SHUTDOWNCMD` activos) **y** `systemctl is-active nut-monitor`. ⚠ cada caso (sin UPS configurada avisa sin frenar, como T-PC6-17; Parada 1). Nunca se imprime la línea `MONITOR` (lleva la contraseña de upsmon).
  13. `Modo de ARCA`: `POS_ARCA` válido (reusa `arcaDe`): ✅ con el valor (`homologacion` o `produccion`); `falso` → ⚠ «simulado: no factura» (Parada 1). ❌ inválido, sin repetir el valor.
- **Carga sintética (real, no reimplementada):** en `os.MkdirTemp(DirDatos, ".diagnostico-")` (borrado con `defer os.RemoveAll`; al empezar se borran restos `.diagnostico-*` de una corrida cortada) con `datos/`, `secretos/` (0700), `backups/` y `config/` (copia de los `*.json` de `DirConfig`, solo lectura del original). El entorno del servidor temporal fija explícitamente las cuatro rutas (`POS_DIR_DATOS`, `POS_DIR_CONFIG`, `POS_DIR_SECRETOS`, `POS_DIR_BACKUPS`) dentro de `.diagnostico-*` y no hereda ninguna `POS_*` del proceso (Parada 1). 1) `inicializar` + `usuarios.FijarPINDueno` con un PIN aleatorio en memoria (nunca impreso); 2) `run(ctx, getenvTemporal, io.Discard, listo)` en el mismo proceso, `POS_DIRECCION=127.0.0.1:0` y todo falso (`POS_ARCA`, `POS_MP`, `POS_DRIVE`, `POS_LLM`, `POS_TERMINAL`, `POS_IMPRESORA=falso`, `POS_EAN=apagado`); 3) por HTTP en loopback: `POST /api/sesion/emparejar`, `POST /api/catalogo/importar/starpos` con un CSV sintético de 4.000 artículos (formato de `testdata/starpos/`, EAN-13 válidos `779…`, nombres de palabras comunes), `POST /api/caja/turno/apertura`, 50 × `POST /api/caja/ticket/escanear` con 50 códigos distintos; 4) `GET /api/caja/busqueda` tipo A (EAN exacto y prefijo), M (palabra y palabra con error de tipeo, RF-87) y B (referencia): 1 de calentamiento descartada y 10 por consulta, se toma el peor; 5) `RSS(self)` con la caja abierta y el ticket de 50 ítems; 6) cancelar `run`, abrir la base temporal con `db.AbrirExistenteSinMigrar` y medir 20 × `catalogo/adaptadores/sqlite.Repositorio.BuscarActivoPorCodigoBarra` (peor). Si el import no deja 4.000 o el ticket no tiene 50 ítems → error de carga.
- **Datos / estados / outbox:** sin migraciones, sin tablas nuevas, sin estados (7.4) ni eventos. La base del local nunca se abre.
- **Red:** ningún socket salvo el loopback del servidor temporal; nada de ARCA, MP, OFF, Drive ni Gemini.
- **`imprimir`:** después del informe, `enviarPaginaPrueba` (sin pulso, sin PIN, sin base) y un renglón 14 `Página de prueba` ✅/❌ con `mensajeFallaImpresora`. Sin `imprimir` no se abre el dispositivo.
- **Frontend:** ninguno.

## Contrato (subcomando; no hay API HTTP)
- **Uso:** `pos-server diagnostico [imprimir]`. Lee `POS_DIR_DATOS`, `POS_DIR_CONFIG`, `POS_DIR_SECRETOS`, `POS_DIR_BACKUPS`, `POS_IMPRESORA` como el servidor (por defecto, producción). Correrlo como el usuario del servicio (`sudo -u pos pos-server diagnostico`).
- **stdout** (UTF-8; el golden fija espacios):
```
Diagnóstico del POS — <versión> — 16/12/2026 10:32 (hora de Buenos Aires)
Usuario: <actual> · servicio: <usuario> [· sin unidad pos.service] · datos: <DirDatos>
Midiendo con 4.000 productos y un ticket de 50 ítems…
✅ OK     Impresora: /dev/epson-pos es un dispositivo y se puede escribir.
❌ FALLA  Regla udev: falta /etc/udev/rules.d/99-epson-pos.rules. Corré el instalador.
⚠ AVISO  Último backup: pos-backup-x.posbkp del 12/12/2026 18:05, 3,2 MiB (hace 4 días).
…
Resultado: 11 OK, 1 falla, 1 aviso.
```
  Cada renglón: `<marca> <Etiqueta>: <detalle>[. <qué hacer>]`, en rioplatense y sin jerga. Solo contiene rutas, usuarios, grupos, modos (`0640`), números y los valores cerrados (`MODE`, `POS_ARCA` válido).
- **stderr:** solo errores de uso o de configuración (`Uso: pos-server diagnostico [imprimir]`). Los logs del servidor temporal se descartan.
- **Códigos:** `0` sin ❌ (⚠ no cuenta); `1` con al menos un ❌ (incluida la página de prueba que falla); `2` uso inválido o `config.Cargar` falla.
- **Pantalla diferida:** ninguna (sin ruta ni pantalla; no va a `FRONTEND-PENDIENTE.md`; `ESTADO.md` → `cerrada`).

## Plan de pruebas
| Prueba | Tipo | Cubre (chequeo → cada ❌/⚠) | Archivo |
| :--- | :--- | :--- | :--- |
| `TestImpresora` | tabla | 1: no existe, no es dispositivo, sin escritura, ✅, `falso` ⚠ (RNF-05) | `diagnostico/chequeos_test.go` |
| `TestReglaUdev` | tabla | 2: falta, ilegible, sin `epson-pos`, ✅ (RNF-05) | ídem |
| `TestGrupos` | tabla | 3: sin `lp`, sin `dialout`, usuario inexistente, ✅ por `/etc/group`, ✅ por unidad (RNF-05) | ídem |
| `TestCUPS` | tabla | 4: `usb://`, `epson`, `tm-t20`, `blacklist usblp`, sin `usblp`, sin `lpstat` ✅, `lpstat` con error y vacío ✅; no ejecuta `modprobe` (sec. 13.2) | ídem |
| `TestPermisos` | tabla | 5: cada carpeta falta, dueño ajeno, escribible por otros, `secretos` abierta, `clave-datos` falta/`0640`/dueño ajeno, `pos.db` ajena, `EACCES`, ✅ (RNF-04) | ídem |
| `TestReloj` | tabla | 6: NTP `no`, otra zona, sin `timedatectl`, ✅ (RNF-15) | ídem |
| `TestEspacioYEscritura` | tabla | 7: < 5 GiB, < 10 %, error; 8: 250 ms (borde ❌), no se pudo crear, ✅ | ídem |
| `TestRAMYBusqueda` | tabla | 9: 100 MiB + 1 ❌, 100 MiB ✅, carga falló; 10: búsqueda 50 ms ❌, SQLite 10 ms ❌, carga falló, ✅; RSS del servicio como dato (RNF-01, RNF-02) | ídem |
| `TestUltimoBackup` | tabla | 11: sin carpeta, sin backups, 0 bytes, ilegible, > 48 h ⚠, ✅ el más nuevo; ignora `.backup-*.tmp` (RN-07) | ídem |
| `TestUPS` | tabla | 12: sin `nut.conf`, `MODE=none`, sin `upsmon.conf`, sin `MONITOR`, sin `SHUTDOWNCMD`, `nut-monitor` inactivo — todos ⚠, nunca ❌ — y ✅ (sec. 13.7) | ídem |
| `TestModoARCA` | tabla | 13: inválido ❌ (sin repetir el valor), `homologacion`/`produccion` ✅, `falso` ⚠, sin unidad → variable del proceso | ídem |
| `TestInforme_Golden` | golden | formato exacto (todo ✅; con fallas y avisos); códigos 0/1; ⚠ no cuenta | `diagnostico/informe_test.go` |
| `TestInforme_SinSecretos` | integración | marcas sembradas en `clave-datos`, `Environment` (`POS_MP_TOKEN=…`), `MONITOR … <clave>`, `lpstat` `ipp://u:<clave>@`, PIN de la carga: ninguna en stdout ni stderr (RNF-04) | ídem |
| `TestSistemaLinux` | integración | `Stat`/`access`/`Statfs`/`Leer` con `raiz` temporal; `EscribirPrueba` no deja archivos; `ErrSinComando`; comando fuera de la lista cerrada rechazado | `adaptadores/linux/sistema_test.go` |
| `TestDiagnostico_CargaReal` | integración | 4.000 productos y 50 ítems con el servidor real (adaptadores falsos, transporte solo-loopback, ADR 0049); `Medicion` con valores > 0; sin restos `.diagnostico-*` (RNF-01, RNF-02) | `cmd/server/diagnostico_test.go` |
| `TestDiagnostico_SoloLee` | integración | las cuatro carpetas reales separadas y sembradas (`POS_DIR_DATOS` con `pos.db`, `POS_DIR_SECRETOS` con `clave-datos`, `POS_DIR_CONFIG`, `POS_DIR_BACKUPS`) idénticas antes y después (nombres, modos, contenido); no crea `impresora-falsa.bin` sin `imprimir` | ídem |
| `TestDiagnostico_Imprimir` | golden | con `imprimir` y `POS_IMPRESORA=falso`, el archivo falso tiene la página de prueba existente y ningún `ESC p` | ídem |
| `TestDiagnostico_Uso` | tabla | `diagnostico foo` → 2 y uso; `config` inválida → 2; `txtUso` menciona `diagnostico` | ídem |
| `TestRunPruebaImpresora_*` existentes | regresión | la extracción de `enviarPaginaPrueba` no cambia `prueba-impresora` | `pruebaimpresora_test.go` |

## Verificación
- `make test`, `make lint`. e2e: no aplica (modo backend, sin cambios de rutas ni respuestas).
- [Persona] (T-PC6-08, no en esta tarea): correrlo en la PC del local y revisar los umbrales.

## Decisiones (Dueño delegado, a confirmar en Parada 1)
1. Medición: carga sintética con el **servidor real en el mismo proceso** sobre una carpeta temporal en la partición de datos; el RSS es del proceso del diagnóstico (cota conservadora: suma el cliente HTTP y el Argon2id del emparejado, como el servidor real). RSS del servicio en marcha, solo como dato.
2. No abre la base del local (ni en solo lectura).
3. Umbrales sin cifra en el maestro: escritura de 1 MiB + fsync < 250 ms; libre ≥ 5 GiB y ≥ 10 %; en `umbrales.go`, a validar en T-PC6-08.
4. Backup: ❌ solo si no hay (o está vacío/ilegible); ⚠ si tiene más de 48 h.
5. Temporales en `DirDatos/.diagnostico-*`, borrados siempre; los restos de una corrida cortada se borran al empezar.
6. Informe solo por stdout; sin archivo ni auditoría.
7. Códigos 0/1/2; ⚠ no cuenta como falla.
8. Comando de sistema ausente → ❌ «no se pudo comprobar» (nunca ✅ dudoso), salvo `lpstat` ausente = sin CUPS = ✅.
9. Marcas con texto: `✅ OK`, `❌ FALLA`, `⚠ AVISO`.
10. Página de prueba con el argumento `imprimir` (como `cajon`), sin PIN.
11. `POS_IMPRESORA=falso` → ⚠ (no ✅): en el local sería un error de instalación, pero no frena.
12. `POS_ARCA` y usuario del servicio se leen de `pos.service` (lo que fija T-PC6-17); sin unidad, del proceso.
- ADR: sí, uno corto (comando, umbrales, carga en el mismo proceso, códigos). Número: lo reserva el orquestador.
- Propuestas al maestro: ninguna. Dependencias nuevas: ninguna (solo biblioteca estándar: `syscall`, `os/user`, `os/exec`).
- Riesgo: **no alto**. No toca dinero, cobros, fiscal, estados, outbox, migraciones ni el código de cripto o secretos: solo hace `stat` de `secretos/` y la carga temporal genera y borra una clave descartable con el código existente. Por tocar `cmd/server` y mencionar secretos entra `revisor-seguridad`.
- Carriles: no reserva migración ni propuesta; ADR sí. Zonas calientes: ninguna (`main.go` solo suma un `case` y `txtUso`).

## Revisores previstos
revisor-alcance, verificador, revisor-seguridad (cmd/server, secretos, exec). `revisor-rendimiento` corre en el cierre de etapa. No aplican dinero, datos, pagos, fiscal, caja ni pruebas (sin riesgo alto).

## Fuera de alcance
- RAM de la interfaz y total ≤ 50 % de la RAM libre (`scripts/interfaz/medir-ram.sh`, T-PC6-08); reparar o instalar nada; balanza y etiquetas en hardware real; endpoint o pantalla.

## Riesgos
- Correrlo con otro usuario da ❌ de permisos y de carga: el encabezado y el detalle dicen con qué usuario correrlo.
- El servidor temporal en el mismo proceso puede tardar en un HDD (import + 50 escaneos): aviso «Midiendo…» y plazo total de 2 min para la carga.
- La copia de `config/` inválida hace fallar la carga: se informa como ❌ de RAM/búsqueda con «la configuración no es válida».
- `kill -9` deja `.diagnostico-*` (con una clave descartable, 0700) hasta la próxima corrida; no entra en el backup (solo empaqueta `pos.db`, `config/` y `clave-datos`).
- Alternativa descartada: medir solo el servicio en marcha (sin ticket de 50 ítems ni 4.000 productos garantizados).
- Alternativa descartada: semilla por SQL directo (reimplementa el catálogo; el import real es una transacción).

## Parada 1 (Dueño delegado, 2026-12-16)
Ronda 1: `CAMBIOS`, aplicados arriba: (1) UPS sin configurar = ⚠, nunca ❌ (T-PC6-17); (2) `POS_ARCA=falso` = ⚠; (3) la carga fija las cuatro rutas `POS_DIR_*` dentro de `.diagnostico-*` sin heredar `POS_*`, y `TestDiagnostico_SoloLee` comprueba las cuatro carpetas reales. Decisiones 1–12 confirmadas; el ADR dice que «solo lee» = «no toca nada existente ni deja restos» (la escritura de prueba y la carga son temporales y se borran). Riesgo normal confirmado; `revisor-seguridad` obligatorio.
