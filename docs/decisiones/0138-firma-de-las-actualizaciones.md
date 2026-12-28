# 0138 — Firma de las actualizaciones

- Estado: **aceptada (2026-12-27, opción A)**; programada en T-NUE-153
- Tarea: AUD-B-021 (auditoría 2026-12-26, B-021 y N-06; decisión D8, opción b)
- Completa: ADR 0027 (enmienda del 2026-12-27)

## Contexto

`actualizar.sh` corre con `sudo` y deja el programa del paquete como servicio, con acceso a la clave de datos, los tokens de Mercado Pago y los certificados de ARCA. Hoy comprueba que el paquete no esté dañado (suma SHA-256), no que lo haya armado el Dueño. Desde la enmienda del ADR 0027 la suma de un paquete bajado se escribe a mano y la del pendrive se muestra antes del PIN, pero eso depende de que alguien compare 64 caracteres.

Una firma lo resuelve sin depender de la vista: el paquete se firma en la PC donde se arma, con una clave que nunca llega a la PC del local, y la PC del local solo acepta paquetes firmados con esa clave.

## Opciones

| | Opción | A favor | En contra |
| :-- | :-- | :-- | :-- |
| A | **Firma Ed25519 hecha y verificada por `pos-server`** (`crypto/ed25519` de la biblioteca estándar). La clave pública queda en la PC del local, en un archivo de root | Sin dependencias ni programas nuevos. Lo verifica el programa **ya instalado**, no el del paquete. Se puede cambiar la clave sin reinstalar | Hay que cuidar un archivo más (la clave privada) en la PC de armado |
| B | La misma firma, con la clave pública metida en el programa al compilar | No hay archivo de clave en la PC del local | Cambiar la clave obliga a pasar por una actualización firmada con la vieja; si se pierde, hay que reinstalar a mano |
| C | `gpg`, `minisign` u `openssl` | Herramientas conocidas | Programas y formatos nuevos en las dos PC; `minisign` no viene en Mint |
| D | Quedarse con la suma comparada a mano | Nada que hacer | Depende de que alguien compare |

## Decisión: A

1. **Clave.** `pos-server firma-clave nueva` (en la PC de armado) crea un par Ed25519 y escribe la privada en un archivo `0600` fuera del repositorio (por defecto `~/.config/pos/firma-actualizaciones.clave`), cifrada con una contraseña que se pide sin eco (Argon2id + AES-256-GCM, como la frase del Dueño). Muestra la clave pública en una línea.
2. **Firmar.** `empaquetar-release.sh` llama a `pos-server firmar-paquete <paquete>`: pide la contraseña y deja al lado `pos-<versión>.tar.gz.firma` (la firma del SHA-256 del paquete, con un prefijo fijo `pos-actualizacion-v1`). Sin clave, el paquete sale sin firma y lo dice.
3. **Instalar la clave pública.** `instalar.sh` la copia a `/etc/pos/firma-actualizaciones.pub` (carpeta y archivo de root, `0644`) cuando el paquete trae `firma-actualizaciones.pub` **y todavía no hay ninguna instalada**: nunca pisa una clave que ya está. Después solo se cambia a mano, con `sudo`. Admite más de una línea (para cambiar de clave sin quedar afuera). No va en `/var/lib/pos/config/`: esa carpeta es del usuario del servicio (`instalar.sh` le hace `chown -R` en cada reinstalación), así que el programa podría cambiar la clave, y además entra en las copias y vuelve al restaurar (revisor de seguridad, 2026-12-27).
4. **Verificar.** `actualizar.sh` llama a `"$RELEASE_ANTERIOR/pos-server" verificar-paquete <paquete> <firma>` **antes** de descomprimir. Si hay clave pública instalada y la firma falta o no coincide, corta. La suma SHA-256 se sigue comprobando (detecta un archivo dañado con un mensaje más claro).
5. **Transición.** Mientras no haya clave pública instalada, `actualizar.sh` sigue como hoy y avisa «Este paquete no está firmado». Con la clave instalada, un paquete sin firma no entra. No hay opción para saltear la verificación.
5 bis. **Versiones viejas.** Con la clave instalada, `actualizar.sh` no instala una versión menor que la de hoy aunque esté bien firmada (un paquete viejo con una falla ya corregida sigue teniendo firma buena). Para volver atrás está `volver-atras.sh`, que usa lo que ya está en la PC.
5 ter. **Reinstalar a mano.** El aviso «descomprimí el paquete y corré `sudo scripts/instalar.sh`» (el que sale si la vuelta atrás falla) hace correr guiones del paquete sin mirar la firma. Con la clave instalada, ese aviso pasa a indicar primero `pos-server verificar-paquete` con el programa ya instalado, y `instalar.sh` corta si encuentra una clave instalada y el paquete del que salió no trae una firma que coincida.
6. **Lo que no cubre.** Quien ya es root en la PC del local puede cambiar la clave pública; la firma no protege de eso ni pretende. Tampoco protege si se pierde o se copia la clave privada: por eso va cifrada y fuera del repositorio.

## Consecuencias

- Dos subcomandos nuevos (`firma-clave`, `firmar-paquete`) y uno de verificación (`verificar-paquete`), sin dependencias nuevas.
- Un paso más al armar el paquete: escribir la contraseña de la clave.
- Si el Dueño pierde la clave privada: crea otra y cambia el archivo de la clave pública a mano, con `sudo`, en la PC del local.
- Pruebas: firma buena, firma de otro paquete, firma con otra clave, paquete cambiado después de firmar, sin clave instalada (transición), y que `actualizar.sh` no descomprime nada si la firma falla.

## Preguntas para el Dueño

1. ¿Va la opción A?
2. ¿Dónde se arma el paquete hoy: en esta PC de desarrollo o en otra? Ahí vive la clave privada.
3. ¿La clave privada lleva contraseña (recomendado) o alcanza con el archivo `0600`?

## Cómo quedó (2026-12-27)

- **«Versión menor» (5 bis) se mide por la fecha de armado, no por el nombre.** La versión sale de `git describe` (`etapa-pc-6-582-g…`), que no se puede ordenar: cambiar de tag haría pasar por vieja una versión nueva. `empaquetar-release.sh` escribe `ARMADO` (UTC, `AAAAMMDDhhmmss`) dentro del paquete, así que queda firmada; con la clave instalada no entra un paquete armado antes que la versión de hoy, ni uno sin ese archivo.
- **`instalar.sh` (5 ter):** con una clave instalada se usa **el que ya está en la PC**: `sudo /opt/pos/scripts/instalar.sh --paquete <paquete.tar.gz>` (con su `.firma` al lado). Comprueba la firma antes de descomprimir y de correr nada del paquete, aplica la misma regla de `ARMADO` que `actualizar.sh` e instala desde una descompresión propia. Sin `--paquete` solo instala lo que ya está en `/opt/pos`; `--paquete` con `POS_BINARIO` es un error. Correr como root el `instalar.sh` de una carpeta descomprimida a mano ejecuta guiones sin verificar: el corte que hace ese guion no protege de un paquete armado con mala intención.
- **Programa que comprueba:** el activo. Si es anterior a la firma (tras `volver-atras.sh`), `actualizar.sh` e `instalar.sh` usan solos el `pos-server` de otra versión guardada en `/opt/pos/releases/`, solo si la carpeta y el programa son de root y nadie más puede escribirlos. Si ninguno sabe, cortan. La salida manual está en `docs/runbooks/actualizaciones-firmadas.md`; la clave pública no se mueve.
- La clave pública que trae un paquete se valida antes de instalarla, y `empaquetar-release.sh` comprueba con ella la firma recién hecha (si el `.pub` no es el de la privada, borra el paquete).
- `firma-clave nueva` escribe además `<clave>.pub`; `empaquetar-release.sh` la copia al paquete. La clave privada no se puede crear dentro del repositorio.
- Preguntas para el Dueño: 1, opción A. 2 sin contestar: la clave vive en la PC donde se arme el paquete (ruta por defecto, o `--clave` / `POS_FIRMA_CLAVE`). 3: con contraseña (lo recomendado), de 8 caracteres o más.
