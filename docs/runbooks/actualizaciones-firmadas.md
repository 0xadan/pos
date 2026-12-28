# Actualizaciones firmadas (ADR 0138)

Si la PC del local tiene la clave de firma (`/etc/pos/firma-actualizaciones.pub`), solo entran paquetes firmados. Copiá siempre los tres archivos juntos: el `.tar.gz`, el `.sha256` y el `.firma`.

## Actualizar

```bash
sudo /opt/pos/scripts/actualizar.sh <paquete.tar.gz>
```

## Volver a instalar (por ejemplo, si cambió `pos.service`)

Con la caja cerrada, y siempre con el `instalar.sh` que **ya está instalado**. No descomprimas el paquete ni corras como `sudo` nada de lo que trae.

```bash
sudo systemctl stop pos.service
sudo /opt/pos/scripts/instalar.sh --paquete <paquete.tar.gz>
sudo systemctl start pos.service
```

## Comprobar un paquete sin instalar nada

```bash
sudo /opt/pos/current/pos-server verificar-paquete <paquete.tar.gz> <paquete.tar.gz.firma>
```

Después de volver atrás, el programa activo puede ser anterior a la firma y contestar con la ayuda general. Usá el de otra versión que ya está en la PC (`ls /opt/pos/releases/`):

```bash
sudo /opt/pos/releases/<versión>/pos-server verificar-paquete <paquete.tar.gz> <paquete.tar.gz.firma>
```

`actualizar.sh` e `instalar.sh` hacen esto solos.

## «Ninguna versión instalada en esta PC sabe comprobar firmas»

No debería pasar. Es para quien mantiene el sistema; no muevas ni borres la clave pública.

1. Copiá el paquete y su `.firma` a una carpeta de la PC (no los uses desde el pendrive).
2. En la PC donde se arman los paquetes, comprobá ese mismo archivo: `pos-server verificar-paquete --publica <clave>.pub <paquete> <firma>`, y anotá `sha256sum <paquete>`.
3. En la PC del local, `sha256sum <paquete>` tiene que dar lo mismo, carácter por carácter. Si no, cortá acá.
4. Poné el programa de ese paquete en una carpeta de versiones y repetí la actualización:
   ```bash
   sudo mkdir -p /opt/pos/releases/verificador
   sudo tar -xzf <paquete.tar.gz> --no-same-owner --no-same-permissions --strip-components=1 -C /opt/pos/releases/verificador pos-<versión>/pos-server
   sudo chmod 0755 /opt/pos/releases/verificador /opt/pos/releases/verificador/pos-server
   ```
