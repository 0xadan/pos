# 0070 — Diagnóstico para la puesta en marcha

- Estado: aceptada (2026-12-16, Dueño delegado); los umbrales se validan en la PC del local con T-PC6-08 [Persona]
- Tarea: T-PC6-12
- Requisitos: RNF-01, RNF-02, RNF-04, RNF-05, RNF-15, RN-07; ADR 0018, 0037, 0049, 0066

## Contexto
La PC del local depende de piezas que el instalador no comprueba de punta a punta: la impresora y su regla udev, los grupos `lp` y `dialout`, CUPS, permisos de `secretos/`, la hora por NTP, el espacio y la velocidad del disco, la memoria del backend, la búsqueda con el catálogo real, el último backup, la UPS y el modo de ARCA. Hasta ahora eso se revisaba con scripts sueltos (`scripts/mint/verificar-*.sh`) o a mano, y no se medía la RAM ni la búsqueda con un catálogo del tamaño del local (RNF-01, RNF-02). Hace falta un solo comando que lo revise todo antes de dar la puesta en marcha por buena, sin cambiar nada del sistema.

## Opciones
| Opción | A favor | En contra |
| :--- | :--- | :--- |
| A. Seguir con scripts sueltos por tema | Ya existen algunos; sin código nuevo | No mide RAM ni búsqueda; hay que correr varios y leer varias salidas |
| B. Endpoint HTTP de diagnóstico | Lo ve la pantalla y la fase Android | Expone datos del sistema por API; necesita sesión; no sirve si el servicio no arranca, que es justo cuando hace falta |
| C. Subcomando de consola `pos-server diagnostico [imprimir]` que lee el sistema y mide con una carga sintética temporal | Un solo comando; corre aunque el servicio esté caído; no agrega superficie de red ni pantalla | Tarda unos 20 s; la medición es del proceso del diagnóstico y no del servicio |
| D. Medir solo el servicio en marcha | No crea nada temporal | No garantiza 4.000 productos ni un ticket de 50 ítems; depende de lo que el local tenga cargado |

## Decisión
Opción **C**.

- **Comando:** `pos-server diagnostico [imprimir]`, corrido como el usuario del servicio (`sudo -u pos pos-server diagnostico`). Lee las rutas `POS_DIR_*` y `POS_IMPRESORA` igual que el servidor. Imprime 13 renglones (`✅ OK`, `❌ FALLA`, `⚠ AVISO`) por stdout. Con `imprimir` agrega la página de prueba existente (`enviarPaginaPrueba`), sin pulso de cajón y sin PIN.
- **Códigos de salida:** `0` sin ❌ (⚠ no cuenta); `1` con al menos un ❌ (incluida la página de prueba fallida); `2` uso inválido o `config.Cargar` falla.
- **Umbrales** (en el código, `backend/internal/shared/diagnostico/puertos.go`, no en el documento maestro):

| Medida | Umbral | Marca si no se cumple |
| :--- | :--- | :--- |
| Escritura de 1 MiB con fsync | menos de 250 ms | ❌ |
| Espacio libre | al menos 5 GiB **y** al menos 10 % | ❌ |
| Último backup | existe, legible, más de 0 bytes | ❌ si no hay o no se puede leer; ⚠ si tiene más de 48 h |
| RSS del proceso del diagnóstico | 100 MiB o menos | ❌ |
| Búsqueda (peor HTTP) | menos de 50 ms | ❌ |
| Consulta SQLite (peor) | menos de 10 ms | ❌ |

- **Carga sintética en el mismo proceso:** el diagnóstico crea una carpeta `POS_DIR_DATOS/.diagnostico-*` con `datos/`, `secretos/` (0700), `backups/` y `config/` (copia de los `*.json`; el original no se toca). Fija las cuatro rutas `POS_DIR_*` dentro de esa carpeta y no hereda ninguna otra `POS_*` del proceso: todos los adaptadores van en falso y el servidor escucha en `127.0.0.1:0`. Ahí inicializa la base, fija un PIN aleatorio que nunca se imprime, empareja, importa 4.000 artículos por el import real de StarPOS, abre la caja, escanea 50 códigos distintos y mide las búsquedas. Después mide 20 consultas por EAN sobre la base temporal. La carpeta se borra al final. La base del local nunca se abre.
- **Qué significa «solo lee»:** no toca nada existente ni deja restos. Las únicas escrituras son temporales (la escritura de prueba y la carpeta `.diagnostico-*`) y se borran siempre; si un `kill -9` deja restos, la próxima corrida los borra antes de empezar. No se escribe archivo de informe, ni auditoría, ni se cambia la configuración.
- **Lo que no se mide ni se toca:** no se ejecuta `modprobe`, no se imprime la salida de `lpstat` (puede traer credenciales en la URI), no se imprime la línea `MONITOR` de la UPS, no se lee `clave-datos` (solo `stat`) y no se abre ningún backup.
- **UPS y modo de ARCA:** una UPS sin configurar es ⚠ y no ❌ (lo mismo que el instalador de T-PC6-17). `POS_ARCA=falso` es ⚠ «simulado: no factura». Un valor de `POS_ARCA` inválido es ❌ y no se repite en el informe.
- **Sin pantalla y sin API:** no hay ruta HTTP ni entrada en `docs/tareas/historial/FRONTEND-PENDIENTE-2026-12.md`.

## Consecuencias
- Corre sin internet, sin ARCA, sin Mercado Pago, sin Drive y sin Gemini. Solo hay sockets de loopback del servidor temporal (ADR 0049).
- El RSS medido es del proceso del diagnóstico, que suma el cliente HTTP y el Argon2id del emparejado; es una cota conservadora. El RSS del servicio en marcha se informa como dato, sin marca propia.
- En un HDD con el catálogo lleno, la carga puede tardar más y dar un falso ❌ de búsqueda o de RAM; el plazo total es de 2 min y el informe dice «Midiendo…» mientras corre.
- Los umbrales son una decisión del Dueño delegado, a confirmar con la PC real en T-PC6-08. Cambiarlos es editar las constantes y actualizar el golden de `informe_test.go` si cambia el formato.
- Cambios en `CLAUDE.md`: un renglón en «Hardware» que nombra el subcomando y este ADR. Hay que regenerar los adaptadores con `python3 scripts/agentes/generar.py`.
- Sin migraciones, sin tablas, sin estados (documento maestro 7.4), sin eventos ni dependencias nuevas: solo biblioteca estándar.

## Cómo se revierte
Quitar el `case` de `diagnostico` en `backend/cmd/server/main.go` y su línea en `txtUso`; borrar `backend/internal/shared/diagnostico/` y `backend/cmd/server/diagnostico*.go`; quitar el renglón de `CLAUDE.md` y regenerar. No hay datos que migrar ni restaurar: el comando no guarda nada.

## Enmienda del 2026-12-29: 14 renglones, con «Celulares» (ADR 0142)
Origen: T-AND1-01. El diagnóstico suma el renglón 14, «Celulares»: lo que Tailscale dice de sí mismo (conectado, mismo nombre, puerto, Funnel apagado, vencimiento de la clave), con consultas de solo lectura. Nunca da FALLA: la caja no depende de los celulares. Si los celulares no están configurados, sale OK «sin configurar: se usa solo la PC».
