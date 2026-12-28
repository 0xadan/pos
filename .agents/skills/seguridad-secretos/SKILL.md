---
name: seguridad-secretos
description: Seguridad del POS — clave de datos local de 256 bits y cifrado AES-256-GCM de secretos, frase del Dueño con Argon2id para los backups y para poner un PIN nuevo por terminal, PIN con Argon2id y verificación reutilizable "requiere PIN", tabla de acciones sensibles RN-21 con LOG_AUDITORIA de solo agregado, filtro de slog que nunca escribe secretos, API sin secretos, permisos de archivos y backend solo en 127.0.0.1. Usala al tocar cripto, usuarios, PIN, auditoría, logs, configuración o instalación.
---

# Seguridad, secretos, PIN y auditoría

Fuentes: `CLAUDE.md`, RNF-04, RF-26, RF-46, RN-21, 13, T-PC1-04.

## Dos claves (RNF-04)
| | Clave de datos | Frase del Dueño |
| :--- | :--- | :--- |
| Qué es | 32 bytes aleatorios (`crypto/rand`) | texto que el Dueño guarda fuera de la PC |
| Dónde | `/var/lib/pos/secretos/clave-datos`, `0600`, carpeta `0700`, dueño `pos` (`systemd-creds` si está) | en ningún lado del sistema; se guarda solo la clave que sale de ella, cifrada con la clave de datos (AAD `backup.clave_frase`, ADR 0063) |
| Para qué | cifrar certificados, tokens, credenciales → el servicio arranca solo tras un corte | Argon2id → clave que cifra backups y **envuelve la clave de datos** dentro del backup; también permite poner un PIN nuevo del Dueño (ADR 0121) |
| Cuándo se pide | nunca | al cargarla (dos veces, con PIN), al restaurar, en `dueno-pin restablecer` (solo por terminal, nunca por la API) y al actualizar sin frase cargada (dos veces, ADR 0027, B-009); el Cierre Z no la pide |
Rutas configurables; en pruebas, `t.TempDir()`. Verificar permisos al arrancar (avisar si son más abiertos).

**Clave de firma de las actualizaciones** (ADR 0138): es otra clave, no se mezcla con las dos de arriba. La privada es Ed25519, cifrada con contraseña (Argon2id + AES-256-GCM), vive en la PC de armado fuera del repo (`~/.config/pos/firma-actualizaciones.clave` o `POS_FIRMA_CLAVE`); la pública va en `/etc/pos/firma-actualizaciones.pub` (root, `0644`).

## AES-256-GCM
```go
bloque, _ := aes.NewCipher(clave)          // 32 bytes
gcm, _ := cipher.NewGCM(bloque)
nonce := make([]byte, gcm.NonceSize())     // 12 bytes, crypto/rand, NUEVO en cada cifrado
_, _ = rand.Read(nonce)
cifrado := gcm.Seal(nil, nonce, plano, []byte(aad)) // aad ata el secreto a su uso: "mp_token:cuenta=3"
guardado := append([]byte{version}, append(nonce, cifrado...)...)
```
Byte de versión para poder rotar formato. Descifrar con el mismo AAD; error → "Secreto dañado", nunca el detalle.

## Argon2id (`golang.org/x/crypto/argon2`)
- Sal de 16 bytes aleatoria; salida 32 bytes; guardar en formato PHC `$argon2id$v=19$m=…,t=…,p=…$<sal>$<hash>` para poder subir parámetros.
- PIN: parámetros moderados para la PC modesta (punto de partida OWASP: m=19 MiB, t=2, p=1); medir < 300 ms en la PC del local.
- Frase del Dueño: parámetros más altos (se usa poco).
- Comparación con `subtle.ConstantTimeCompare`.
- Un PIN de 4–6 dígitos es débil si roban la base: considerar un *pepper* HMAC con la clave de datos (decisión con ADR en T-PC1-04).

## PIN y RN-21
Servicio reutilizable: `RequierePIN(ctx, accion, operador) (autorizante, error)`.
- PIN incorrecto → rechazo + registro en `LOG_AUDITORIA`.
- PC-1: siempre se pide el PIN del Dueño en las acciones marcadas (como confirmación). Desde PC-4 no se pide si el operador ya es el Dueño; bloqueo tras `pin_intentos_max` fallos.

| Acción | PIN | Auditoría |
| :--- | :---: | :---: |
| Anular venta confirmada / devolución | Sí | Sí |
| Descuento manual `D` | Sí | Sí |
| Recargo manual `E` | No | Sí |
| Abrir cajón sin venta `G` | Sí | Sí |
| Fiado por encima del límite | Sí | Sí |
| Confirmar a mano un cobro digital | Solo Cajero | Sí |
| Cancelar ticket con ítems `F11` | No | Sí |
| Borrar ítem `Supr` | No | Sí |
| Retiro `R`, pago a proveedor `Y`, ingreso `Alt+I` | No | Sí |
| Cierre X y Z | No | Sí |
| Cambio de precio o costo | No | Sí (+ historial) |
| Reimpresión de ticket o cierre | No | Sí |
| Cambio de configuración, flags o usuarios | Sí | Sí |
| Restaurar backup o actualizar | Sí | Sí |

`LOG_AUDITORIA(usuario_id, autorizado_por, dispositivo_id, accion, entidad, entidad_id, detalle_json, fecha_hora)`: solo agregado (triggers que impiden `UPDATE`/`DELETE`). `detalle_json` sin secretos.

## Logs sin secretos
- Tipo `Secreto` que implementa `slog.LogValuer` (devuelve `"[REDACTADO]"`), `String()` y `MarshalJSON` redactados.
- `Handler` envoltorio con `ReplaceAttr` que redacta claves con `token|clave|secret|password|pin|frase|cert|authorization|sign`.
- Prueba: capturar logs en un `bytes.Buffer`, ejercitar el flujo con un secreto conocido y afirmar que no aparece (criterio de T-PC1-04).

## API y red
- La API nunca devuelve secretos: `{"token_configurado": true}`.
- Fase PC: escuchar en `127.0.0.1:<puerto>` (nunca `":puerto"` ni `0.0.0.0`). Desde AND-1, también Tailscale con token por dispositivo.
- Validar rutas de archivos recibidas (sin `..`).
