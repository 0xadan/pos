# Recuperar el sistema en otra PC

Para cuando se rompe la PC del local. **Imprimí esta hoja y guardala junto con la contraseña de las copias, fuera del local.** Lleva unos 15 minutos, sin contar la instalación de Linux Mint.

## Anotá esto hoy
- **Contraseña de las copias** (la terminal la llama también «frase del Dueño»; sin ella la copia no se abre): ______________________________
- **PIN del Dueño** (después de recuperar vale el que tenías cuando se hizo la copia): ____________
- **Cuenta de Google** donde se guardan las copias: ______________________________
- **Dónde está el instalador:** ______________________________

Si cambiás la contraseña de las copias, las copias viejas siguen abriendo con la anterior: anotá la nueva y no taches la vieja.

## Qué hace falta
1. **Una PC con Linux Mint**, con internet y un usuario que pueda usar `sudo`.
2. **El instalador. No viene dentro de la copia.** Guardalo hoy en un pendrive y también en tu Google Drive, y reemplazalo cada vez que actualices el sistema. Son estos archivos:
   - `pos-<versión>.tar.gz`
   - `pos-<versión>.tar.gz.sha256`
   - `pos-<versión>.tar.gz.firma` (si armás los paquetes firmados)
   - el `.deb` de la ventana de la caja

   Tiene que ser de la misma versión que usaba el local o de una más nueva. Si no lo tenés, se arma en otra PC desde el repositorio con `make paquete-release` y `make build-tauri`.
3. **La última copia.** Está en Google Drive, en la carpeta «POS Backups»: bajá la más nueva. El nombre empieza con `pos-backup-` y termina en `.posbkp`.

## Pasos
En la terminal, uno por vez. Cambiá lo que está entre `< >`. Al escribir la contraseña o el PIN no se ve nada: es normal.

1. Poné los archivos del instalador y la copia en tu carpeta personal y abrí ahí la terminal. Todavía no conectes la impresora.
2. Revisá que el instalador esté entero (tiene que decir que la suma coincide) y abrilo:
   ```bash
   sha256sum -c pos-<versión>.tar.gz.sha256
   tar -xzf pos-<versión>.tar.gz
   cd pos-<versión>
   ```
3. Instalá. Si el local ya facturaba de verdad:
   ```bash
   sudo POS_ARCA=produccion POS_TAURI_DEB="$HOME/<ventana de la caja>.deb" scripts/instalar.sh
   ```
   Si todavía estaba en pruebas, poné `homologacion` en lugar de `produccion`.
   Si la PC ya tenía el sistema instalado y pide **paquetes firmados**, no uses el de la carpeta que abriste: hace falta también el archivo `.firma` al lado del paquete y el comando es
   ```bash
   sudo POS_ARCA=produccion /opt/pos/scripts/instalar.sh --paquete "$HOME/pos-<versión>.tar.gz"
   ```
4. **No corras `primer-arranque.sh`**: es para empezar de cero.
5. Traé los datos. Te pide la contraseña de las copias:
   ```bash
   sudo scripts/restaurar.sh "$HOME/<archivo>.posbkp"
   ```
   Tiene que terminar con «Backup restaurado y servidor en funcionamiento». **Leé y anotá los avisos** que muestre sobre la facturación.
6. Conectá la impresora y reiniciá la PC. La caja se abre sola.

## Si algo no sale
- **«Esa frase no abre la copia»:** probá de nuevo; fijate mayúsculas y espacios. Si la cambiaste, probá la anterior.
- **«El archivo de la copia está dañado o incompleto»:** bajalo otra vez, o usá la copia anterior.
- **«Esa copia es de producción de ARCA…»** (o de otro modo): en el paso 3 quedó otro modo. Corré el comando que te muestra y repetí el paso 5.
- **«Hay una impresora USB/Epson dada de alta en CUPS»:** borrala en «Impresoras» de Mint y repetí el paso 3.
- **Pide el «PIN del Dueño» al recuperar:** esa PC ya tenía un PIN cargado. Es el de esa PC, no el de la copia. Si después pide escribir `VOLVER`, es porque se reemplaza lo que hay en ella: seguí solo si no lo necesitás.

## Qué revisar al final
- [ ] Entrás con el PIN del Dueño.
- [ ] Están los productos, los clientes con su deuda y el último cierre. **Lo que se vendió después de la copia no está.**
- [ ] Imprime. Se prueba con `sudo -u pos /opt/pos/current/pos-server prueba-impresora`.
- [ ] **Facturación:** la automática vuelve en pausa. Fijate en ARCA qué se facturó después de la copia y recién ahí reanudala en Configuración › Cuentas de cobro. Si quedaron facturas detenidas, están en «Facturas».
- [ ] En Configuración › Copias de seguridad, Google Drive figura conectado (si no, tocá «Conectar»). Hacé una copia nueva.
- [ ] Las fotos de productos y de boletas y las listas de corredores no vienen en la copia: hay que cargarlas de nuevo.
- [ ] Si la PC vieja vuelve a andar, no la uses para vender: quedarían dos sistemas distintos.
