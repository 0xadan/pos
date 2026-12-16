# Análisis — T-PC6-12 Diagnóstico para la puesta en marcha

**Modo backend:** toda la tarea es backend (subcomando de consola, sin pantalla). «Pantalla diferida»: ninguna.

## Tarea (del plan)
> `pos-server diagnostico`: informe de texto, sin secretos: impresora y regla `udev` (sin imprimir salvo que se pida la página de prueba), CUPS sin tomar la impresora, permisos de `/var/lib/pos`, NTP y zona horaria, espacio en disco, RAM del backend con 4.000 productos y ticket de 50 ítems, tiempos de búsqueda y de escritura en disco, último backup. Solo lee.
> *Acepta:* con adaptadores falsos y carpetas temporales, el informe marca ✅/❌ cada punto y una prueba cubre cada ❌ posible; ningún secreto aparece en el informe.

Marcas: ninguna (el Dueño lo corre al instalar, T-PC6-08).

## En alcance
| ID | Qué pide | Parte |
| :--- | :--- | :--- |
| RNF-01 | «búsqueda … backend responde en < 50 ms» con 4.000 productos; «consultas SQLite < 10 ms» | medir y marcar |
| RNF-02 | «backend ≤ 100 MB de RSS» con caja abierta y ticket de 50 ítems | solo el backend (la interfaz la mide `scripts/interfaz/medir-ram.sh`) |
| RNF-04 | `/var/lib/pos/secretos/clave-datos` dueño `pos`, `0600`; nunca secretos en logs | permisos + informe sin secretos |
| RNF-05 | Epson por `usblp`, `/dev/epson-pos`, usuario en grupos `lp` y `dialout`, udev | chequeo |
| RNF-15 | «NTP activo»; zona America/Argentina/Buenos_Aires | chequeo |
| Sec. 13 | pasos 1-3, 6, 7 (usuario, impresora sin CUPS, servicio/datos, reloj, UPS) y 9 (último backup; RNF-11) | chequeos de lectura |
| RN-07 | backup al Cierre Z | «último backup» y su antigüedad |

Escenarios `@PC-6`: ninguno menciona el diagnóstico; no hay CP. Criterio: el *Acepta* del plan.

## Chequeos (cada uno ✅/❌; umbral)
1. **Impresora**: `POS_IMPRESORA` existe, es dispositivo de caracteres/enlace y el usuario puede abrirlo para escribir (`access`, sin abrir ni escribir). `falso` = ✅ «simulada». Página de prueba solo con `--imprimir` (reusa `prueba-impresora`; sin pulso).
2. **Regla udev**: existe `99-epson-pos.rules` en `/etc/udev/rules.d` con `epson-pos` (sec. 13.2). Falta = ❌.
3. **Grupos** `lp` y `dialout` del usuario del servicio (RNF-05).
4. **CUPS**: sin impresora USB/Epson en `lpstat -v`, sin `blacklist usblp`, `usblp` cargado (misma lógica de `verificar-cups.sh`; «la impresora **no** se da de alta en CUPS»). Sin `lpstat` = ✅ «no hay CUPS».
5. **Permisos de datos**: `POS_DIR_DATOS`, `config/`, `backups/`, `secretos/` existen, dueño = usuario del servicio, escribibles; `secretos/` y `clave-datos` `0600` (RNF-04). Hoy el servidor ya los crea (`permisos_test.go`).
6. **NTP** (`timedatectl show -p NTPSynchronized`) y **zona** = America/Argentina/Buenos_Aires (RNF-15).
7. **Espacio en disco**: libre en la partición de `POS_DIR_DATOS`; sin umbral en el maestro (ver hueco 3).
8. **RAM** (RNF-02): RSS ≤ 100 MB (100 MiB, `VmRSS` de `/proc/self`) midiendo el propio proceso del diagnóstico tras la carga sintética (hueco 1).
9. **Búsqueda** (RNF-01): 4.000 productos sintéticos; < 50 ms por consulta (peor de N; incluye tolerante y por EAN), < 10 ms para una consulta SQLite simple.
10. **Escritura en disco**: tiempo de escribir+`fsync` un archivo temporal en la partición de datos; umbral en hueco 3.
11. **Último backup** (sec. 13.9, RN-07): existe y es legible (solo nombre, fecha, tamaño); antigüedad (hueco 4). Nunca se descifra.
12. **UPS/NUT** (sec. 13.7, T-PC6-17): servicio `nut-*` activo; sin NUT = ❌ con aviso. **POS_ARCA** informado (sin secretos), `produccion` solo se muestra.

## Reglas de CLAUDE.md que aplican
- **Solo lee**: no cambia nada del sistema (ni `chmod`, ni `modprobe`, ni `timedatectl set-*`). Sin secretos en informe ni logs (nunca leer ni imprimir `clave-datos`, tokens, PIN, frase; solo existencia y modo). Filtro de `slog` de secretos.
- **Impresora real nunca en pruebas** (`sin_impresora_real_test.go`): las pruebas usan `POS_IMPRESORA=falso` y rutas temporales. Red: no abre sockets; no consulta ARCA, MP, OFF ni Drive.
- Dominio sin adaptadores: chequeos tras interfaz (`Sistema`: exec, `/proc`, `statfs`) con adaptador real y falso. Tiempos y RAM con reloj/medidor inyectado para que la prueba de cada ❌ sea determinista.
- Subcomando en `main.go` junto a `prueba-impresora`; actualizar `txtUso` y `CHANGELOG`. Nuevo ADR (número con `scripts/agentes/reservar.py`). Mensajes en rioplatense, cortos.
- Offline: no requiere internet.

## Fuera de alcance
- RAM de la interfaz (Tauri/kiosco) y total ≤ 50 % de RAM libre → `medir-ram.sh` (T-PC1-08) y T-PC6-08.
- Reparar o instalar (el instalador y `verificar-*.sh` son de T-PC6-16/17); probar hardware real, balanza, etiquetas → Dueño en T-PC6-08 [Persona].
- Endpoint HTTP o pantalla: no (consola; sin API nueva).

## Dependencias
- Reusa: `config.Config` (rutas), `pruebaimpresora.go` (`impresoraDe`), `backups/servicio.Listar`, lógica de `scripts/mint/verificar-cups.sh`/`verificar-ups.sh`, catálogo y búsqueda tolerante (RF-87), semilla de pruebas (`semilla_test.go`).
- T-PC6-17 ya cerrada (NUT/POS_ARCA). Deja el comando listo para el cierre en la PC real.

## Huecos y preguntas (propuesta conservadora; ninguno bloquea)
| # | Pregunta | Opciones | Recomendación |
| :--- | :--- | :--- | :--- |
| 1 | ¿Cómo medir RAM/búsqueda con 4.000 productos y 50 ítems sin tocar nada? | a) base **temporal** (`os.MkdirTemp` en la partición de datos o `/tmp`) con productos sintéticos y venta de 50 ítems en memoria, medido en el proceso del diagnóstico; b) leer RSS del servicio en marcha; c) ambas | **a**, y como dato informativo el RSS del servicio si `pos.service` está activo (solo lectura de `/proc/<pid>/status`). El RSS del diagnóstico es cota del backend; se aclara en el informe. Nunca se escribe en la base real. |
| 2 | ¿Abre la base del local? | a) no; b) solo lectura (`mode=ro`) | **a**: no hace falta (backup se ve por archivos de `backups/`; fiscal/ARCA no se consulta). Evita bloqueos con el servicio en marcha. |
| 3 | Umbrales sin cifra en el maestro: escritura en disco, espacio libre | escritura+fsync de 1 MiB: a) < 100 ms, b) < 250 ms; libre: a) ≥ 5 GiB, b) ≥ 10 % | escritura **< 250 ms** y libre **≥ 5 GiB y ≥ 10 %** (HDD, PC de entrada); configurables por constantes, a validar por el Dueño en T-PC6-08. |
| 4 | Antigüedad del último backup | a) ≤ 2 días; b) cualquiera existente; c) ❌ solo si no hay | **c** con ⚠ informativo > 2 días; sin backups = ❌. |
| 5 | Archivo temporal de escritura: ¿dónde? | a) `POS_DIR_DATOS/.diag-<pid>` y borrar; b) `/tmp` | **a** (mide el disco real, partición de datos), borrado siempre (`defer`); «solo lee» = no deja cambios ni toca archivos existentes. Si no se puede crear, ❌ «no escribible». |
| 6 | ¿Dónde sale el informe? | a) stdout; b) además archivo | **a** solo stdout (respeta «solo lee»); redirigible. Sin archivo ni auditoría. Errores a stderr. |
| 7 | Código de salida | a) 0 siempre; b) 0 si todo ✅, 1 si hay ❌ | **b**; 2 para uso inválido. ⚠ no cuenta como fallo. |
| 8 | Chequeos de sistema sin binario (`timedatectl`, `lpstat`, NUT) | ❌ o «no se pudo comprobar» | ❌ con texto «no se pudo comprobar» (nunca ✅ dudoso). |
| 9 | Marcador ✅/❌ y UTF-8 | con emoji o texto `OK`/`FALLA` | emoji del plan + texto (`✅ OK`, `❌ FALLA`) para terminales sin fuente. |
| 10 | `--imprimir` | flag o argumento `imprimir` | argumento `imprimir` (igual que `cajon`); sin PIN, como la página de prueba. |

## Riesgos
- Falsos ❌ en desarrollo (sin udev, sin NUT): que cada chequeo sea omitible con `POS_IMPRESORA=falso` o distinguible como «no aplica».
- Medición en el proceso del diagnóstico ≠ servicio real (Go GC): documentarlo; cota conservadora.
- Filtración: rutas y nombres de usuario son aceptables; nunca contenido de `secretos/`. Prueba que busca valores sembrados en el informe.
- Pruebas lentas/inestables por tiempos: inyectar reloj y medidor; una prueba por cada ❌ posible (≈12).
